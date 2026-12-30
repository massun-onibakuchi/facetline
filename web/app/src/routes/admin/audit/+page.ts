import { read } from "@facetline/client";
import { orFail } from "#lib/load.ts";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ fetch, parent, url }) => {
  const { denied, me } = await parent();
  const kind = url.searchParams.get("kind") ?? "";
  const target = url.searchParams.get("target") ?? "";
  if (!me || denied) return { kind, target, entries: [], next: null };
  const answer = await orFail(read(fetch, "/v1/admin/audit-log", { query: { target_kind: kind, target_id: target, cursor: url.searchParams.get("cursor") ?? undefined } }));
  return { kind, target, entries: answer.entries, next: answer.next };
};
