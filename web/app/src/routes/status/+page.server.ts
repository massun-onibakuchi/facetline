import { Problem, read } from "@facetline/client";
import type { PageServerLoad } from "./$types";

// Probe from the web server so the reader's own connection cannot be mistaken for an arena outage.
export const load: PageServerLoad = async ({ fetch, depends }) => {
  depends("app:status");
  try {
    const status = await read(fetch, "/v1/status");
    return { status, arena: status.arena, checked: new Date().toISOString() };
  } catch (error) {
    const arena = error instanceof Problem && error.status < 500 ? "unreachable" : "down";
    return { status: null, arena, checked: new Date().toISOString() } as const;
  }
};
