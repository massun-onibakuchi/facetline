import assert from "node:assert/strict";
import { test } from "node:test";
import type { Step } from "@facetline/client";
import { parseQuery } from "./query.ts";
import { makeReplay } from "./replay.ts";
import { detail, fixture, fold, game, manual, snapshotAt, synthetic } from "./testing.ts";
import { PACE, Viewer, bankOf } from "./viewer.ts";

const plan4 = Array.from({ length: 30 }, (_, i) => ({ seat: i % 4, ...(i % 7 === 3 ? { kind: "forced" as const } : {}) }));
const bundle = synthetic(4, plan4);
const prestigeAt = (v: Viewer): number[] => v.state.position!.observation.players.map((p) => p.prestige);

test("seeking to any step shows the position that folding the steps up to it gives", () => {
  const v = new Viewer({ game: game(4, "finished"), replay: makeReplay(bundle) });
  const order = [...bundle.steps.keys(), bundle.steps.length].sort((a, b) => ((a * 7919) % 31) - ((b * 7919) % 31));
  for (const at of order) {
    v.seek(at);
    assert.equal(v.state.at, at);
    assert.deepEqual(prestigeAt(v), fold(4, bundle.steps.slice(0, at)).prestige);
    assert.equal(v.state.position!.rev, at);
    assert.equal(v.state.arrival.how, "show");
  }
});

test("playing reaches every position in order, each the same as seeking there", () => {
  const env = manual();
  const v = new Viewer({ game: game(4, "finished"), replay: makeReplay(bundle), env });
  const seen: number[] = [];
  v.subscribe(() => seen.push(v.state.at));
  v.play();
  const waits: number[] = [];
  for (let w = env.fire(); w !== null; w = env.fire()) {
    waits.push(w);
    const at = v.state.at;
    assert.equal(v.state.arrival.how, "play");
    assert.equal(v.state.arrival.step, bundle.steps[at - 1]);
    assert.equal(v.state.previous, bundle.steps[at - 1]);
    const walked = prestigeAt(v);
    const other = new Viewer({ game: game(4, "finished"), replay: makeReplay(bundle) });
    other.seek(at);
    assert.deepEqual(walked, prestigeAt(other));
    assert.deepEqual(walked, fold(4, bundle.steps.slice(0, at)).prestige);
  }
  assert.equal(v.state.at, bundle.steps.length);
  assert.equal(v.state.playing, false);
  assert.deepEqual(waits, Array(bundle.steps.length).fill(PACE));
  assert.deepEqual([...new Set(seen)].filter((a) => a > 0).slice(0, 3), [1, 2, 3]);
});

test("the speed sets the pace, and changing it while playing re-arms the timer", () => {
  const env = manual();
  const v = new Viewer({ game: game(4, "finished"), replay: makeReplay(bundle), env });
  v.setSpeed(4);
  v.play();
  assert.equal(env.fire(), PACE / 4);
  v.setSpeed(0.5);
  assert.equal(env.due.length, 1);
  assert.equal(env.fire(), PACE / 0.5);
  assert.equal(v.state.at, 2);
});

test("playback waits for the table to settle a move before the next step, and not longer", async () => {
  const env = manual();
  const v = new Viewer({ game: game(4, "finished"), replay: makeReplay(bundle), env });
  let settled!: () => void;
  v.settle = () => new Promise<void>((resolve) => { settled = resolve; });
  v.play();
  env.fire();
  assert.equal(v.state.at, 0);
  settled();
  await Promise.resolve();
  assert.equal(v.state.at, 1);
  v.settle = () => null;
  env.fire();
  assert.equal(v.state.at, 2);
});

test("a seek while the table is still moving cancels the step that was waiting for it", async () => {
  const env = manual();
  const v = new Viewer({ game: game(4, "finished"), replay: makeReplay(bundle), env });
  let settled!: () => void;
  v.settle = () => new Promise<void>((resolve) => { settled = resolve; });
  v.play();
  env.fire();
  v.seek(10);
  settled();
  await Promise.resolve();
  assert.equal(v.state.at, 10);
  assert.equal(env.due.length, 0);
});

test("a seek during playback applies at once, pauses, and no stale tick follows", () => {
  const env = manual();
  const v = new Viewer({ game: game(4, "finished"), replay: makeReplay(bundle), env });
  v.play();
  env.fire(); env.fire();
  const id = v.state.arrival.id;
  v.seek(20);
  assert.equal(v.state.at, 20);
  assert.equal(v.state.playing, false);
  assert.equal(env.due.length, 0);
  assert.equal(env.fire(), null);
  assert.equal(v.state.at, 20);
  assert.ok(v.state.arrival.id > id);
  assert.equal(v.state.arrival.how, "show");
});

test("stepping back at the start cancels playback without moving the cursor", () => {
  const env = manual();
  const v = new Viewer({ game: game(4, "finished"), replay: makeReplay(bundle), env });
  v.play();
  v.step(-1);
  assert.equal(v.state.playing, false);
  env.fire();
  assert.equal(v.state.at, 0);
});

