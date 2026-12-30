import { deciding } from "#lib/home/deciding.ts";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async ({ fetch }) => ({ deciding: await deciding(fetch) });
