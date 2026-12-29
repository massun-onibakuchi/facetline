import type { Inspected, Rect } from "./types.ts";

/** A pickable thing on the table, by where it sits. */
export type Target = { kind: "card"; slot: number; id: number } | { kind: "noble"; index: number; id: number } | { kind: "stack"; color: number };

export function inspected(t: Target, rect: Rect, bank: readonly number[]): Inspected {
  return t.kind === "stack" ? { kind: "stack", color: t.color, count: bank[t.color]!, rect } : { kind: t.kind, id: t.id, rect };
}
