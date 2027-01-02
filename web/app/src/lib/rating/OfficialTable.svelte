<script lang="ts">
	import type { StandingRow } from "@facetline/client";
	import { page } from "$app/state";
	import Bars from "#lib/charts/Bars.svelte";
	import { integer, percent } from "#lib/format.ts";
	import { words } from "#lib/text.ts";
	import When from "#lib/ui/When.svelte";
	import BotName from "./BotName.svelte";
	import Explain from "./Explain.svelte";
	import PlacementStrip from "./PlacementStrip.svelte";
	import RangeMark from "./RangeMark.svelte";
	import { vocab } from "./vocab.ts";

	/** The bots of an official ranking, one row each, with the details of a row opening below it. House bots have no rank. */
	let { rows, domain, seats, open, toggle, compare }: {
		rows: StandingRow[];
		domain: { min: number; max: number };
		seats: number;
		open: number[];
		toggle: (id: number) => void;
		compare: (id: number) => { href: string; on: boolean; blocked: boolean };
	} = $props();

	const text = words(
		{
			rank: "Rank", unranked: "Unranked", bot: "Bot / Owner", games: "Games", placement: "Placement", last: "Last played", details: (name: string) => `Details of ${name}`,
			list: "Official standings", split: "Games by opponent", withHouse: "With house bots", withGeneral: "With general bots", owners: (n: number) => `against bots of ${n} ${n === 1 ? "owner" : "owners"}`,
			add: "Add to the chart", remove: "Remove from the chart", full: "The chart is full: remove a bot first", profile: "Open profile", never: "–",
			of: (n: number, all: number) => `${n} of ${all}`,
		},
		{
			rank: "順位", unranked: "順位なし", bot: "bot / オーナー", games: "対局数", placement: "順位の分布", last: "最終対局", details: (name: string) => `${name}の詳細`,
			list: "公式ランキング", split: "相手の区分ごとの対局", withHouse: "ハウスbotとの対局", withGeneral: "一般のbotとの対局", owners: (n: number) => `${n}人のオーナーのbotが相手`,
			add: "グラフに追加", remove: "グラフから外す", full: "グラフがいっぱいです。先に1つ外してください", profile: "プロフィールを開く", never: "–",
			of: (n: number, all: number) => `${all}局中${n}局`,
		},
	);
	const lang = $derived(page.data.lang);
	const places = ({ official }: StandingRow) => (official.rank === null ? "–" : `${official.rank_low} – ${official.rank_high}`);
	const strips = $derived(Array.from({ length: seats }, (_, i) => vocab.now.place(i + 1)).join(" / "));
</script>

