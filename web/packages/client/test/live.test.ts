import assert from "node:assert/strict";
import { test, type TestContext } from "node:test";
import { setImmediate } from "node:timers/promises";
import { type Link, watchArena, watchGame } from "../src/live.ts";

function sources(t: TestContext) {
  const opened: Source[] = [];
  class Source extends EventTarget {
    static CLOSED = 2;
    readyState = 0;
    onerror: (() => void) | null = null;
    constructor() { super(); opened.push(this); }
    close(): void { this.readyState = Source.CLOSED; }
    send(type: string, data: unknown): void {
      this.dispatchEvent(new MessageEvent(type, { data: JSON.stringify(data) }));
    }
  }
  const original = Object.getOwnPropertyDescriptor(globalThis, "EventSource");
  Object.defineProperty(globalThis, "EventSource", { configurable: true, value: Source });
  t.after(() => {
    if (original) Object.defineProperty(globalThis, "EventSource", original);
    else Reflect.deleteProperty(globalThis, "EventSource");
  });
  return opened;
}

test("a gap reconnects for a full snapshot and drops events from the replaced stream", (t) => {
  const opened = sources(t);
  const seen: (number | string)[] = [];
  const stop = watchGame(1, {
    snapshot: (s) => seen.push(`snapshot ${s.rev}`),
    step: (s) => seen.push(s.rev),
    clocks: () => seen.push("clocks"),
    finish: () => seen.push("finished"),
    link: () => {},
  });
  t.after(stop);
  const first = opened[0]!;
  first.send("snapshot", { rev: 3 });
  first.onerror?.(); // While connecting the browser already handles reconnecting.
  first.send("step", { rev: 4 });
  assert.deepEqual(seen, ["snapshot 3", 4]);
  assert.equal(opened.length, 1);

  first.send("step", { rev: 6 });
  assert.equal(first.readyState, 2);
  const next = opened[1]!;
  first.send("finish", {});
  first.send("clocks", {});
  next.send("snapshot", { rev: 3 });
  next.send("snapshot", { rev: 7 });
  next.send("step", { rev: 8 });
  assert.deepEqual(seen, ["snapshot 3", 4, "snapshot 7", 8]);
});

test("arena fallback reports polling only after a successful read", async (t) => {
  const opened = sources(t);
  t.mock.timers.enable({ apis: ["setTimeout"] });
  let reads = 0;
  t.mock.method(globalThis, "fetch", async () => ++reads === 1 ? new Response(undefined, { status: 503 }) : Response.json({ tiles: [], activity: [], next: null }));
  const links: Link[] = [], synced: number[] = [];
  const stop = watchArena({ sync: (arena) => synced.push(arena.tiles.length), tile: () => {}, activity: () => {}, link: (state) => links.push(state) });
  t.after(stop);
  const first = opened[0]!;
  first.close();
  first.onerror?.();
  await setImmediate();
  t.mock.timers.tick(2_999);
  await setImmediate();
  assert.equal(links.includes("polling"), false);
  assert.deepEqual(synced, []);

  t.mock.timers.tick(1);
  await setImmediate();
  assert.equal(links.at(-1), "polling");
  assert.deepEqual(synced, [0]);
});

test("stopping a watch aborts an in-flight poll and suppresses its late result", async (t) => {
  const opened = sources(t);
  const reply = Promise.withResolvers<Response>();
  let signal: AbortSignal | null | undefined;
  t.mock.method(globalThis, "fetch", (_url: string, init?: RequestInit) => { signal = init?.signal; return reply.promise; });
  const seen: string[] = [];
  const stop = watchGame(1, {
    snapshot: () => seen.push("snapshot"),
    step: () => seen.push("step"),
    clocks: () => seen.push("clocks"),
    finish: () => seen.push("finish"),
    link: (state) => seen.push(state),
  });
  t.after(stop);
  const first = opened[0]!;
  first.close();
  first.onerror?.();
  assert.equal(signal?.aborted, false);
  stop();
  reply.resolve(Response.json({ rev: 2, observation: { to_move: 0 } }));
  await setImmediate();
  assert.equal(signal?.aborted, true);
  assert.deepEqual(seen, ["reconnecting"]);
});

test("a vanished snapshot still resolves the result and ends the watch", async (t) => {
  const opened = sources(t);
  t.mock.method(globalThis, "fetch", async (url: string) => url.endsWith("/snapshot")
    ? Response.json(null, { status: 404 })
    : Response.json({ status: "finished" }));
  const seen: string[] = [];
  const stop = watchGame(1, {
    snapshot: () => seen.push("snapshot"),
    step: () => seen.push("step"),
    clocks: () => seen.push("clocks"),
    finish: (game) => seen.push(game.status),
    link: (state) => seen.push(state),
  });
  t.after(stop);
  const first = opened[0]!;
  first.close();
  first.onerror?.();
  await setImmediate();
  assert.deepEqual(seen, ["reconnecting", "finished"]);
  first.send("finish", { status: "finished" });
  assert.deepEqual(seen, ["reconnecting", "finished"]);
});
