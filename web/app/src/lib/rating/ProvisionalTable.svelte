<script lang="ts">
	import { page } from "$app/state";
	import { integer } from "#lib/format.ts";
	import { words } from "#lib/text.ts";
	import BotName from "./BotName.svelte";
	import type { ProvisionalRow } from "./types.ts";
	import { unmet } from "./unmet.ts";
	import { vocab } from "./vocab.ts";

	/** Bots that do not meet the listing conditions yet, by quick rating and without a rank. */
	let { rows }: { rows: ProvisionalRow[] } = $props();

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
				<th scope="col" class="num">{text.now.games}</th>
				<th scope="col">{text.now.why}</th>
			</tr>
		</thead>
		<tbody>
			{#each rows as row (row.bot.id)}
				<tr id="bot-{row.bot.id}">
					<td class="c-bot"><BotName bot={row.bot} /></td>
					<td class="num">
						<strong class="rating">{integer(lang, row.quick.rating)}{#if row.quick.provisional}<span class="q" aria-hidden="true">?</span>{/if}</strong>
						<span class="pm secondary">{text.now.pm} {integer(lang, 2 * row.quick.sigma)}</span>
						{#if row.quick.provisional}<span class="sr">{vocab.now.provisional}</span>{/if}
					</td>
					<td class="num">{integer(lang, row.games)}</td>
					<td class="why secondary">{reasons(row).join(" · ")}</td>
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
	.why { font: var(--font-caption) }
	tr:target { background: var(--color-selected) }
	@media (max-width: 767px) { .provisional { min-width: 0 } .why { display: none } th:last-child { display: none } }
</style>
