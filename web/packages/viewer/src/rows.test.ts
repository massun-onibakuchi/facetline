import assert from "node:assert/strict";
import { test } from "node:test";
import { group, rowOf, summarize } from "./rows.ts";
import { fixture } from "./testing.ts";

for (const name of ["3p-elimination", "2p-noble"]) {
  test(`the events of a live snapshot fall into the steps of the replay (${name})`, () => {
    const bundle = fixture(name);
    const rows = group(bundle.steps.flatMap((s) => s.events));
    assert.deepEqual(rows, bundle.steps.map(rowOf));
  });
}

test("what a step did, with the nobles and the return that came with it, and refills left out", () => {
  const bundle = fixture("2p-noble");
  const noble = bundle.steps.find((s) => s.events.some((e) => e.type === "noble"))!;
  const parts = summarize(rowOf(noble));
  assert.ok(parts.some((p) => p.kind === "noble"));
  assert.ok(!parts.some((p) => (p as { kind: string }).kind === "refill"));
  const buy = bundle.steps.flatMap((s) => s.events).find((e) => e.type === "buy")!;
  const row = rowOf(bundle.steps.find((s) => s.events.includes(buy))!);
  const first = summarize(row)[0]!;
  assert.equal(first.kind, "buy");
  assert.ok(first.kind === "buy" && first.paid.every((n) => n >= 0));
});

test("an unseen reservation shows its card only to a reader who may know it", () => {
  const bundle = fixture("2p-noble");
  const c = bundle.concealed[0]!;
  const row = rowOf(bundle.steps[c.from_rev - 1]!);
  const hidden = summarize(row)[0]!;
  assert.deepEqual(hidden.kind === "reserve" && hidden.card, null);
  const shown = summarize(row, c.card)[0]!;
  assert.deepEqual(shown.kind === "reserve" && shown.card, c.card);
});

test("forced steps and eliminations are told from timed decisions", () => {
  const rows = fixture("3p-elimination").steps.map(rowOf);
  assert.ok(rows.some((r) => r.kind === "forced" && r.decision === null && r.events[0]!.auto === true));
  assert.ok(rows.some((r) => r.kind === "elimination" && r.events[0]!.type === "eliminated"));
  assert.ok(rows.some((r) => r.kind === "decision" && r.standin));
});
