import { execFileSync } from "node:child_process";
import { cpSync, mkdirSync, mkdtempSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { pathToFileURL } from "node:url";

// Load the actual host adapter in an isolated worktree, including the other checks
// that could accidentally interrupt a turn or consume its first finding.
export async function hookFixture(t, host, getSessionId) {
  const root = mkdtempSync(join(tmpdir(), `facetline-${host}-`));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  execFileSync("git", ["init", "-q"], { cwd: root });
  for (const dir of ["web/app/src/routes", "web/packages/client/src", "engine"]) {
    mkdirSync(join(root, dir), { recursive: true });
  }
  writeFileSync(join(root, ".gitignore"), ".dev/\nnode_modules/\n");
  writeFileSync(join(root, "go.mod"), "module example.org/fixture\n\ngo 1.27\n");
  writeFileSync(join(root, "engine/game.go"), "package engine\n");
  const adapter = `.${host}/extensions/repo-hooks.ts`;
  for (const file of [adapter, ".agents/hooks", "TRANSLATION.json", "DESIGN.md", "web/app/design.ts", "web/app/vite.config.ts",
    "tools/design_files.mjs", "tools/check_design.mjs", "tools/check_boundaries.mjs", "tools/check_skill_links.py"]) {
    cpSync(file, join(root, file), { recursive: true });
  }
  for (const dir of ["node_modules", "web/app/node_modules", "web/packages/client/node_modules"]) {
    symlinkSync(resolve(dir), join(root, dir), "junction");
  }
  const extension = await import(pathToFileURL(join(root, adapter)));
  const handlers = {};
  const reload = () => extension.default({ on: (name, fn) => { handlers[name] = fn; } });
  reload();
  const ctx = { sessionManager: { getSessionId } };
  const input = (source = "interactive") => handlers.input({ source }, ctx);
  const stop = (event = { outcome: "completed", entries: [] }) => (handlers.session_stop ?? handlers.agent_before_settle)(event, ctx);
  return { root, input, stop, reload };
}