test("buttons step with motion forward and without it back; play at the end starts over", () => {
  const env = manual();
  const v = new Viewer({ game: game(4, "finished"), replay: makeReplay(bundle), env });
  v.step(1);
  assert.deepEqual([v.state.at, v.state.arrival.how], [1, "play"]);
  v.step(1);
  v.step(-1);
  assert.deepEqual([v.state.at, v.state.arrival.how, v.state.arrival.step], [1, "show", undefined]);
  v.step(-1); v.step(-1);
  assert.equal(v.state.at, 0);
  v.last();
  assert.equal(v.state.at, bundle.steps.length);
  assert.equal(v.state.marked, null);
  v.play();
  assert.equal(v.state.at, 0);
  assert.equal(v.state.playing, true);
});

test("the marked row is the action taken from the shown position, forced steps included", () => {
  const v = new Viewer({ game: game(4, "finished"), replay: makeReplay(bundle) });
  const forced = bundle.steps.findIndex((s) => s.decision === null);
  v.seek(forced);
  assert.equal(v.state.marked?.kind, "forced");
  assert.equal(v.state.marked?.rev, forced + 1);
  v.seek(forced + 1);
  assert.equal(v.state.marked?.decision, bundle.steps[forced + 1]!.decision);
});

test("the cursor of a real game with eliminations and stand-ins walks every step", () => {
  const real = fixture("3p-elimination");
  const v = new Viewer({ game: game(3, "finished"), replay: makeReplay(real) });
  assert.equal(v.state.last, real.steps.length);
  for (let i = 0; i < real.steps.length; i++) {
    assert.equal(v.state.position, i === 0 ? real.initial : real.steps[i - 1]);
    assert.equal(v.state.marked?.rev, i + 1);
    v.step(1);
  }
  assert.equal(v.state.position, real.steps.at(-1));
});

const live = () => {
  const env = manual();
  const real = fixture("2p-noble");
  const v = new Viewer({ game: game(2), env });
  return { env, real, v };
};

test("a live viewer follows the newest step with motion and keeps every step in its history", () => {
  const { real, v } = live();
  assert.equal(v.state.position, null);
  v.watcher.snapshot(snapshotAt(real, 10));
  assert.deepEqual([v.state.at, v.state.following, v.state.arrival.how, v.state.rows.length], [10, true, "show", 10]);
  v.watcher.step(real.steps[10]!);
  assert.deepEqual([v.state.at, v.state.arrival.how, v.state.arrival.step], [11, "play", real.steps[10]]);
  assert.deepEqual(v.state.rows.map((r) => r.rev), Array.from({ length: 11 }, (_, i) => i + 1));
  assert.deepEqual(v.state.rows, makeReplay(real).rows.slice(0, 11));
});

test("a reader who went back stays where they are as steps arrive, and returns with last", () => {
  const { real, v } = live();
  v.watcher.snapshot(snapshotAt(real, 10));
  v.watcher.step(real.steps[10]!);
  v.watcher.step(real.steps[11]!);
  v.step(-1);
  assert.deepEqual([v.state.at, v.state.following, v.state.arrival.how], [11, false, "show"]);
  const shown = v.state.position;
  v.watcher.step(real.steps[12]!);
  assert.equal(v.state.position, shown);
  assert.deepEqual([v.state.at, v.state.last], [11, 13]);
  v.step(1);
  assert.deepEqual([v.state.at, v.state.arrival.how], [12, "play"]);
  v.last();
  assert.deepEqual([v.state.at, v.state.following], [13, true]);
  v.seek(10);
  assert.equal(v.state.following, false);
  v.step(1); v.step(1); v.step(1);
  assert.deepEqual([v.state.at, v.state.following], [13, true]);
});

test("steps missed in a reconnect arrive as a snapshot and a reader who follows jumps to it", () => {
  const { real, v } = live();
  v.watcher.snapshot(snapshotAt(real, 10));
  v.watcher.link("reconnecting");
  assert.equal(v.state.link, "reconnecting");
  v.watcher.snapshot(snapshotAt(real, 16));
  v.watcher.link("live");
  assert.deepEqual([v.state.at, v.state.arrival.how, v.state.link], [16, "show", "live"]);
  assert.deepEqual(v.state.rows, makeReplay(real).rows.slice(0, 16));
  v.watcher.step(real.steps[16]!);
  assert.equal(v.state.at, 17);
  v.step(-1);
  assert.equal(v.state.at, 16);
  v.step(-1);
  assert.equal(v.state.at, 10);
});

test("a step that arrives twice or out of date changes nothing", () => {
  const { real, v } = live();
  v.watcher.snapshot(snapshotAt(real, 10));
  v.watcher.step(real.steps[10]!);
  const state = v.state;
  v.watcher.step(real.steps[10]!);
  v.watcher.step(real.steps[4]!);
  v.watcher.snapshot(snapshotAt(real, 8));
  assert.equal(v.state, state);
});

