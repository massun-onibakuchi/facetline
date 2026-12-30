import { Problem, read } from "@facetline/client";
import { error } from "@sveltejs/kit";
import { identify } from "#lib/account.svelte.ts";
import { orFail } from "#lib/load.ts";
import type { LayoutLoad } from "./$types";

// Staff tools are read in the browser with the person's own cookie, and are not there for anybody else.
export const ssr = false;

export const load: LayoutLoad = async ({ fetch, depends }) => {
  depends("app:cases");
  const me = await orFail(identify(true));
  if (me && me.role !== "staff" && me.role !== "admin") error(404, "There is nothing here");
  if (!me) return { me, cases: [], denied: false };
  try {
    return { me, cases: (await read(fetch, "/v1/admin/cases", { query: { open: true } })).cases, denied: false };
  } catch (problem) {
    if (problem instanceof Problem && problem.status === 403) return { me, cases: [], denied: true };
    return orFail(Promise.reject(problem));
  }
};
