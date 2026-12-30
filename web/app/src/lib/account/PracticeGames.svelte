<script lang="ts">
	import { type Game, read } from "@facetline/client";
	import { page } from "$app/state";
	import { integer } from "#lib/format.ts";
	import { words } from "#lib/text.ts";
	import Problem from "#lib/ui/Problem.svelte";
	import When from "#lib/ui/When.svelte";
	import { task } from "#lib/ui/task.svelte.ts";
	import { terms } from "./sanctions.ts";

	let { bot, first }: { bot: number; first: { games: Game[]; next: string | null } } = $props();
	const lang = $derived(page.data.lang);
	const text = words(
		{
			title: "Practice games",
			intro: "Practice games are against house bots, unrated, visible only to you, and deleted after 30 days. One that ends without an elimination or a refused move validates the bot.",
			none: "No practice game in the last 30 days.",
			game: "Game",
			started: "Started",
			status: "Status",
			place: "Place",
			opponents: "Opponents",
			open: "Open",
			more: "Show older games",
			statuses: { live: "Playing", finished: "Finished", aborted: "Aborted" },
			of: (place: number, seats: number) => `${integer(lang, place)} of ${seats}`,
			out: "out",
		},
		{
			title: "練習対局",
			intro: "練習対局はハウス bot が相手で、レートには関係せず、あなただけに見え、30 日後に削除されます。脱落も拒否された手もなく終局した 1 局で、bot は検証に合格します。",
			none: "直近 30 日の練習対局はありません。",
			game: "対局",
			started: "開始",
			status: "状態",
			place: "順位",
			opponents: "相手",
			open: "開く",
			more: "さらに古い対局を表示",
			statuses: { live: "対局中", finished: "終局", aborted: "中断" },
			of: (place: number, seats: number) => `${seats} 人中 ${integer(lang, place)} 位`,
			out: "脱落",
		},
	);
	let older = $state<Game[]>([]);
	let later = $state<{ next: string | null } | null>(null);
	const cursor = $derived(later ? later.next : first.next);
	const rows = $derived(
		[...first.games, ...older].map((game) => ({
			game,
			seat: game.players.find((p) => p.bot?.id === bot),
			others: game.players.filter((p) => p.bot && p.bot.id !== bot).map((p) => p.bot?.name).join(", ") || "–",
		})),
	);
	const more = task(async () => {
		const answer = await read(fetch, "/v1/me/bots/{bot_id}/practice-games", { params: { bot_id: bot }, query: { cursor: cursor ?? undefined } });
		older = [...older, ...answer.games];
		later = { next: answer.next };
	});
</script>

<section class="panel" aria-labelledby="practice-title">
	<h2 id="practice-title">{text.now.title}</h2>
	<p class="secondary">{text.now.intro}</p>
	{#if rows.length === 0}
		<p class="caption">{text.now.none}</p>
	{:else}
		<div class="scroll">
			<table class="table">
				<thead><tr><th>{text.now.game}</th><th>{text.now.started}</th><th>{text.now.status}</th><th>{text.now.place}</th><th>{text.now.opponents}</th><th></th></tr></thead>
				<tbody>
					{#each rows as { game, seat, others } (game.id)}
						<tr>
							<td><a class="link" href="/me/games/{game.id}">#{game.id}</a></td>
							<td><When at={game.started_at} /></td>
							<td>{text.now.statuses[game.status]}</td>
							<td>
								{#if game.status === "finished" && seat?.placement}{text.now.of(seat.placement, game.seats)}{#if seat.eliminated} · {terms.now.elimination[seat.eliminated]}{/if}{:else}–{/if}
							</td>
							<td class="clip">{others}</td>
							<td><a class="button quiet" href="/me/games/{game.id}">{text.now.open}</a></td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
		<Problem message={more.failure} />
		{#if cursor}<div><button type="button" class="button" disabled={more.busy} onclick={() => more.run()}>{text.now.more}</button></div>{/if}
	{/if}
</section>

<style>
	section { display: grid; gap: 12px }
	td.clip { max-width: 220px }
</style>