<div class="ranking">
	<table class="table standings">
		<caption class="sr">{text.now.list}</caption>
		<thead>
			<tr>
				<th scope="col" class="c-rank">{text.now.rank}</th>
				<th scope="col" class="c-bot">{text.now.bot}</th>
				<th scope="col" class="num c-rating">{vocab.now.rating}</th>
				<th scope="col" class="estimate">{vocab.now.range} <Explain label={vocab.now.range}>{vocab.now.rangeHelp}</Explain></th>
				<th scope="col" class="num estimate">{vocab.now.rankRange}</th>
				<th scope="col" class="num games">{text.now.games}</th>
				<th scope="col" class="placement">{text.now.placement} ({strips})</th>
				<th scope="col" class="num extra">{vocab.now.dropout}</th>
				<th scope="col" class="extra">{text.now.last}</th>
				<th scope="col" class="c-open"></th>
			</tr>
		</thead>
		<tbody>
			{#each rows as row (row.bot.id)}
				<tr id="bot-{row.bot.id}" class={["row", open.includes(row.bot.id) && "expanded"]}>
					<td class="c-rank num">{#if row.official.rank === null}<span class="muted" aria-hidden="true">–</span><span class="sr">{text.now.unranked}</span>{:else}<strong>{row.official.rank}</strong>{/if}</td>
					<td class="c-bot"><BotName bot={row.bot} owner={row.bot.kind !== "house"} /></td>
					<td class="c-rating num"><strong class="rating">{integer(lang, row.official.rating)}</strong></td>
					<td class="estimate"><RangeMark rating={row.official.rating} low={row.official.low} high={row.official.high} {domain} /></td>
					<td class="num estimate">{places(row)}</td>
					<td class="num games">{integer(lang, row.games)}</td>
					<td class="placement"><PlacementStrip credits={row.placement_credits} label={text.now.placement} /></td>
					<td class="num extra">{percent(lang, row.eliminations, row.games)}</td>
					<td class="extra secondary">{#if row.last_played_at}<When at={row.last_played_at} as="date" />{:else}{text.now.never}{/if}</td>
					<td class="c-open">
						<button type="button" class="chevron" aria-expanded={open.includes(row.bot.id)} aria-controls="detail-{row.bot.id}" aria-label={text.now.details(row.bot.name)} onclick={() => toggle(row.bot.id)}>
							<svg width="16" height="16" viewBox="0 0 16 16" aria-hidden="true"><path d="M3 6l5 5 5-5" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" /></svg>
						</button>
					</td>
				</tr>
				{#if open.includes(row.bot.id)}
					<tr class="detail" id="detail-{row.bot.id}">
						<td colspan="10">
							<div class="panelrow">
								<dl class="facts">
									<div class="estimate"><dt>{vocab.now.range}</dt><dd><RangeMark rating={row.official.rating} low={row.official.low} high={row.official.high} {domain} /></dd></div>
									<div class="estimate"><dt>{vocab.now.rankRange}</dt><dd class="num">{places(row)}</dd></div>
									<div class="games"><dt>{text.now.games}</dt><dd class="num">{integer(lang, row.games)}</dd></div>
									<div class="placement"><dt>{text.now.placement} ({strips})</dt><dd><PlacementStrip credits={row.placement_credits} label={text.now.placement} /></dd></div>
									<div class="extra"><dt>{vocab.now.dropout}</dt><dd class="num">{percent(lang, row.eliminations, row.games)} · {text.now.of(row.eliminations, row.games)}</dd></div>
									<div class="extra"><dt>{text.now.last}</dt><dd>{#if row.last_played_at}<When at={row.last_played_at} as="date" />{:else}{text.now.never}{/if}</dd></div>
								</dl>
								<div class="split">
									<h3>{text.now.split}</h3>
									<Bars
										label={text.now.split} max={row.games}
										bars={[
											{ label: text.now.withHouse, value: row.house_games, text: `${percent(lang, row.house_games, row.games)} · ${vocab.now.games(row.house_games)}` },
											{ label: text.now.withGeneral, value: row.general_games, text: `${percent(lang, row.general_games, row.games)} · ${vocab.now.games(row.general_games)}`, color: "var(--color-series-two)" },
										]}
									/>
									<p class="caption">{text.now.owners(row.general_owners)}</p>
								</div>
								<div class="actions" data-sveltekit-reset="false">
									{#if compare(row.bot.id).blocked}
										<span class="button" aria-disabled="true" title={text.now.full}>{text.now.add}</span>
									{:else}
										<a class="button" href={compare(row.bot.id).href}>{compare(row.bot.id).on ? text.now.remove : text.now.add}</a>
									{/if}
									<a class="button quiet" href="/bots/{row.bot.id}">{text.now.profile}</a>
								</div>
							</div>
						</td>
					</tr>
				{/if}
			{/each}
		</tbody>
	</table>
</div>

<style>
	.ranking { container-type: inline-size }
	td.c-bot { max-width: 0 }
	th.c-rank, td.c-rank { width: 64px; padding-left: 4px }
	td.c-rank strong { font-size: 18px }
	.c-bot :global(.owner) { max-width: 100% }
	.c-rating { width: 124px }
	.rating { font: var(--font-rating); font-size: 22px }
	th.estimate { width: 276px }
	th.estimate.num { width: 132px }
	th.games { width: 96px }
	th.placement { width: 288px; white-space: normal }
	th.extra { width: 136px }
	th.extra.num { width: 96px }
	th.c-open, td.c-open { width: 48px; text-align: center; padding: 0 }
	.chevron { width: 44px; height: 44px; display: inline-flex; align-items: center; justify-content: center; color: var(--color-secondary); border-radius: var(--radius-md) }
	.chevron:hover { color: var(--color-text); background: var(--color-raised) }
	.chevron[aria-expanded="true"] svg { transform: rotate(180deg) }
	tr.row:target, tr.row:target + tr.detail { background: var(--color-selected) }
	tr.row { scroll-margin-top: 16px }
	tr.expanded td { border-bottom-color: transparent }
	.detail:hover { background: transparent }
	.detail > td { height: auto; padding: 4px 12px 20px }
	.panelrow { display: grid; grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr); gap: 16px 32px; align-items: start; padding: 12px 16px; background: var(--color-surface); border: 1px solid var(--color-divider); border-radius: var(--radius-lg) }
	.facts { display: none }
	.split h3 { margin-bottom: 4px }
	.actions { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; grid-column: 1 / -1 }
	.button[aria-disabled="true"] { opacity: .5; cursor: default }

	/* Move secondary columns into the expanded row as the table gets narrower. */
	@container (width < 1440px) {
		tr > .extra, .facts > div { display: none }
		.facts { display: grid; gap: 10px }
		.facts > div { grid-template-columns: minmax(0, 40%) minmax(0, 1fr); gap: 8px; align-items: center }
		.facts > .extra { display: grid }
		.facts dt { font: var(--font-caption); color: var(--color-muted) }
		.facts dd { font: var(--font-data); min-width: 0 }
	}
	@container (width < 1200px) {
		tr > .placement { display: none }
		.facts > .placement { display: grid }
	}
	@container (width < 944px) {
		tr > .estimate { display: none }
		.facts > .estimate { display: grid }
		.panelrow { grid-template-columns: minmax(0, 1fr) }
	}
	@container (width < 544px) {
		tr > .games { display: none }
		.facts > .games { display: grid }
		.standings :is(th, td):not(.c-open) { padding-inline: 4px }
		th.c-rank, td.c-rank { width: 44px }
		.standings th.c-bot { width: 100%; white-space: normal }
		.c-rating { width: 96px }
		.panelrow { padding: 12px }
		.facts :global(.mark) { display: flex; flex-direction: column; align-items: stretch; gap: 6px }
		.facts :global(.ends) { min-width: 0 }
		.facts :global(.track) { flex: none; max-width: none }
		.actions .button { white-space: normal }
	}
	@container (width < 400px) {
		.facts > div { grid-template-columns: minmax(0, 1fr); gap: 4px }
		.facts dd, .facts :global(.ends) { text-align: left }
		.c-bot :global(.bot) { gap: 4px }
	}
</style>
