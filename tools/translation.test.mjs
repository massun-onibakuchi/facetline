import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { cpSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { pathToFileURL } from "node:url";

for (const host of ["omp", "pi"]) {
  test(`${host} requests a contextual translation review once per session`, async t => {
    const root = mkdtempSync(join(tmpdir(), "facetline-translation-"));
    t.after(() => rmSync(root, { recursive: true, force: true }));
    execFileSync("git", ["init", "-q"], { cwd: root });
    mkdirSync(join(root, "web/app/src"), { recursive: true });
    mkdirSync(join(root, "web/packages"));
    for (const path of ["DESIGN.md", "web/app/design.ts", "web/app/vite.config.ts", "tools/check_design.mjs"]) {
      mkdirSync(join(root, path, ".."), { recursive: true });
      writeFileSync(join(root, path), "");
    }
    for (const file of ["tools/design_files.mjs", "tools/check_skill_links.py", ".agents/hooks/check-gate.mjs",
      ".agents/hooks/design.mjs", ".agents/hooks/skill-links.mjs", ".agents/hooks/translation.mjs",
      `.${host}/extensions/repo-hooks.ts`]) cpSync(file, join(root, file));
    writeFileSync(join(root, ".gitignore"), ".dev/\n");
    mkdirSync(join(root, "localization"));
    const file = join(root, "localization/labels.ts");
    writeFileSync(file, 'export const words = ["Ranking", "順位"];');
    const extension = await import(pathToFileURL(join(root, `.${host}/extensions/repo-hooks.ts`)));
    const handlers = {};
    const reload = () => extension.default({ on: (name, fn) => { handlers[name] = fn; } });
    reload();
    let id = "first";
    const ctx = { sessionManager: { getSessionId: () => id } };
    const input = (source = "interactive") => handlers.input({ source }, ctx);
    const stop = event => (handlers.session_stop ?? handlers.agent_before_settle)(event, ctx);
    const event = { outcome: "completed", entries: [] };

    input();
    writeFileSync(join(root, "unrelated.txt"), "hello");
    assert.equal(await stop(event), undefined);
    input();
    writeFileSync(file, 'export const words = ["Standings", "順位"];');
    if (host === "pi") {
      input("extension");
      assert.equal(await stop({ outcome: "aborted" }), undefined);
    } else assert.equal(await stop({ stop_hook_active: true }), undefined);
    const result = await stop(event);
    const message = host === "pi" ? result.entries[0].content : result.reason;
    assert.match(message, /TRANSLATION\.md/);
    assert.match(message, /localization\/labels\.ts/);
    assert.equal(await stop(event), undefined);
    reload();
    input();
    writeFileSync(file, 'export const words = ["Rank", "順位表"];');
    assert.equal(await stop(event), undefined);
    id = "second";
    input();
    writeFileSync(file, 'export const words = ["Rank", "順位"];');
    assert.ok(await stop(event));
    id = "third";
    input();
    rmSync(file);
    assert.ok(await stop(event));
  });
}
