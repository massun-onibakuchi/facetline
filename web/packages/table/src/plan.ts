import type { GameEvent, Step } from "@gemgate/client";
import { type Board, boardOf, cloneBoard, sameBoard } from "./board.ts";

export type Spot = { at: "market"; slot: number } | { at: "deck"; tier: number } | { at: "seat"; seat: number };

export type Move =
  | { kind: "chip"; color: number; seat: number; leave: boolean; index: number; start: number }
  | { kind: "card"; how: "take" | "show" | "refill" | "present"; card: number | null; tier: number; from: Spot; to: Spot; faceUp: boolean; start: number }
  | { kind: "noble"; noble: number; seat: number; start: number; shown?: boolean };

export interface Plan { moves: Move[]; board: Board }

/** Seconds a move takes at speed 1, as the samplers in physics.ts realise it. */
const NOMINAL = { chipArrive: 0.58, chipLeave: 0.38, take: 0.36, show: 0.95, refill: 0.52, present: 0.33, noble: 0.34 };
const BUDGET = 1;
/** How long a piece is held up to the camera. */
export const HOLD = 0.24;

const durationOf = (m: Move): number =>
  m.kind === "chip" ? (m.leave ? NOMINAL.chipLeave : NOMINAL.chipArrive) : m.kind === "noble" ? (m.shown ? NOMINAL.show : NOMINAL.noble) : NOMINAL[m.how];

/** When the last move of a plan is expected to settle, in seconds at speed 1. */
export const planEnd = (plan: Plan): number => Math.max(0, ...plan.moves.map((m) => m.start + durationOf(m)));

/**
 * The same plan told one thing after another, for the camera: a bought card or a noble is held up before it goes,
 * the payment follows, and the slot is filled last.
 */
export function stage(plan: Plan): Plan {
  const bought = plan.moves.some((m) => m.kind === "card" && m.how === "take" && m.to.at === "seat" && plan.moves.some((c) => c.kind === "chip" && !c.leave));
  const noble = plan.moves.some((m) => m.kind === "noble");
  if (!bought && !noble) return plan;
  let chip = 0;
  const after = bought ? 0.62 : 0, last = (): number => after + chip * 0.09;
  const moves = plan.moves.map((m): Move => {
    if (!bought) return m;
    if (m.kind === "card" && m.how === "take") return { ...m, how: "show", start: 0 };
    if (m.kind === "chip") return { ...m, start: after + chip++ * 0.09 };
    return m;
  });
  const free = Math.max(last(), bought ? NOMINAL.show * 0.8 : 0);
  return {
    board: plan.board,
    moves: moves.map((m) => (bought && m.kind === "card" && m.how === "refill" ? { ...m, start: free }
      : m.kind === "noble" ? { ...m, shown: true, start: bought ? free + 0.3 : m.start } : m)),
  };
}

/** The board change at the moment a move lets go of its source … */
export function begin(b: Board, m: Move): void {
  if (m.kind === "chip") { if (m.leave) b.bank[m.color]!--; }
  else if (m.kind === "noble") b.nobles.splice(b.nobles.indexOf(m.noble), 1);
  else if (m.from.at === "market") b.market[m.from.slot] = null;
  else if (m.from.at === "deck") b.decks[m.from.tier - 1]!--;
}

/** … and at the moment it touches its destination. */
export function land(b: Board, m: Move): void {
  if (m.kind === "chip") { if (!m.leave) b.bank[m.color]!++; }
  else if (m.kind === "card" && m.to.at === "market") b.market[m.to.slot] = m.card;
}

type Reveal = { seat: number; card: number }[];

/**
 * Turns the events of a step into the motions that carry `before` to the step's position.
 * Null when they do not (the caller then just shows the position).
 */
export function planStep(before: Board, step: Step, reveal: Reveal, tierOfCard: (id: number) => number): Plan | null {
  const moves: Move[] = [];
  const counts = [...before.bank];
  let t = 0;
  let lastCard = 0;

  const chips = (e: GameEvent, from: number): number => {
    let at = from;
    (e.gems ?? []).forEach((g, color) => {
      for (let i = 0; i < Math.abs(g); i++, at += 0.06) {
        const leave = g > 0;
        moves.push({ kind: "chip", color, seat: e.seat!, leave, index: leave ? --counts[color]! : counts[color]!++, start: at });
      }
    });
    return at;
  };

  const identity = (e: GameEvent): number | null => {
    if (e.card != null) return e.card;
    const seen = reveal.filter((r) => r.seat === e.seat && tierOfCard(r.card) === e.tier);
    return seen.length ? seen[seen.length - 1]!.card : null;
  };

  for (const e of step.events) {
    switch (e.type) {
      case "take": case "discard":
        t = Math.max(t, chips(e, t));
        break;
      case "reserve": case "buy": {
        const fromMarket = e.source === "market", fromDeck = e.source === "deck";
        const card = fromDeck ? identity(e) : e.card!;
        lastCard = t;
        const from: Spot = fromMarket ? { at: "market", slot: e.slot! } : fromDeck ? { at: "deck", tier: e.tier! } : { at: "seat", seat: e.seat! };
        const to: Spot = { at: "seat", seat: e.seat! };
        moves.push({ kind: "card", how: from.at === "seat" ? "present" : "take", card, tier: e.tier!, from, to, faceUp: card != null, start: t });
        t = Math.max(t, chips(e, t + (e.type === "buy" ? 0.06 : 0)));
        break;
      }
      case "refill":
        if (e.card != null) {
          moves.push({ kind: "card", how: "refill", card: e.card, tier: e.tier!, from: { at: "deck", tier: e.tier! }, to: { at: "market", slot: e.slot! }, faceUp: false, start: lastCard + 0.22 });
          t = Math.max(t, lastCard + 0.22);
        }
        break;
      case "noble":
        moves.push({ kind: "noble", noble: e.noble!, seat: e.seat!, start: t + 0.25 });
        t += 0.25;
        break;
      default:
    }
  }

  if (planEnd({ moves, board: before }) > BUDGET) {
    const latest = Math.max(...moves.map((m) => m.start));
    const k = Math.max(0.25, (BUDGET - Math.max(...moves.map(durationOf))) / (latest || 1));
    for (const m of moves) m.start *= Math.min(1, k);
  }

  const board = cloneBoard(before);
  const order = moves.flatMap((m) => [{ m, land: false, at: m.start }, { m, land: true, at: m.start + durationOf(m) }]).sort((a, b) => a.at - b.at);
  for (const o of order) (o.land ? land : begin)(board, o.m);
  return sameBoard(board, boardOf(step.observation)) ? { moves, board } : null;
}
