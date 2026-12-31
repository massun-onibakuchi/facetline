import { read, type Fetch } from "@facetline/client";

export const LADDERS = ["2p", "3p", "4p"] as const;
export type Ladder = (typeof LADDERS)[number];
export const homeLadder = (value: string | null): Ladder => LADDERS.find((l) => l === value) ?? "2p";

export const DAY = 86_400_000;
export type Sample = { as_of: string; rating: number };

/** Shared vertical scale for every sparkline, including a flat series. */
export function sparkDomain(series: readonly { points: readonly Sample[] }[]): { min: number; max: number } {
  const values = series.flatMap((s) => s.points.map((p) => p.rating)).filter(Number.isFinite);
  if (!values.length) return { min: 0, max: 1 };
  const min = Math.min(...values), max = Math.max(...values);
  return min === max ? { min: min - 0.5, max: max + 0.5 } : { min, max };
}

/** Project stored snapshots onto the same time and rating axes. Missing runs break the line. */
export function sparkPaths(points: readonly Sample[], from: number, to: number, domain: { min: number; max: number }) {
  const samples = points.map((p) => ({ t: Date.parse(p.as_of), y: p.rating }))
    .filter((p) => Number.isFinite(p.t) && Number.isFinite(p.y) && p.t >= from && p.t <= to)
    .sort((a, b) => a.t - b.t);
  const segments: { x: number; y: number }[][] = [];
  let previous: number | undefined;
  for (const p of samples) {
    if (previous === undefined || p.t - previous > 18 * 3_600_000) segments.push([]);
    const x = 3 + 194 * (p.t - from) / Math.max(1, to - from);
    const y = 25 - 22 * (p.y - domain.min) / Math.max(Number.EPSILON, domain.max - domain.min);
    segments.at(-1)!.push({ x, y });
    previous = p.t;
  }
  return {
    segments,
    first: samples.length ? new Date(samples[0]!.t).toISOString() : null,
    last: samples.length ? new Date(samples.at(-1)!.t).toISOString() : null,
    firstRating: samples[0]?.y ?? null,
    lastRating: samples.at(-1)?.y ?? null,
    end: segments.at(-1)?.at(-1) ?? null,
  };
}

/** Read only listed bots, then request their stored official history. */
export async function homeStandings(fetch: Fetch, ladder: Ladder) {
  const to = Date.now(), from = to - 30 * DAY;
  const base = { ladder, from, to };
  const standings = await read(fetch, "/v1/ladders/{ladder}/standings", {
    params: { ladder }, query: { limit: 3 },
  }).catch(() => null);
  if (!standings) return { ...base, status: "failed" as const, rows: [], history: [], historyFailed: false };
  const rows = standings.rows.filter((r) => r.bot.kind === "user" && r.official.rank !== null).slice(0, 3);
  if (!rows.length) return { ...base, status: "ready" as const, rows, history: [], historyFailed: false };
  const history = await read(fetch, "/v1/ladders/{ladder}/rating-history", {
    params: { ladder }, query: { bot: rows.map((r) => r.bot.id), period: "30d" },
  }).catch(() => null);
  return { ...base, status: "ready" as const, rows, history: history?.series ?? [], historyFailed: history === null };
}
