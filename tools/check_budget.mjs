// Holds the built web app to the budgets of ARCHITECTURE.md 11: what a first visit to each kind of page loads, and
// the table, which match pages load after their first paint. Sizes are those of the gzipped files.
import { readFileSync } from 'node:fs';
import { gzipSync } from 'node:zlib';

const root = new URL('../web/app/.svelte-kit/output/client/', import.meta.url);
const manifest = JSON.parse(readFileSync(new URL('.vite/manifest.json', root), 'utf8'));
const size = (file) => gzipSync(readFileSync(new URL(file, root))).length;
const closure = (keys, seen = new Set()) => {
  for (const key of keys) if (!seen.has(key)) { seen.add(key); closure(manifest[key].imports ?? [], seen); }
  return seen;
};
const kilobytes = (keys) => [...keys].reduce((sum, key) => sum + size(manifest[key].file), 0) / 1024;
const table = Object.keys(manifest).filter((key) => key.includes('packages/table/src/index'));
if (table.length !== 1) throw new Error('the table is not a chunk of its own');
// Every layout and page is a node, and Vite calls each an entry. Nodes 0 and 1 are the outer layout and the error page.
const nodes = Object.keys(manifest).filter((key) => /\/nodes\/\d+\.js$/.test(key));
const entries = Object.keys(manifest).filter((key) => manifest[key].isEntry && !nodes.includes(key));
const shell = closure([...entries, ...nodes.filter((key) => /\/nodes\/[01]\.js$/.test(key))]);
let failed = false;
const check = (name, measured, budget) => {
  console.log(`${name.padEnd(28)} ${measured.toFixed(0).padStart(4)} KB of ${budget}`);
  failed ||= measured > budget;
};
check('shell with heaviest page', Math.max(...nodes.map((key) => kilobytes(closure([key], new Set(shell))))), 300);
// The table's 3D part is a chunk of its own, fetched after the table.
const whole = closure([...table, ...(manifest[table[0]].dynamicImports ?? [])]);
check('table', kilobytes([...whole].filter((key) => !shell.has(key))), 250);
if (failed) process.exit(1);
