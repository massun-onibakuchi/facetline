import { read } from "@facetline/client";
import { orFail } from "#lib/load.ts";
import { remembered } from "#lib/memory.ts";
import { parse, query } from "#lib/arena/filter.ts";
import type { PageLoad } from "./$types";

export const load: PageLoad = async (event) => {
  const { url } = event;
  // The page brings its tables up to date itself, and a minute is what its stream can catch up with.
  const fetch = remembered(event, { lasts: 60_000, renew: false });
  const filter = parse(url.searchParams);
  return { filter, arena: await orFail(read(fetch, "/v1/arena", { query: query(filter) })) };
};
