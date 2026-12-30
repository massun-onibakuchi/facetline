import type { Clocks } from "@facetline/client";

/** Clocks as they were received, with when. The running seat's bank counts down from there. */
export interface Anchor {
  clocks: Clocks;
  /** The reader's monotonic time at receipt, in milliseconds. */
  received: number;
  /** How old the clocks already were on arrival, from the server's `as_of`. */
  age: number;
}

/**
 * A reader's wall clock can be minutes off, so only a small, one-sided difference counts as age:
 * the second a cached snapshot may have waited. Anything else is taken as no age at all.
 */
const MAX_AGE = 2000;

export function anchor(clocks: Clocks, now: number, wall: number): Anchor {
  const age = wall - Date.parse(clocks.as_of);
  return { clocks, received: now, age: Number.isFinite(age) ? Math.min(Math.max(age, 0), MAX_AGE) : 0 };
}

/** The bank of a seat at `now`, which counts down only if its clock runs and the anchor is the newest. */
export function remaining(a: Anchor, seat: number, now: number, ticking: boolean): number {
  const bank = a.clocks.remaining_ms[seat] ?? 0;
  return ticking && a.clocks.running === seat ? Math.max(0, bank - Math.max(0, now - a.received) - a.age) : bank;
}
