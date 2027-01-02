<script lang="ts">
	import { page } from "$app/state";
	import { integer } from "#lib/format.ts";
	import { words } from "#lib/text.ts";
	import BotName from "./BotName.svelte";
	import CompareLink, { type Comparison } from "./CompareLink.svelte";
	import Explain from "./Explain.svelte";
	import RangeMark from "./RangeMark.svelte";
	import type { HouseRow } from "./types.ts";
	import { vocab } from "./vocab.ts";

	/** The operator's bots with their official rating and interval, without rank. */
	let { rows, compare }: { rows: HouseRow[]; compare: (id: number) => Comparison } = $props();

	const text = words(
		{ list: "House bots", bot: "Bot", policy: "Policy", anchor: "Anchor, pinned at 1500", none: "No official rating yet", noRank: "House bots have no rank" },
		{ list: "ハウスbot", bot: "bot", policy: "方策", anchor: "基準（1500に固定）", none: "公式レートはまだありません", noRank: "ハウスbotに順位はありません" },
	);
	const lang = $derived(page.data.lang);
	const rated = $derived(rows.flatMap((r) => (r.official ? [r.official.low, r.official.high] : [])));
	const domain = $derived(rated.length ? { min: Math.min(...rated), max: Math.max(...rated) } : { min: 0, max: 0 });
</script>

<div class="scroll">
	<table class="table house">
		<caption class="sr">{text.now.list}. {text.now.noRank}</caption>
		<thead>
			<tr>
				<th scope="col" class="c-bot">{text.now.bot}</th>
				<th scope="col" class="num">{vocab.now.rating}</th>
				<th scope="col" class="opt">{vocab.now.range} <Explain label={vocab.now.range}>{vocab.now.rangeHelp}</Explain></th>
				<th scope="col" class="num quick">{vocab.now.quickRating}</th>
				<th scope="col" class="c-compare"></th>
			</tr>
		</thead>
		<tbody>
			{#each rows as row (row.bot.id)}
				<tr id="bot-{row.bot.id}">
					<td class="c-bot">
						<BotName bot={row.bot} owner={false} />
						<span class="caption policy">{text.now.policy} {row.policy}{#if row.anchor} · <span class="anchor">{text.now.anchor}</span>{/if}</span>
						<span class="caption narrow">{vocab.now.quickRating} {integer(lang, row.quick.rating)}{row.quick.provisional ? "?" : ""}</span>
					</td>
					{#if row.official}
						<td class="num">
							<strong class="rating">{integer(lang, row.official.rating)}</strong>
							<span class="caption narrow"><span class="sr">{vocab.now.range}</span>{integer(lang, row.official.low)}–{integer(lang, row.official.high)}</span>
						</td>
						<td class="opt"><RangeMark rating={row.official.rating} low={row.official.low} high={row.official.high} {domain} /></td>
					{:else}
						<td class="num muted">–</td>
						<td class="opt caption">{text.now.none}</td>
					{/if}
					<td class="num secondary quick">{integer(lang, row.quick.rating)}{#if row.quick.provisional}<span class="muted" aria-hidden="true">?</span>{/if}</td>
					<td class="c-compare" data-sveltekit-reset="false">
						{#if row.official}<CompareLink to={compare(row.bot.id)} quiet compact />{/if}
					</td>
				</tr>
			{/each}
		</tbody>
	</table>
</div>

<style>
	.house { min-width: 760px }
	.c-bot { min-width: 240px }
	.c-bot :global(.bot) { display: flex }
	.policy { display: block; padding-left: 38px }
	.anchor { color: var(--color-secondary) }
	.rating { font: var(--font-rating); font-size: 22px }
	.c-compare { text-align: right; white-space: nowrap }
	tr:target { background: var(--color-selected) }
	.narrow { display: none }
	@media (max-width: 767px) {
		.house, .c-bot { min-width: 0 }
		.opt, .quick { display: none }
		.narrow { display: block }
		.c-bot { width: 100%; max-width: 0; overflow-wrap: anywhere }
		.policy { padding: 0 }
		.house :is(td, th) { padding-inline: 6px }
		.house .c-compare { padding: 0 }
	}
</style>
