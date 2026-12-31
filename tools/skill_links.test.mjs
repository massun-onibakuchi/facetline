import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { cpSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { pathToFileURL } from "node:url";

for (const host of ["omp", "pi"]) {
  test(`${host} checks skill links after a change and reports only the first failure per session`, async t => {
    const root = mkdtempSync(join(tmpdir(), "facetline-skills-"));
    t.after(() => rmSync(root, { recursive: true, force: true }));
    execFileSync("git", ["init", "-q"], { cwd: root });
    mkdirSync(join(root, "web/app/src"), { recursive: true });
    mkdirSync(join(root, "web/packages"));
    for (const path of ["DESIGN.md", "web/app/design.ts", "web/app/vite.config.ts", "tools/check_design.mjs"]) {
      // This test leaves the design snapshot untouched.
      mkdirSync(join(root, path, ".."), { recursive: true });
      writeFileSync(join(root, path), "");
    }
    for (const file of ["TRANSLATION.json", "tools/design_files.mjs", "tools/check_skill_links.py",
      ".agents/hooks/check-gate.mjs", ".agents/hooks/design.mjs", ".agents/hooks/skill-links.mjs", ".agents/hooks/translation.mjs",
      `.${host}/extensions/repo-hooks.ts`]) {
      cpSync(file, join(root, file));
    }
    writeFileSync(join(root, ".gitignore"), ".dev/\n");
    const skill = ".agents/skills/example";
    mkdirSync(join(root, skill), { recursive: true });
    const entry = join(root, skill, "SKILL.md");
    const reference = join(root, skill, "reference.md");
    writeFileSync(entry, "[reference](reference.md)");
    writeFileSync(reference, "example");
    const extension = await import(pathToFileURL(join(root, `.${host}/extensions/repo-hooks.ts`)));
    const handlers = {};
    const reload = () => extension.default({ on: (name, fn) => { handlers[name] = fn; } });
    reload();
    let id = "first";
    const ctx = { sessionManager: { getSessionId: () => id } };
    const event = { outcome: "completed", entries: [] };
    const input = () => handlers.input({ source: "interactive" }, ctx);
    const stop = () => (handlers.session_stop ?? handlers.agent_before_settle)(event, ctx);

    input();
    writeFileSync(join(root, "unrelated.txt"), "no skill change");
    assert.equal(await stop(), undefined);
    input();
    writeFileSync(reference, "valid edit");
    assert.equal(await stop(), undefined);
    input();
    rmSync(reference);
    const result = await stop();
    if (host === "pi") {
      assert.equal(result.continue, true);
      assert.match(result.entries[0].content, /missing or unbundled skill link target/);
    } else {
      assert.equal(result.decision, "block");
      assert.match(result.reason, /missing or unbundled skill link target/);
    }
    assert.equal(await stop(), undefined);
    reload();
    input();
    writeFileSync(entry, "[another](missing.md)");
    assert.equal(await stop(), undefined);

    id = "second";
    input();
    writeFileSync(entry, "[new](missing.md)");
    assert.ok(await stop());
  });
}
