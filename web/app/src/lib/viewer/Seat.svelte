<script lang="ts">
	import type { EliminationReason, GameSeat, Player } from "@gemgate/client";
	import { clock, signed } from "#lib/format.ts";
	import { page } from "$app/state";
	import Emblem from "#lib/ui/Emblem.svelte";
	import Mark from "./Mark.svelte";
	import Pip from "./Pip.svelte";
	import { GEMS, text } from "./words.ts";

	let { seat, player, info, named, toMove, bank, reason, standin }: {
		seat: number;
		/** The seat's holdings in the shown position; null before there is one. */
		player: Player | null;
		/** What the game says of the seat: prestige, and after the end who sat there and how it went. */
		info: GameSeat | undefined;
		named: boolean;
		toMove: boolean;
		/** The seat's time bank in milliseconds, if known. */
		bank: number | null;
		reason: EliminationReason | null;
		standin: boolean;
	} = $props();
	const lang = $derived(page.data.lang);
	const gem = $derived(GEMS[lang]);
	const prestige = $derived(player?.prestige ?? info?.prestige ?? null);
	const bot = $derived(named ? info?.bot : undefined);
	const out = $derived(player?.eliminated ?? info?.eliminated != null);
	const label = $derived(`${text.now.seat(seat + 1)}${bot ? `, ${bot.name}` : ""}`);
</script>

<section class={["seat", toMove && "move", out && "out"]} aria-label={label}>
	<header>
		<Pip {seat} size={14} />
		{#if bot}
			<a class="who clip" href="/bots/{bot.id}"><Emblem id={bot.id} house={bot.kind === "house"} size={22} /><span class="clip">{bot.name}</span></a>
			<span class="no caption">{text.now.seat(seat + 1)}</span>
		{:else}
			<span class="who clip">{text.now.seat(seat + 1)}</span>
		{/if}
		<span class="grow"></span>
		<b class="pts num">{prestige === null ? "–" : text.now.points(prestige)}</b>
		<span class="clock num" role="timer" aria-label={text.now.clock}>{bank === null ? "–:–" : clock(bank)}</span>
	</header>
	<dl>
		<div class="row">
			<dt>{text.now.tokens}</dt>
			<dd>
				<ul>
					{#each gem as name, i (i)}
						<li><Mark color={i} shape="disc" /><span class="sr">{name}</span><b class="n">{player ? player.tokens[i] : "–"}</b></li>
					{/each}
				</ul>
			</dd>
		</div>
		<div class="row">
			<dt>{text.now.bonuses}</dt>
			<dd>
				<ul>
					{#each gem.slice(0, 5) as name, i (i)}
						<li><Mark color={i} shape="square" /><span class="sr">{name}</span><b class="n">{player ? player.bonuses[i] : "–"}</b></li>
					{/each}
				</ul>
			</dd>
		</div>
	</dl>
	<footer class="caption">
		{#if named && info?.placement}
			<span class="badge" title={text.now.ratingChange}>{text.now.place(info.placement)}{#if info.quick}<span class={info.quick.after >= info.quick.before ? "gain" : "loss"}>{signed(info.quick.after - info.quick.before)}</span>{/if}</span>
		{/if}
		<span>{player ? text.now.reserved(player.reserved.length) : text.now.reserved("–")}</span>
		<span>{player ? text.now.nobles(player.nobles.length) : text.now.nobles("–")}</span>
		{#if toMove}<strong class="flag">{text.now.toMove}</strong>{/if}
		{#if standin}<span class="badge">{text.now.standin}</span>{/if}
		{#if out}<span class="badge loss">{reason ? text.now.eliminated(reason) : text.now.out}</span>{/if}
	</footer>
</section>

<style>
	.seat { container-type: inline-size; background: var(--color-surface); border: 1px solid var(--color-divider); border-radius: var(--radius-lg); padding: 10px 12px; display: grid; grid-template-columns: minmax(0, 1fr); gap: 8px; min-width: 0 }
	@media (max-width: 767px) { .seat { padding: 8px } }
	@media (min-width: 1024px) { .seat { padding: 7px 12px; gap: 4px } dl { gap: 3px } }
	.move { border-color: var(--color-primary); box-shadow: inset 0 0 0 1px var(--color-primary) }
	.out { opacity: .8 }
	header { display: flex; align-items: center; gap: 8px; min-width: 0 }
	.who { display: inline-flex; align-items: center; gap: 8px; font: var(--font-label); min-width: 0 }
	.move .who { color: var(--color-primary) }
	a.who:hover span { text-decoration: underline }
	.grow { flex: 1 }
	.pts { font: var(--font-score); font-size: 18px; white-space: nowrap }
	.clock { font: var(--font-data); color: var(--color-secondary); background: var(--color-raised); border-radius: var(--radius-sm); padding: 1px 6px; white-space: nowrap }
	dl { display: grid; gap: 6px }
	.row { display: grid; grid-template-columns: 72px 1fr; align-items: center; gap: 8px }
	dt { font: var(--font-caption); color: var(--color-muted) }
	ul { display: flex; gap: 6px; flex-wrap: nowrap }
	li { display: inline-flex; align-items: center; gap: 3px; min-width: 0 }
	.n { font: var(--font-data); background: var(--color-raised); border-radius: var(--radius-sm); min-width: 20px; padding: 0 4px; text-align: center }
	footer { display: flex; flex-wrap: wrap; gap: 2px 12px; align-items: center }
	.flag { color: var(--color-primary); font-weight: 700 }
	@container (max-width: 400px) {
		.row { grid-template-columns: minmax(0, 1fr) }
		.n { min-width: 16px; padding: 0 2px }
		dt { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%) }
		.no { display: none }
	}
	@container (max-width: 250px) {
		dt { position: static; width: auto; height: auto; clip-path: none }
		header { flex-wrap: wrap; row-gap: 2px }
		.who { flex: 1 1 60% }
		.grow { display: none }
		.pts { margin-left: auto }
		.row { gap: 2px }
		ul { justify-content: space-between; gap: 2px }
		li { flex-direction: column; gap: 1px }
		.n { background: none; padding: 0; min-width: 0 }
		.pts { font-size: 16px }
	}
</style>
