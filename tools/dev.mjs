// Runs every server process from source against the services of compose.yaml, and a stand-in for
// GitHub that signs in whoever types a name. For development only: every key below is public.
//
//   mise run dev                 start this checkout's stack and print its endpoints
//   mise run dev:down            remove its backing containers, retaining volumes
//
// DATABASE_URL and OBJECTS_ENDPOINT point it at other services.
import { execFileSync, spawn } from 'node:child_process';
import { createHash } from 'node:crypto';
import { once } from 'node:events';
import { createServer } from 'node:http';
import { mkdirSync, mkdtempSync } from 'node:fs';
import { createServer as createProbe } from 'node:net';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

const checkout = createHash('sha256').update(process.cwd()).digest('hex').slice(0, 16);
const compose = (...args) => execFileSync('docker-compose', ['-p', `facetline-${checkout}`, ...args],
  { encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'] }).trim();
if (process.argv[2] === 'down') {
  compose('down');
  process.exit();
}
const services = [];
if (!process.env.DATABASE_URL) services.push('postgres');
if (!process.env.OBJECTS_ENDPOINT) services.push('objects');
if (services.length) compose('up', '--detach', '--wait', ...services);
const owner = process.env.DATABASE_URL ?? `postgres://facetline:facetline@${compose('port', 'postgres', '5432')}/facetline`;
const objects = process.env.OBJECTS_ENDPOINT ?? `http://${compose('port', 'objects', '7070')}`;

// The sign-in listener leases a whole block before we probe the other ports. Even two
// simultaneous starts with the same preferred block cannot hand it to different stacks.
const host = '127.0.0.1';
const signIn = createServer();
async function allocate() {
  const roles = ['github', 'site', 'api', 'bot', 'live', 'house', 'arenaMetrics', 'jobsMetrics', 'webMetrics'];
  const blocks = Math.floor(20000 / roles.length);
  const preferred = parseInt(checkout.slice(0, 8), 16) % blocks;
  for (let attempt = 0; attempt < blocks; attempt++) {
    const base = 10000 + ((preferred + attempt) % blocks) * roles.length;
    const ports = {};
    try {
      for (const [index, role] of roles.entries()) {
        const listener = index === 0 ? signIn : createProbe();
        ports[role] = base + index;
        await once(listener.listen(ports[role], host), 'listening');
        if (listener !== signIn) listener.close();
      }
      return ports;
    } catch (error) {
      if (error.code !== 'EADDRINUSE') throw error;
      if (signIn.listening) signIn.close();
    }
  }
  throw new Error('No free development port block');
}
const ports = await allocate();
const address = (port) => `${host}:${port}`;
const app = process.env.PUBLIC_URL ?? `http://${address(ports.site)}`;
const api = `http://${address(ports.api)}`;
const github = `http://${address(ports.github)}`;
const key = (name) => createHash('sha256').update(`development ${name}`).digest('hex');
const as = (role) => {
  const url = new URL(owner);
  url.username = `facetline_${role}`;
  url.password = key(role);
  return url.href;
};

const binary = join(mkdtempSync(join(tmpdir(), 'facetline-')), 'facetline');
execFileSync('go', ['build', '-o', binary, './server/cmd/facetline'], { stdio: 'inherit' });
const passwords = { ARENA_DB_PASSWORD: key('arena'), WEB_DB_PASSWORD: key('web'), JOBS_DB_PASSWORD: key('jobs') };
const admin = (...args) =>
  execFileSync(binary, ['admin', ...args], { stdio: 'inherit', env: { ...process.env, ...passwords, DATABASE_URL: owner, HOUSEBOTS_KEY: key('house') } });
admin('migrate');
admin('init');

const stores = {
  OBJECTS_ENDPOINT: objects, OBJECTS_REGION: 'us-east-1', OBJECTS_PUBLIC_BUCKET: 'facetline-public', OBJECTS_PRIVATE_BUCKET: 'facetline-private',
  OBJECTS_ACCESS_KEY_ID: 'facetline', OBJECTS_SECRET_ACCESS_KEY: 'facetline-dev-secret',
};
const data = `${objects}/facetline-public`;

// Anybody may read the public bucket, and the web app's pages both, as in production.
const configure = (bucket, what, body) =>
  execFileSync('curl', ['--silent', '--show-error', '--fail', '--aws-sigv4', 'aws:amz:us-east-1:s3',
    '--user', `${stores.OBJECTS_ACCESS_KEY_ID}:${stores.OBJECTS_SECRET_ACCESS_KEY}`, '--request', 'PUT', `${objects}/${bucket}?${what}`,
    '--header', `Content-MD5: ${createHash('md5').update(body).digest('base64')}`,
    '--header', `x-amz-content-sha256: ${createHash('sha256').update(body).digest('hex')}`, '--data-binary', '@-'], { input: body });
configure('facetline-public', 'policy', JSON.stringify({
  Version: '2012-10-17', Statement: [{ Effect: 'Allow', Principal: '*', Action: 's3:GetObject', Resource: 'arn:aws:s3:::facetline-public/*' }],
}));
for (const [bucket, origin] of [['facetline-public', '*'], ['facetline-private', app]]) {
  configure(bucket, 'cors', `<CORSConfiguration><CORSRule><AllowedOrigin>${origin}</AllowedOrigin><AllowedMethod>GET</AllowedMethod></CORSRule></CORSConfiguration>`);
}

const journal = join('.dev', 'journal');
mkdirSync(journal, { recursive: true });
const processes = {
  arena: [['arena', '-journal', journal, '-public-url', app, '-data-url', data, '-listen', address(ports.bot),
    '-house-listen', address(ports.house), '-live-listen', address(ports.live), '-metrics-listen', address(ports.arenaMetrics)], { DATABASE_URL: as('arena') }],
  housebots: [['housebots', '-workers', '2', '-url', `ws://${address(ports.house)}/v1/bot`], { HOUSEBOTS_KEY: key('house') }],
  jobs: [['jobs', '-data-url', data, '-metrics-listen', address(ports.jobsMetrics)],
    { ...stores, DATABASE_URL: as('jobs'), WEBHOOK_PRIVATE_KEY: '_H0Dhc-IoAY-T0Jr5Jqu6vF-6tC877zO1C-tF1cFIR4' }],
  web: [['web', '-public-url', app, '-data-url', data, '-listen', address(ports.api), '-arena-live-url', `http://${address(ports.live)}`,
    '-metrics-listen', address(ports.webMetrics), '-no-edge-sign-in', '-github-url', github, '-github-api-url', github],
    { ...stores, DATABASE_URL: as('web'), GITHUB_CLIENT_ID: 'development', GITHUB_CLIENT_SECRET: 'development', SESSION_KEY: key('session'),
      ACCOUNT_HMAC_KEY: key('account'), WEBHOOK_PUBLIC_KEY: 'FW0GYhmg2awpsduF9qtPfzg9EuPokOrR0U9gjbKAPE0' }],
};

// The stand-in: the name typed into the form is the code, the token and the person.
signIn.on('request', (request, response) => {
  const url = new URL(request.url, github);
  const send = (type, body) => response.writeHead(200, { 'content-type': type }).end(body);
  if (url.pathname === '/login/oauth/authorize') {
    const hidden = `<input type="hidden" name="state" value="${encodeURIComponent(url.searchParams.get('state') ?? '')}">`;
    return send('text/html', `<!doctype html><title>Development sign-in</title><form action="${encodeURI(url.searchParams.get('redirect_uri') ?? '')}">
      <label>Sign in as <input name="code" value="dev" autofocus></label>${hidden}<button>Sign in</button></form>`);
  }
  if (url.pathname === '/login/oauth/access_token') {
    let body = '';
    request.on('data', (chunk) => (body += chunk));
    return request.on('end', () => send('application/json', JSON.stringify({ access_token: new URLSearchParams(body).get('code') })));
  }
  const login = (request.headers.authorization ?? '').replace('Bearer ', '');
  const id = createHash('sha256').update(login).digest().readUInt32BE() + 1;
  send('application/json', JSON.stringify({ id, login, avatar_url: 'https://avatars.githubusercontent.com/u/583231?v=4', created_at: '2015-01-01T00:00:00Z' }));
});

console.log(`Site: ${app}\nAPI: ${api}\nBot: ws://${address(ports.bot)}/v1/bot`);

const running = [...Object.entries(processes).map(([name, [args, env]]) => [name, binary, args, env]),
  ['app', 'pnpm', ['--filter', '@facetline/app', 'dev', '--host', host, '--port', String(ports.site), '--clearScreen', 'false'],
    { HOME: process.env.HOME, DATA_URL: objects, API_URL: api, PUBLIC_URL: app }],
].map(([name, program, args, env]) => {
  const child = spawn(program, args, { env: { PATH: process.env.PATH, ...env }, stdio: ['ignore', 'inherit', 'inherit'] });
  child.on('exit', (code) => { console.error(`${name} ended with ${code}`); stop(); });
  return child;
});
function stop() {
  for (const child of running) child.kill('SIGTERM');
  setTimeout(() => process.exit(), 1000);
}
process.on('SIGINT', stop);
process.on('SIGTERM', stop);
