import { read } from "@facetline/client";
import { orFail } from "#lib/load.ts";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ fetch, parent, depends }) => {
  depends("app:queue");
  const { denied, me } = await parent();
  return { queue: me && !denied ? await orFail(read(fetch, "/v1/admin/queue")) : { flags: [], reports: [], listing_reviews: [], appeals: [] } };
};
