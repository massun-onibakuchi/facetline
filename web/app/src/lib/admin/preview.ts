import { type Game, Problem, read } from "@facetline/client";

const DAY = 86_400_000;

/** Whole numbers in a text, once each, in order. */
export function numbers(text: string): number[] {
  return [...new Set((text.match(/\d+/g) ?? []).map(Number).filter((n) => Number.isSafeInteger(n) && n > 0))];
}

/** The games a list of ids names, and the ids that name none. */
export async function byId(ids: number[]): Promise<{ games: Game[]; missing: number[] }> {
  const answers = await Promise.allSettled(ids.map((id) => read(fetch, "/v1/games/{game_id}", { params: { game_id: id } })));
  const games: Game[] = [];
  const missing: number[] = [];
  answers.forEach((answer, i) => {
    if (answer.status === "fulfilled") games.push(answer.value);
    else if (answer.reason instanceof Problem && answer.reason.status === 404) missing.push(ids[i]!);
    else throw answer.reason;
  });
  return { games, missing };
}

/** Every finished game in a range in which bots of all the accounts sat, as the server will mean them. */
export async function together(accounts: number[], ladder: string, from: string, to: string): Promise<{ games: Game[]; more: boolean }> {
  const seen = new Map<number, Game>();
  let more = false;
  for (const mode of ["ranked", "calibration"] as const) {
    let cursor: string | undefined;
    for (let page = 0; page < 10; page++) {
      const answer = await read(fetch, "/v1/games", { query: { owner: accounts, ladder: ladder || undefined, from, to, mode, limit: 100, cursor } });
      for (const game of answer.games) if (accounts.every((a) => game.players.some((p) => p.bot?.owner.id === a))) seen.set(game.id, game);
      cursor = answer.next ?? undefined;
      if (!cursor) break;
      if (page === 9) more = true;
    }
  }
  return { games: [...seen.values()].sort((a, b) => a.id - b.id), more };
}

/** Whether the result of a game is still open to quick ratings, or final: the deadline that governs a void and its reversal. */
export function recent(game: Game, finalityDays: number, now = Date.now()): boolean {
  return !!game.finished_at && now - new Date(game.finished_at).getTime() < finalityDays * DAY;
}
