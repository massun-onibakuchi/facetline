import { read } from "@facetline/client";
import { orFail } from "#lib/load.ts";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ fetch, params, parent, depends }) => {
  depends("app:bot");
  const { me } = await parent();
  if (!me) return { bot: null, conduct: null, practice: { games: [], next: null } };
  const id = Number(params.id);
  const [bot, conduct, practice] = await Promise.all([
    orFail(read(fetch, "/v1/me/bots/{bot_id}", { params: { bot_id: id } })),
    orFail(read(fetch, "/v1/me/bots/{bot_id}/conduct", { params: { bot_id: id } })),
    orFail(read(fetch, "/v1/me/bots/{bot_id}/practice-games", { params: { bot_id: id } })),
  ]);
  return { bot, conduct, practice };
};
