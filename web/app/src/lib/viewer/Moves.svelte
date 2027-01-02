<script lang="ts">
	import type { Catalog, GameSeat, Move } from "@facetline/client";
	import type { ViewerState } from "@facetline/viewer";
	import { expectedPlace, summarize } from "@facetline/viewer";
	import { decimal, percent, seconds } from "#lib/format.ts";
	import { page } from "$app/state";
	import Icon from "#lib/ui/Icon.svelte";
	import Act from "./Act.svelte";
	import Pip from "./Pip.svelte";
	import { moveSummary } from "./moves.ts";
	import { text } from "./words.ts";

	let { st, catalog, players, named, onseek }: {
		st: ViewerState;
		catalog: Catalog | null;
		players: GameSeat[];
		named: boolean;
		onseek: (at: number) => void;
	} = $props();
	const lang = $derived(page.data.lang);
	const replay = $derived(st.replay);
	const selected = $derived(st.marked ? st.marked.rev : st.mode === "replay" ? null : st.at);
	const who = (seat: number): string => (named ? players[seat]?.bot?.name : undefined) ?? text.now.seat(seat + 1);

	let list = $state<HTMLDivElement>();
	// Centres the marked row in the list, and scrolls nothing else.
	$effect(() => {
		const rev = selected;
		void st.rows.length;
		if (!list || rev === null) return;
		const row = list.querySelector<HTMLElement>(`[data-rev="${rev}"]`);
		if (!row) return;
		const box = list.getBoundingClientRect(), at = row.getBoundingClientRect();
		list.scrollTop += at.top - box.top - (box.height - at.height) / 2;
	});
	const candidate = (move: Move) => (replay && shownReport ? moveSummary(move, replay.position(st.at).observation, shownReport.seat) : null);
	const shownReport = $derived(st.marked && replay ? replay.report(st.at) : undefined);
</script>

