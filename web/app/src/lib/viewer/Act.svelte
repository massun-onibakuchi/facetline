<script lang="ts">
	import type { Catalog } from "@facetline/client";
	import type { Summary } from "@facetline/viewer";
	import { page } from "$app/state";
	import { COLORS, sentence, text } from "./words.ts";

	/**
	 * What a step did, drawn: coins that come and go, the card in its colour with its points and tier.
	 * The sentence is there for the pointer and for screen readers.
	 */
	let { parts, catalog }: { parts: Summary[]; catalog: Catalog | null } = $props();
	const words = $derived(sentence(page.data.lang, parts, catalog));
	const plus = (gems: number[]): number[] => gems.map((n) => Math.max(n, 0));
	const minus = (gems: number[]): number[] => gems.map((n) => Math.max(-n, 0));
</script>

{#snippet coins(sign: "+" | "−", gems: number[])}
	{#if gems.some(Boolean)}
		<span class="group"><i>{sign}</i>{#each gems as n, color (color)}{#if n > 0}<b class="coin {COLORS[color]}">{n}</b>{/if}{/each}</span>
	{/if}
{/snippet}

{#snippet card(id: number | null, tier: number, held = false)}
	{const known = $derived(id === null ? undefined : catalog?.cards[id])}
	<span class={["card", known?.bonus ?? "back", held && "held"]}><b>{known ? known.prestige || "" : "?"}</b><span class="tier">{#each { length: tier }, n (n)}<u></u>{/each}</span></span>
{/snippet}

{#snippet icon(d: string)}<svg viewBox="0 0 16 16"><path {d} /></svg>{/snippet}

<span class="act" title={words}>
	<span class="sr">{words}</span>
	<span class="drawn" aria-hidden="true">
		{#each parts as s, i (i)}
			{#if s.kind === "take" || s.kind === "discard"}
				{@render coins("+", plus(s.gems))}{@render coins("−", minus(s.gems))}
				{#if !s.gems.some(Boolean)}{@render icon("M3 7h10v2H3z")}{/if}
			{:else if s.kind === "buy"}
				{@render icon("M6.3 13 1.8 8.5l1.7-1.7 2.8 2.8 6.2-6.3 1.7 1.7z")}{@render card(s.card, s.tier, s.source === "reserve")}{@render coins("−", s.paid)}
			{:else if s.kind === "reserve"}
				{@render icon("M4 2h8v12l-4-3.2L4 14z")}{@render card(s.card, s.tier)}{#if s.gold}{@render coins("+", [0, 0, 0, 0, 0, 1])}{/if}
			{:else if s.kind === "noble"}
				<span class="noble">{@render icon("M2 4.5l3 2.6L8 2.5l3 4.6 3-2.6L12.8 13H3.2z")}<b>{catalog?.nobles[s.noble]?.prestige ?? ""}</b></span>
			{:else if s.kind === "pass"}
				{@render icon("M3 7h10v2H3z")}
			{:else}
				<span class="out">{@render icon("M4.4 3 8 6.6 11.6 3 13 4.4 9.4 8l3.6 3.6-1.4 1.4L8 9.4 4.4 13 3 11.6 6.6 8 3 4.4z")}{text.now.eliminated(s.reason)}</span>
			{/if}
		{/each}
	</span>
</span>

<style>
	.act { display: inline-block; vertical-align: middle; position: relative }
	.drawn { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 8px }
	.group, .out { display: inline-flex; flex-wrap: wrap; align-items: center; gap: 3px }
	i { font: var(--font-label); color: var(--color-muted); min-width: 10px; text-align: center }
	svg { width: 14px; height: 14px; fill: var(--color-secondary); flex: none }
	b { font: var(--font-label); font-size: 13px; line-height: 1; font-variant-numeric: tabular-nums }
	.coin, .card { border: 1px solid rgb(0 0 0 / .4) }
	.coin { display: inline-grid; place-items: center; width: 22px; height: 22px; border-radius: 50% }
	.card { position: relative; display: inline-flex; align-items: center; justify-content: space-between; width: 34px; height: 24px; padding: 0 4px 0 5px; border-radius: 4px }
	.tier { display: grid; gap: 2px }
	u { width: 4px; height: 4px; border-radius: 50%; background: currentColor }
	/* A corner turned down: it had been reserved. */
	.held::before { content: ""; position: absolute; left: -1px; top: -1px; border: 5px solid transparent; border-left-color: var(--color-gem-gold); border-top-color: var(--color-gem-gold); border-top-left-radius: 4px }
	.white { background: var(--color-gem-white); color: var(--color-table-ink) }
	.blue { background: var(--color-gem-blue); color: #fff }
	.green { background: var(--color-gem-green); color: #fff }
	.red { background: var(--color-gem-red); color: #fff }
	.black { background: var(--color-gem-black); color: #fff; border-color: var(--color-secondary) }
	.gold { background: var(--color-gem-gold); color: var(--color-table-ink) }
	.back { background: var(--color-raised); color: var(--color-secondary); border: 1px dashed var(--color-secondary) }
	.noble { display: inline-flex; align-items: center; gap: 3px; height: 24px; padding: 0 6px; border-radius: 4px; background: var(--color-gem-gold); color: var(--color-table-ink) }
	.noble svg { fill: currentColor }
	.out { color: var(--color-negative) }
	.out svg { fill: currentColor }
</style>
