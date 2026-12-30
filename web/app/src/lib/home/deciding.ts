import type { Catalog, GameSeat, PublicPosition } from "@facetline/client";
import { type Fetch, read } from "@facetline/client";
import { type Row, makeReplay } from "@facetline/viewer";

/** One position of a finished game: the one before the purchase that decided it, with the moves around it. */
export interface Deciding {
  id: number;
  seats: number;
  /** The decision the page links to, and how many the game had. */
  decision: number;
  decisions: number;
  position: PublicPosition;
  players: GameSeat[];
  rows: Row[];
  /** The step the position comes before. */
  rev: number;
  /** Prestige of each seat after every step, from the start. */
  points: number[][];
  catalog: Catalog;
}

const TARGET = 15;
const AROUND = 4;

/** Picks a recent game, the shortest comeback of four if there is one, and reads the moment the winner bought the last points. */
async function find(fetch: Fetch): Promise<Deciding | null> {
  const lists = await Promise.all([
    read(fetch, "/v1/games", { query: { ladder: "4p", termination: "target_score", highlight: "comeback", limit: 20 } }),
    read(fetch, "/v1/games", { query: { ladder: "4p", termination: "target_score", limit: 1 } }),
    read(fetch, "/v1/games", { query: { termination: "target_score", limit: 1 } }),
  ]);
  // In a short game the market is still full at the end.
  const game = lists.map((l) => l.games.toSorted((a, b) => a.decision - b.decision)[0]).find(Boolean);
  if (!game) return null;
  const detail = await read(fetch, "/v1/games/{game_id}", { params: { game_id: game.id } });
  if (!detail.published || !detail.files.replay) return null;
  const file = async <T>(url: string): Promise<T> => {
    const answer = await fetch(url);
    if (!answer.ok) throw new Error(`${url}: ${answer.status}`);
    return answer.json() as Promise<T>;
  };
  const replay = makeReplay(await file(detail.files.replay));
  const catalog = await file<Catalog>(new URL(`../../catalogs/${replay.bundle.catalog_sha256}.json`, detail.files.replay).href);
  const winner = detail.players.findIndex((p) => p.placement === 1);
  const steps = replay.bundle.steps;
  const at = steps.findIndex((s) => s.seat === winner && s.decision !== null && s.observation.players[winner]!.prestige >= TARGET);
  if (at < 0) return null;
  const start = Math.max(0, Math.min(at - AROUND, replay.length - 2 * AROUND - 1));
  return {
    id: detail.id, seats: replay.seats, decision: steps[at]!.decision!, decisions: replay.decisions, rev: at + 1,
    position: replay.position(at), players: detail.players.map(({ placement: _, quick: __, ...p }) => p), rows: replay.rows.slice(start, start + 2 * AROUND + 1), catalog,
    points: detail.players.map((_, seat) => [0, ...steps.map((s) => s.observation.players[seat]!.prestige)]),
  };
}

const KEEP_MS = 5 * 60_000;
let kept: { until: number; found: Deciding } | undefined;

/** Null while there is nothing to show, or the data cannot be read. A game found is shown to everybody for a while. */
export async function deciding(fetch: Fetch): Promise<Deciding | null> {
  if (kept && kept.until > Date.now()) return kept.found;
  const found = await find(fetch).catch(() => null);
  if (found) kept = { until: Date.now() + KEEP_MS, found };
  return found ?? kept?.found ?? null;
}
