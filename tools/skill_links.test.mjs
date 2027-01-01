import assert from "node:assert/strict";
import { mkdirSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import test from "node:test";
import { hookFixture } from "./hook_fixture.mjs";

for (const host of ["omp", "pi"]) {
  test(`${host} checks skill links after a change and reports only the first failure per session`, async t => {
    let id = "first";
    const { root, input, stop, reload } = await hookFixture(t, host, () => id);
    const skill = ".agents/skills/example";
    mkdirSync(join(root, skill), { recursive: true });
    const entry = join(root, skill, "SKILL.md");
    const reference = join(root, skill, "reference.md");
    writeFileSync(entry, "[reference](reference.md)");
    writeFileSync(reference, "example");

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
