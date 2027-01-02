<script lang="ts">
	import { page } from "$app/state";
	import { integer } from "#lib/format.ts";
	import { words } from "#lib/text.ts";
	import BotName from "./BotName.svelte";
	import CompareLink, { type Comparison } from "./CompareLink.svelte";
	import type { ProvisionalRow } from "./types.ts";
	import { unmet } from "./unmet.ts";
	import { vocab } from "./vocab.ts";

	/** Bots that do not meet the listing conditions yet, by quick rating and without a rank. */
	let { rows, compare }: { rows: ProvisionalRow[]; compare: (id: number) => Comparison } = $props();

	const text = words(
		{ list: "Provisional bots", bot: "Bot / Owner", games: "Games", why: "Not listed yet", pm: "±2σ", },
		{ list: "暫定のbot", bot: "bot / オーナー", games: "対局数", why: "未掲載の理由", pm: "±2σ", },
	);
	const lang = $derived(page.data.lang);
	const reasons = (row: ProvisionalRow) => row.unmet.map((u) => unmet.now[u]);
</script>

<div class="scroll">
	<table class="table provisional">
		<caption class="sr">{text.now.list}</caption>
		<thead>
			<tr>
				<th scope="col" class="c-bot">{text.now.bot}</th>
				<th scope="col" class="num">{vocab.now.quickRating}</th>
				<th scope="col" class="num games">{text.now.games}</th>
				<th scope="col" class="why">{text.now.why}</th>
				<th scope="col" class="c-compare"></th>
			</tr>
		</thead>
		<tbody>
			{#each rows as row (row.bot.id)}
				<tr id="bot-{row.bot.id}">
					<td class="c-bot"><BotName bot={row.bot} /></td>
					<td class="num">
						<strong class="rating">{integer(lang, row.quick.rating)}{#if row.quick.provisional}<span class="q" aria-hidden="true">?</span>{/if}</strong>
						<span class="pm secondary"><span class="played">{vocab.now.games(row.games)} ·{" "}</span>{text.now.pm} {integer(lang, 2 * row.quick.sigma)}</span>
						{#if row.quick.provisional}<span class="sr">{vocab.now.provisional}</span>{/if}
					</td>
					<td class="num games">{integer(lang, row.games)}</td>
					<td class="why secondary">{reasons(row).join(" · ")}</td>
					<td class="c-compare" data-sveltekit-reset="false"><CompareLink to={compare(row.bot.id)} quiet compact /></td>
				</tr>
			{/each}
		</tbody>
	</table>
</div>

<style>
	.provisional { min-width: 640px }
	.c-bot { min-width: 220px }
	.rating { font: var(--font-rating); font-size: 20px; margin-right: 8px }
	.q { color: var(--color-muted); margin-left: 2px }
	.pm { font: var(--font-caption); white-space: nowrap }
	.played { display: none }
	td.why { font: var(--font-caption) }
	.c-compare { text-align: right; white-space: nowrap }
	tr:target { background: var(--color-selected) }
	@media (max-width: 767px) { .provisional, .c-bot { min-width: 0 } td.c-bot { width: 100%; max-width: 0 } .why, .games { display: none } .pm { display: block } .played { display: inline } .c-compare { padding-inline: 0 } .rating { margin-right: 0 } }
</style>
