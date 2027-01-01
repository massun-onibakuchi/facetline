import { error } from "@sveltejs/kit";
import { read } from "@facetline/client";
import { orFail } from "#lib/load.ts";
import { remembered } from "#lib/memory.ts";
import type { PageLoad } from "./$types";

export const load: PageLoad = async (event) => {
  const id = Number(event.params.id);
  if (!Number.isInteger(id) || id < 1) error(404, "Not found");
  return await orFail(read(remembered(event), "/v1/owners/{account_id}", { params: { account_id: id } }));
};
