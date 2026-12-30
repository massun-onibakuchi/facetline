<script lang="ts">
	import { page } from "$app/state";
	import { integer } from "#lib/format.ts";
	import { words } from "#lib/text.ts";
	import BotName from "./BotName.svelte";
	import Explain from "./Explain.svelte";
	import RangeMark from "./RangeMark.svelte";
	import type { HouseRow } from "./types.ts";
	import { vocab } from "./vocab.ts";

	/** The operator's bots with their official rating and interval, without rank. */
	let { rows, compare }: { rows: HouseRow[]; compare: (id: number) => { href: string; on: boolean; blocked: boolean } } = $props();

	const text = words(
		{ list: "House bots", bot: "Bot", policy: "Policy", anchor: "Anchor, pinned at 1500", none: "No official rating yet", add: "Add to the chart", remove: "Remove from the chart", full: "The chart is full: remove a bot first", noRank: "House bots have no rank" },
		{ list: "ハウスbot", bot: "bot", policy: "方策", anchor: "基準（1500に固定）", none: "公式レートはまだありません", add: "グラフに追加", remove: "グラフから外す", full: "グラフがいっぱいです。先に1つ外してください", noRank: "ハウスbotに順位はありません" },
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
				<th scope="col" class="num">{vocab.now.quickRating}</th>
				<th scope="col" class="c-compare"></th>
			</tr>
		</thead>
		<tbody>
			{#each rows as row (row.bot.id)}
				<tr id="bot-{row.bot.id}">
					<td class="c-bot">
						<BotName bot={row.bot} owner={false} />
						<span class="caption policy">{text.now.policy} {row.policy}{#if row.anchor} · <span class="anchor">{text.now.anchor}</span>{/if}</span>
					</td>
					{#if row.official}
						<td class="num"><strong class="rating">{integer(lang, row.official.rating)}</strong></td>
						<td class="opt"><RangeMark rating={row.official.rating} low={row.official.low} high={row.official.high} {domain} /></td>
					{:else}
						<td class="num muted">–</td>
						<td class="opt caption">{text.now.none}</td>
					{/if}
					<td class="num secondary">{integer(lang, row.quick.rating)}{#if row.quick.provisional}<span class="muted" aria-hidden="true">?</span>{/if}</td>
					<td class="c-compare" data-sveltekit-reset="false">
						{#if row.official}
							{#if compare(row.bot.id).blocked}
								<span class="button quiet" aria-disabled="true" title={text.now.full}>{text.now.add}</span>
							{:else}
								<a class="button quiet" href={compare(row.bot.id).href}>{compare(row.bot.id).on ? text.now.remove : text.now.add}</a>
							{/if}
						{/if}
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
	.button[aria-disabled="true"] { opacity: .5; cursor: default }
	tr:target { background: var(--color-selected) }
	@media (max-width: 767px) { .house { min-width: 0 } .opt { display: none } .c-compare { display: none } th:last-child { display: none } }
</style>
