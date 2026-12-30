import { read } from "@facetline/client";
import { browser } from "$app/env";
import { dayKey } from "#lib/charts/axis.ts";
import { orFail } from "#lib/load.ts";
import { periodOf } from "#lib/rating/types.ts";
import { trailOf } from "#lib/rating/url.ts";
import type { PageLoad } from "./$types";

const SIZE = 100;

// The days are the reader's own, which only the browser knows: the server renders the page without them.
export const load: PageLoad = async ({ fetch, params, url }) => {
  const bot_id = Number(params.id);
  const period = periodOf(url);
  const trail = trailOf(url);
  const day = url.searchParams.get("day");
  if (!browser) return { period, trail, size: SIZE, tz: null, activity: null, day, games: null };

  const tz = Intl.DateTimeFormat().resolvedOptions().timeZone;
  const activity = await orFail(read(fetch, "/v1/bots/{bot_id}/activity", { params: { bot_id }, query: { period, tz } }));
  const chosen = activity.buckets.find((b) => dayKey(Date.parse(b.from), tz) === day) ?? activity.buckets.findLast((b) => b.games > 0);
  const games = chosen && chosen.games > 0
    ? await orFail(read(fetch, "/v1/bots/{bot_id}/games", { params: { bot_id }, query: { from: chosen.from, to: chosen.to, limit: SIZE, cursor: trail.at(-1) } }))
    : null;
  return { period, trail, size: SIZE, tz, activity, day: chosen ? dayKey(Date.parse(chosen.from), tz) : null, games };
};