test("a running clock counts down from when it was received and stops when the game does", () => {
  const { env, real, v } = live();
  v.watcher.snapshot(snapshotAt(real, 10));
  const c = real.steps[9]!.clocks;
  const running = c.running!;
  const bank = c.remaining_ms[running]!;
  env.wallTime = Date.parse(c.as_of);
  env.time = 1000;
  v.watcher.clocks({ ...c, as_of: c.as_of });
  assert.equal(bankOf(v.state, running, 1000), bank);
  assert.equal(bankOf(v.state, running, 4500), bank - 3500);
  assert.equal(bankOf(v.state, 1 - running, 4500), c.remaining_ms[1 - running]);
  v.watcher.clocks({ ...c, running: null });
  assert.equal(bankOf(v.state, running, 9000), bank);
});

test("a cached snapshot counts its age, within reason, and a wrong wall clock counts none", () => {
  const { env, real, v } = live();
  const c = real.steps[9]!.clocks;
  const running = c.running!;
  env.wallTime = Date.parse(c.as_of) + 800;
  v.watcher.snapshot(snapshotAt(real, 10));
  assert.equal(bankOf(v.state, running, env.time), c.remaining_ms[running]! - 800);
  const skewed = live();
  skewed.env.wallTime = Date.parse(c.as_of) + 3_600_000;
  skewed.v.watcher.snapshot(snapshotAt(real, 10));
  assert.equal(bankOf(skewed.v.state, running, skewed.env.time), c.remaining_ms[running]! - 2000);
  const behind = live();
  behind.env.wallTime = Date.parse(c.as_of) - 3_600_000;
  behind.v.watcher.snapshot(snapshotAt(real, 10));
  assert.equal(bankOf(behind.v.state, running, behind.env.time), c.remaining_ms[running]);
});

test("the end of a live game keeps the last position until the replay is published, then hands over to it", () => {
  const { real, v } = live();
  v.watcher.snapshot(snapshotAt(real, real.steps.length - 1));
  v.watcher.step(real.steps.at(-1)!);
  v.watcher.finish(detail(2, false));
  assert.deepEqual([v.state.mode, v.state.published, v.state.position, v.state.following, v.state.ticking], ["ended", false, real.steps.at(-1), true, false]);
  assert.equal((v.state.game as { players: { bot?: unknown }[] }).players[0]!.bot !== undefined, true);
  v.update(detail(2, true));
  assert.equal(v.state.published, true);
  v.adopt(makeReplay(real));
  assert.deepEqual([v.state.mode, v.state.at, v.state.last, v.state.following, v.state.replay !== null], ["replay", real.steps.length, real.steps.length, false, true]);
  assert.equal(v.state.position, real.steps.at(-1));
  v.step(-1);
  assert.equal(v.state.at, real.steps.length - 1);
  v.play();
  assert.equal(v.state.playing, true);
});

test("a late snapshot does not replace the ended game's named details", () => {
  const { real, v } = live();
  const done = detail(2, true);
  v.watcher.finish(done);
  v.watcher.snapshot(snapshotAt(real, 30));
  assert.equal(v.state.game, done);
  assert.equal(v.state.at, 30);
});

test("a reader who had gone back keeps their step across the hand-over", () => {
  const { real, v } = live();
  v.watcher.snapshot(snapshotAt(real, 20));
  for (let i = 20; i < 30; i++) v.watcher.step(real.steps[i]!);
  v.seek(22);
  v.watcher.finish(detail(2, true));
  v.watcher.snapshot(snapshotAt(real, 30));
  v.adopt(makeReplay(real), parseQuery("?view=seat2"));
  assert.equal(v.state.at, 22);
  assert.equal(v.state.position, real.steps[21]);
  assert.equal(v.state.view, 1);
  v.watcher.step(real.steps[30] as Step);
  assert.equal(v.state.at, 22);
});

test("a linked replay position takes precedence over the live cursor on hand-over", () => {
  const { real, v } = live();
  v.watcher.snapshot(snapshotAt(real, 30));
  v.watcher.finish(detail(2, true));
  v.adopt(makeReplay(real), parseQuery("?s=11&view=all"));
  assert.deepEqual([v.state.at, v.state.view], [10, "all"]);
  assert.equal(v.state.position, real.steps[9]);
});

test("the view of a seat or of everything is for finished games only and shows the cards that seat reserved unseen", () => {
  const real = fixture("2p-noble");
  const concealed = real.concealed[0]!;
  const replay = makeReplay(real);
  const v = new Viewer({ game: game(2), env: manual() });
  v.watcher.snapshot(snapshotAt(real, 10));
  v.setView(0);
  assert.equal(v.state.view, "public");
  const w = new Viewer({ game: detail(2, true), replay });
  const during = concealed.from_rev;
  w.seek(during);
  assert.deepEqual(w.state.hidden, []);
  w.setView(concealed.seat);
  assert.deepEqual(w.state.hidden, [{ seat: concealed.seat, card: concealed.card }]);
  w.setView(1 - concealed.seat);
  assert.deepEqual(w.state.hidden, []);
  w.setView("all");
  assert.equal(w.state.hidden.length, 1);
  w.seek(concealed.to_rev ?? real.steps.length);
  assert.deepEqual(w.state.hidden, concealed.to_rev === null ? w.state.hidden : []);
  w.setView(5);
  assert.equal(w.state.view, "public");
});
