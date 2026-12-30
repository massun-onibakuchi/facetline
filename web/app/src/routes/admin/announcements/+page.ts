import { read } from "@facetline/client";
import { orFail } from "#lib/load.ts";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ fetch, depends }) => {
  depends("app:announcements");
  return { announced: (await orFail(read(fetch, "/v1/announcements"))).announcements };
};
