<script lang="ts">
	import type { Game } from "@gemgate/client";
	import { integer, percent, signed } from "#lib/format.ts";
	import { page } from "$app/state";
	import { words } from "#lib/text.ts";
	import Emblem from "#lib/ui/Emblem.svelte";
	import When from "#lib/ui/When.svelte";
	import { marks } from "./search.ts";

	let { games }: { games: Game[] } = $props();

	const text = words(
		{
			caption: "Finished games, newest first", game: "Game", finished: "Finished", players: "Players", ended: "Ended by", replay: "Replay", open: "Open the replay of game",
			place: (n: number) => `Place ${n}`, shared: "shared place", out: "Out", house: "House bot", points: "points", turns: (n: number) => `${n} turns`,
			target_score: "Target score", turn_cap: "Turn limit", arena_end: "Arena ended",
			upset: (p: string) => `Upset · winner had ${p}`, comeback: (n: number) => `Comeback · ${n} behind`,
		},
		{
			caption: "終局した対局（新しい順）", game: "対局", finished: "終局", players: "対局者", ended: "終局の理由", replay: "リプレイ", open: "リプレイを開く:対局",
			place: (n: number) => `${n}位`, shared: "同順位", out: "脱落", house: "ハウス bot", points: "点", turns: (n: number) => `${n}ターン`,
			target_score: "目標点に到達", turn_cap: "ターン上限", arena_end: "アリーナが終了",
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
				<th scope="col"><span class="sr">{text.now.replay}</span></th>
			</tr>
		</thead>
		<tbody>
			{#each games as game (game.id)}
				<tr>
					<th scope="row" class="first">
						<a class="link id" href="/games/{game.id}">#{String(game.id).padStart(4, "0")}</a>
						<span class="badge">{game.ladder.toUpperCase()}</span>
					</th>
					<td class="when secondary">{#if game.finished_at}<When at={game.finished_at} />{/if}</td>
					<td>
						<ol class="seats">
							{#each seats(game) as p (p.seat)}
								<li>
									<span class="place" title={p.shared ? text.now.shared : undefined}>{p.placement ?? "–"}{p.shared ? "=" : ""}<span class="sr"> {p.placement ? text.now.place(p.placement) : ""}{p.shared ? `, ${text.now.shared}` : ""}</span></span>
									{#if p.bot}
										<Emblem id={p.bot.id} house={p.bot.kind === "house"} size={20} />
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
					<td class="go"><a class="button" href="/games/{game.id}" aria-label="{text.now.open} {game.id}">{text.now.replay}</a></td>
				</tr>
			{/each}
		</tbody>
	</table>
</div>

<style>
	.table { min-width: 760px }
	.table th, .table td { vertical-align: top; padding-block: 12px }
	.table td { height: auto }
	tbody th { font: var(--font-data); text-align: left }
	.first { position: sticky; left: 0; background: var(--color-background); z-index: 1; white-space: nowrap; width: 1% }
	tbody tr:hover .first { background: var(--color-hover) }
	.id { display: block; font-weight: 600; margin-bottom: 4px }
	.when { white-space: nowrap }
	.seats { display: grid; gap: 6px }
	.seats li { display: flex; align-items: center; gap: 8px; min-height: 28px; min-width: 0 }
	.place { width: 26px; flex: none; color: var(--color-secondary); text-align: center }
	.seats .clip { max-width: 240px }
	.pts { min-width: 28px; font-weight: 700 }
	.delta { font-size: 14px; min-width: 36px }
	.end { display: grid; gap: 4px; justify-items: start; align-content: start }
	.mark { color: var(--color-text); background: var(--color-selected) }
	.go { text-align: right; width: 1%; white-space: nowrap }
</style>
