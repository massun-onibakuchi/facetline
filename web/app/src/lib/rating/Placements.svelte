<script lang="ts">
	import type { BotStats } from "@facetline/client";
	import Donut from "#lib/charts/Donut.svelte";
	import { placeColor } from "./places.ts";

	/** The placement ring of a selection of games; each place leads to the games that count toward it. */
	let { stats, href, scope, label }: { stats: BotStats; href: (place: number) => string; scope: string; label: string } = $props();
	const slices = $derived(stats.placements.counts.map((count, i) => ({ place: i + 1, count, credit: stats.placements.credits[i] ?? 0, color: placeColor(i + 1), href: href(i + 1) })));
</script>

<Donut {slices} games={stats.games} shared={stats.placements.shared_results} {scope} {label} />
