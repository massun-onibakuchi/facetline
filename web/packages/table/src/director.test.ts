import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import type { Catalog, ReplayBundle } from "@gemgate/client";
import { boardOf } from "./board.ts";
import { contractBounds, contractMargin, contractPose, exitReach, inFrame, project } from "./camera.ts";
import { type DirectorState, film } from "./director.ts";
import { CARD_D, CARD_W, HELD, marketPos, seatExit } from "./layout.ts";
import { planStep, stage } from "./plan.ts";

const load = <T>(name: string): T => JSON.parse(readFileSync(new URL(`../demo/public/${name}.json`, import.meta.url), "utf8"));
const catalog = load<Catalog>("catalog");
const games = ["2p", "3p", "4p"].map((n) => load<ReplayBundle>(`replay-${n}`));
const DEG = Math.PI / 180;

/** Every step of every game, filmed. */
function run(aspect: number, speed: number, continuous: boolean) {
  const contract = contractPose(aspect);
  return games.flatMap((bundle) => {
    const state: DirectorState = { side: 1 };
    let before = boardOf(bundle.initial.observation);
    return bundle.steps.map((step) => {
      const plan = stage(planStep(before, step, [], (id) => catalog.cards[id]!.tier)!);
      const scene = film(step, plan, { aspect, speed, contract, before, continuous, prestigeOf: (c) => catalog.cards[c]!.prestige }, state);
      before = boardOf(step.observation);
      return { step, plan, scene, contract };
    });
  });
}

test("the contract view shows the whole table at every aspect ratio, phones included", () => {
  for (const aspect of [0.4, 0.62, 1, 1.4, 2, 3]) {
    const p = contractPose(aspect);
    assert.ok(inFrame(p, aspect, contractBounds(aspect), contractMargin(aspect)), `aspect ${aspect}`);
    assert.equal(p.yaw, 0);
  }
});

test("above speed 2 the director keeps to the wide view and does not slow the action", () => {
  for (const { scene, contract } of run(1.4, 3, false)) {
    assert.deepEqual(scene.shots.map((s) => s.pose), [contract]);
    assert.equal(scene.lead, 0); assert.equal(scene.pace, 1);
  }
});

test("a card that is bought stays inside the frame from its slot until it is held up, near a screen third", () => {
  for (const aspect of [0.62, 0.91, 1.4, 2.2]) for (const { step, scene } of run(aspect, 1, false)) {
    const e = step.events.find((x) => x.type === "buy" && x.source === "market");
    if (!e || step.observation.to_move === null || step.events.some((x) => x.type === "noble")) continue;
    const m = marketPos(e.slot!), pose = scene.shots[0]!.pose, tilt = 0.72, exit = seatExit(e.seat!, step.observation.players.length, 0.6);
    const flat = [-1, 1].flatMap((sx) => [-1, 1].map((sz) => ({ x: m.x + (sx * CARD_W) / 2, y: 0, z: m.z + (sz * CARD_D) / 2 })));
    const held = [-1, 1].flatMap((sx) => [-1, 1].map((sz) => ({
      x: m.x * 0.9 + exit.x * 0.1 + (sx * CARD_W) / 2, y: HELD - (sz * CARD_D * Math.sin(tilt)) / 2, z: m.z + 0.012 + (sz * CARD_D * Math.cos(tilt)) / 2,
    })));
    assert.ok(inFrame(pose, aspect, [...flat, ...held], 0.01), `slot ${e.slot} at ${aspect}`);
    assert.ok(Math.abs(project(pose, aspect, { x: m.x, y: 0, z: m.z }).x) > 0.12, "off centre");
  }
});

test("the camera is in place before the action starts", () => {
  for (const { step, scene, contract } of run(1.4, 1, false)) {
    const first = scene.shots[0]!;
    if (first.pose === contract || step.rev === 1) continue;
    // What a critically damped spring still has to travel when the action begins.
    const left = (1 + first.omega * scene.lead) * Math.exp(-first.omega * scene.lead);
    assert.ok(left < 0.4, `rev ${step.rev}: ${left.toFixed(2)} of the way left`);
    assert.ok(scene.pace < 1);
  }
});

test("continuous coverage keeps the camera on one side of the action", () => {
  const sides = run(1.4, 1, true).flatMap(({ step, scene }) => scene.shots.filter((s) => !s.cut && step.rev > 1 && Math.abs(s.pose.yaw) > 1e-6).map((s) => Math.sign(s.pose.yaw)));
  assert.ok(sides.length > 5);
  assert.equal(new Set(sides).size, 1);
});

test("things sent to a seat leave beyond the frame of the contract view", () => {
  for (const aspect of [0.62, 1.4]) {
    const p = contractPose(aspect);
    for (const [seat, seats] of [[0, 4], [1, 4], [2, 4], [3, 4], [0, 2], [1, 2]] as const) {
      const reach = exitReach(p, aspect, (r) => seatExit(0, 2, r)), n = project(p, aspect, seatExit(seat, seats, reach));
      assert.ok(Math.abs(n.y) > 1 || Math.abs(n.x) > 1, `seat ${seat}/${seats} at ${aspect}`);
    }
  }
});

test("close shots use a long lens and hardly turn, so that the table stays level", () => {
  for (const { scene, contract } of run(1.4, 1, false)) for (const s of scene.shots) {
    assert.ok(Math.abs(s.pose.yaw) <= 10 * DEG, "yaw");
    if (s.pose.dist < contract.dist * 0.9) assert.ok(s.pose.fov <= 28.01 * DEG, "lens");
  }
});
