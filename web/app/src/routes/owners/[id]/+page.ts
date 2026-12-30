import { error } from "@sveltejs/kit";
import { read } from "@facetline/client";
import { orFail } from "#lib/load.ts";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ fetch, params }) => {
  const id = Number(params.id);
  if (!Number.isInteger(id) || id < 1) error(404, "Not found");
  return await orFail(read(fetch, "/v1/owners/{account_id}", { params: { account_id: id } }));
};
