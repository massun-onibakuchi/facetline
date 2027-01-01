import { read } from "@facetline/client";
import { orFail } from "#lib/load.ts";
import { remembered } from "#lib/memory.ts";
import { parse, query } from "#lib/arena/search.ts";
import type { PageLoad } from "./$types";

export const load: PageLoad = async (event) => {
  const fetch = remembered(event);
  const search = parse(event.url.searchParams);
  const [list, bots, owners, archives] = await Promise.all([
    orFail(read(fetch, "/v1/games", { query: query(search) })),
    Promise.all(search.bots.map((bot_id) => read(fetch, "/v1/bots/{bot_id}", { params: { bot_id } }).then((profile) => profile.bot, () => null))),
    Promise.all(search.owners.map((account_id) => read(fetch, "/v1/owners/{account_id}", { params: { account_id } }).then((found) => found.owner, () => null))),
    read(fetch, "/v1/archives", { query: { ladder: search.ladder ?? undefined } }).catch(() => null),
  ]);
  return {
    search,
    list,
    names: { bots: search.bots.map((id, i) => ({ id, name: bots[i]?.name ?? `#${id}` })), owners: search.owners.map((id, i) => ({ id, name: owners[i]?.login ?? `#${id}` })) },
    archives,
  };
};
