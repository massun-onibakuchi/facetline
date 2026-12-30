import { defineEnvVars } from "@sveltejs/kit/env";

export const variables = defineEnvVars({
  /** Where the server side of the app reaches the API. The browser uses its own origin. */
  API_URL: { schema: optional("http://localhost:8080") },
  /** The site's address in links that leave it. */
  PUBLIC_URL: { schema: optional("http://localhost:5173") },
});

/** A value that has a default for development. */
function optional(fallback: string) {
  return { "~standard": { version: 1 as const, vendor: "facetline", validate: (value: unknown) => ({ value: typeof value === "string" && value ? value : fallback }) } };
}
