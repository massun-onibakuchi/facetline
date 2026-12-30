// Applies db/migrations and db/grants.sql in an in-process PostgreSQL, so the check needs no
// running server, and proves the boundaries between processes that the design relies on.
import { readdirSync, readFileSync } from 'node:fs';
import { PGlite } from '@electric-sql/pglite';
import { pg_trgm } from '@electric-sql/pglite/contrib/pg_trgm';

const sql = (name) => readFileSync(new URL(`../db/${name}`, import.meta.url), 'utf8');
const db = new PGlite({ extensions: { pg_trgm } });
for (const name of readdirSync(new URL('../db/migrations/', import.meta.url)).sort()) await db.exec(sql(`migrations/${name}`));
await db.exec(sql('grants.sql'));
// Every deploy applies the grants again.
await db.exec(sql('grants.sql'));

await db.exec(`
  INSERT INTO accounts (login, login_key, role) VALUES ('operator', 'operator', 'system');
  INSERT INTO rulesets VALUES ('r', 2, 'a', 'o', 'r', repeat('0', 64), 160);
  INSERT INTO ladders (id, seats, ruleset_id, initial_ms, increment_ms) VALUES ('2p', 2, 'r', 120000, 3000);
  INSERT INTO bots (account_id, ladder_id, name, name_key, token_hash) VALUES (1, '2p', 'bot', 'bot', 'x');
  INSERT INTO bots (account_id, ladder_id, name, name_key, token_hash, kind, policy_id) VALUES (1, '2p', 'teacher', 'teacher', 'h', 'house', 'teacher');
  INSERT INTO games (ladder_id, ruleset_id, mode, status, seats, initial_ms, increment_ms, finished_at, termination, decisions, turns, seq)
    VALUES ('2p', 'r', 'ranked', 'finished', 2, 120000, 3000, now(), 'target_score', 60, 50, 1),
           ('2p', 'r', 'ranked', 'finished', 2, 120000, 3000, now(), 'target_score', 60, 50, 2),
           ('2p', 'r', 'practice', 'finished', 2, 120000, 3000, now(), 'target_score', 60, 50, NULL);
  UPDATE games SET void_kind = 'violation', voided_at = now(), quick_excluded = true WHERE seq = 2;
  INSERT INTO quick_rating_log VALUES ('2p', 1, 0, 1, 1500, 350, 1510, 340, 1, 0);`);

