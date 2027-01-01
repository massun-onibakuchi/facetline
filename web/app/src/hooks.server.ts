import type { Handle, HandleFetch } from "@sveltejs/kit/hooks";
import { API_URL } from "$app/env/private";
import { negotiate } from "#lib/text.ts";

export const handle: Handle = async ({ event, resolve }) => {
  event.locals.lang = negotiate(event.cookies.get("lang"), event.request.headers.get("accept-language"));
  const response = await resolve(event, {
    transformPageChunk: ({ html }) => html.replace("%lang%", event.locals.lang),
    filterSerializedResponseHeaders: (name) => name === "content-type" || name === "content-length" || name === "retry-after",
  });
  const embedded = event.route.id?.startsWith("/embed/") ?? false;
  response.headers.set("Referrer-Policy", "strict-origin-when-cross-origin");
  response.headers.set("X-Content-Type-Options", "nosniff");
  // Only the player made for it may appear inside other sites.
  if (!embedded) response.headers.set("X-Frame-Options", "DENY");
  return response;
};

/**
 * The app's server asks the API itself; what it asks for is public, so it forwards nothing of the reader's but
 * the address. Cloudflare hands X-Real-IP to the API as CF-Connecting-IP; without it all readers would share
 * one rate limit.
 */
export const handleFetch: HandleFetch = ({ event, request, fetch }) => {
  const url = new URL(request.url);
  if (url.origin !== event.url.origin || !url.pathname.startsWith("/v1/")) return fetch(request);
  const address = event.request.headers.get("cf-connecting-ip");
  return fetch(API_URL + url.pathname + url.search, {
    headers: address ? { "X-Real-IP": address } : {},
    signal: AbortSignal.timeout(4000),
  });
};
