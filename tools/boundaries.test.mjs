import assert from "node:assert/strict";
import { mkdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import test from "node:test";
import { hookFixture } from "./hook_fixture.mjs";

for (const host of ["omp", "pi"]) {
  test(`${host} reports dependency violations once per session, including across reloads`, async t => {
    let id = "first";
    const { root, input, stop, reload } = await hookFixture(t, host, () => id);
    const game = join(root, "engine/game.go");
    input();
    writeFileSync(game, 'package engine\nimport _ "math"\n');
    assert.equal(await stop(), undefined, "allowed imports leave the gate armed");
    input();
    writeFileSync(game, 'package engine\nimport _ "net/http"\n');
    if (host === "omp") assert.equal(await stop({ stop_hook_active: true }), undefined);
    else {
      input("extension");
      assert.equal(await stop({ outcome: "aborted" }), undefined);
    }
    const result = await stop();
    if (host === "omp") assert.equal(result.decision, "block");
    else assert.equal(result.continue, true);
    const message = host === "omp" ? result.reason : result.entries[0].content;
    assert.match(message, /engine -> net\/http/);
    assert.match(message, /node tools\/check_boundaries\.mjs/);
    assert.equal(await stop(), undefined);
    input();
    writeFileSync(game, 'package engine\nimport _ "os"\n');
    assert.equal(await stop(), undefined, "even a different violation cannot trigger a loop");
    reload();
    input();
    writeFileSync(game, 'package engine\nimport _ "database/sql"\n');
    assert.equal(await stop(), undefined, "session claim survives reload");

    id = "second";
    input();
    writeFileSync(join(root, "engine/game_test.go"), 'package engine\nimport _ "os"\n');
    assert.equal(await stop(), undefined, "test-only changes do not surface an existing violation");
    input();
    writeFileSync(game, "package engine\n");
    assert.equal(await stop(), undefined);
    input();
    const lib = join(root, "web/app/src/lib");
    for (const dir of ["charts", "rating"]) mkdirSync(join(lib, dir), { recursive: true });
    writeFileSync(join(lib, "charts/Chart.svelte"), '<script lang="ts">import "#lib/rating/labels.ts";</script>');
    writeFileSync(join(lib, "rating/labels.ts"), 'import "../charts/Chart.svelte";');
    const cycle = await stop();
    const diagnostic = host === "omp" ? cycle.reason : cycle.entries[0].content;
    assert.match(diagnostic, /Web dependency cycle: .*lib\/charts/);
    assert.match(diagnostic, /Web dependency cycle: .*lib\/rating/);
  });
}
