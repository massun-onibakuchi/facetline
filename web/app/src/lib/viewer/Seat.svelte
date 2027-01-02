<script lang="ts">
	import type { EliminationReason, GameSeat, Player } from "@facetline/client";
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
			<a class="who clip" href="/bots/{bot.id}"><Emblem bot={bot} size={22} /><span class="clip">{bot.name}</span></a>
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
		{#if toMove}<strong class="flag">{text.now.toMove}</strong>{/if}
		{#if named && info?.placement}
			<span class="badge" title={text.now.ratingChange}>{text.now.place(info.placement)}{#if info.quick}<span class={info.quick.after >= info.quick.before ? "gain" : "loss"}>{signed(info.quick.after - info.quick.before)}</span>{/if}</span>
		{/if}
		<span>{player ? text.now.reserved(player.reserved.length) : text.now.reserved("–")}</span>
		<span>{player ? text.now.nobles(player.nobles.length) : text.now.nobles("–")}</span>
		{#if standin}<span class="badge">{text.now.standin}</span>{/if}
		{#if out}<span class="badge loss">{reason ? text.now.eliminated(reason) : text.now.out}</span>{/if}
	</footer>
</section>

<style>
	.seat { container-type: inline-size; background: var(--color-surface); border: 1px solid var(--color-divider); border-radius: var(--radius-lg); padding: 10px 12px; display: grid; grid-template-columns: minmax(0, 1fr); gap: 6px; align-content: start; min-width: 0 }
	.move { border-color: var(--color-primary); background: color-mix(in srgb, var(--color-selected) 40%, var(--color-surface)) }
	header, .who, footer { display: flex; align-items: center; gap: 8px; min-width: 0 }
	.who { font: var(--font-label) }
	a.who:hover span { text-decoration: underline }
	.grow { flex: 1 }
	.pts { font: var(--font-score); font-size: 19px; white-space: nowrap }
	.clock { font: var(--font-data); color: var(--color-secondary); background: var(--color-background); border-radius: var(--radius-sm); padding: 2px 6px; white-space: nowrap }
	dl { display: grid; gap: 4px }
	.row { display: grid; grid-template-columns: 72px minmax(0, 1fr); align-items: center; gap: 4px }
	dt { font: var(--font-caption); color: var(--color-muted) }
	ul { display: grid; grid-template-columns: repeat(6, minmax(0, 1fr)) }
	li { display: inline-flex; align-items: center; gap: 3px }
	.n { font: var(--font-data) }
	footer { flex-wrap: wrap; gap: 2px 10px; min-height: 21px }
	.flag { color: var(--color-primary); font-weight: 700 }
	.out .who { color: var(--color-muted) }
	@media (max-width: 767px) { .seat { padding: 8px 6px } }
	@container (max-width: 350px) {
		.row { grid-template-columns: minmax(0, 1fr) }
		dt { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%) }
		.no { display: none }
	}
	@container (max-width: 260px) {
		header { flex-wrap: wrap; gap: 4px 6px; min-height: 50px }
		.who { flex: 1 1 calc(100% - 22px) }
		.grow { display: none }
		.clock { margin-left: auto; font-size: 13px }
		.badge.loss { white-space: normal; overflow-wrap: anywhere; color: var(--color-negative) }
		li { flex-direction: column; gap: 0 }
		li :global(svg) { width: 18px; height: 18px }
		.n { font-size: 14px }
		.pts { font-size: 17px }
		footer { gap: 2px 6px; font-size: 12px; min-height: 42px; align-content: start }
	}
</style>
