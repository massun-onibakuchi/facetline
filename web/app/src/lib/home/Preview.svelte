<script lang="ts">
	import { page } from "$app/state";
	import { words } from "#lib/text.ts";
	import Act from "#lib/viewer/Act.svelte";
	import Pip from "#lib/viewer/Pip.svelte";
	import Seat from "#lib/viewer/Seat.svelte";
	import { summarize } from "@facetline/viewer";
	import type { Deciding } from "./deciding.ts";
	import Points from "./Points.svelte";

	/** A look into a finished game. The whole of it is one link; what is drawn inside is for the eye only. */
	let { game }: { game: Deciding } = $props();
	const text = words(
		{ replay: "Replay", at: (d: number, of: number) => `Decision ${d} of ${of}`, points: "Points", moves: "Moves", open: (id: number, d: number) => `Open the replay of game ${id} at decision ${d}` },
		{ replay: "リプレイ", at: (d: number, of: number) => `判断 ${d} / ${of}`, points: "得点", moves: "手の一覧", open: (id: number, d: number) => `対局 ${id} のリプレイを判断 ${d} から開く` },
	);
	const top = $derived(game.seats === 4 ? [0, 1] : [0]);
	const bottom = $derived(Array.from({ length: game.seats - top.length }, (_, i) => i + top.length));
	const o = $derived(game.position.observation);

	let host = $state<HTMLDivElement>();
	$effect(() => {
		if (!host) return;
		const el = host, lang = page.data.lang, { catalog } = game, observation = o;
		let remove: (() => void) | undefined, gone = false;
		void import("@facetline/table/still").then(({ drawStill }) => { if (!gone) remove = drawStill(el, catalog, lang, { observation }); });
		return () => { gone = true; remove?.(); };
	});
</script>

{#snippet seat(i: number)}
	<Seat seat={i} player={o.players[i]!} info={game.players[i]} named toMove={o.to_move === i} bank={game.position.clocks.remaining_ms[i] ?? null} reason={null} standin={false} />
{/snippet}

<div class="shot">
	<a href="/games/{game.id}?d={game.decision}" aria-label={text.now.open(game.id, game.decision)}></a>
	<div class="head"><b>{text.now.replay} #{game.id}</b><span>{game.seats}P</span><span class="num">{text.now.at(game.decision, game.decisions - 1)}</span>
		<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 12h16m-7-7 7 7-7 7" /></svg></div>
	<div class="body" inert aria-hidden="true">
		<div class="play">
			<div class={["seats", top.length === 1 && "one"]}>{#each top as i (i)}{@render seat(i)}{/each}</div>
			<div class="table"><div class="host" bind:this={host}></div></div>
			<div class={["seats", bottom.length === 1 && "one"]}>{#each bottom as i (i)}{@render seat(i)}{/each}</div>
		</div>
		<div class="rail">
			<section><h3>{text.now.points}</h3><Points points={game.points} rev={game.rev} /></section>
			<section class="moves"><h3>{text.now.moves}</h3>
				<ol>{#each game.rows as row (row.rev)}
					<li class={[row.rev === game.rev && "on", Math.abs(row.rev - game.rev) > 2 && "far"]}><span class="num">{row.decision ?? "·"}</span><Pip seat={row.seat} /><span class="clip">{game.players[row.seat]?.bot?.name}</span><Act parts={summarize(row)} catalog={game.catalog} /></li>
				{/each}</ol>
			</section>
		</div>
	</div>
</div>

<style>
	.shot { position: relative; max-width: 1080px; margin: 0 auto 46px; border: 1px solid var(--color-divider); border-radius: var(--radius-lg); background: var(--color-surface); overflow: hidden; text-align: left }
	.shot:hover { border-color: var(--color-outline) }
	.shot > a { position: absolute; inset: 0; z-index: 2; border-radius: var(--radius-lg) }
	.shot > a:focus-visible { outline-offset: -3px }
	.head { display: flex; align-items: center; gap: 16px; padding: 12px 18px; border-bottom: 1px solid var(--color-divider); font: var(--font-caption); color: var(--color-secondary) }
	.head b { font: var(--font-label); color: var(--color-text); margin-right: auto }
	.head svg { width: 20px; height: 20px; fill: none; stroke: currentColor; stroke-width: 1.8; stroke-linecap: round; stroke-linejoin: round }
	.body { display: grid; grid-template-columns: minmax(0, 63fr) minmax(0, 37fr); gap: 12px; padding: 12px }
	.play { display: grid; gap: 8px; align-content: start; min-width: 0 }
	.seats { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px }
	.seats.one > :global(*) { grid-column: 1 / -1; width: calc(50% - 4px); justify-self: center }
	/* The table's own drawing, laid back so that it reads as a table. */
	.table { height: 440px; border-radius: var(--radius-lg); overflow: hidden; background: radial-gradient(ellipse at 50% 30%, #33241b, #120d0b 75%); perspective: 1100px }
	.host { height: 100%; transform: rotateX(20deg) }
	.host :global(.fl-board[data-visual]) { background: none }
	.host :global(.fl-table) { width: min(96cqw, 100cqh * 1.42) !important; aspect-ratio: 1.42 !important; box-shadow: inset 0 0 40px rgb(0 0 0 / .55), 0 18px 30px rgb(0 0 0 / .6) !important }
	.host :global(.fl-coin) { box-shadow: 0 3px 0 rgb(0 0 0 / .45), 0 3px 0 1px var(--color-table-ivory), 0 7px 0 rgb(0 0 0 / .5), 0 12px 14px rgb(0 0 0 / .5) !important }
	.rail { display: grid; gap: 12px; align-content: start; min-width: 0; grid-template-rows: auto 1fr }
	.rail section { border: 1px solid var(--color-divider); border-radius: var(--radius-lg); padding: 12px }
	h3 { margin-bottom: 8px }
	li { display: grid; grid-template-columns: 26px 12px minmax(0, 1fr) auto; align-items: center; gap: 8px; min-height: 38px; border-top: 1px solid var(--color-divider); font: var(--font-data); font-size: 14px }
	li.on { background: var(--color-selected); box-shadow: inset 3px 0 var(--color-primary) }
	.moves { padding-inline: 8px }
	.moves h3 { padding-inline: 4px }
	@media (max-width: 960px) { .body { grid-template-columns: minmax(0, 1fr) } .rail section:first-child { display: none } }
	@media (max-width: 780px) {
		.shot { margin-bottom: 24px }
		.head { padding: 10px 12px; gap: 12px }
		.body { padding: 0; gap: 0 }
		.seats { display: none }
		.table { height: 76vw; border-radius: 0 }
		.rail section { border: 0; border-radius: 0; padding: 12px }
		.far { display: none }
	}
</style>
