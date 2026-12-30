import { Problem, read } from "@facetline/client";
import { orFail } from "#lib/load.ts";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ fetch, parent, url, depends }) => {
  depends("app:account");
  const { denied, me } = await parent();
  const q = url.searchParams.get("q")?.trim() ?? "";
  const id = Number(url.searchParams.get("account"));
  if (!me || denied) return { q, found: null, subject: null };
  const found = q.length >= 2 ? await orFail(read(fetch, "/v1/search", { query: { q } })) : null;
  if (!id) return { q, found, subject: null };
  const owner = await orFail(read(fetch, "/v1/owners/{account_id}", { params: { account_id: id } }));
  // Sanctions are public on every bot of an owner; an owner without a bot has none to show here.
  const first = owner.bots[0];
  const profile = first ? await read(fetch, "/v1/bots/{bot_id}", { params: { bot_id: first.id } }).catch((problem) => (problem instanceof Problem ? null : Promise.reject(problem))) : null;
  return { q, found, subject: { owner: owner.owner, bots: owner.bots, sanctions: profile?.sanctions ?? [] } };
};
