import { type BotRef, type Fetch, read } from "@facetline/client";

const LADDERS = [{ id: "2p", seats: 2 }, { id: "3p", seats: 3 }, { id: "4p", seats: 4 }] as const;
const SHOWN = 5;

/** What the landing page prints of a bot. House bots have no rank. */
export type Leader = { bot: BotRef; rank: number | null; rating: number; low: number; high: number };

const leader = (bot: BotRef, official: Omit<Leader, "bot">): Leader =>
  ({ bot, rank: official.rank, rating: official.rating, low: official.low, high: official.high });

/** The ranked leaders of a ladder, then its strongest house bots in the places left; null if neither can be read. */
async function leaders(fetch: Fetch, ladder: (typeof LADDERS)[number]["id"]): Promise<Leader[] | null> {
  const standings = await read(fetch, "/v1/ladders/{ladder}/standings", { params: { ladder }, query: { limit: SHOWN } }).catch(() => null);
  if (!standings) return null;
  const ranked = standings.rows.map((r) => leader(r.bot, r.official));
  if (ranked.length >= SHOWN) return ranked;
  const house = await read(fetch, "/v1/ladders/{ladder}/standings/house", { params: { ladder } }).catch(() => null);
  if (!house) return ranked.length ? ranked : null;
  return [...ranked, ...house.rows.flatMap((r) => r.official ? [leader(r.bot, r.official)] : []).slice(0, SHOWN - ranked.length)];
}

/** The leaders of every ladder. One that cannot be read leaves the others standing. */
export const homeStandings = (fetch: Fetch) =>
  Promise.all(LADDERS.map(async ({ id, seats }) => ({ id, seats, leaders: await leaders(fetch, id) })));
