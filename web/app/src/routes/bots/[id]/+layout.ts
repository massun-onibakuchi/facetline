import { read } from "@facetline/client";
import { error } from "@sveltejs/kit";
import { orFail } from "#lib/load.ts";
import type { LayoutLoad } from "./$types";

export const load: LayoutLoad = async ({ fetch, params }) => {
  const id = Number(params.id);
  if (!Number.isInteger(id) || id < 1) error(404, "No such bot");
  return { profile: await orFail(read(fetch, "/v1/bots/{bot_id}", { params: { bot_id: id } })) };
};
