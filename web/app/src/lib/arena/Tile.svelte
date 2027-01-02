<script lang="ts">
	import type { Game } from "@facetline/client";
	import { integer, signed } from "#lib/format.ts";
	import { page } from "$app/state";
	import { words } from "#lib/text.ts";
	import When from "#lib/ui/When.svelte";
	import Icon from "#lib/ui/Icon.svelte";
	import { places } from "./filter.ts";

	let { game }: { game: Game } = $props();

	const text = words(
		{
			live: "Live", finished: "Finished", table: "Table", turn: (n: number) => `Turn ${n}`,
			seat: (n: number) => `Seat ${n}`, points: (n: string) => `${n} points`, out: "Out", outFull: "Eliminated",
			watch: "Watch live", replay: "Open the replay", ladder: (name: string) => `${name} ladder`, rank: (n: number) => `Place ${n}`, band: (b: string) => `average rating ${b}`,
		},
		{
			live: "ライブ", finished: "終局", table: "卓", turn: (n: number) => `${n}ターン目`,
			seat: (n: number) => `席${n}`, points: (n: string) => `${n}点`, out: "脱落", outFull: "脱落",
			watch: "観戦する", replay: "リプレイを開く", ladder: (name: string) => `${name}部門`, rank: (n: number) => `${n}位`, band: (b: string) => `平均レート ${b}`,
		},
	);
	const lang = $derived(page.data.lang);
	const live = $derived(game.status === "live");
	const id = $derived(`#${String(game.id).padStart(4, "0")}`);
	const ladder = $derived(game.ladder.toUpperCase());
	const rows = $derived(places(game));
	const share = (points: number): number => Math.min(1, Math.max(0, points / 15));
	const band = $derived(game.band ? `${game.band.low}–${game.band.high - 1}` : null);
</script>

<a class={["tile", live && "live"]} href="/games/{game.id}" data-tile={game.id}>
	<span class="sr">{live ? text.now.live : text.now.finished}, {text.now.table} {game.id}, {text.now.ladder(ladder)}{#if live}, {text.now.turn(game.turn)}{#if band}, {text.now.band(band)}{/if}{/if}. {live ? text.now.watch : text.now.replay}.</span>
	<span class="top" aria-hidden="true">
		<span class="state">{#if live}<i class="dot"></i>{text.now.live}{:else}<Icon name="replays" size={16} />{text.now.finished}{/if}</span>
		<span class="badge">{ladder}</span>
		<span class="id">{id}</span>
		<span class="meta clip">{#if live}{text.now.turn(game.turn)}{:else if game.finished_at}<When at={game.finished_at} as="ago" />{/if}</span>
	</span>
	<ol class="rows">
		{#each rows as row (row.seat)}
			<li class={{ lead: row.lead }}>
				<span class="rank" aria-hidden="true">{row.rank}</span><span class="sr">{text.now.rank(row.rank)}</span>
				<span class="name clip">{row.name ?? text.now.seat(row.seat + 1)}</span>
				{#if row.out}<span class="badge loss" title={text.now.outFull}>{text.now.out}</span>{/if}
				{#if row.delta !== null}<span class="delta {row.delta > 0 ? 'gain' : row.delta < 0 ? 'loss' : 'muted'}">{signed(row.delta)}</span>{/if}
				<span class="num points" aria-hidden="true">{integer(lang, row.points)}</span><span class="sr">{text.now.points(integer(lang, row.points))}</span>
				<span class="track"><span class="fill" style:width="{share(row.points) * 100}%"></span></span>
			</li>
		{/each}
	</ol>
	<span class="foot caption" aria-hidden="true">
		{#if live && band}<span class="clip">{text.now.band(band)}</span>{/if}
		<span class="open">{live ? text.now.watch : text.now.replay}<Icon name="arrow" size={16} /></span>
	</span>
</a>

<style>
	.tile { display: flex; flex-direction: column; height: 100%; padding: 16px 18px; background: var(--color-surface); border: 1px solid var(--color-divider); border-radius: var(--radius-lg); transition: border-color 120ms ease-out, background-color 120ms ease-out; font-variant-numeric: tabular-nums }
	.tile:hover { border-color: var(--color-outline); background: var(--color-raised) }
	.tile:focus-visible { border-radius: var(--radius-lg) }
	.top, .foot, .state, .open { display: flex; align-items: center; gap: 8px }
	.top { border-bottom: 1px solid var(--color-divider); padding-bottom: 12px; color: var(--color-secondary); font: var(--font-caption) }
	.state { gap: 5px; font-weight: 700; text-transform: uppercase; letter-spacing: .04em; white-space: nowrap }
	.live .state { color: var(--color-live) }
	.id { color: var(--color-muted) }
	.meta, .open { margin-left: auto }
	.open { white-space: nowrap; font-weight: 600; color: var(--color-primary) }
	.rows { display: grid; gap: 10px; margin-block: auto; padding: 12px 0 16px }
	li { display: flex; align-items: center; gap: 8px; position: relative; padding-bottom: 9px; font: var(--font-data) }
	.rank { width: 18px; color: var(--color-muted); text-align: center }
	.name { flex: 1; font-size: 16px; font-weight: 600 }
	.points { font: var(--font-score); min-width: 2ch }
	.lead .points { color: var(--color-primary) }
	.delta { font-size: 14px }
	.track { position: absolute; bottom: 0; left: 26px; right: 0; height: 4px; background: var(--color-score-track); border-radius: var(--radius-sm) }
	.fill { display: block; height: 100%; background: var(--color-score-fill); border-radius: inherit }
	.lead .fill { background: var(--color-primary) }
	@container (max-width: 360px) {
		.tile { padding: 12px }
		.top, .foot { gap: 6px }
		.state { letter-spacing: 0 }
		.foot { flex-wrap: wrap }
	}
</style>
