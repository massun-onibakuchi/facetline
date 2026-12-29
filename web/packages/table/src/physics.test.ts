import assert from "node:assert/strict";
import { test } from "node:test";
import { type Pose, newPose } from "./math.ts";
import { G, arc, arcAt, chipArrive, glide, leave, refill, show, showing } from "./physics.ts";

const near = (a: number, b: number, eps = 1e-9): void => assert.ok(Math.abs(a - b) < eps, `${a} vs ${b}`);

test("the ballistic solver lands exactly on its target and peaks at the requested height", () => {
  for (const [from, to, apex] of [
    [{ x: 0, y: 0.01, z: 0.15 }, { x: 0.2, y: -0.05, z: 0.6 }, 0.1],
    [{ x: -0.3, y: -0.05, z: -0.6 }, { x: 0.044, y: 0.0198, z: 0.152 }, 0.08],
    [{ x: 0.1, y: 0.02, z: 0 }, { x: 0.1, y: 0.02, z: 0 }, 0.09],
  ] as const) {
    const a = arc(from, to, apex), out = { x: 0, y: 0, z: 0 };
    arcAt(a, a.T, out);
    near(out.x, to.x); near(out.y, to.y); near(out.z, to.z);
    near(a.vy * a.vy / (2 * G) + from.y, apex);
    assert.ok(a.T > 0);
  }
});

test("a thrown chip comes to rest flat, exactly on its stack, after it first touches", () => {
  const rest = { x: -0.088, y: 0.0198, z: 0.152 }, f = chipArrive({ x: 0.2, y: -0.05, z: 0.6 }, rest, 0.3, 42), p = newPose();
  f.at(f.duration, p);
  near(p.p.x, rest.x, 1e-6); near(p.p.y, rest.y, 1e-6); near(p.p.z, rest.z, 1e-6);
  near(Math.hypot(p.q.x, p.q.z), 0, 1e-4);
  near(Math.abs(p.q.w), Math.cos(0.15), 1e-4);
  assert.ok(f.impact > 0.15 && f.impact < f.duration);
  f.at(f.impact + 1e-3, p);
  assert.ok(p.p.y > rest.y, "it is still above its resting height just after the touch");
});

test("a flight is a pure function of time", () => {
  const f = chipArrive({ x: 0, y: -0.05, z: 0.6 }, { x: 0, y: 0.0198, z: 0.152 }, 0, 7), a = newPose(), b = newPose();
  for (const t of [0, 0.1, 0.3, 0.45, 5]) { f.at(t, a); f.at(0.2, b); f.at(t, b); assert.deepEqual(a, b); }
});

test("a refilled card starts face down on its deck and ends face up on its slot", () => {
  const deck = { x: -0.2, y: 0.02, z: 0 }, slot = { x: 0.2, y: 0.00045, z: 0 }, f = refill(deck, slot), p: Pose = newPose();
  f.at(0, p);
  near(p.q.x, 1, 1e-9); // a half turn about the long edge
  f.at(f.duration, p);
  near(p.p.x, slot.x, 1e-9); near(p.p.z, slot.z, 1e-9);
  assert.ok(Math.abs(p.p.y - slot.y) < 1e-6);
  near(Math.abs(p.q.w), 1, 2e-3);
});

test("a taken card or chip never lands: it ends at its exit", () => {
  const exit = { x: 0.2, y: -0.05, z: 0.6 };
  const f = leave({ from: { x: 0, y: 0.01, z: 0.15 }, to: exit, q0: { x: 0, y: 0, z: 0, w: 1 }, lift: 0.012, liftTime: 0.05, tilt: 0.2, w: { x: 5, y: 2, z: 3 }, rise: 0.08, bend: 0 });
  const p = newPose();
  f.at(f.duration, p);
  near(p.p.x, exit.x); near(p.p.y, exit.y); near(p.p.z, exit.z);
  assert.equal(f.impact, Infinity);
});

test("a gliding tile stops exactly where it is sent", () => {
  const to = { x: 0.08, y: 0.0009, z: -0.1475 }, f = glide({ x: -0.004, y: 0.0009, z: -0.1475 }, to, 0.008), p = newPose();
  f.at(f.duration, p);
  near(p.p.x, to.x); near(p.p.y, to.y, 1e-6);
});

test("a piece held up to the camera starts on the table, rests in the hand and never jumps", () => {
  const from = { x: 0.1, y: 0.0005, z: -0.07 }, hand = { x: 0.1, y: 0.072, z: -0.058 }, exit = { x: -0.2, y: -0.05, z: 0.6 };
  const f = show(from, hand, exit, 0.72, 0.24, 1), a = newPose(), b = newPose();
  f.at(0, a);
  near(a.p.x, from.x); near(a.p.y, from.y); near(a.p.z, from.z);
  f.at(showing(0.24) - 0.12, a);
  assert.ok(Math.hypot(a.p.x - hand.x, a.p.y - hand.y, a.p.z - hand.z) < 0.004, "where the hand is");
  f.at(f.duration, a);
  near(a.p.x, exit.x, 1e-6); near(a.p.z, exit.z, 1e-6);
  const dt = 1 / 240, fastest = Math.hypot(exit.x - hand.x, exit.z - hand.z) / 0.1;
  for (let t = 0; t + dt <= f.duration; t += dt) {
    f.at(t, a); f.at(t + dt, b);
    assert.ok(Math.hypot(b.p.x - a.p.x, b.p.y - a.p.y, b.p.z - a.p.z) < fastest * dt, `no jump at ${t.toFixed(3)} s`);
  }
});
