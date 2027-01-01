import type { Row } from "./rows.ts";

/** Whose knowledge the board shows: the audience's, one seat's, or everything. */
export type Perspective = "public" | "all" | number;

/** Which forecasts the chart compares: every bot's of one seat, or one bot's of every seat. */
export interface Focus { on: "target" | "reporter"; seat: number }

/** What a link to a game page says: where in the game, from whose view, and which forecasts the chart compares. */
export interface Query {
  /** The decision whose position is shown. */
  decision: number | null;
  /** A step the server played alone has no decision; this is its number. */
  rev: number | null;
  /** After the last step. */
  end: boolean;
  view: Perspective;
  /** Null for each bot's forecast of its own seat. */
  focus: Focus | null;
}

const number = (value: string | null): number | null => (value !== null && /^\d{1,9}$/.test(value) ? Number(value) : null);
const seat = (value: string | null): number | null => { const m = /^seat([1-4])$/.exec(value ?? ""); return m ? Number(m[1]) - 1 : null; };

export function parseQuery(search: string | URLSearchParams): Query {
  const p = typeof search === "string" ? new URLSearchParams(search) : search;
  const d = p.get("d"), view = p.get("view"), target = seat(p.get("target")), reporter = seat(p.get("reporter"));
  return {
    decision: number(d), rev: number(p.get("s")), end: d === "end",
    view: view === "all" ? "all" : (seat(view) ?? "public"),
    focus: target !== null ? { on: "target", seat: target } : reporter !== null ? { on: "reporter", seat: reporter } : null,
  };
}

/** The cursor a query points at: the number of steps taken before the shown position. Anything that is not there goes to the nearest. */
export function cursorOf(rows: readonly Row[], query: Query): number {
  if (query.end) return rows.length;
  if (query.rev !== null) return Math.min(Math.max(query.rev - 1, 0), rows.length);
  if (query.decision !== null) {
    const found = rows.findIndex((row) => row.decision !== null && row.decision >= query.decision!);
    return found < 0 ? rows.length : found;
  }
  return 0;
}

/** The query of a cursor, without what is the default. */
export function queryOf(rows: readonly Row[], at: number, view: Perspective, focus: Focus | null): string {
  const p = new URLSearchParams();
  const row = rows[at];
  if (at >= rows.length && rows.length) p.set("d", "end");
  else if (row && at > 0) { if (row.decision !== null) p.set("d", String(row.decision)); else p.set("s", String(row.rev)); }
  if (view === "all") p.set("view", "all"); else if (view !== "public") p.set("view", `seat${view + 1}`);
  if (focus) p.set(focus.on, `seat${focus.seat + 1}`);
  return p.toString();
}
