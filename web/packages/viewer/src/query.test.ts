import assert from "node:assert/strict";
import { test } from "node:test";
import { cursorOf, parseQuery, queryOf } from "./query.ts";
import { makeReplay } from "./replay.ts";
import { fixture } from "./testing.ts";

const real = makeReplay(fixture("3p-elimination"));
const rows = real.rows;

test("every cursor of a game with forced steps and eliminations survives a round trip through its URL", () => {
  for (let at = 0; at <= rows.length; at++) {
    for (const view of ["public", "all", 0, 2] as const) for (const target of [null, 1]) {
      const q = queryOf(rows, at, view, target);
      const back = parseQuery(q);
      assert.equal(cursorOf(rows, back), at, q);
      assert.equal(back.view, view, q);
      assert.equal(back.target, target, q);
    }
  }
});

test("the URL names a decision, a forced step by its number, and the end", () => {
  assert.equal(queryOf(rows, 0, "public", null), "");
  const decision = rows.findIndex((r) => r.decision === 12);
  assert.equal(queryOf(rows, decision, 1, null), "d=12&view=seat2");
  const forced = rows.findIndex((r) => r.kind === "forced");
  assert.equal(queryOf(rows, forced, "public", null), `s=${forced + 1}`);
  assert.equal(queryOf(rows, rows.length, "all", null), "d=end&view=all");
});

test("a link that asks for what is not there lands on the nearest position", () => {
  assert.equal(cursorOf(rows, parseQuery("d=99999")), rows.length);
  assert.equal(cursorOf(rows, parseQuery("s=99999")), rows.length);
  assert.equal(cursorOf(rows, parseQuery("s=0")), 0);
  assert.equal(cursorOf(rows, parseQuery("")), 0);
  assert.equal(cursorOf(rows, parseQuery("d=abc&view=seat9&target=x")), 0);
  assert.deepEqual(parseQuery("d=abc&view=seat9&target=x"), { decision: null, rev: null, end: false, view: "public", target: null });
  assert.equal(parseQuery("view=seat1").view, 0);
});
