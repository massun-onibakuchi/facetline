import { read } from "@facetline/client";
import { error } from "@sveltejs/kit";
import { orFail } from "#lib/load.ts";
import type { PageLoad } from "./$types";

// A practice game belongs to its owner: the layout of /me reads it in the browser, with their cookie.
export const load: PageLoad = async ({ fetch, params, parent }) => {
  if (!(await parent()).me) return { game: null };
  const id = Number(params.id);
  if (!Number.isSafeInteger(id) || id < 1) error(404, "No such game");
  return { game: await orFail(read(fetch, "/v1/me/games/{game_id}", { params: { game_id: id } })) };
};