<div class="moves">
	<h2><Icon name="moves" size={20} />{text.now.moves}</h2>
	<div class="list scroll" bind:this={list} role="region" aria-label={text.now.movesList} tabindex="-1">
		{#if st.rows.length === 0}
			<p class="muted pad">{st.position ? text.now.noMoves : text.now.loading}</p>
		{:else}
			<table class="table">
				<thead><tr><th class="num">{text.now.num}</th><th>{text.now.by}</th><th>{text.now.action}</th><th class="num">{text.now.time}</th></tr></thead>
				<tbody>
					{#each st.rows as row (row.rev)}
						<tr data-rev={row.rev} class={[row.rev === selected && "on", row.kind !== "decision" && "quiet"]} onclick={() => onseek(row.rev - 1)}>
							<td class="num">
								<button type="button" class="pick" aria-current={row.rev === selected ? "step" : undefined} onclick={(e) => { e.stopPropagation(); onseek(row.rev - 1); }}>
									{row.decision ?? "·"}<span class="sr">{row.decision === null ? text.now.automatic : ""}</span>
								</button>
							</td>
							<td><span class="who"><Pip seat={row.seat} /><span class="clip name">{who(row.seat)}</span></span></td>
							<td>
								<Act parts={summarize(row, replay ? replay.revealed(row, st.view) : null)} {catalog} />
								{#if row.kind === "forced"}<span class="badge">{text.now.auto}</span>{/if}
								{#if row.standin}<span class="badge">{text.now.standin}</span>{/if}
								{#if replay?.report(row.rev - 1)}<span class="badge" title={text.now.selfReported}>R</span>{/if}
							</td>
							<td class="num nowrap">{row.kind === "decision" && !row.standin ? seconds(lang, row.elapsed_ms) : "–"}</td>
						</tr>
						{#if row.rev === selected && shownReport && replay}
							<tr class="detail"><td colspan="4">
								<p class="caption">{text.now.selfReported} · {text.now.reportFrom(shownReport.seat + 1)}</p>
								{#if shownReport.placement_probabilities}
									{#if replay.seats === 2}
										<p class="chips">{#each shownReport.placement_probabilities as places, seat (seat)}<span class="badge"><Pip {seat} size={10} />{who(seat)} {percent(lang, places[0]!, 1, 0)}</span>{/each}</p>
									{:else}
										<table class="table forecast"><thead><tr><th>{text.now.by}</th>{#each shownReport.placement_probabilities as _, i (i)}<th class="num">{text.now.place(i + 1)}</th>{/each}<th class="num">{text.now.expected}</th></tr></thead>
											<tbody>{#each shownReport.placement_probabilities as places, seat (seat)}
												<tr><td><span class="who"><Pip {seat} size={10} /><span class="clip">{who(seat)}</span></span></td>{#each places as p, i (i)}<td class="num">{percent(lang, p, 1, 0)}</td>{/each}<td class="num"><b>{decimal(lang, expectedPlace(places), 2)}</b></td></tr>
											{/each}</tbody>
										</table>
									{/if}
								{/if}
								{#if shownReport.candidates?.length}
									<table class="table cands"><thead><tr><th>{text.now.candidates}</th><th class="num">{text.now.value}</th><th class="num">{text.now.visits}</th></tr></thead>
										<tbody>{#each shownReport.candidates as c, i (i)}
											{const s = $derived(candidate(c.move))}
											<tr><td>{#if s}<Act parts={[s]} {catalog} />{:else}{JSON.stringify(c.move)}{/if}</td><td class="num">{c.value ?? "–"}</td><td class="num">{c.visits ?? "–"}</td></tr>
										{/each}</tbody>
									</table>
								{/if}
								{#if shownReport.nodes !== undefined}<p class="caption">{text.now.nodes}: {shownReport.nodes}</p>{/if}
								{#if shownReport.note}<p class="note">{text.now.note}: {shownReport.note}</p>{/if}
							</td></tr>
						{/if}
					{/each}
				</tbody>
			</table>
		{/if}
	</div>
</div>

<style>
	.moves { container-type: inline-size; display: grid; grid-template-rows: auto minmax(0, 1fr); gap: 8px; min-height: 0; height: 100% }
	h2 { display: flex; gap: 8px; align-items: center; font-size: 19px; padding: 2px 4px 6px }
	h2 :global(svg) { color: var(--color-primary) }
	.list { overflow: auto; min-height: 0; max-height: 100%; position: relative }
	.pad { padding: 16px 0 }
	table { table-layout: auto }
	thead th { position: sticky; top: 0; background: var(--color-raised); z-index: 1 }
	td { height: 44px !important }
	tr { cursor: pointer }
	.nowrap { white-space: nowrap }
	tr.on { background: var(--color-selected) }
	tr.on td:first-child { box-shadow: inset 3px 0 var(--color-primary) }
	tr.quiet td { color: var(--color-secondary) }
	.pick { min-width: 36px; min-height: 32px; font: inherit; color: inherit; font-variant-numeric: tabular-nums }
	.who { display: inline-flex; align-items: center; gap: 8px; max-width: 14ch }
	@container (max-width: 420px) {
		.who { max-width: 10ch; gap: 5px }
		.pick { min-width: 24px }
		td, th { padding-inline: 4px !important }
		.forecast .who { max-width: 7ch }
		.forecast th:last-child { white-space: normal }
	}
	.detail { cursor: default; background: var(--color-selected) }
	.detail td { height: auto !important; padding: 8px 12px 12px; display: table-cell }
	.chips { display: flex; flex-wrap: wrap; gap: 6px; margin: 6px 0 }
	.cands, .forecast { margin: 6px 0 }
	.cands td, .forecast td { height: 32px !important }
	.forecast :is(td, th) { padding-inline: 4px !important }
	.note { margin-top: 6px; overflow-wrap: anywhere }
</style>
