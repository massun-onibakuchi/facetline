import { read } from "@facetline/client";
import { orFail } from "#lib/load.ts";
import { parse, query } from "#lib/arena/filter.ts";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ fetch, url }) => {
  const filter = parse(url.searchParams);
  return { filter, arena: await orFail(read(fetch, "/v1/arena", { query: query(filter) })) };
};
