import { homeLadder, homeStandings } from "#lib/home/standings.ts";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = ({ fetch, url }) => homeStandings(fetch, homeLadder(url.searchParams.get("ladder")));
