import type { EliminationReason, GameEvent, Step } from "@facetline/client";

/** One public step of a game as a line of its history. `rev` is the step's number from 1; the position it leads to has the same rev. */
export interface Row {
  rev: number;
  seat: number;
  /** The decision the step resolved; null for a step the server played alone and for an elimination. */
  decision: number | null;
  /** decision: asked of the seat and timed. forced: the only legal move, applied at once. elimination: the seat left the game. */
  kind: "decision" | "forced" | "elimination";
  standin: boolean;
  elapsed_ms: number;
  events: GameEvent[];
}

export function rowOf(step: Step): Row {
  const first = step.events[0];
  return {
    rev: step.rev, seat: step.seat, decision: step.decision, standin: step.standin, elapsed_ms: step.elapsed_ms, events: step.events,
    kind: first?.type === "eliminated" ? "elimination" : step.decision === null ? "forced" : "decision",
  };
}

const ACTIONS = new Set(["take", "reserve", "buy", "pass", "discard"]);

/**
 * The steps of a flat list of events, as a live snapshot carries them. A step starts at an event that
 * answers a decision, at a move the server applied itself, and at an elimination; the refill and the
 * nobles that follow belong to it.
 */
export function group(events: readonly GameEvent[]): Row[] {
  const rows: Row[] = [];
  for (const event of events) {
    const starts = event.type === "eliminated" || (event.type !== "refill" && event.decision != null) || (event.auto === true && ACTIONS.has(event.type));
    const last = rows.at(-1);
    if (starts || !last) {
      rows.push({
        rev: rows.length + 1, seat: event.seat ?? 0, decision: event.decision ?? null, standin: event.standin === true,
        elapsed_ms: event.elapsed_ms ?? 0, events: [event],
        kind: event.type === "eliminated" ? "elimination" : event.decision == null ? "forced" : "decision",
      });
    } else last.events.push(event);
  }
  return rows;
}

/** What a step did, for words. Refills are left out: they are consequences. */
export type Summary =
  | { kind: "take"; gems: number[] }
  | { kind: "reserve"; card: number | null; tier: number; source: "market" | "deck"; gold: boolean }
  | { kind: "buy"; card: number; tier: number; source: "market" | "reserve"; paid: number[] }
  | { kind: "pass" }
  | { kind: "discard"; gems: number[] }
  | { kind: "noble"; noble: number }
  | { kind: "eliminated"; reason: EliminationReason };

/** `hidden` is the card of an unseen reservation, when the reader may know it. */
export function summarize(row: Row, hidden: number | null = null): Summary[] {
  const out: Summary[] = [];
  for (const e of row.events) {
    const gems = e.gems ?? [0, 0, 0, 0, 0, 0];
    switch (e.type) {
      case "take": out.push({ kind: "take", gems }); break;
      case "reserve": out.push({ kind: "reserve", card: e.card ?? hidden, tier: e.tier ?? 0, source: e.source === "deck" ? "deck" : "market", gold: (gems[5] ?? 0) > 0 }); break;
      case "buy": out.push({ kind: "buy", card: e.card ?? 0, tier: e.tier ?? 0, source: e.source === "reserve" ? "reserve" : "market", paid: gems.map((n) => -n) }); break;
      case "pass": out.push({ kind: "pass" }); break;
      case "discard": out.push({ kind: "discard", gems }); break;
      case "noble": out.push({ kind: "noble", noble: e.noble ?? 0 }); break;
      case "eliminated": out.push({ kind: "eliminated", reason: e.reason ?? "disqualified" }); break;
    }
  }
  return out;
}
