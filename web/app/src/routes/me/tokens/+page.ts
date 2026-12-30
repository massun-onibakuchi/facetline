import { read } from "@facetline/client";
import { orFail } from "#lib/load.ts";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ fetch, parent, depends }) => {
  depends("app:tokens");
  const { me } = await parent();
  return { tokens: me ? (await orFail(read(fetch, "/v1/me/tokens"))).tokens : [] };
};
