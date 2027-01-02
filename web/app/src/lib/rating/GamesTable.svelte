<script lang="ts" module>
	export type Column = "game" | "ended" | "time" | "opponents" | "seat" | "place" | "prestige" | "cards" | "delta" | "replay";
	export type SortKey = "finished_at" | "placement" | "prestige" | "purchased_cards" | "quick_delta";
</script>

<script lang="ts">
	import type { BotGame } from "@facetline/client";
	import { page } from "$app/state";
	import { integer } from "#lib/format.ts";
	import { words } from "#lib/text.ts";
	import When from "#lib/ui/When.svelte";
	import Delta from "./Delta.svelte";
	import Opponents from "./Opponents.svelte";
	import PlaceBadge from "./PlaceBadge.svelte";
	import { vocab } from "./vocab.ts";

	/** A bot's finished games, with the columns a page asks for; sortable where the page gives the links. */
	let { games, columns, caption, sort, order = "desc", sortHref }: {
		games: BotGame[];
		columns: Column[];
		caption: string;
		sort?: SortKey;
		order?: "asc" | "desc";
		sortHref?: (key: SortKey) => string;
	} = $props();

	const text = words(
		{ ended: "Ended", time: "Time", opponents: "Opponents", seat: "Seat", place: "Place", prestige: "Points", cards: "Cards", delta: "Quick Δ", replay: "Replay", game: "Game", eliminated: "Eliminated", pts: "pts", cardsUnit: "cards" },
		{ ended: "終了", time: "時刻", opponents: "対戦相手", seat: "席", place: "順位", prestige: "威信点", cards: "購入", delta: "速報Δ", replay: "再生", game: "対局", eliminated: "脱落", pts: "点", cardsUnit: "枚" },
	);
	const lang = $derived(page.data.lang);
	const sorting: Partial<Record<Column, SortKey>> = { ended: "finished_at", place: "placement", prestige: "prestige", cards: "purchased_cards", delta: "quick_delta" };
	const has = (c: Column) => columns.includes(c);
	/** Each game with what the bot's own seat came to. */
	const rows = $derived(games.map(({ game, seat }) => {
		const own = game.players.find((p) => p.seat === seat)!;
		return {
			game, seat, place: own.placement!, shared: game.players.some((p) => p !== own && p.placement === own.placement), prestige: own.prestige, cards: own.purchased_cards!,
			eliminated: own.eliminated, delta: own.quick ? own.quick.after - own.quick.before : null,
		};
	}));
	const anyEliminated = $derived(rows.some((g) => g.eliminated));
</script>

<div class="scroll">
	<table class="table games">
		<caption class="sr">{caption}</caption>
		<thead>
			<tr>
				{#each columns as c (c)}
					<th scope="col" class={[`c-${c}`, (c === "prestige" || c === "cards" || c === "delta") && "num"]} aria-sort={sortHref && sorting[c] && sorting[c] === sort ? (order === "asc" ? "ascending" : "descending") : undefined}>
						{#if sortHref && sorting[c]}
							<a href={sortHref(sorting[c]!)} data-sveltekit-reset="false">{text.now[c]}{#if sorting[c] === sort}<span aria-hidden="true"> {order === "asc" ? "↑" : "↓"}</span>{/if}</a>
						{:else if c === "replay"}<span class="sr">{text.now.replay}</span>
						{:else}{text.now[c]}{/if}
					</th>
				{/each}
			</tr>
		</thead>
		<tbody>
			{#each rows as g (g.game.id)}
				<tr class={{ void: g.game.void }}>
					{#each columns as c (c)}
						{#if c === "game"}
							<td class="c-game"><a class="link" href="/games/{g.game.id}">#{g.game.id}</a>{#if g.game.void}<span class="badge void-badge">{vocab.now.void}</span>{/if}</td>
						{:else if c === "ended"}
							<td class="c-ended secondary">{#if g.game.finished_at}<When at={g.game.finished_at} as={sortHref ? "minute" : "ago"} />{:else}–{/if}</td>
						{:else if c === "time"}
							<td class="c-time">{#if g.game.finished_at}<When at={g.game.finished_at} as="time" />{/if}</td>
						{:else if c === "opponents"}
							<td class="c-opponents">
								<Opponents players={g.game.players} seat={g.seat} />
								<span class="sub caption">
									{#if has("ended") && g.game.finished_at}<When at={g.game.finished_at} as={sortHref ? "minute" : "ago"} /> · {/if}{vocab.now.seatShort(g.seat)} · {integer(lang, g.prestige)} {text.now.pts}{#if g.eliminated}†{/if} · {integer(lang, g.cards)} {text.now.cardsUnit}
								</span>
							</td>
						{:else if c === "seat"}
							<td class="c-seat">{vocab.now.seatShort(g.seat)}</td>
						{:else if c === "place"}
							<td class="c-place"><PlaceBadge place={g.place} shared={g.shared} /></td>
						{:else if c === "prestige"}
							<td class="c-prestige num">
								{integer(lang, g.prestige)}{#if g.eliminated}<abbr class="dagger" title={vocab.now.eliminated} aria-label="{text.now.eliminated}: {g.eliminated}">†</abbr>{/if}
							</td>
						{:else if c === "cards"}
							<td class="c-cards num">{integer(lang, g.cards)}</td>
						{:else if c === "delta"}
							<td class="c-delta num">{#if g.game.void}<span class="muted" title={vocab.now.voidNote}>–</span>{:else}<Delta value={g.delta} />{/if}</td>
						{:else}
							<td class="c-replay">
								<a class="play" href="/games/{g.game.id}" aria-label={vocab.now.replayOf(g.game.id)}>
									<svg width="24" height="24" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="10.5" fill="none" stroke="currentColor" stroke-width="1.6" /><path d="M10 8l6 4-6 4z" fill="currentColor" /></svg>
								</a>
							</td>
						{/if}
					{/each}
				</tr>
			{/each}
		</tbody>
	</table>
</div>
{#if anyEliminated && has("prestige")}<p class="caption note">† {vocab.now.eliminated}</p>{/if}

<style>
	.games th a { color: inherit; display: inline-flex; align-items: center; min-height: 32px }
	.games th a:hover { color: var(--color-text) }
	th[aria-sort] { color: var(--color-text) }
	.c-game { white-space: nowrap }
	.c-ended, .c-time { white-space: nowrap }
	.c-replay { width: 56px }
	.play { display: inline-flex; align-items: center; justify-content: center; width: 44px; height: 44px; color: var(--color-text); border-radius: 50% }
	.play:hover { color: var(--color-primary) }
	.dagger { text-decoration: none; margin-left: 4px; color: var(--color-negative); cursor: help }
	.void-badge { margin-left: 8px }
	tr.void { opacity: .75 }
	.sub { display: none }
	.note { padding-top: 8px }
	@media (max-width: 767px) {
		.c-seat, .c-prestige, .c-cards, .c-ended, .c-replay { display: none }
		.sub { display: block }
		.table :global(td), .table :global(th) { padding-inline: 8px }
	}
</style>
