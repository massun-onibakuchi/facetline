import { read } from "@facetline/client";
import { remembered } from "#lib/memory.ts";
import type { PageLoad } from "./$types";

const LADDERS = [{ id: "2p", seats: 2 }, { id: "3p", seats: 3 }, { id: "4p", seats: 4 }] as const;

/** The leaders of every ladder, cut down to what the page prints. One that cannot be read is null and leaves the others standing. */
export const load: PageLoad = async (event) => {
  const fetch = remembered(event);
  const [ladders, recent] = await Promise.all([
    Promise.all(LADDERS.map(async ({ id, seats }) => {
      const standings = await read(fetch, "/v1/ladders/{ladder}/standings", { params: { ladder: id }, query: { fill: "house", limit: 3 } }).catch(() => null);
      return { id, seats, leaders: standings?.rows.map(({ bot, official: { rank, rating, low, high } }) => ({ bot, rank, rating, low, high })) ?? null };
    })),
    read(fetch, "/v1/arena", { query: { status: "finished", limit: 3 } }).catch(() => null),
  ]);
  return { ladders, games: recent?.tiles ?? null };
};
