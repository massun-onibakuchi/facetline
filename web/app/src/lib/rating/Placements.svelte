<script lang="ts">
	import type { BotStats } from "@facetline/client";
	import { page } from "$app/state";
	import { decimal, integer, percent } from "#lib/format.ts";
	import { words } from "#lib/text.ts";
	import { placeColor } from "./places.ts";
	import { vocab } from "./vocab.ts";

	/** Each place links to the games credited to it, including fractional shares of ties. */
	let { stats, href, scope, label }: { stats: BotStats; href: (place: number) => string; scope: string; label: string } = $props();
	const games = $derived(stats.games);
	const shared = $derived(stats.placements.shared_results);
	const slices = $derived(stats.placements.counts.map((count, i) => ({
		place: i + 1, count, credit: stats.placements.credits[i] ?? 0, color: placeColor(i + 1), href: href(i + 1),
	})));

	const text = words(
		{ games: "games", of: "of", credits: "Place credits", count: "Games", share: "Share", place: "Place", tied: (n: number) => `${n} shared ${n === 1 ? "result" : "results"}: a tie of k seats gives each of its k places 1/k of a game.`, open: (place: string, games: string, share: string) => `${place}: ${games}, ${share}. Show these games` },
		{ games: "局", of: "/", credits: "順位クレジット", count: "対局数", share: "割合", place: "順位", tied: (n: number) => `同順位の対局が${n}局あります。k席が同順位のときは、その k 個の順位に 1/k 局ずつ数えます。`, open: (place: string, games: string, share: string) => `${place}：${games}、${share}。該当する対局を表示` },
	);
	const lang = $derived(page.data.lang);

	const D = 200, R = D / 2, r = R * 0.62;
	const total = $derived(slices.reduce((sum, s) => sum + s.credit, 0));
	const occupied = $derived(slices.filter((s) => s.credit > 0));
	const fractional = $derived(shared > 0);

	const point = (turn: number, radius: number) => `${(R + radius * Math.sin(2 * Math.PI * turn)).toFixed(2)} ${(R - radius * Math.cos(2 * Math.PI * turn)).toFixed(2)}`;
	const arcs = $derived.by(() => {
		let at = 0;
		return occupied.map((s) => {
			const from = at, share = s.credit / total;
			at += share;
			const large = share > 0.5 ? 1 : 0;
			return { s, d: `M${point(from, R)}A${R} ${R} 0 ${large} 1 ${point(at, R)}L${point(at, r)}A${r} ${r} 0 ${large} 0 ${point(from, r)}Z` };
		});
	});

	let active = $state<number | null>(null);
	const current = $derived(slices.find((s) => s.place === active));
</script>

<div class="room">
<div class="donut">
	<svg width={D} height={D} viewBox="0 0 {D} {D}" role="img" aria-label={label}>
		{#if occupied.length === 1}
			<a href={occupied[0]!.href} tabindex="-1" aria-hidden="true">
				<path d="M{R} 0A{R} {R} 0 1 1 {R} {D}A{R} {R} 0 1 1 {R} 0ZM{R} {R - r}A{r} {r} 0 1 0 {R} {R + r}A{r} {r} 0 1 0 {R} {R - r}Z" fill-rule="evenodd" fill={occupied[0]!.color} />
			</a>
		{:else}
			{#each arcs as arc (arc.s.place)}
				<a href={arc.s.href} tabindex="-1" aria-hidden="true" onpointerenter={() => (active = arc.s.place)} onpointerleave={() => (active = null)}>
					<path d={arc.d} fill={arc.s.color} stroke="var(--color-surface)" stroke-width={active === arc.s.place ? 0 : 1.5} opacity={active && active !== arc.s.place ? 0.45 : 1} />
				</a>
			{/each}
		{/if}
	</svg>
	<div class="centre" aria-hidden="true">
		{#if current}
			<strong class="num">{percent(lang, current.credit, total)}</strong>
			<span>{vocab.now.place(current.place)}</span>
		{:else}
			<strong class="num">{integer(lang, games)}</strong>
			<span>{text.now.games}</span>
			<span class="scope">{scope}</span>
		{/if}
	</div>

	<table class="legend">
		<caption class="sr">{label}</caption>
		<thead>
			<tr>
				<th scope="col">{text.now.place}</th>
				<th scope="col" class="num">{text.now.count}</th>
				{#if fractional}<th scope="col" class="num">{text.now.credits}</th>{/if}
				<th scope="col" class="num">{text.now.share}</th>
			</tr>
		</thead>
		<tbody>
			{#each slices as s (s.place)}
				<tr class={{ active: active === s.place }} onpointerenter={() => (active = s.place)} onpointerleave={() => (active = null)}>
					<th scope="row">
						<a
							href={s.href} onfocus={() => (active = s.place)} onblur={() => (active = null)}
							aria-label={text.now.open(vocab.now.place(s.place), vocab.now.games(s.count), percent(lang, s.credit, total))}
						><i style="background: {s.color}"></i>{vocab.now.place(s.place)}</a>
					</th>
					<td class="num">{integer(lang, s.count)}</td>
					{#if fractional}<td class="num">{decimal(lang, s.credit, 1)}</td>{/if}
					<td class="num">{percent(lang, s.credit, total)}</td>
				</tr>
			{/each}
		</tbody>
	</table>
	{#if fractional}<p class="caption note">{text.now.tied(shared)}</p>{/if}
</div>
</div>

<style>
	.room { container-type: inline-size }
	.donut { position: relative; display: grid; grid-template-columns: 200px minmax(0, 1fr); gap: 16px 24px; align-items: center }
	svg { grid-column: 1; grid-row: 1 }
	svg a { cursor: pointer }
	.centre { grid-column: 1; grid-row: 1; width: 200px; height: 200px; display: grid; align-content: center; justify-items: center; pointer-events: none; text-align: center }
	.centre strong { font: var(--font-score); font-size: 32px; line-height: 1.1; font-variant-numeric: tabular-nums }
	.centre span { color: var(--color-secondary); font: var(--font-caption) }
	.centre .scope { color: var(--color-muted); max-width: 110px }
	.legend { grid-column: 2; grid-row: 1; width: 100%; border-collapse: collapse; font: var(--font-data) }
	.legend th { font: var(--font-caption); color: var(--color-muted); text-align: left; padding: 0 8px 4px; font-weight: 500 }
	.legend th.num { text-align: right }
	.legend td, .legend th[scope="row"] { padding: 0 8px; height: 44px; font: var(--font-data); color: var(--color-text); text-align: left }
	.legend td { text-align: right }
	.legend tr.active { background: var(--color-hover) }
	.legend tbody tr { border-top: 1px solid var(--color-divider) }
	.legend a { display: inline-flex; align-items: center; gap: 10px; min-height: 44px; min-width: 44px }
	.legend i { width: 12px; height: 12px; border-radius: 3px; flex: none }
	.note { grid-column: 1 / -1 }
	@container (max-width: 499px) {
		.donut { grid-template-columns: minmax(0, 1fr); justify-items: center }
		.legend { grid-column: 1; grid-row: 2; max-width: 420px }
	}
</style>
