<script lang="ts">
	import type { Catalog } from "@facetline/client";
	import type { Inspected } from "@facetline/table";
	import { onMount } from "svelte";
	import { page } from "$app/state";
	import Mark from "./Mark.svelte";
	import { GEMS, text } from "./words.ts";

	let { target, catalog, onclose }: { target: Inspected; catalog: Catalog; onclose: () => void } = $props();
	const lang = $derived(page.data.lang);
	const card = $derived(target.kind === "card" ? catalog.cards.find((c) => c.id === target.id) : undefined);
	const noble = $derived(target.kind === "noble" ? catalog.nobles.find((n) => n.id === target.id) : undefined);
	const cost = $derived(card ? card.cost : (noble?.requires ?? []));
	const bonus = $derived(card ? ["white", "blue", "green", "red", "black"].indexOf(card.bonus) : -1);

	let box = $state<HTMLDivElement>();
	let place = $state("");
	onMount(() => {
		const before = document.activeElement as HTMLElement | null;
		box?.querySelector<HTMLElement>("button")?.focus({ preventScroll: true });
		const onkey = (e: KeyboardEvent) => { if (e.key === "Escape") onclose(); };
		window.addEventListener("keydown", onkey);
		return () => { window.removeEventListener("keydown", onkey); before?.focus?.({ preventScroll: true }); };
	});
	$effect(() => {
		const r = target.rect, w = innerWidth, h = innerHeight;
		if (w < 768) { place = "left:8px;right:8px;bottom:8px"; return; }
		const left = Math.min(Math.max(r.x + r.width + 10 + 280 > w ? r.x - 290 : r.x + r.width + 10, 8), w - 288);
		place = `left:${left}px;top:${Math.min(Math.max(r.y, 8), h - 230)}px;width:280px`;
	});
</script>

<div class="detail" role="dialog" aria-label={text.now.inspect} style={place} bind:this={box}>
	<header>
		<h2>
			{#if target.kind === "card"}{text.now.cardTitle(target.id)}{:else if target.kind === "noble"}{text.now.nobleTitle(target.id)}{:else}{text.now.stackTitle}{/if}
		</h2>
		<button type="button" class="button quiet" onclick={onclose} aria-label={text.now.close}>×</button>
	</header>
	{#if target.kind === "stack"}
		<p class="line"><Mark color={target.color} shape="disc" size={28} /><b>{GEMS[lang][target.color]}</b><span class="secondary">{text.now.inBank(target.count)}</span></p>
	{:else if card}
		<p class="line secondary">{text.now.tier(card.tier)} · {text.now.pointsLong(card.prestige)}</p>
		<p class="line"><span class="label">{text.now.bonus}</span><Mark color={bonus} shape="square" size={26} /><b>{GEMS[lang][bonus]}</b></p>
	{:else if noble}
		<p class="line secondary">{text.now.pointsLong(noble.prestige)}</p>
	{/if}
	{#if card || noble}
		<p class="line"><span class="label">{card ? text.now.cost : text.now.requires}</span>
			{#each cost as n, i (i)}{#if n > 0}<span class="need"><Mark color={i} shape={card ? "disc" : "square"} size={22} /><b class="num">{n}</b><span class="sr">{GEMS[lang][i]}</span></span>{/if}{/each}
		</p>
	{/if}
</div>

<style>
	.detail { position: fixed; z-index: 20; background: var(--color-raised); border: 1px solid var(--color-outline); border-radius: var(--radius-md); padding: 12px; display: grid; gap: 8px; box-shadow: 0 8px 24px rgb(0 0 0 / .5) }
	header { display: flex; justify-content: space-between; align-items: center }
	h2 { font: var(--font-label) }
	.line { display: flex; align-items: center; gap: 8px; flex-wrap: wrap }
	.label { font: var(--font-caption); color: var(--color-muted); min-width: 52px }
	.need { display: inline-flex; align-items: center; gap: 3px }
</style>
