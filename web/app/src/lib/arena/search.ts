import type { Game } from "@facetline/client";

export const LADDERS = ["2p", "3p", "4p"] as const;
export const ENDS = ["target_score", "turn_cap", "arena_end"] as const;
export const HIGHLIGHTS = ["upset", "comeback"] as const;
export const LIMIT = 8;

export type End = (typeof ENDS)[number];
export type Highlight = (typeof HIGHLIGHTS)[number];

/** What the address of Replays asks for. Days are UTC days, as the server's times are. */
export interface Search {
  ladder: string | null;
  bots: number[];
  owners: number[];
  q: string;
  from: string | null;
  to: string | null;
  end: End | null;
  place: 1 | 2 | 3 | 4 | null;
  highlight: Highlight | null;
}

export const NONE: Search = { ladder: null, bots: [], owners: [], q: "", from: null, to: null, end: null, place: null, highlight: null };

const day = (value: string | null): string | null => (value && /^\d{4}-\d{2}-\d{2}$/.test(value) && !Number.isNaN(Date.parse(value)) ? value : null);
const ids = (values: string[]): number[] => [...new Set(values.map(Number).filter((n) => Number.isInteger(n) && n > 0))].slice(0, LIMIT);

export function parse(params: URLSearchParams): Search {
  const ladder = params.get("ladder");
  const end = params.get("end");
  const highlight = params.get("highlight");
  const place = Number(params.get("place"));
  const search: Search = {
    ladder: LADDERS.find((l) => l === ladder) ?? null,
    bots: ids(params.getAll("bot")),
    owners: ids(params.getAll("owner")),
    q: (params.get("q") ?? "").trim().slice(0, 39),
    from: day(params.get("from")),
    to: day(params.get("to")),
    end: ENDS.find((e) => e === end) ?? null,
    place: null,
    highlight: HIGHLIGHTS.find((h) => h === highlight) ?? null,
  };
  if (place >= 1 && place <= 4 && Number.isInteger(place) && named(search)) search.place = place as Search["place"];
  return search;
}

/** Whether somebody is asked for, which the place only means then. */
export const named = (s: Search): boolean => s.bots.length > 0 || s.owners.length > 0 || s.q !== "";

export function address(s: Search): string {
  const params = new URLSearchParams();
  if (s.ladder) params.set("ladder", s.ladder);
  for (const id of s.bots) params.append("bot", String(id));
  for (const id of s.owners) params.append("owner", String(id));
  if (s.q) params.set("q", s.q);
  if (s.from) params.set("from", s.from);
  if (s.to) params.set("to", s.to);
  if (s.end) params.set("end", s.end);
  if (s.place && named(s)) params.set("place", String(s.place));
  if (s.highlight) params.set("highlight", s.highlight);
  return params.size ? `/replays?${params}` : "/replays";
}

/** The same search with something changed; a place that nobody is asked for is dropped. */
export const change = (s: Search, by: Partial<Search>): Search => {
  const next = { ...s, ...by };
  return named(next) ? next : { ...next, place: null };
};

export const active = (s: Search): boolean => address(s) !== "/replays";

/** The end of a UTC day: the API takes the first moment that is no longer meant. */
const after = (date: string): string => new Date(Date.parse(date) + 86_400_000).toISOString();

export function query(s: Search) {
  return {
    ladder: s.ladder ?? undefined,
    bot: s.bots,
    owner: s.owners,
    q: s.q || undefined,
    from: s.from ? `${s.from}T00:00:00Z` : undefined,
    to: s.to ? after(s.to) : undefined,
    termination: s.end ?? undefined,
    placement: s.place ?? undefined,
    highlight: s.highlight ?? undefined,
  };
}

export interface Mark { kind: "upset" | "comeback"; value: number }

/** The marks of a finished game, by the rules the API names for the highlights. */
export function marks(game: Game): Mark[] {
  const all: Mark[] = [];
  if (game.upset_p != null && game.upset_p < 0.2) all.push({ kind: "upset", value: game.upset_p });
  if (game.comeback_deficit != null && game.comeback_deficit >= 6) all.push({ kind: "comeback", value: game.comeback_deficit });
  return all;
}
