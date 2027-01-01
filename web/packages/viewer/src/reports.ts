import type { Focus } from "./query.ts";
import type { Replay } from "./replay.ts";

export interface Point { decision: number; value: number }

/** What one bot forecast for one seat, as runs of consecutive turns: its chance to win in a game of two, its expected place in a larger one. */
export interface Series {
  /** The seat of the bot that reported. */
  reporter: number;
  /** The seat the forecasts are about. */
  target: number;
  /** A missing report ends a run; a run is never joined to the next, and nothing is drawn for what was not reported. */
  runs: Point[][];
  points: Point[];
}

/** The mean of the places 1, 2, … weighted by their chances, which sum to 1 only up to rounding. */
export function expectedPlace(chances: readonly number[]): number {
  let sum = 0, total = 0;
  chances.forEach((p, i) => { sum += p * (i + 1); total += p; });
  return sum / total;
}

/** The forecasts a focus compares; without one, every bot's of its own seat. */
export function series(replay: Replay, focus: Focus | null): Series[] {
  const out: Series[] = [];
  const reporters = [...new Set((replay.reports?.reports ?? []).map((r) => r.seat))].sort((a, b) => a - b);
  const pairs = focus?.on === "reporter"
    ? Array.from({ length: replay.seats }, (_, target) => [focus.seat, target] as const)
    : reporters.map((reporter) => [reporter, focus?.seat ?? reporter] as const);
  for (const [reporter, target] of pairs) {
    const s: Series = { reporter, target, runs: [], points: [] };
    let run: Point[] | null = null;
    replay.rows.forEach((row, at) => {
      if (row.seat !== reporter || row.decision === null) return;
      const chances = row.standin ? undefined : replay.report(at)?.placement_probabilities?.[target];
      if (!chances) { run = null; return; }
      const point = { decision: row.decision, value: replay.seats === 2 ? chances[0]! : expectedPlace(chances) };
      if (!run) s.runs.push((run = []));
      run.push(point); s.points.push(point);
    });
    if (s.points.length) out.push(s);
  }
  return out;
}

export interface Reading {
  value: number;
  /** The decision it was given at. */
  decision: number;
  /** Given at the shown decision itself, and not an earlier one. */
  exact: boolean;
}

/** What a series says at a decision: its value there, or else the latest earlier one with its own number. Null: no report yet. */
export function reading(s: Series, decision: number | null, marked: boolean): Reading | null {
  let found: Point | undefined;
  for (const p of s.points) { if (decision === null || p.decision > decision) break; found = p; }
  return found ? { value: found.value, decision: found.decision, exact: marked && found.decision === decision } : null;
}
