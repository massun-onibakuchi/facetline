import { homeStandings } from "#lib/home/standings.ts";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async ({ fetch }) => ({ ladders: await homeStandings(fetch) });
