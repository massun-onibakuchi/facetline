import { read } from "@facetline/client";
import { identify } from "#lib/account.svelte.ts";
import { orFail } from "#lib/load.ts";
import type { LayoutLoad } from "./$types";

// What is behind the sign-in is read in the browser, with the person's own cookie.
export const ssr = false;

export const load: LayoutLoad = async ({ fetch, depends }) => {
  depends("app:me");
  const me = await orFail(identify(true));
  return { me, inbox: me ? await orFail(read(fetch, "/v1/me/notifications")) : null };
};
