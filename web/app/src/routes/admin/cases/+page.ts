import { read } from "@facetline/client";
import { orFail } from "#lib/load.ts";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ fetch, parent, url, depends }) => {
  depends("app:cases");
  const { denied, me } = await parent();
  const show = url.searchParams.get("show") === "all" ? "all" : "open";
  if (!me || denied) return { show, cases: [], next: null };
  const answer = await orFail(read(fetch, "/v1/admin/cases", { query: { open: show === "open", cursor: url.searchParams.get("cursor") ?? undefined } }));
  return { show, cases: answer.cases, next: answer.next };
};