const DENIED = '42501';
const KEPT = '23001';
const NO_ROW = 'no row';
const cases = [
  // Nobody but the referee's writer states a result, and nobody edits one.
  ['web', `INSERT INTO game_seats (game_id) VALUES (1)`, DENIED],
  ['web', `UPDATE games SET termination = 'turn_cap'`, DENIED],
  ['jobs', `UPDATE game_seats SET placement = 1`, DENIED],
  ['arena', `UPDATE game_seats SET placement = 1`, DENIED],
  ['web', `UPDATE quick_ratings SET mu = 3000`, DENIED],
  // The web tier cannot raise its own power or hide what staff did.
  ['web', `UPDATE accounts SET role = 'admin'`, DENIED],
  ['web', `INSERT INTO accounts (login, login_key, role) VALUES ('a', 'a', 'system')`, DENIED],
  ['web', `INSERT INTO bots (account_id, ladder_id, name, name_key, token_hash, kind, policy_id) VALUES (1, '2p', 'house', 'house', 'y', 'house', 'p')`, DENIED],
  ['web', `UPDATE bots SET token_hash = 'stolen' WHERE kind = 'house'`, NO_ROW],
  ['arena', `UPDATE bots SET status = 'revalidate' WHERE kind = 'house'`, NO_ROW],
  ['web', `DELETE FROM audit_log`, DENIED],
  ['web', `UPDATE audit_log SET detail = '{}'`, DENIED],
  // What must not leak is not readable by the tier that answers the public.
  ['web', `SELECT ip FROM connection_log`, DENIED],
  ['web', `SELECT reports FROM record_spool`, DENIED],
  ['web', `SELECT secret_ciphertext FROM webhooks`, DENIED],
  ['arena', `SELECT github_id FROM accounts`, DENIED],
  ['arena', `SELECT token_hash FROM web_sessions`, DENIED],
  ['jobs', `SELECT token_hash FROM web_sessions`, DENIED],
  // Decisions about people are staff's, through web.
  ['arena', `INSERT INTO sanctions (account_id) VALUES (1)`, DENIED],
  ['jobs', `INSERT INTO sanctions (account_id) VALUES (1)`, DENIED],
  ['jobs', `INSERT INTO listing_reviews (bot_id, house_z, outcome, decided_by) VALUES (1, -5, 'cleared', 1)`, DENIED],
  ['jobs', `INSERT INTO flags (kind, bot_id, score, evidence, resolved_by) VALUES ('house_residual', 1, 5, '{}', 1)`, DENIED],
  // Only practice games can be deleted, whatever the state of a rated one.
  ['jobs', `DELETE FROM games WHERE seq = 1`, KEPT],
  ['jobs', `DELETE FROM games WHERE mode = 'ranked' AND void_kind IS NOT NULL`, KEPT],
  ['jobs', `DELETE FROM games WHERE mode = 'practice'`, null],
  // The paths the processes take.
  ['arena', `SELECT id FROM ladders WHERE id = '2p' FOR UPDATE`, null],
  ['arena', `UPDATE ladders SET next_seq = next_seq + 1`, null],
  ['arena', `INSERT INTO games (ladder_id, ruleset_id, mode, seats, initial_ms, increment_ms) VALUES ('2p', 'r', 'ranked', 2, 1, 0)`, null],
  ['web', `INSERT INTO bots (account_id, ladder_id, name, name_key, token_hash) VALUES (1, '2p', 'new', 'new', 'z')`, null],
  ['web', `UPDATE bots SET token_hash = 'rotated' WHERE name_key = 'new'`, null],
  ['arena', `UPDATE bots SET status = 'active', validated_at = now() WHERE name_key = 'new'`, null],
  ['web', `UPDATE games SET void_kind = 'violation', voided_at = now(), quick_excluded = true WHERE seq = 1`, null],
  ['jobs', `DELETE FROM web_sessions WHERE expires_at < now()`, null],
  ['jobs', `DELETE FROM api_tokens WHERE expires_at < now()`, null],
  ['jobs', `INSERT INTO listing_reviews (bot_id, house_z) VALUES (1, -5)`, null],
  ['jobs', `SELECT id FROM ladders WHERE id = '2p' FOR UPDATE`, null],
  // Whoever causes work can ask for it; only jobs sees and settles it.
  ['arena', `INSERT INTO jobs (kind, key) VALUES ('publish', '1') ON CONFLICT DO NOTHING`, null],
  ['web', `INSERT INTO jobs (kind, key) VALUES ('publish', '1') ON CONFLICT DO NOTHING`, null],
  ['web', `INSERT INTO jobs (kind, key) VALUES ('publish', '1') ON CONFLICT (kind, key) DO UPDATE SET requested_at = now()`, null],
  ['web', `SELECT payload FROM jobs`, DENIED],
  ['arena', `DELETE FROM jobs`, DENIED],
  ['jobs', `DELETE FROM jobs`, null],
];

const failures = [];
for (const [role, statement, expected] of cases) {
  let code = null;
  try {
    const results = await db.exec(`SET ROLE facetline_${role}; ${statement}`);
    if (expected === NO_ROW && results.at(-1).affectedRows === 0) code = NO_ROW;
  } catch (error) {
    code = error.code ?? String(error);
  }
  await db.exec('RESET ROLE');
  if (code !== expected) failures.push(`${role}: ${statement}\n  expected ${expected ?? 'success'}, got ${code ?? 'success'}`);
}
if (failures.length) {
  console.error(failures.join('\n'));
  process.exit(1);
}

const { rows } = await db.query(`
  SELECT version() AS version,
         (SELECT count(*)::int FROM information_schema.tables WHERE table_schema = 'public') AS tables,
         (SELECT count(*)::int FROM pg_indexes WHERE schemaname = 'public') AS indexes`);
const refused = cases.filter(([, , expected]) => expected).length;
console.log(`${rows[0].version.split(' on ')[0]}: ${rows[0].tables} tables, ${rows[0].indexes} indexes; ${refused} forbidden statements refused, ${cases.length - refused} needed ones allowed`);
