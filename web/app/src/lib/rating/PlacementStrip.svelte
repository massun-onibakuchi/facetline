<script lang="ts">
	import { page } from "$app/state";
	import { percent } from "#lib/format.ts";
	import { placeColor, placeInk } from "./places.ts";
	import { vocab } from "./vocab.ts";

	/** One segment per place, sized by its credits, on the same scale for every row. */
	let { credits, label }: { credits: number[]; label: string } = $props();
	const lang = $derived(page.data.lang);
	const total = $derived(credits.reduce((a, b) => a + b, 0));
	const speech = $derived(`${label}: ${credits.map((c, i) => `${vocab.now.place(i + 1)} ${percent(lang, c, total)}`).join(", ")}`);
</script>

<span class="strip" role="img" aria-label={speech}>
	{#each credits as credit, i (i)}
		{#if credit > 0}
			<span style="flex: {credit} 1 0; background: {placeColor(i + 1)}; color: {placeInk(i + 1)}" aria-hidden="true">{#if credit / total >= 0.14}{percent(lang, credit, total)}{/if}</span>
		{/if}
	{/each}
</span>

<style>
	.strip { display: flex; width: 100%; min-width: 120px; height: 24px; border-radius: var(--radius-sm); overflow: hidden; gap: 1px; background: var(--color-background) }
	span span { display: flex; align-items: center; justify-content: center; min-width: 2px; font: 700 13px/1 var(--sans); font-variant-numeric: tabular-nums; overflow: hidden }
</style>
