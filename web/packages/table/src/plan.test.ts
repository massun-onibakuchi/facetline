import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import type { Catalog, ReplayBundle } from "@gemgate/client";
import { boardOf } from "./board.ts";
import { cloneBoard } from "./board.ts";
import { begin, land, planEnd, planStep, stage } from "./plan.ts";

const load = <T>(name: string): T => JSON.parse(readFileSync(new URL(`../demo/public/${name}.json`, import.meta.url), "utf8"));
const catalog = load<Catalog>("catalog");
const tierOfCard = (id: number): number => catalog.cards[id]!.tier;

for (const n of ["2p", "3p", "4p"]) {
  test(`every step of the ${n} game has a motion plan that ends in the step's position`, () => {
    const bundle = load<ReplayBundle>(`replay-${n}`);
    let before = boardOf(bundle.initial.observation);
    for (const step of bundle.steps) {
      const plan = planStep(before, step, [], tierOfCard);
      assert.ok(plan, `step ${step.rev} has a plan`);
      assert.deepEqual(plan.board, boardOf(step.observation));
      for (const e of step.events) {
        const chips: number = plan.moves.filter((m) => m.kind === "chip" && m.seat === e.seat).length;
        if (e.type === "take" || e.type === "discard") assert.equal(chips, (e.gems ?? []).reduce((s, g) => s + Math.abs(g), 0));
      }
      before = boardOf(step.observation);
    }
  });
}

test("a plan that cannot reach the position is refused instead of drawn", () => {
  const bundle = load<ReplayBundle>("replay-2p");
  const wrong = boardOf(bundle.steps[5]!.observation);
  assert.equal(planStep(wrong, bundle.steps[0]!, [], tierOfCard), null);
});

test("an ordinary step moves within one second", () => {
  const bundle = load<ReplayBundle>("replay-4p");
  let before = boardOf(bundle.initial.observation);
  for (const step of bundle.steps) {
    const plan = planStep(before, step, [], tierOfCard)!;
    for (const m of plan.moves) assert.ok(m.start <= 0.6, `start ${m.start}`);
    before = plan.board;
  }
});

test("a blind reserve flies face up only when its identity is known", () => {
  const bundle = load<ReplayBundle>("replay-3p");
  let before = boardOf(bundle.initial.observation);
  for (const step of bundle.steps) {
    const e = step.events.find((x) => x.type === "reserve" && x.source === "deck");
    if (e) {
      const hidden = planStep(before, step, [], tierOfCard)!.moves.find((m) => m.kind === "card")!;
      assert.equal(hidden.kind === "card" && hidden.faceUp, e.card != null);
      const shown = planStep(before, step, [{ seat: e.seat!, card: catalog.cards.find((c) => c.tier === e.tier)!.id }], tierOfCard)!.moves.find((m) => m.kind === "card")!;
      assert.ok(shown.kind === "card" && shown.faceUp);
    }
    before = boardOf(step.observation);
  }
});

test("an ordinary step moves for roughly half a second to a second at speed 1", () => {
  for (const n of ["2p", "3p", "4p"]) {
    const bundle = load<ReplayBundle>(`replay-${n}`);
    let before = boardOf(bundle.initial.observation);
    for (const step of bundle.steps) {
      const plan = planStep(before, step, [], tierOfCard)!;
      if (plan.moves.length) {
        const end = planEnd(plan);
        assert.ok(end >= 0.4 && end <= 1.05, `${n} rev ${step.rev}: ${end.toFixed(2)} s`);
      }
      before = plan.board;
    }
  }
});

test("a step staged for the camera moves the same pieces and ends in the same position", () => {
  for (const n of ["2p", "3p", "4p"]) {
    const bundle = load<ReplayBundle>(`replay-${n}`);
    let before = boardOf(bundle.initial.observation);
    for (const step of bundle.steps) {
      const staged = stage(planStep(before, step, [], tierOfCard)!), board = cloneBoard(before);
      // The refill lies down after the card has left its slot, whenever that is.
      for (const m of [...staged.moves].sort((a, b) => a.start - b.start)) begin(board, m);
      for (const m of [...staged.moves].sort((a, b) => a.start - b.start)) land(board, m);
      assert.deepEqual(board, boardOf(step.observation), `${n} rev ${step.rev}`);
      assert.ok(planEnd(staged) <= 3, `${n} rev ${step.rev}: ${planEnd(staged)} s`);
      before = boardOf(step.observation);
    }
  }
});
