import { Problem, read } from "@facetline/client";
import { orFail } from "#lib/load.ts";
import { remembered } from "#lib/memory.ts";
import { periodOf } from "#lib/rating/types.ts";
import type { PageLoad } from "./$types";

export const load: PageLoad = async (event) => {
  const { params, url } = event;
  const fetch = remembered(event);
  const bot_id = Number(params.id);
  const period = periodOf(url);
  const seatText = url.searchParams.get("seat");
  const seat = seatText !== null && /^[0-3]$/.test(seatText) ? Number(seatText) : undefined;
  const opponent_class = ["house", "general"].find((c) => c === url.searchParams.get("class")) as "house" | "general" | undefined;
  const opponentText = Number(url.searchParams.get("opponent"));
  const opponent = Number.isInteger(opponentText) && opponentText > 0 ? opponentText : undefined;
  const [stats, style] = await Promise.all([
    orFail(read(fetch, "/v1/bots/{bot_id}/stats", { params: { bot_id }, query: { period, seat, opponent_class, opponent } })),
    // A bot without enough games has no style, which is no reason to fail the page.
    read(fetch, "/v1/bots/{bot_id}/style", { params: { bot_id } }).catch((problem: unknown) => {
      if (problem instanceof Problem && problem.status < 500) return null;
      throw problem;
    }),
  ]);
  return { period, seat, opponentClass: opponent_class ?? "all", opponent, stats, style };
};
