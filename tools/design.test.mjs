import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { cpSync, mkdirSync, mkdtempSync, readFileSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import test from "node:test";
import { pathToFileURL } from "node:url";
import { checkDesign } from "./check_design.mjs";
import { designCSS } from "../web/app/design.ts";

const source = readFileSync("DESIGN.md", "utf8");

test("Google lint reports broken component references", () => {
  const broken = source.replace("{colors.text}", "{colors.unknown}");
  assert.match(checkDesign(broken, []).join("\n"), /broken-ref/);
});

test("a renamed token is reported where the prose still uses it", () => {
  const stale = `${source}\nUse {colors.primary} and {colors.renamed}.\n`;
  assert.deepEqual(checkDesign(stale, []), ["DESIGN.md unknown {colors.renamed}"]);
});

test("the Vite token set covers nested colors, fonts, radii and spacing", () => {
  const css = designCSS(source);
  for (const key of ["color-gem-red", "font-body", "radius-md", "space-lg"]) {
    assert.ok(css.includes(`--${key}:`));
  }
  const sample = "var(--color-gem-{name}) var(--local) var(--font-body)\nvar(--space-typo, 2px)";
  assert.deepEqual(checkDesign(source, [["A.svelte", sample]]), ["A.svelte:2 unknown --space-typo in DESIGN.md"]);
});

for (const host of ["omp", "pi"]) {
  test(`${host} injects only on the first failure per session, including after reload`, async t => {
    const root = mkdtempSync(join(tmpdir(), "facetline-design-"));
    t.after(() => rmSync(root, { recursive: true, force: true }));
    execFileSync("git", ["init", "-q"], { cwd: root });
    mkdirSync(join(root, "web/app/src"), { recursive: true });
    mkdirSync(join(root, "web/packages"));
    for (const file of ["DESIGN.md", "TRANSLATION.json", "web/app/design.ts", "web/app/vite.config.ts",
      "tools/check_design.mjs", "tools/design_files.mjs", ".agents/hooks/design.mjs",
      ".agents/hooks/check-gate.mjs", ".agents/hooks/skill-links.mjs", ".agents/hooks/translation.mjs",
      `.${host}/extensions/repo-hooks.ts`]) {
      cpSync(file, join(root, file));
    }
    for (const dir of ["node_modules", "web/app/node_modules"]) {
      symlinkSync(resolve(dir), join(root, dir), "junction");
    }
    const extension = await import(pathToFileURL(join(root, `.${host}/extensions/repo-hooks.ts`)));
    const handlers = {};
    const reload = () => extension.default({ on: (name, fn) => { handlers[name] = fn; } });
    reload();
    let id = "first";
    const ctx = { sessionManager: { getSessionId: () => id } };
    const input = (source = "interactive") => handlers.input({ source }, ctx);
    const stop = event => (handlers.session_stop ?? handlers.agent_before_settle)(event, ctx);
    const event = { outcome: "completed", entries: [{ type: "prior" }] };
    const file = join(root, "web/app/src/new.css");
    input();
    writeFileSync(join(root, "unrelated.txt"), "ok");
    assert.equal(await stop(event), undefined);
    input();
    writeFileSync(file, "a { color: var(--color-text) }");
    assert.equal(await stop(event), undefined);
    input();
    writeFileSync(file, "a { color: var(--color-typo) }");
    if (host === "pi") {
      input("extension");
      assert.equal(await stop({ outcome: "aborted" }), undefined);
    } else assert.equal(await stop({ stop_hook_active: true }), undefined);
    const result = await stop(event);
    if (host === "pi") {
      assert.equal(result.continue, true);
      assert.equal(result.entries[0], event.entries[0]);
      assert.match(result.entries[1].content, /new.css:1 unknown --color-typo/);
    } else {
      assert.equal(result.decision, "block");
      assert.match(result.reason, /new.css:1 unknown --color-typo/);
    }
    assert.equal(await stop(event), undefined);
    input();
    writeFileSync(file, "a { color: var(--color-another) }");
    assert.equal(await stop(event), undefined);
    reload();
    input();
    writeFileSync(file, "a { color: var(--color-after-reload) }");
    assert.equal(await stop(event), undefined);
    id = "second";
    input();
    writeFileSync(file, "a { color: var(--color-typo) }");
    assert.ok(await stop(event));
    id = "first";
    input();
    writeFileSync(file, "a { color: var(--color-again) }");
    assert.equal(await stop(event), undefined);
  });
}
