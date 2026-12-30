import { onMount } from "svelte";

/**
 * The reader's time zone. The server does not know it and writes UTC; once mounted, a chart
 * redraws its dates in the zone of the browser.
 */
const viewer = $state({ zone: "UTC" });

export function useZone(): { readonly zone: string } {
	onMount(() => { viewer.zone = Intl.DateTimeFormat().resolvedOptions().timeZone || "UTC"; });
	return viewer;
}
