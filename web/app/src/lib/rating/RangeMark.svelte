<script lang="ts">
	import { page } from "$app/state";
	import { integer } from "#lib/format.ts";
	import { vocab } from "./vocab.ts";

	/**
	 * An estimate with its 95% interval on a scale the caller shares between rows: a capped segment from the
	 * lower to the upper bound and a white point at the rating. Where every row uses the same domain the
	 * marks can be compared by eye.
	 */
	let { rating, low, high, domain, text = true }: { rating: number; low: number; high: number; domain: { min: number; max: number }; text?: boolean } = $props();
	const lang = $derived(page.data.lang);

	const span = $derived(domain.max > domain.min ? domain : { min: domain.min - 50, max: domain.max + 50 });
	const at = (v: number) => (100 * Math.min(1, Math.max(0, (v - span.min) / (span.max - span.min)))).toFixed(2);
	const speech = $derived(vocab.now.rangeSpeech(integer(lang, rating), integer(lang, low), integer(lang, high), integer(lang, high - low)));
</script>

<span class="mark">
	{#if text}<span class="ends num" aria-hidden="true">{integer(lang, low)} – {integer(lang, high)}</span>{/if}
	<span class="track" aria-hidden="true">
		<span class="segment" style="left: {at(low)}%; width: {Number(at(high)) - Number(at(low))}%"></span>
		<span class="point" style="left: {at(rating)}%"></span>
	</span>
	<span class="sr">{speech}</span>
</span>

<style>
	.mark { display: inline-flex; align-items: center; gap: 12px; min-width: 0 }
	.ends { color: var(--color-secondary); font: var(--font-data); white-space: nowrap; min-width: 8.5em; text-align: right }
	.track { position: relative; flex: 1 1 96px; min-width: 96px; max-width: 190px; height: 6px; margin: 0 6px; border-radius: 3px; background: var(--color-divider) }
	.segment { position: absolute; top: 0; height: 6px; min-width: 2px; border-radius: 3px; background: var(--color-primary) }
	.segment::before, .segment::after { content: ""; position: absolute; top: -4px; width: 2px; height: 14px; border-radius: 1px; background: var(--color-primary) }
	.segment::before { left: 0 }
	.segment::after { right: 0 }
	.point { position: absolute; top: -2px; width: 10px; height: 10px; margin-left: -5px; border-radius: 50%; background: var(--color-text); box-shadow: 0 0 0 1.5px var(--color-background) }
</style>
