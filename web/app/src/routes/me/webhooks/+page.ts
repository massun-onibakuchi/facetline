import { read } from "@facetline/client";
import { orFail } from "#lib/load.ts";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ fetch, parent, depends }) => {
  depends("app:webhooks");
  const { me } = await parent();
  return { webhooks: me ? (await orFail(read(fetch, "/v1/me/webhooks"))).webhooks : [] };
};
