import { read } from "@facetline/client";
import { orFail } from "#lib/load.ts";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ fetch, parent, depends }) => {
  depends("app:bots");
  const { me } = await parent();
  if (!me) return { bots: [], ladders: [] };
  const [mine, all] = await Promise.all([orFail(read(fetch, "/v1/me/bots")), orFail(read(fetch, "/v1/ladders"))]);
  return { bots: mine.bots, ladders: all.ladders.map((ladder) => ({ id: ladder.id, seats: ladder.seats })) };
};
