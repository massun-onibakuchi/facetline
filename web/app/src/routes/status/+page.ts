import { read } from "@facetline/client";
import type { PageLoad } from "./$types";

/** The state of the arena is what this page is for, so a failure to read it is part of the page. */
export const load: PageLoad = async ({ fetch }) => ({ status: await read(fetch, "/v1/status").catch(() => null) });
