import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { cpSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { pathToFileURL } from "node:url";
import { translationGate } from "../.agents/hooks/translation.mjs";

for (const host of ["omp", "pi"]) {
  test(`${host} reviews new translation pattern matches once per session`, async t => {
    const root = mkdtempSync(join(tmpdir(), "facetline-translation-"));
    t.after(() => rmSync(root, { recursive: true, force: true }));
    execFileSync("git", ["init", "-q"], { cwd: root });
    mkdirSync(join(root, "web/app/src/routes"), { recursive: true });
    mkdirSync(join(root, "web/packages"));
    for (const path of ["DESIGN.md", "web/app/design.ts", "web/app/vite.config.ts", "tools/check_design.mjs"]) {
      mkdirSync(join(root, path, ".."), { recursive: true });
      writeFileSync(join(root, path), "");
    }
    for (const file of ["TRANSLATION.json", "tools/design_files.mjs", "tools/check_skill_links.py", ".agents/hooks/check-gate.mjs",
      ".agents/hooks/design.mjs", ".agents/hooks/skill-links.mjs", ".agents/hooks/translation.mjs",
      `.${host}/extensions/repo-hooks.ts`]) cpSync(file, join(root, file));
    writeFileSync(join(root, ".gitignore"), ".dev/\n");
    const file = join(root, "web/app/src/labels.ts");
    writeFileSync(file, 'export const words = ["Ranking", "順位表"];');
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
    writeFileSync(file, 'export const words = ["Standings", "順位表"];');
    assert.equal(await stop(event), undefined, "unchanged pre-existing match");
    input();
    writeFileSync(file, 'export const words = ["Ranking", "順位"];');
    assert.equal(await stop(event), undefined, "removing a match");
    input();
    writeFileSync(file, 'export const words = ["Public view", "公開の視点", "Arena", "アリーナ"];');
    if (host === "pi") {
      input("extension");
      assert.equal(await stop({ outcome: "aborted" }), undefined);
    } else assert.equal(await stop({ stop_hook_active: true }), undefined);
    const result = await stop(event);
    const message = host === "pi" ? result.entries[0].content : result.reason;
    assert.match(message, /TRANSLATION\.json/);
    assert.match(message, /web\/app\/src\/labels\.ts/);
    assert.match(message, /公開の視点/);
    assert.match(message, /観戦者視点/);
    assert.match(message, /アリーナ/);
    assert.match(message, /対局一覧/);
    assert.match(message, /サーバー/);
    assert.equal(await stop(event), undefined);
    reload();
    input();
    writeFileSync(file, 'export const words = ["Public view", "観戦者視点", "Arena", "対局一覧", "順位表"];');
    assert.equal(await stop(event), undefined, "session claim survives reload");
    id = "second";
    input();
    writeFileSync(file, 'export const words = ["Public view", "観戦者視点", "Arena", "対局一覧", "順位表", "順位表"];');
    assert.ok(await stop(event), "additional occurrence is flagged");
    id = "third";
    input();
    rmSync(file);
    assert.equal(await stop(event), undefined, "deleting a file is not a new issue");
    input();
    writeFileSync(file, 'export const words = ["宝石の煌き", "AIリーグ"];');
    assert.ok(await stop(event), "new file with matches is flagged");
  });
}

test("tagline punctuation is flagged only for the landing page", async t => {
  const root = mkdtempSync(join(tmpdir(), "facetline-tagline-"));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  execFileSync("git", ["init", "-q"], { cwd: root });
  cpSync("TRANSLATION.json", join(root, "TRANSLATION.json"));
  const dir = join(root, "web/app/src/routes");
  mkdirSync(dir, { recursive: true });
  const file = join(dir, "+page.svelte");
  writeFileSync(file, 'intro: "Splendor AI が腕を競うオープンな対局サイト"');
  const gate = translationGate(root);
  gate.start("first");
  writeFileSync(file, 'intro: "Splendor AI が腕を競うオープンな対局サイト。"');
  assert.match(await gate.stop("first"), /tagline punctuation/);
  gate.start("second");
  writeFileSync(file, 'intro: "An open arena for Splendor AI."');
  assert.equal(await gate.stop("second"), undefined, "existing punctuation count is unchanged");
  gate.start("second");
  writeFileSync(file, 'intro: "An open arena for Splendor AI"\nintro: "Splendor AI が腕を競うオープンな対局サイト"');
  assert.equal(await gate.stop("second"), undefined);
  gate.start("second");
  writeFileSync(file, 'intro: "An open arena for Splendor AI."\nintro: "Splendor AI が腕を競うオープンな対局サイト"');
  assert.match(await gate.stop("second"), /tagline punctuation/);
});

test("new structured terms and suggestions work without changing hook code", async t => {
  const root = mkdtempSync(join(tmpdir(), "facetline-terms-"));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  execFileSync("git", ["init", "-q"], { cwd: root });
  const rules = JSON.parse(readFileSync("TRANSLATION.json", "utf8"));
  rules.terms.push({ match: "不自然な表現", suggestions: [{ text: "自然な表現", when: "in this context" }] });
  writeFileSync(join(root, "TRANSLATION.json"), JSON.stringify(rules));
  mkdirSync(join(root, "web/app/src"), { recursive: true });
  const file = join(root, "web/app/src/labels.ts");
  writeFileSync(file, 'const label = "表示";');
  const gate = translationGate(root);
  gate.start("first");
  writeFileSync(file, 'const label = "不自然な表現";');
  const message = await gate.stop("first");
  assert.match(message, /不自然な表現/);
  assert.match(message, /自然な表現/);
  assert.match(message, /in this context/);
});

test("public UI, legal copy and SDK guides are in scope, unlike staff screens and tests", async t => {
  const root = mkdtempSync(join(tmpdir(), "facetline-scope-"));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  execFileSync("git", ["init", "-q"], { cwd: root });
  cpSync("TRANSLATION.json", join(root, "TRANSLATION.json"));
  for (const dir of ["docs", "tools", "web/app/src/lib/docs/pages", "web/app/src/lib/__tests__", "web/app/src/routes/admin", "web/packages/table/src", "sdk/python"]) {
    mkdirSync(join(root, dir), { recursive: true });
  }
  const gate = translationGate(root);
  gate.start("first");
  for (const path of ["docs/internal.md", "tools/internal.ts", "web/app/src/lib/labels.test.ts", "web/app/src/lib/__tests__/fixture.ts"]) {
    writeFileSync(join(root, path), "ラダー");
  }
  writeFileSync(join(root, "web/app/src/routes/admin/+page.svelte"), "<h1>アリーナ</h1>");
  writeFileSync(join(root, "sdk/python/internal.md"), "アリーナ");
  assert.equal(await gate.stop("first"), undefined, "internal files and tests are excluded");
  gate.start("first");
  writeFileSync(join(root, "web/app/src/lib/docs/pages/terms.ja.svelte"), "<p>順位表</p>");
  const legal = await gate.stop("first");
  assert.match(legal, /terms\.ja\.svelte/);
  gate.start("second");
  writeFileSync(join(root, "web/packages/table/src/text.ts"), 'const label = "ラダー";');
  const ui = await gate.stop("second");
  assert.match(ui, /web\/packages\/table\/src\/text\.ts/);
  gate.start("third");
  writeFileSync(join(root, "sdk/python/README.md"), "終わった対局はすべて公開されます。");
  const sdk = await gate.stop("third");
  assert.match(sdk, /sdk\/python\/README\.md/);
  assert.match(sdk, /練習対局は非公開/);
});

test("standalone lint exits nonzero with contextual suggestions for existing copy", t => {
  const root = mkdtempSync(join(tmpdir(), "facetline-lint-"));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  execFileSync("git", ["init", "-q"], { cwd: root });
  cpSync("TRANSLATION.json", join(root, "TRANSLATION.json"));
  mkdirSync(join(root, "web/app/src"), { recursive: true });
  const file = join(root, "web/app/src/labels.ts");
  const command = [new URL("../.agents/hooks/translation.mjs", import.meta.url).pathname];
  const run = () => execFileSync(process.execPath, command, { cwd: root, stdio: "pipe" });
  writeFileSync(file, 'const label = "公開の視点";');
  assert.throws(run, error => error.status === 1 && /観戦者視点/.test(error.stderr.toString()));
  writeFileSync(file, 'const label = "観戦者視点";');
  run();
});
