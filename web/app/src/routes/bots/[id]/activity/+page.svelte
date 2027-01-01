<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { page } from "$app/state";
	import { DAY, dayKey, dayName, dayShort } from "#lib/charts/axis.ts";
	import ColumnChart, { type Column } from "#lib/charts/ColumnChart.svelte";
	import { integer } from "#lib/format.ts";
	import GamesTable from "#lib/rating/GamesTable.svelte";
	import Pager from "#lib/rating/Pager.svelte";
	import PeriodSwitch from "#lib/rating/PeriodSwitch.svelte";
	import { DAYS } from "#lib/rating/types.ts";
	import { joinTrail, withQuery } from "#lib/rating/url.ts";
	import { vocab } from "#lib/rating/vocab.ts";
	import { words } from "#lib/text.ts";
	import Notice from "#lib/ui/Notice.svelte";
	import When from "#lib/ui/When.svelte";

	let { data } = $props();
	const bot = $derived(data.profile.bot);

	const text = words(
		{
			title: "Activity", heading: "Match activity", perDay: "Games per day", perWeek: "Games per week", active: "Active days", total: "Completed games", last: "Last finished", never: "No game yet",
			loading: "Loading activity", loadingWhy: "The days are counted in your time zone.", week: (day: string) => `Week of ${day}`,
			coverage: (date: string) => `Games before ${date} are not recorded, which is not the same as no games.`, none: "No completed games in this period",
			noneWhy: "No valid ranked game finished in this window.", day: "Games of", label: (period: string) => `Completed games of ${bot.name}, ${period}`,
			selected: (name: string) => `Games of ${name}`, noDay: "Select a bar to list its games.", partial: "Partial intervals are marked with a dashed outline.",
		},
		{
			title: "アクティビティ", heading: "対局のアクティビティ", perDay: "日ごとの対局数", perWeek: "週ごとの対局数", active: "活動日数", total: "完了した対局", last: "最後の対局", never: "対局なし",
			loading: "アクティビティを読み込み中", loadingWhy: "日付はお使いのタイムゾーンで数えます。", week: (day: string) => `${day}の週`,
			coverage: (date: string) => `${date}より前の対局は記録されていません。これは対局が0件という意味ではありません。`, none: "この期間に完了した対局はありません",
			noneWhy: "この期間に終了した有効なランク対局がありません。", day: "対局", label: (period: string) => `${bot.name}の完了した対局（${period}）`,
			selected: (name: string) => `${name}の対局`, noDay: "棒を選ぶと、その期間の対局を一覧します。", partial: "途中の期間は破線の枠で示します。",
		},
	);
	const lang = $derived(page.data.lang);
	const here = (changes: Record<string, string | null>) => withQuery(page.url, changes, { period: "30d" });
	const periodName = $derived(vocab.now.periodName[data.period]);

	const a = $derived(data.activity);
	const tz = $derived(data.tz ?? "UTC");
	const weekly = $derived(data.period === "1y");
	const covered = $derived(a ? Date.parse(a.covered_from) : 0);
	const columns = $derived<Column[]>(!a ? [] : a.buckets.map((b) => {
		const from = Date.parse(b.from), to = Date.parse(b.to);
		const key = dayKey(from, tz);
		const name = weekly ? text.now.week(dayName(lang, from, tz)) : dayName(lang, from, tz);
		return { name, tick: dayShort(lang, from, tz), value: to <= covered ? null : b.games, partial: b.partial, selected: key === data.day, href: here({ day: key, after: null }) };
	}));
	const denominator = $derived(a ? Math.min(DAYS[data.period], Math.max(1, Math.ceil((Date.now() - covered) / DAY))) : 0);
	const unavailable = $derived(columns.some((c) => c.value === null) || (a !== null && covered > Date.now() - DAYS[data.period] * DAY));
	const chosenBucket = $derived(a?.buckets.find((b) => dayKey(Date.parse(b.from), tz) === data.day));
</script>

<svelte:head>
	<title>{bot.name} · {text.now.title} · {BRAND}</title>
</svelte:head>

<section class="activity" aria-labelledby="activity">
	<div class="head dense">
		<h2 id="activity">{text.now.heading}</h2>
		<PeriodSwitch value={data.period} href={(p) => here({ period: p, day: null, after: null })} />
		{#if a}<span class="range secondary">{dayShort(lang, Math.max(covered, Date.now() - DAYS[data.period] * DAY), tz)} – {dayShort(lang, Date.now(), tz)}</span>{/if}
	</div>

	{#if !a}
		<Notice title={text.now.loading}>{text.now.loadingWhy}</Notice>
	{:else}
		<div class="grid">
			<div class="plot">
				<h3>{weekly ? text.now.perWeek : text.now.perDay}</h3>
				<ColumnChart {columns} label={text.now.label(periodName)} count={(n) => vocab.now.games(n)} />
				<p class="caption">{text.now.partial}{#if unavailable}{" "}{text.now.coverage(dayShort(lang, covered, tz))}{/if}</p>
			</div>
			<dl class="totals">
				<div><dt>{text.now.active}</dt><dd class="num">{integer(lang, a.active_days)} / {integer(lang, denominator)}</dd></div>
				<div><dt>{text.now.total}</dt><dd class="num">{integer(lang, a.total_games)}</dd></div>
				<div><dt>{text.now.last}</dt><dd>{#if a.last_finished_at}<When at={a.last_finished_at} as="ago" />{:else}<span class="muted">{text.now.never}</span>{/if}</dd></div>
			</dl>
		</div>

		{#if a.total_games === 0}
			<Notice title={text.now.none}>{text.now.noneWhy}</Notice>
		{:else}
			<section class="day" aria-labelledby="day">
				{#if chosenBucket && data.games}
					<h2 id="day">{weekly ? text.now.week(dayName(lang, Date.parse(chosenBucket.from), tz)) : dayName(lang, Date.parse(chosenBucket.from), tz)}</h2>
					<GamesTable games={data.games.games} columns={["time", "game", "place", "opponents", "delta", "replay"]} caption={text.now.selected(dayName(lang, Date.parse(chosenBucket.from), tz))} />
					<Pager total={data.games.total} size={data.size} trail={data.trail} next={data.games.next} label={text.now.day} href={(t) => here({ after: joinTrail(t) })} />
				{:else}
					<p class="muted">{text.now.noDay}</p>
				{/if}
			</section>
		{/if}
	{/if}
</section>

<style>
	.head { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 24px; margin-bottom: 16px }
	.range { margin-left: 8px; font: var(--font-data) }
	.grid { display: grid; grid-template-columns: minmax(0, 1fr) 240px; gap: 24px 32px; align-items: start }
	.plot h3 { margin-bottom: 8px }
	.totals { border-left: 1px solid var(--color-divider); padding-left: 24px; display: grid }
	.totals div { padding: 12px 0; border-bottom: 1px solid var(--color-divider) }
	.totals div:last-child { border-bottom: 0 }
	dt { font: var(--font-label); font-weight: 500; color: var(--color-secondary) }
	dd { font: var(--font-h1); font-size: 32px; font-variant-numeric: tabular-nums; text-align: left }
	dd.num { text-align: left }
	.day { margin-top: 24px; padding-top: 16px; border-top: 1px solid var(--color-divider) }
	.day h2 { margin-bottom: 8px }
	@media (max-width: 1199px) { .grid { grid-template-columns: minmax(0, 1fr) } .totals { border-left: 0; padding-left: 0; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px } .totals div { border-bottom: 0 } dd { font-size: 24px } }
	@media (max-width: 767px) { .totals { grid-template-columns: 1fr 1fr } }
</style>
