import { read } from "@facetline/client";
import { error } from "@sveltejs/kit";
import { SERIES } from "#lib/charts/marker.ts";
import { orFail } from "#lib/load.ts";
import { remembered } from "#lib/memory.ts";
import { periodOf, periodStart } from "#lib/rating/types.ts";
import { trailOf } from "#lib/rating/url.ts";
import type { PageLoad } from "./$types";

const SIZE = 50;
const tabs = ["official", "quick", "house"] as const;

export const load: PageLoad = async (event) => {
  const { params, url } = event;
  const fetch = remembered(event);
  const period = periodOf(url);
  const tab = tabs.find((t) => t === url.searchParams.get("tab")) ?? "official";
  const q = (url.searchParams.get("q") ?? "").trim().slice(0, 39);
  const top = url.searchParams.get("top") === "1";
  const unlisted = url.searchParams.get("unlisted") === "1";
  const bots = [...new Set(url.searchParams.getAll("bot").map(Number).filter((n) => Number.isInteger(n) && n > 0))].slice(0, SERIES.length);
  const trail = trailOf(url);
  const cursor = trail.at(-1);
  const ladder = params.ladder;

  const now = Date.now();
  const [{ ladders }, history, quickHistory, official, quick, house] = await Promise.all([
    orFail(read(fetch, "/v1/ladders")),
    tab === "quick" ? null : orFail(read(fetch, "/v1/ladders/{ladder}/rating-history", { params: { ladder }, query: { bot: bots, period, fill: bots.length ? undefined : "house" } })),
    tab === "quick" ? orFail(read(fetch, "/v1/ladders/{ladder}/quick-rating-history", { params: { ladder }, query: { bot: bots, period, unlisted: (!bots.length && unlisted) || undefined } })) : null,
    tab === "official" ? orFail(read(fetch, "/v1/ladders/{ladder}/standings", { params: { ladder }, query: { q, top_per_owner: top || undefined, fill: "house", cursor, limit: SIZE } })) : null,
    tab === "quick" ? orFail(read(fetch, "/v1/ladders/{ladder}/standings/quick", { params: { ladder }, query: { q, unlisted: unlisted || undefined, cursor, limit: SIZE } })) : null,
    tab === "house" ? orFail(read(fetch, "/v1/ladders/{ladder}/standings/house", { params: { ladder } })) : null,
  ]);
  const current = ladders.find((l) => l.id === ladder);
  if (!current) error(404, "No such ladder");
  return { size: SIZE, ladders, current, period, tab, q, top, unlisted, bots, trail, history, quickHistory, official, quick, house, window: { from: periodStart(period, new Date(now)).getTime(), to: now } };
};
