import { type Fetch, read } from "@facetline/client";
import { error } from "@sveltejs/kit";
import { SERIES } from "#lib/charts/marker.ts";
import { orFail } from "#lib/load.ts";
import { periodOf, periodStart } from "#lib/rating/types.ts";
import { trailOf } from "#lib/rating/url.ts";
import type { PageLoad } from "./$types";

const SIZE = 50;
type Ladder = { ladder: string };
const houseOf = (fetch: Fetch, params: Ladder) => orFail(read(fetch, "/v1/ladders/{ladder}/standings/house", { params }));
const provisionalOf = (fetch: Fetch, params: Ladder, q = "", cursor?: string) =>
  orFail(read(fetch, "/v1/ladders/{ladder}/standings/provisional", { params, query: { q, cursor, limit: SIZE } }));
const tabs = ["official", "provisional", "house"] as const;

export const load: PageLoad = async ({ fetch, params, url }) => {
  const period = periodOf(url);
  const tab = tabs.find((t) => t === url.searchParams.get("tab")) ?? "official";
  const q = (url.searchParams.get("q") ?? "").trim().slice(0, 39);
  const top = url.searchParams.get("top") === "1";
  const bots = [...new Set(url.searchParams.getAll("bot").map(Number).filter((n) => Number.isInteger(n) && n > 0))].slice(0, SERIES.length);
  const trail = trailOf(url);
  const cursor = trail.at(-1);
  const ladder = params.ladder;

  const { ladders } = await orFail(read(fetch, "/v1/ladders"));
  const current = ladders.find((l) => l.id === ladder);
  if (!current) error(404, "No such ladder");

  const now = Date.now();
  const official = tab === "official" ? orFail(read(fetch, "/v1/ladders/{ladder}/standings", { params: { ladder }, query: { q, top_per_owner: top || undefined, cursor, limit: SIZE } })) : null;
  // A ranking shorter than the chart also shows the house bots and who is on the way. It stands without them too.
  const short = official?.then(({ run, ranked }) => run !== null && ranked < SERIES.length && !cursor);
  const beside = async <T>(reading: () => Promise<T>) => (await short) ? reading().catch(() => null) : null;
  const [history, ranking, provisional, house] = await Promise.all([
    orFail(read(fetch, "/v1/ladders/{ladder}/rating-history", { params: { ladder }, query: { bot: bots, period, fill: bots.length ? undefined : "house" } })),
    official,
    tab === "provisional" ? provisionalOf(fetch, { ladder }, q, cursor) : q ? null : beside(() => provisionalOf(fetch, { ladder })),
    tab === "house" ? houseOf(fetch, { ladder }) : beside(() => houseOf(fetch, { ladder })),
  ]);
  return { size: SIZE, ladders, current, period, tab, q, top, bots, trail, history, official: ranking, provisional, house, window: { from: periodStart(period, new Date(now)).getTime(), to: now } };
};
