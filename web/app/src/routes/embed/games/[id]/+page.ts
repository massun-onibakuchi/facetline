import { read } from "@facetline/client";
import { error } from "@sveltejs/kit";
import { orFail } from "#lib/load.ts";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ fetch, params }) => {
  const id = Number(params.id);
  if (!Number.isSafeInteger(id) || id < 1) error(404, "No such game");
  const game = await orFail(read(fetch, "/v1/games/{game_id}", { params: { game_id: id } }));
  return { game, live: game.status === "live" };
};
