import type { Game } from "@facetline/client";

export type Status = "all" | "live" | "finished";
export type Seats = 2 | 3 | 4;
export const LADDERS = [{ id: "2p", seats: 2 }, { id: "3p", seats: 3 }, { id: "4p", seats: 4 }] as const;

/**
 * What the address of the Arena says. `chosen` is the status as written there; `status` is the one
 * in force, which is Finished whenever a name is searched for and no status was chosen.
 */
export interface Filter {
  chosen: Status;
  status: Status;
  seats: Seats | null;
  q: string;
}

export const NAME_LIMIT = 39;

export function parse(params: URLSearchParams): Filter {
  const asked = params.get("status");
  const chosen: Status = asked === "live" || asked === "finished" ? asked : "all";
  const n = Number(params.get("seats"));
  const seats = n === 2 || n === 3 || n === 4 ? n : null;
  const q = chosen === "live" ? "" : (params.get("q") ?? "").trim().slice(0, NAME_LIMIT);
  return { chosen, status: q && chosen === "all" ? "finished" : chosen, seats, q };
}

/** The address that says this filter. What was not chosen is not written. */
export function address({ chosen, seats, q }: Pick<Filter, "chosen" | "seats" | "q">): string {
  const search = new URLSearchParams();
  if (chosen !== "all") search.set("status", chosen);
  if (seats) search.set("seats", String(seats));
  if (q) search.set("q", q);
  return search.size ? `/arena?${search}` : "/arena";
}

export function query(filter: Filter): { status?: "live" | "finished"; seats?: Seats; q?: string } {
  return { status: filter.status === "all" ? undefined : filter.status, seats: filter.seats ?? undefined, q: filter.q || undefined };
}

/** Whether a table that was not on the grid belongs on it. Names are only searched for on the server. */
export function fits(game: Game, filter: Filter): boolean {
  if (game.mode !== "ranked" || filter.q) return false;
  if (filter.status === "all" ? game.status === "aborted" : game.status !== filter.status) return false;
  return filter.seats === null || game.seats === filter.seats;
}

export interface Place {
  seat: number;
  rank: number;
  name: string | null;
  points: number;
  delta: number | null;
  out: boolean;
  lead: boolean;
}

/**
 * The seats of a tile in the order they are shown. A live table says seat numbers and scores
 * only; a finished one follows the official places, ties included.
 */
export function places(game: Game): Place[] {
  const done = game.status === "finished";
  const sorted = game.players
    .map((p) => ({ p, place: done ? (p.placement ?? 0) : 0 }))
    .sort((a, b) => (done && a.place !== b.place ? (a.place || 9) - (b.place || 9) : b.p.prestige - a.p.prestige || a.p.seat - b.p.seat));
  let rank = 0;
  return sorted.map(({ p, place }, i, all) => {
    const tied = i > 0 && (done && place ? place === all[i - 1]!.place : p.prestige === all[i - 1]!.p.prestige);
    if (!tied) rank = i + 1;
    const lead = rank === 1 && p.prestige > 0;
    return {
      seat: p.seat,
      rank: done && place ? place : rank,
      name: done ? (p.bot?.name ?? null) : null,
      points: p.prestige,
      delta: done && p.quick ? p.quick.after - p.quick.before : null,
      out: p.eliminated != null,
      lead: done && place ? place === 1 : lead,
    };
  });
}
