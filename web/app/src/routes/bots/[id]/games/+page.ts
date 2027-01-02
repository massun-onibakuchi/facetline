import { Problem, read } from "@facetline/client";
import { orFail } from "#lib/load.ts";
import { periodStart } from "#lib/rating/types.ts";
import { trailOf } from "#lib/rating/url.ts";
import type { PageLoad } from "./$types";

const SIZE = 25;
const ranges = ["7d", "30d", "90d", "1y", "all", "custom"] as const;
const sorts = ["finished_at", "placement", "prestige", "purchased_cards", "quick_delta"] as const;
const ends = ["target_score", "turn_cap", "arena_end"] as const;

const ids = (url: URL, name: string) => [...new Set(url.searchParams.getAll(name).map(Number).filter((n) => Number.isInteger(n) && n > 0))].slice(0, 8);
const whole = (url: URL, name: string, least: number, most: number) => {
  const text = url.searchParams.get(name);
  return text !== null && /^\d$/.test(text) && Number(text) >= least && Number(text) <= most ? Number(text) : undefined;
};
/** A calendar date typed by the reader, as the start of that day in their zone (the browser's; the server has only UTC). */
const startOf = (date: string | null, later = 0): string | undefined => {
  if (!date || !/^\d{4}-\d{2}-\d{2}$/.test(date)) return undefined;
  const at = new Date(`${date}T00:00:00`);
  if (Number.isNaN(at.getTime())) return undefined;
  at.setDate(at.getDate() + later);
  return at.toISOString();
};

export const load: PageLoad = async ({ fetch, params, url }) => {
  const bot_id = Number(params.id);
  const range = ranges.find((r) => r === url.searchParams.get("period")) ?? "30d";
  const sort = sorts.find((s) => s === url.searchParams.get("sort")) ?? "finished_at";
  const order: "asc" | "desc" = url.searchParams.get("order") === "asc" ? "asc" : "desc";
  const termination = ends.find((t) => t === url.searchParams.get("termination"));
  const opponentClass = (["house", "general"] as const).find((c) => c === url.searchParams.get("class"));
  const eliminated = url.searchParams.get("eliminated");
  // A cursor holds for the query it came with, while a period ends now and a date is a different moment in
  // every time zone: a list keeps the moments it began with.
  const [first = "", ...trail] = trailOf(url);
  const kept = /^(\d{13})?-(\d{13})?$/.exec(first);
  const opponent = ids(url, "opponent"), owner = ids(url, "opponent_owner");
  const dayFrom = url.searchParams.get("from"), dayTo = url.searchParams.get("to");
  const moment = (ms: string | undefined) => (ms ? new Date(Number(ms)).toISOString() : undefined);
  const from = kept ? moment(kept[1]) : range === "custom" ? startOf(dayFrom) : range === "all" ? undefined : periodStart(range).toISOString();
  const to = kept ? moment(kept[2]) : range === "custom" ? startOf(dayTo, 1) : undefined;
  const span = [from, to].map((at) => (at ? Date.parse(at) : "")).join("-");
  const filters = {
    range, from: dayFrom ?? "", to: dayTo ?? "", sort, order, termination, opponentClass, opponent, owner,
    seat: whole(url, "seat", 0, 3), placement: whole(url, "placement", 1, 4), credited: whole(url, "credited_place", 1, 4),
    eliminated: eliminated === "1" ? true : eliminated === "0" ? false : undefined, voided: url.searchParams.get("void") === "only",
  };

  const [chips, listing] = await Promise.all([
    Promise.all([
      ...opponent.map(async (id) => ({ kind: "bot" as const, id, label: await read(fetch, "/v1/bots/{bot_id}", { params: { bot_id: id } }).then((b) => b.bot.name, () => `#${id}`) })),
      ...owner.map(async (id) => ({ kind: "owner" as const, id, label: await read(fetch, "/v1/owners/{account_id}", { params: { account_id: id } }).then((o) => `@${o.owner.login}`, () => `#${id}`) })),
    ]),
    read(fetch, "/v1/bots/{bot_id}/games", {
      params: { bot_id },
      query: {
        opponent, opponent_owner: owner, from, to, seat: filters.seat, placement: filters.placement, credited_place: filters.credited, opponent_class: opponentClass,
        eliminated: filters.eliminated, termination, void: filters.voided ? "only" : undefined, sort, order, cursor: trail.at(-1), limit: SIZE,
      },
    }).catch((problem: unknown) => {
      // Too wide a query is not a missing page: the reader narrows it.
      if (problem instanceof Problem && problem.status === 503) return null;
      return orFail(Promise.reject(problem));
    }),
  ]);
  return { filters, chips, listing, trail, span, size: SIZE };
};
