import { read } from "@facetline/client";
import { facts } from "#lib/docs/facts.ts";
import { remembered } from "#lib/memory.ts";
import type { LayoutLoad } from "./$types";

// Prose that quotes numbers asks the API for them, and says so when it cannot.
export const load: LayoutLoad = async (event) => {
  const fetch = remembered(event);
  const [settings, ladders, status] = await Promise.all([
    read(fetch, "/v1/settings").catch(() => null),
    read(fetch, "/v1/ladders").catch(() => null),
    read(fetch, "/v1/status").catch(() => null),
  ]);
  const { lang } = await event.parent();
  return { facts: facts(lang, settings?.settings ?? [], ladders?.ladders ?? [], status) };
};
