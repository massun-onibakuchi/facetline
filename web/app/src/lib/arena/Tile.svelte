<script lang="ts">
	import type { Game } from "@facetline/client";
	import { integer, signed } from "#lib/format.ts";
	import { page } from "$app/state";
	import { words } from "#lib/text.ts";
	import When from "#lib/ui/When.svelte";
	import { places } from "./filter.ts";

	let { game }: { game: Game } = $props();

	const text = words(
		{
			live: "Live", finished: "Finished", table: "Table", turn: (n: number) => `Turn ${n}`, standings: "Final standings",
			seat: (n: number) => `Seat ${n}`, points: (n: string) => `${n} points`, out: "Out", outFull: "Eliminated",
			watch: "Watch live", replay: "Open the replay", ladder: (name: string) => `${name} ladder`, rank: (n: number) => `Place ${n}`, band: (b: string) => `average rating ${b}`,
		},
		{
			live: "ライブ", finished: "終局", table: "卓", turn: (n: number) => `${n}ターン目`, standings: "最終順位",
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
	const sub = $derived(live ? (band ? `${ladder} · ${band}` : ladder) : `${ladder} · ${text.now.standings}`);
</script>

<a class={["tile", live && "live"]} href="/games/{game.id}" data-tile={game.id}>
	<span class="sr">{live ? text.now.live : text.now.finished}, {text.now.table} {game.id}, {text.now.ladder(ladder)}{#if live}, {text.now.turn(game.turn)}{#if band}, {text.now.band(band)}{/if}{/if}. {live ? text.now.watch : text.now.replay}.</span>
	<span class="top" aria-hidden="true">
		<span class="state">
			{#if live}<i class="dot"></i>{:else}<svg width="16" height="16" viewBox="0 0 16 16"><path d="M3 8.5l3.2 3.2L13 4.8" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" /></svg>{/if}
			<span class="word">{live ? text.now.live : text.now.finished}</span>
		</span>
		<span class="id"><span class="word">{`${text.now.table} `}</span>{id}</span>
		<span class="meta caption">{#if live}{text.now.turn(game.turn)}{:else if game.finished_at}<When at={game.finished_at} as="ago" />{/if}</span>
		<svg class="go" width="28" height="28" viewBox="0 0 28 28" fill="none" stroke="currentColor" stroke-width="1.8">
			<circle cx="14" cy="14" r="12.5" />
			{#if live}<path d="M11.5 9.5v9l7.5-4.5z" fill="currentColor" stroke-linejoin="round" />
			{:else}<path d="M8.5 13a5.5 5.5 0 0 1 9.6-3.2M19.5 15a5.5 5.5 0 0 1-9.6 3.2" stroke-linecap="round" /><path d="M18.5 6.5v3.6h-3.6M9.5 21.5v-3.6h3.6" stroke-linecap="round" stroke-linejoin="round" />{/if}
		</svg>
	</span>
	<span class="sub secondary" aria-hidden="true">{sub}</span>
	<ol class="rows">
		{#each rows as row (row.seat)}
			<li class={{ lead: row.lead }}>
				<span class="rank" aria-hidden="true">{row.rank}</span><span class="sr">{text.now.rank(row.rank)}</span>
				<span class="track">
					<span class="fill" style:width="{share(row.points) * 100}%"></span>
					<span class="who clip">
						<span class="name clip">{row.name ?? text.now.seat(row.seat + 1)}</span>
						{#if row.delta !== null}<span class="delta {row.delta > 0 ? 'gain' : row.delta < 0 ? 'loss' : 'muted'}">{signed(row.delta)}</span>{/if}
						{#if row.out}<span class="out" title={text.now.outFull}>{text.now.out}</span>{/if}
					</span>
				</span>
				<span class="num points" aria-hidden="true">{integer(lang, row.points)}</span><span class="sr">{text.now.points(integer(lang, row.points))}</span>
			</li>
		{/each}
	</ol>
</a>

<style>
	.tile { display: flex; flex-direction: column; gap: 4px; height: 100%; padding: var(--space-lg); background: var(--color-surface); border: 1px solid var(--color-divider); border-radius: var(--radius-lg); transition: border-color 120ms ease-out, background-color 120ms ease-out }
	.tile:hover { border-color: var(--color-outline); background: var(--color-raised) }
	.tile:focus-visible { border-radius: var(--radius-lg) }
	.top { display: flex; align-items: center; gap: 12px; min-height: 28px }
	.state { display: inline-flex; align-items: center; gap: 8px; font: var(--font-label); letter-spacing: .02em; text-transform: uppercase; color: var(--color-secondary); padding-right: 12px; border-right: 1px solid var(--color-divider); line-height: 20px }
	.live .state { color: var(--color-primary) }
	.id { font: 700 18px/1.2 var(--sans); white-space: nowrap }
	.meta { margin-left: auto; white-space: nowrap; color: var(--color-secondary); font-size: 14px; min-height: 20px }
	.go { flex: none; color: var(--color-text) }
	.sub { font: var(--font-data) }
	.rows { display: grid; gap: 6px; margin-block: auto; padding-top: 12px }
	li { display: grid; grid-template-columns: 28px minmax(0, 1fr) 40px; align-items: center; column-gap: 8px; min-height: 38px; border-left: 3px solid transparent; padding-left: 4px }
	li.lead { border-left-color: var(--color-primary) }
	.rank { color: var(--color-secondary); font: var(--font-data); text-align: center }
	.track { position: relative; display: flex; align-items: center; height: 38px; background: var(--color-score-track); border-radius: var(--radius-sm); min-width: 0 }
	.fill { position: absolute; inset: 0 auto 0 0; background: var(--color-score-fill); border-radius: var(--radius-sm) }
	.lead .fill { background: var(--color-selected) }
	.who { position: relative; display: flex; align-items: center; gap: 8px; padding: 0 10px; width: 100%; font: 600 17px/1.2 var(--sans) }
	.delta, .out { flex: none; padding: 1px 6px; border-radius: var(--radius-sm); background: var(--color-background); font: var(--font-data); font-size: 14px }
	.out { color: var(--color-secondary) }
	.points { font: var(--font-score); text-align: right; font-size: 22px }
	/* The container is whatever holds the tile, so its own width decides: first the heading loses its words, then the rows shrink. */
	@container (max-width: 399px) {
		.word { display: none }
		.state { padding-right: 0; border-right: 0 }
	}
	@container (max-width: 299px) {
		.tile { gap: 2px; padding: 8px }
		.go, .delta { display: none }
		.top { gap: 4px; min-height: 20px }
		.id { font-size: 14px }
		.meta { overflow: hidden; text-overflow: ellipsis; font-size: 13px }
		.sub { font: var(--font-caption) }
		.rows { gap: 3px; padding-top: 6px }
		li { grid-template-columns: 12px minmax(0, 1fr) 22px; column-gap: 4px; min-height: 24px; padding-left: 2px }
		.rank { font-size: 13px }
		.track { height: 24px }
		.who { gap: 4px; padding: 0 6px; font-size: 13px }
		.out { padding: 0 4px; font-size: 12px }
		.points { font-size: 17px }
	}
</style>
