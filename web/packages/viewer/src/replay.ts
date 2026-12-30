import type { GameReports, PublicPosition, ReplayBundle, Report, Step } from "@facetline/client";
import type { Perspective } from "./query.ts";
import { type Row, rowOf } from "./rows.ts";

export interface Hidden { seat: number; card: number }

/** A finished game: every position, from the first to the last, and what the bots said while playing it. */
export interface Replay {
  readonly bundle: ReplayBundle;
  readonly reports: GameReports | null;
  readonly seats: number;
  /** Steps in the game; the positions are numbered 0 to `length`. */
  readonly length: number;
  readonly rows: readonly Row[];
  /** The position after `at` steps. Shown, it is the position before step `at`, whose action it marks. */
  position(at: number): PublicPosition;
  /** The step that leads from position `at` to the next. */
  step(at: number): Step | undefined;
  /** The report of the decision that step `at` resolves. */
  report(at: number): (Report & { seat: number }) | undefined;
  /** Cards reserved unseen that a view may see at position `at`. */
  hidden(at: number, view: Perspective): Hidden[];
  /** The card an unseen reservation took, for a view that may know it. */
  revealed(row: Row, view: Perspective): number | null;
  /** The decision number a chart plots position `at` at: how many decisions were resolved before it. */
  x(at: number): number;
  /** The decision of step `at`, or else the latest one before it; null before the first. */
  decisionAt(at: number): number | null;
  /** Decisions resolved in the game. */
  readonly decisions: number;
}

export function makeReplay(bundle: ReplayBundle, reports: GameReports | null = null): Replay {
  if (bundle.format !== "facetline-replay-v1") throw new Error(`unsupported replay format ${String(bundle.format)}`);
  const rows = bundle.steps.map(rowOf);
  const xs = new Int32Array(rows.length + 1);
  rows.forEach((row, i) => { xs[i + 1] = xs[i]! + (row.decision === null ? 0 : 1); });
  const latest: (number | null)[] = [];
  let seen: number | null = null;
  rows.forEach((row) => { if (row.decision !== null) seen = row.decision; latest.push(seen); });
  const reported = new Map<number, Report & { seat: number }>();
  for (const r of reports?.reports ?? []) reported.set(r.decision, { ...r.report, seat: r.seat });
  const concealed = [...bundle.concealed].sort((a, b) => a.from_rev - b.from_rev);
  const sees = (view: Perspective, seat: number): boolean => view === "all" || view === seat;
  return {
    bundle, reports, rows, seats: bundle.initial.observation.players.length, length: rows.length, decisions: xs[rows.length]!,
    position: (at) => (at <= 0 ? bundle.initial : bundle.steps[Math.min(at, rows.length) - 1]!),
    step: (at) => bundle.steps[at],
    report: (at) => { const d = rows[at]?.decision; return d == null ? undefined : reported.get(d); },
    hidden: (at, view) => view === "public" ? [] : concealed.filter((c) => sees(view, c.seat) && c.from_rev <= at && (c.to_rev === null || at < c.to_rev)).map(({ seat, card }) => ({ seat, card })),
    revealed: (row, view) => view === "public" ? null : (concealed.find((c) => c.seat === row.seat && c.from_rev === row.rev && sees(view, c.seat))?.card ?? null),
    decisionAt: (at) => latest[Math.min(Math.max(at, 0), rows.length - 1)] ?? null,
    x: (at) => xs[Math.min(Math.max(at, 0), rows.length)]!,
  };
}
