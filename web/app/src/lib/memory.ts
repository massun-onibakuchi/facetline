import type { Fetch } from "@facetline/client";
import { browser } from "$app/env";
import { invalidate } from "$app/navigation";
import { navigating } from "$app/state";

/** How many answers a tab keeps. The one stored longest ago goes first. */
const MOST = 40;
/** An answer this young is not asked for again, in milliseconds. */
const FRESH = 5_000;

const answers = new Map<string, { body: string; at: number; renewing: boolean }>();

function keep(url: string, body: string): void {
  answers.delete(url);
  answers.set(url, { body, at: performance.now(), renewing: false });
  if (answers.size > MOST) answers.delete(answers.keys().next().value!);
}

/**
 * The fetch of a load function that reads public data, with what this tab has read before. An answer younger than
 * `lasts` milliseconds is given at once, so that the page opens without waiting for the network, and asked for again
 * behind it; if it has changed, the page loads once more with the new one. A page that brings itself up to date
 * passes `renew: false`. Nothing private may be read through it.
 */
export function remembered(event: { fetch: Fetch; depends: (...names: `${string}:${string}`[]) => void }, { lasts = 300_000, renew = true } = {}): Fetch {
  const { fetch, depends } = event;
  if (!browser) return fetch;
  return async (url, init) => {
    const name = `memory:${url}` as const;
    depends(name);
    const had = answers.get(url);
    const age = had ? performance.now() - had.at : Infinity;
    if (!had || age > lasts) {
      const response = await fetch(url, init);
      if (!response.ok) return response;
      const body = await response.text();
      keep(url, body);
      return new Response(body);
    }
    if (renew && age > FRESH && !had.renewing) {
      had.renewing = true;
      void fetch(url, init).then(async (response) => {
        if (response.ok) {
          const body = await response.text();
          keep(url, body);
          if (body === had.body) return;
        } else if (response.status === 404) answers.delete(url);
        else return;
        // An invalidation would be dropped by a navigation that is under way.
        while (navigating.to) await new Promise((done) => setTimeout(done, 50));
        await invalidate(name, true);
      }).catch(() => {}).finally(() => { had.renewing = false; }); // what was shown stays, and the next visit asks again
    }
    return new Response(had.body);
  };
}
