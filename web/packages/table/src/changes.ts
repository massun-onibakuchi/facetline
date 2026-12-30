import type { Step } from "@facetline/client";

/** What a step touched on the table: market slots that were refilled and token colours that moved. */
export function changesOf(step: Step | undefined): { slots: number[]; colors: number[] } {
  const slots = new Set<number>(), colors = new Set<number>();
  for (const e of step?.events ?? []) {
    if (e.type === "refill" && e.card != null) slots.add(e.slot!);
    e.gems?.forEach((g, c) => { if (g) colors.add(c); });
  }
  return { slots: [...slots], colors: [...colors] };
}
