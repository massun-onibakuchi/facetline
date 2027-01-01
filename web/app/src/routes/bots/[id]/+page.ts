import { read } from "@facetline/client";
import { orFail } from "#lib/load.ts";
import { remembered } from "#lib/memory.ts";
import { periodOf, periodStart } from "#lib/rating/types.ts";
import type { PageLoad } from "./$types";

export const load: PageLoad = async (event) => {
  const { params, url } = event;
  const fetch = remembered(event);
  const bot_id = Number(params.id);
  const period = periodOf(url);
  const now = Date.now();
  const [ratings, stats, recent] = await Promise.all([
    orFail(read(fetch, "/v1/bots/{bot_id}/ratings", { params: { bot_id }, query: { period } })),
    orFail(read(fetch, "/v1/bots/{bot_id}/stats", { params: { bot_id }, query: { period } })),
    orFail(read(fetch, "/v1/bots/{bot_id}/games", { params: { bot_id }, query: { limit: 5 } })),
  ]);
  return { period, ratings, stats, recent, window: { from: periodStart(period, new Date(now)).getTime(), to: now } };
};
