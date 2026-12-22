// Executes db/schema.sql in an in-process PostgreSQL, so the check needs no running server.
import { readFileSync } from 'node:fs';
import { PGlite } from '@electric-sql/pglite';
import { pg_trgm } from '@electric-sql/pglite/contrib/pg_trgm';

const db = new PGlite({ extensions: { pg_trgm } });
await db.exec(readFileSync(new URL('../db/schema.sql', import.meta.url), 'utf8'));
const { rows } = await db.query(`
  SELECT version() AS version,
         (SELECT count(*)::int FROM information_schema.tables WHERE table_schema = 'public') AS tables,
         (SELECT count(*)::int FROM pg_indexes WHERE schemaname = 'public') AS indexes`);
console.log(`${rows[0].version.split(' on ')[0]}: ${rows[0].tables} tables, ${rows[0].indexes} indexes`);
