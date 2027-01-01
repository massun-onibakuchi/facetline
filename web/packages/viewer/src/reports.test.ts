import assert from "node:assert/strict";
import { test } from "node:test";
import { makeReplay } from "./replay.ts";
import { reading, series } from "./reports.ts";
import { reportsOf, synthetic } from "./testing.ts";

// Seats 0 and 1 alternate; decisions are 0 1 2 3 ..., seat 1 has a forced step and then a stand-in turn.
const plan = [
  { seat: 0 }, { seat: 1 }, { seat: 0 }, { seat: 1 }, { seat: 0 }, { seat: 1, kind: "forced" as const }, { seat: 0 },
  { seat: 1 }, { seat: 0 }, { seat: 1, kind: "standin" as const }, { seat: 0 }, { seat: 1, kind: "standin" as const },
];
const bundle = synthetic(2, plan);
// decisions: 0:s0 1:s1 2:s0 3:s1 4:s0 (forced) 5:s0 6:s1 7:s0 8:s1* 9:s0 10:s1*
/** The forecast of a game of two, from the chance of each seat to win. */
const duel = ([a, b]: [number, number]): number[][] => [[a, b], [b, a]];
const replay = (entries: Parameters<typeof reportsOf>[0]) => makeReplay(bundle, reportsOf(entries));

test("one series for each bot that reported, with its estimate for its own seat", () => {
  const r = replay([{ decision: 0, seat: 0, chances: duel([0.5, 0.5]) }, { decision: 1, seat: 1, chances: duel([0.4, 0.6]) }, { decision: 2, seat: 0, chances: duel([0.55, 0.45]) }]);
  const s = series(r, null);
  assert.deepEqual(s.map((x) => [x.reporter, x.target]), [[0, 0], [1, 1]]);
  assert.deepEqual(s[0]!.points, [{ decision: 0, value: 0.5 }, { decision: 2, value: 0.55 }]);
  assert.deepEqual(s[1]!.points, [{ decision: 1, value: 0.6 }]);
});

test("a target seat compares every bot's estimate of that seat", () => {
  const r = replay([{ decision: 0, seat: 0, chances: duel([0.5, 0.5]) }, { decision: 1, seat: 1, chances: duel([0.4, 0.6]) }]);
  const s = series(r, { on: "target", seat: 1 });
  assert.deepEqual(s.map((x) => [x.reporter, x.target, x.points[0]!.value]), [[0, 1, 0.5], [1, 1, 0.6]]);
});

test("in a game of three a series holds expected places, and one bot's forecasts of every seat can be compared", () => {
  const three = makeReplay(synthetic(3, [{ seat: 0 }, { seat: 1 }, { seat: 2 }]), reportsOf([
    { decision: 0, seat: 0, chances: [[0.5, 0.25, 0.25], [0.5, 0, 0.5], [0, 0.75, 0.25]] },
    { decision: 1, seat: 1, chances: [[0, 0, 1], [1, 0, 0], [0, 0.98, 0]] }, // a row that rounding left short of 1
  ]));
  const values = (focus: Parameters<typeof series>[1]) => series(three, focus).map((s) => [s.reporter, s.target, s.points[0]!.value]);
  assert.deepEqual(values(null), [[0, 0, 1.75], [1, 1, 1]]);
  assert.deepEqual(values({ on: "reporter", seat: 0 }), [[0, 0, 1.75], [0, 1, 2], [0, 2, 2.25]]);
  assert.deepEqual(values({ on: "target", seat: 2 }), [[0, 2, 2.25], [1, 2, 2]]);
  assert.deepEqual(values({ on: "reporter", seat: 2 }), []);
});

test("a turn without a report ends a run and the next run starts apart from it", () => {
  const r = replay([
    { decision: 0, seat: 0, chances: duel([0.5, 0.5]) }, { decision: 2, seat: 0, chances: duel([0.6, 0.4]) },
    // decision 4 is seat 0's and has no report at all; decision 5 has a report without an estimate
    { decision: 5, seat: 0 }, { decision: 7, seat: 0, chances: duel([0.7, 0.3]) }, { decision: 9, seat: 0, chances: duel([0.8, 0.2]) },
  ]);
  const s = series(r, null)[0]!;
  assert.deepEqual(s.runs.map((run) => run.map((p) => p.decision)), [[0, 2], [7, 9]]);
  assert.deepEqual(s.points.map((p) => p.decision), [0, 2, 7, 9]);
});

test("a forced step is not a reporting turn and does not break a run; a stand-in turn does", () => {
  const r = replay([
    { decision: 1, seat: 1, chances: duel([0.4, 0.6]) }, { decision: 3, seat: 1, chances: duel([0.3, 0.7]) }, { decision: 6, seat: 1, chances: duel([0.2, 0.8]) },
    { decision: 8, seat: 1, chances: duel([0.1, 0.9]) }, { decision: 10, seat: 1, chances: duel([0, 1]) },
  ]);
  const s = series(r, null)[0]!;
  assert.deepEqual(s.runs.map((run) => run.map((p) => p.decision)), [[1, 3, 6]]);
});

test("no reports, no series; zero is a value and not a gap", () => {
  assert.deepEqual(series(makeReplay(bundle, null), null), []);
  const s = series(replay([{ decision: 0, seat: 0, chances: duel([0, 1]) }]), null)[0]!;
  assert.deepEqual(s.points, [{ decision: 0, value: 0 }]);
});

test("at a decision a series gives its exact value, or the latest earlier one with its own number, or nothing", () => {
  const s = series(replay([{ decision: 2, seat: 0, chances: duel([0.55, 0.45]) }, { decision: 7, seat: 0, chances: duel([0.7, 0.3]) }]), null)[0]!;
  assert.equal(reading(s, 0, true), null);
  assert.deepEqual(reading(s, 2, true), { value: 0.55, decision: 2, exact: true });
  assert.deepEqual(reading(s, 3, true), { value: 0.55, decision: 2, exact: false });
  assert.deepEqual(reading(s, 7, false), { value: 0.7, decision: 7, exact: false });
  assert.deepEqual(reading(s, 9, true), { value: 0.7, decision: 7, exact: false });
  assert.equal(reading(s, null, false), null);
});

test("the report of the decision a step resolves, with the seat that sent it", () => {
  const r = replay([{ decision: 1, seat: 1, chances: duel([0.4, 0.6]) }]);
  assert.deepEqual(r.report(1), { placement_probabilities: [[0.4, 0.6], [0.6, 0.4]], seat: 1 });
  assert.equal(r.report(0), undefined);
  const forced = bundle.steps.findIndex((s) => s.decision === null);
  assert.equal(r.report(forced), undefined);
  assert.equal(r.decisionAt(forced), 4);
  assert.equal(r.x(forced), 5);
  assert.equal(r.x(r.length), r.decisions);
});
