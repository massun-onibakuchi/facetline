import { read } from "@facetline/client";
import { error } from "@sveltejs/kit";
import { orFail } from "#lib/load.ts";
import { remembered } from "#lib/memory.ts";
import type { LayoutLoad } from "./$types";

export const load: LayoutLoad = async (event) => {
  const id = Number(event.params.id);
  if (!Number.isInteger(id) || id < 1) error(404, "No such bot");
  return { profile: await orFail(read(remembered(event), "/v1/bots/{bot_id}", { params: { bot_id: id } })) };
};
