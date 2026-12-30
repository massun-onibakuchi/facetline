import { read } from "@facetline/client";
import { orFail } from "#lib/load.ts";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ fetch, parent, depends }) => {
  depends("app:voids");
  const { denied, me } = await parent();
  if (!me || denied) return { finality: null as number | null, voided: [] };
  const [settings, voided] = await Promise.all([orFail(read(fetch, "/v1/settings")), orFail(read(fetch, "/v1/games", { query: { void: "only", limit: 20 } }))]);
  const finality = settings.settings.find((s) => s.key === "quick_finality_days")?.value;
  return { finality: typeof finality === "number" ? finality : null, voided: voided.games };
};
