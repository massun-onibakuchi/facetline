<script lang="ts">
	import { placeColor } from "./places.ts";
	import { vocab } from "./vocab.ts";

	/** The place a seat finished in; a place shared with another seat is marked. */
	let { place, shared = false }: { place: number; shared?: boolean } = $props();
</script>

<span class="place" style="--tone: {placeColor(place)}">
	{#if shared}<i aria-hidden="true">=</i>{/if}{vocab.now.place(place)}{#if shared}<span class="sr">, {vocab.now.shared}</span>{/if}
</span>

<style>
	.place {
		display: inline-flex; align-items: center; justify-content: center; min-width: 52px; padding: 2px 10px; border-radius: var(--radius-sm); white-space: nowrap;
		background: color-mix(in srgb, var(--tone) 38%, var(--color-background)); border: 1px solid color-mix(in srgb, var(--tone) 55%, var(--color-background));
		color: var(--color-text); font: 700 14px/1.4 var(--sans); font-variant-numeric: tabular-nums
	}
	i { font-style: normal; margin-right: 1px }
</style>
