import { read } from "@facetline/client";
import { orFail } from "#lib/load.ts";
import { remembered } from "#lib/memory.ts";
import type { PageLoad } from "./$types";

export const load: PageLoad = async (event) => {
  const fetch = remembered(event);
  const [news, settings] = await Promise.all([orFail(read(fetch, "/v1/announcements")), orFail(read(fetch, "/v1/settings"))]);
  return { news, settings: settings.settings };
};
