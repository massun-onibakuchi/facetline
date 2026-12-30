import type { AnswerOf } from "@facetline/client";

export type StandingsAnswer = AnswerOf<"/v1/ladders/{ladder}/standings">;
export type ProvisionalRow = AnswerOf<"/v1/ladders/{ladder}/standings/provisional">["rows"][number];
export type HouseRow = AnswerOf<"/v1/ladders/{ladder}/standings/house">["rows"][number];
export type Run = NonNullable<StandingsAnswer["run"]>;

export const periods = ["7d", "30d", "90d", "1y"] as const;
export type Period = (typeof periods)[number];
export const DAYS: Record<Period, number> = { "7d": 7, "30d": 30, "90d": 90, "1y": 365 };

/** The period a page was asked for; anything else is the default. */
export const periodOf = (url: { searchParams: { get(name: string): string | null } }): Period => periods.find((p) => p === url.searchParams.get("period")) ?? "30d";
/** The start of a period, as the server counts it. */
export const periodStart = (period: Period, now = new Date()): Date => {
  const from = new Date(now);
  if (period === "1y") from.setUTCFullYear(from.getUTCFullYear() - 1);
  else from.setUTCDate(from.getUTCDate() - DAYS[period]);
  return from;
};
