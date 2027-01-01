<script lang="ts">
	import type { Game } from "@facetline/client";
	import { integer, percent, signed } from "#lib/format.ts";
	import { page } from "$app/state";
	import { words } from "#lib/text.ts";
	import Emblem from "#lib/ui/Emblem.svelte";
	import When from "#lib/ui/When.svelte";
	import { marks } from "./search.ts";

	let { games }: { games: Game[] } = $props();

	const text = words(
		{
			caption: "Finished games, newest first", game: "Game", finished: "Finished", players: "Players", ended: "Ended by", open: "Open the replay of game",
			place: (n: number) => `Place ${n}`, shared: "shared place", out: "Out", house: "House bot", points: "points", turns: (n: number) => `${n} turns`,
			target_score: "Target score", turn_cap: "Turn limit", arena_end: "Arena ended",
			upset: (p: string) => `Upset · winner had ${p}`, comeback: (n: number) => `Comeback · ${n} behind`,
		},
		{
			caption: "終局した対局（新しい順）", game: "対局", finished: "終局", players: "対局者", ended: "終局の理由", open: "リプレイを開く:対局",
			place: (n: number) => `${n}位`, shared: "同順位", out: "脱落", house: "ハウス bot", points: "点", turns: (n: number) => `${n}ターン`,
			target_score: "目標点に到達", turn_cap: "ターン上限", arena_end: "運営側で対局を終了",
			upset: (p: string) => `番狂わせ・勝者の予測 ${p}`, comeback: (n: number) => `逆転・${n}点差から`,
		},
	);
	const lang = $derived(page.data.lang);

	function seats(game: Game) {
		const sorted = game.players.toSorted((a, b) => (a.placement ?? 9) - (b.placement ?? 9) || b.prestige - a.prestige || a.seat - b.seat);
		return sorted.map((p) => ({ ...p, shared: p.placement !== undefined && sorted.filter((o) => o.placement === p.placement).length > 1, delta: p.quick ? p.quick.after - p.quick.before : null }));
	}
</script>

<div class="scroll">
	<table class="table">
		<caption class="sr">{text.now.caption}</caption>
		<thead>
			<tr>
				<th scope="col" class="first">{text.now.game}</th>
				<th scope="col">{text.now.finished}</th>
				<th scope="col">{text.now.players}</th>
				<th scope="col">{text.now.ended}</th>
			</tr>
		</thead>
		<tbody>
			{#each games as game (game.id)}
				<tr>
					<th scope="row" class="first">
						<a class="id" href="/games/{game.id}">
							<span class="link"><span class="sr">{text.now.open} </span>#{String(game.id).padStart(4, "0")}</span>
							<span class="badge">{game.ladder.toUpperCase()}</span>
						</a>
					</th>
					<td class="when secondary">{#if game.finished_at}<When at={game.finished_at} />{/if}</td>
					<td>
						<ol class="seats">
							{#each seats(game) as p (p.seat)}
								<li>
									<span class="place" title={p.shared ? text.now.shared : undefined}>{p.placement ?? "–"}{p.shared ? "=" : ""}<span class="sr"> {p.placement ? text.now.place(p.placement) : ""}{p.shared ? `, ${text.now.shared}` : ""}</span></span>
									{#if p.bot}
										<Emblem bot={p.bot} size={20} />
										<a class="link clip" href="/bots/{p.bot.id}">{p.bot.name}</a>
									{/if}
									<span class="num pts">{integer(lang, p.prestige)}<span class="sr"> {text.now.points}</span></span>
									{#if p.delta !== null}<span class="delta {p.delta > 0 ? 'gain' : p.delta < 0 ? 'loss' : 'muted'}">{signed(p.delta)}</span>{/if}
									{#if p.eliminated}<span class="badge">{text.now.out}</span>{/if}
								</li>
							{/each}
						</ol>
					</td>
					<td>
						<div class="end">
						<span class="secondary">{game.termination ? text.now[game.termination] : "–"}</span>
						<span class="caption">{text.now.turns(game.turn)}</span>
						{#each marks(game) as mark (mark.kind)}
							<span class="badge mark">{mark.kind === "upset" ? text.now.upset(percent(lang, mark.value, 1, 0)) : text.now.comeback(mark.value)}</span>
						{/each}
						</div>
					</td>
				</tr>
			{/each}
		</tbody>
	</table>
</div>

<style>
	.table { min-width: 640px }
	.table th, .table td { vertical-align: top; padding-block: 12px }
	.table td { height: auto }
	tbody th { font: var(--font-data); text-align: left }
	.first { position: sticky; left: 0; background: var(--color-background); z-index: 1; white-space: nowrap; width: 1% }
	tbody tr:hover .first { background: var(--color-hover) }
	.id { display: grid; gap: 4px; justify-items: start; align-items: center; min-height: 44px; font-weight: 600 }
	.when { white-space: nowrap }
	.seats { display: grid; gap: 6px }
	.seats li { display: flex; align-items: center; gap: 8px; min-height: 28px; min-width: 0 }
	.place { width: 26px; flex: none; color: var(--color-secondary); text-align: center }
	.seats .clip { max-width: 240px }
	.pts { min-width: 28px; font-weight: 700 }
	.delta { font-size: 14px; min-width: 36px }
	.end { display: grid; gap: 4px; justify-items: start; align-content: start }
	.mark { color: var(--color-text); background: var(--color-selected) }
	@media (max-width: 767px) {
		.table, tbody { display: block; min-width: 0 }
		thead { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%) }
		tbody tr { display: grid; grid-template-columns: auto minmax(0, 1fr); gap: 4px 8px; padding-bottom: 10px; border-top: 1px solid var(--color-divider) }
		.table th, .table td { padding: 0; border: 0; min-width: 0 }
		.first { position: static; width: auto; background: transparent }
		.id, .end { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 8px }
		.when { align-self: center; text-align: right; white-space: normal }
		td:not(.when) { grid-column: 1 / -1 }
		.seats { gap: 2px; grid-template-columns: minmax(0, 1fr) }
		.seats li { gap: 6px; min-height: 32px }
		.seats .clip { flex: 1; max-width: none }
		.end { font: var(--font-caption) }
	}
</style>
