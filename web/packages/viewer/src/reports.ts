import type { Replay } from "./replay.ts";

export interface Point { decision: number; value: number }

/** The estimates one bot gave of one seat's chance to finish first, as runs of consecutive turns. */
export interface Series {
  /** The seat of the bot that reported. */
  reporter: number;
  /** The seat the estimates are about. */
  target: number;
  /** A missing report ends a run; a run is never joined to the next, and nothing is drawn for what was not reported. */
  runs: Point[][];
  points: Point[];
}

/**
 * One series for every bot that reported. Without a target each is its bot's estimate for its own
 * seat; with one, every bot's estimate for that seat.
 */
export function series(replay: Replay, target: number | null): Series[] {
  const out: Series[] = [];
  const reporters = new Set((replay.reports?.reports ?? []).map((r) => r.seat));
  for (const reporter of [...reporters].sort((a, b) => a - b)) {
    const about = target ?? reporter;
    const s: Series = { reporter, target: about, runs: [], points: [] };
    let run: Point[] | null = null;
    replay.rows.forEach((row, at) => {
      if (row.seat !== reporter || row.decision === null) return;
      const given = row.standin ? undefined : replay.report(at)?.first_place?.[about];
      if (given === undefined || !Number.isFinite(given)) { run = null; return; }
      const point = { decision: row.decision, value: given };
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
