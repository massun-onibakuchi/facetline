<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import type { BotRef } from "@facetline/client";
	import { goto } from "$app/navigation";
	import { navigating, page } from "$app/state";
	import { onDestroy, untrack } from "svelte";
	import LineChart, { type Line, type Point } from "#lib/charts/LineChart.svelte";
	import { SERIES } from "#lib/charts/marker.ts";
	import Marker from "#lib/charts/Marker.svelte";
	import { integer } from "#lib/format.ts";
	import HouseTable from "#lib/rating/HouseTable.svelte";
	import OfficialTable from "#lib/rating/OfficialTable.svelte";
	import Pager from "#lib/rating/Pager.svelte";
	import PeriodSwitch from "#lib/rating/PeriodSwitch.svelte";
	import QuickTable from "#lib/rating/QuickTable.svelte";
	import { type Changes, joinTrail, withQuery } from "#lib/rating/url.ts";
	import { vocab } from "#lib/rating/vocab.ts";
	import { words } from "#lib/text.ts";
	import Notice from "#lib/ui/Notice.svelte";
	import Search from "#lib/ui/Search.svelte";
	import Switch from "#lib/ui/Switch.svelte";
	import When from "#lib/ui/When.svelte";
	import type { Snapshot } from "./$types";

	let { data } = $props();

	const text = words(
		{
			title: "Standings", history: "Rating history", officialOnly: "Official ratings only", quickOnly: "Quick ratings", official: "Official", quick: "Quick", house: "House bots",
			search: "Bot or owner", searchLabel: "Search bots or owners", top: "Top bot per owner", ladder: "Ladder", view: "List",
			show: (name: string) => `Show the line of ${name}`, remove: (name: string) => `Remove ${name} from the chart`, reset: "Back to top 8",
			noHistory: "No official estimates in this period yet.", noHistoryWhy: "Official ratings are calculated from games in a rolling window; the chart fills as runs are published.",
			noQuick: "No bot on this list has played in this period", noQuickWhy: "The chart shows quick ratings from a bot's first ranked game on.",
			quickLabel: (ladder: string, period: string) => `Quick rating history, ${ladder}, ${period}`,
			label: (ladder: string, period: string) => `Official rating history, ${ladder}, ${period}`,
			asOf: "Official ranking as of", window: "games since", stale: "The latest official calculation is old; the ranking may lag behind recent games.",
			emptyTitle: "Nobody is ranked on this ladder yet", emptyWhy: "A bot is listed once it has enough games, including some against house and general bots. Every bot that has played is under Quick.",
			seeQuick: "See quick ratings", noMatch: "No bots match", noMatchWhy: "Nothing on this list fits the search.", clear: "Clear the search",
			noRun: "There is no official calculation on this ladder yet", noRunWhy: "The first one runs after the ladder has played its first games.",
			quickNone: "No bot has played on this ladder yet", quickNoneWhy: "A bot appears here after its first ranked game.", allListed: "No unlisted bots", allListedWhy: "Every bot that has played is on the official ranking.", all: "Show all bots", unlistedOnly: "Unlisted only", houseNone: "No house bots on this ladder",
			quickNote: "The latest estimate for every general bot, updated after each game, with its ±2σ uncertainty. “?” marks a provisional rating, one still too uncertain to rely on. Ranks come from official ratings.", ratingsHelp: "How the two ratings differ", houseNote: "House bots are the operator's own, with an official rating and interval but no rank.",
			description: (ladder: string, top: string) => `Official ${ladder} standings of the ${BRAND} Splendor AI league${top}.`,
			
		},
		{
			title: "ランキング", history: "レートの推移", officialOnly: "公式レートのみ", quickOnly: "速報レート", official: "公式", quick: "速報", house: "ハウスbot",
			search: "bot・オーナー", searchLabel: "botやオーナーを検索", top: "オーナー別の最上位", ladder: "対戦人数", view: "一覧",
			show: (name: string) => `${name}の線を表示`, remove: (name: string) => `${name}をグラフから外す`, reset: "上位8つに戻す",
			noHistory: "この期間の公式推定値はまだありません。", noHistoryWhy: "公式レートは直近の対局から計算されます。計算が公開されるとグラフが埋まります。",
			noQuick: "この一覧に、この期間に対局したbotはいません", noQuickWhy: "botがランク戦を終えると、最初の対局から速報レートの推移を表示します。",
			quickLabel: (ladder: string, period: string) => `速報レートの推移（${ladder}、${period}）`,
			label: (ladder: string, period: string) => `公式レートの推移（${ladder}、${period}）`,
			asOf: "公式順位の算出時刻", window: "以降の対局", stale: "公式レートの最新の計算が古くなっています。最近の対局が反映されていない可能性があります。",
			emptyTitle: "この部門にはまだ順位のあるbotがいません", emptyWhy: "対局数が十分で、ハウスbotと一般のbotの両方と対局したbotが掲載されます。対局したbotはすべて「速報」で確認できます。",
			seeQuick: "速報レートを見る", noMatch: "該当するbotがありません", noMatchWhy: "検索条件に合うbotはこの一覧にいません。", clear: "検索を解除",
			noRun: "この部門にはまだ公式レートの計算がありません", noRunWhy: "最初の対局が終わると、最初の計算が行われます。",
			quickNone: "この部門で対局したbotはまだいません", quickNoneWhy: "最初のランク戦を終えたbotから表示します。", allListed: "未掲載のbotはいません", allListedWhy: "対局したbotはすべて公式ランキングに載っています。", all: "すべてのbotを表示", unlistedOnly: "未掲載のみ", houseNone: "この部門にハウスbotはいません",
			quickNote: "対局ごとに更新する、一般のbotの最新の推定値です。±2σは不確かさ、「?」は値がまだ定まっていない暫定のレートを示します。順位は公式レートで決まります。", ratingsHelp: "2つのレートの違い", houseNote: "ハウスbotは運営のbotです。公式レートと区間を表示しますが、順位はありません。",
			description: (ladder: string, top: string) => `${BRAND}の${ladder}公式ランキング${top}。`,
			
		},
	);
	const lang = $derived(page.data.lang);
	const DEFAULTS = { period: "30d", tab: "official" };
	const here = (changes: Changes) => withQuery(page.url, changes, DEFAULTS);

	const ladderHref = (id: string) => {
		const to = new URL(page.url.href);
		to.pathname = `/standings/${id}`;
		return withQuery(to, { bot: null, after: null }, DEFAULTS);
	};
	const tabs = $derived([
		{ value: "official", label: text.now.official }, { value: "quick", label: text.now.quick }, { value: "house", label: text.now.house },
	] as const);

	const HOUR = 3_600_000, DAY = 24 * HOUR;
	/** Bots whose line is switched off in the legend. One that leaves the chart comes back switched on. */
	let hidden = $state<number[]>([]);
	const series = $derived((data.quickHistory ?? data.history)?.series ?? []);
	const flip = (id: number) => { hidden = hidden.includes(id) ? hidden.filter((x) => x !== id) : [...hidden, id]; };
	$effect(() => { const there = series.map((s) => s.bot.id); untrack(() => { if (hidden.some((id) => !there.includes(id))) hidden = hidden.filter((id) => there.includes(id)); }); });
	const identity = (bot: BotRef, i: number) => ({ id: bot.id, name: bot.name, color: SERIES[i]!, shape: i, hidden: hidden.includes(bot.id), quiet: bot.kind === "house" });
	const lines = $derived<Line[]>(data.quickHistory ? data.quickHistory.series.map((s, i) => {
		let before: number | undefined;
		const points: Point[] = s.points.map((p) => {
			const t = Date.parse(p.finished_at);
			const gap = before !== undefined && t - before > (data.window.to - data.window.from) / 4;
			before = t;
			return { t, y: p.rating, low: p.rating - 2 * p.sigma, high: p.rating + 2 * p.sigma, gap };
		});
		return { ...identity(s.bot, i), points };
	}) : (data.history?.series ?? []).map((s, i) => {
		let before: number | undefined;
		const points: Point[] = s.points.map((p) => {
			const t = Date.parse(p.as_of);
			const gap = before !== undefined && t - before > (data.window.to - before > 30 * DAY ? 36 * HOUR : data.period === "7d" ? 6 * HOUR : 18 * HOUR);
			before = t;
			return { t, y: p.rating, gap, note: p.rank === null ? undefined : `#${p.rank}` };
		});
		return { ...identity(s.bot, i), points };
	}));
	const describe = (_: Line, p: Point) => data.quickHistory ? `${integer(lang, p.y)} ± ${integer(lang, (p.high! - p.low!) / 2)}` : integer(lang, p.y);
	const drawn = $derived(lines.some((l) => l.points.length));
	// A history shorter than the period fills the chart instead of its last few pixels.
	const since = $derived(Math.max(data.window.from, Math.min(data.window.to - DAY, ...lines.flatMap((l) => l.points[0]?.t ?? []))));
	const chosen = $derived(data.bots.length ? data.bots : series.map((s) => s.bot.id));
	const compare = (id: number) => {
		const on = chosen.includes(id);
		const next = on ? chosen.filter((b) => b !== id) : [...chosen, id];
		return { href: here({ bot: next.map(String) }), on, blocked: on ? chosen.length <= 1 : chosen.length >= SERIES.length };
	};

	let open = $state<number[]>([]);
	const toggle = (id: number) => { open = open.includes(id) ? open.filter((x) => x !== id) : [...open, id]; };
	const ladderId = $derived(data.current.id);
	$effect(() => { void ladderId; untrack(() => { open = []; }); });

	export const snapshot: Snapshot<{ open: number[]; focus: string | null }> = {
		capture: () => ({ open, focus: document.activeElement?.closest("tr[id]")?.id ?? null }),
		restore: (saved) => {
			open = saved.open;
			if (saved.focus) requestAnimationFrame(() => document.getElementById(saved.focus!)?.querySelector("a")?.focus());
		},
	};

	let query = $state(untrack(() => data.q));
	let field = $state<HTMLInputElement>();
	$effect(() => { const q = data.q; if (document.activeElement !== field) query = q; });
	let timer: ReturnType<typeof setTimeout> | undefined;
	onDestroy(() => clearTimeout(timer));
	function typed() {
		clearTimeout(timer);
		timer = setTimeout(() => void goto(here({ q: query, after: null }), { replace: true, reset: false }), 300);
	}

	const ladder = $derived(vocab.now.ladder(data.current.seats));
	const periodName = $derived(vocab.now.periodName[data.period]);
	const run = $derived(data.current.run);
	/** House bots, which the API puts after the ranked ones, take their place by rating. */
	const listed = $derived([...(data.official?.rows ?? [])].sort((a, b) => b.official.rating - a.official.rating));
	const stale = $derived(run !== null && data.window.to - Date.parse(run.as_of) > 26 * HOUR);
	const best = $derived(data.official?.rows.find((r) => r.official.rank === 1));
	const description = $derived(text.now.description(ladder, best ? ` — ${best.bot.name} leads at ${integer(lang, best.official.rating)}` : ""));
	const busy = $derived(navigating.to !== null);
</script>

<svelte:head>
	<title>{text.now.title} {ladder} · {BRAND}</title>
	<meta name="description" content={description} />
	<meta property="og:title" content="{text.now.title} {ladder} · {BRAND}" />
	<meta property="og:description" content={description} />
	<meta property="og:type" content="website" />
</svelte:head>

<div class="page" aria-busy={busy}>
	<header class="top dense">
		<div class="heading">
			<h1>{text.now.title}</h1>
			<Switch label={text.now.ladder} options={data.ladders.map((l) => ({ value: l.id, label: vocab.now.ladder(l.seats) }))} value={data.current.id} href={ladderHref} />
		</div>
		<PeriodSwitch value={data.period} href={(p) => here({ period: p })} />
	</header>

	<section class="history" aria-labelledby="history">
		<div class="legendrow dense">
			<h2 id="history">{text.now.history}</h2>
			<span class="badge">{data.quickHistory ? text.now.quickOnly : text.now.officialOnly}</span>
			<ul class="legend" data-sveltekit-reset="false">
				{#each lines as line (line.id)}
					<li class={[line.hidden && "off"]}>
						<button type="button" class="name" aria-pressed={!line.hidden} aria-label={text.now.show(line.name)} title={line.name} onclick={() => flip(Number(line.id))}>
							<Marker shape={line.shape} color={line.color} /><span class="clip">{line.name}</span>
						</button>
						{#if lines.length > 1}<a class="x" href={here({ bot: chosen.filter((b) => b !== line.id).map(String) })} aria-label={text.now.remove(line.name)}>×</a>{/if}
					</li>
				{/each}
				{#if data.bots.length}<li><a class="link clip reset" href={here({ bot: null })}>{text.now.reset}</a></li>{/if}
			</ul>
		</div>
		{#if drawn}
			<LineChart {lines} from={since} to={data.window.to} label={(data.quickHistory ? text.now.quickLabel : text.now.label)(ladder, periodName)} {describe} grain={data.quickHistory ? (data.window.to - since) / 100 : 0} height={300} />
		{:else}
			<div class="blank"><Notice title={data.quickHistory ? text.now.noQuick : text.now.noHistory}>{data.quickHistory ? text.now.noQuickWhy : text.now.noHistoryWhy}</Notice></div>
		{/if}
	</section>

	<section class="list" aria-label={text.now.view}>
		<div class="controls dense">
			<Switch label={text.now.view} look="line" options={[...tabs]} value={data.tab} href={(t) => here({ tab: t, after: null })} />
			{#if data.tab !== "house"}
				<form class="search" role="search" method="get" onsubmit={(e) => { e.preventDefault(); clearTimeout(timer); void goto(here({ q: query, after: null }), { reset: false }); }}>
					<Search label={text.now.searchLabel} placeholder={text.now.search} name="q" bind:element={field} bind:value={query} oninput={typed} />
					{#if data.tab !== "official"}<input type="hidden" name="tab" value={data.tab} />{/if}
					{#if data.period !== "30d"}<input type="hidden" name="period" value={data.period} />{/if}
				</form>
			{/if}
			{#if data.tab === "official"}
				<label class="check">
					<input type="checkbox" checked={data.top} onchange={(e) => void goto(here({ top: e.currentTarget.checked ? "1" : null, after: null }), { reset: false })} />
					<span>{text.now.top}</span>
				</label>
			{:else if data.tab === "quick"}
				<label class="check">
					<input type="checkbox" checked={data.unlisted} onchange={(e) => void goto(here({ unlisted: e.currentTarget.checked ? "1" : null, after: null }), { reset: false })} />
					<span>{text.now.unlistedOnly}</span>
				</label>
			{/if}
		</div>

		<div class="body" data-sveltekit-reset="false">
			{#if data.tab === "official"}
				{#if !run}
					<Notice title={text.now.noRun}>{text.now.noRunWhy}</Notice>
				{:else}
					<p class="caption asof">
						{text.now.asOf} <When at={run.as_of} /> · <When at={run.window_start} as="date" /> {text.now.window}
					</p>
					{#if stale}<p class="stale" role="status">{text.now.stale}</p>{/if}
					{#if data.official?.domain}
						{#key data.current.id}
							<OfficialTable rows={listed} domain={data.official.domain} seats={data.current.seats} {open} {toggle} {compare} />
						{/key}
						<Pager total={data.official.total} size={data.size} trail={data.trail} next={data.official.next} label={text.now.official} href={(t) => here({ after: joinTrail(t) })} />
					{:else if data.q || (data.official && data.official.ranked > 0)}
						<Notice title={text.now.noMatch}>
							{text.now.noMatchWhy}
							{#snippet action()}<a class="button" href={here({ q: null, top: null, after: null })}>{text.now.clear}</a>{/snippet}
						</Notice>
					{:else}
						<Notice title={text.now.emptyTitle}>
							{text.now.emptyWhy}
							{#snippet action()}<a class="button" href={here({ tab: "quick", after: null })}>{text.now.seeQuick}</a>{/snippet}
						</Notice>
					{/if}
				{/if}
			{:else if data.tab === "quick" && data.quick}
				{#if data.quick.rows.length}
					<p class="caption asof">{text.now.quickNote} <a class="link" href="/docs/ratings#two">{text.now.ratingsHelp}</a></p>
					<QuickTable rows={data.quick.rows} {compare} />
					<Pager total={data.trail.length * data.size + data.quick.rows.length + (data.quick.next ? 1 : 0)} size={data.size} trail={data.trail} next={data.quick.next} label={text.now.quick} href={(t) => here({ after: joinTrail(t) })} />
				{:else if data.q}
					<Notice title={text.now.noMatch}>
						{text.now.noMatchWhy}
						{#snippet action()}<a class="button" href={here({ q: null, unlisted: null, after: null })}>{text.now.clear}</a>{/snippet}
					</Notice>
				{:else if data.unlisted}
					<Notice title={text.now.allListed}>
						{text.now.allListedWhy}
						{#snippet action()}<a class="button" href={here({ unlisted: null, after: null })}>{text.now.all}</a>{/snippet}
					</Notice>
				{:else}
					<Notice title={text.now.quickNone}>{text.now.quickNoneWhy}</Notice>
				{/if}
			{:else if data.house}
				{#if data.house.rows.length}
					<p class="caption asof">{text.now.houseNote}</p>
					<HouseTable rows={data.house.rows} {compare} />
				{:else}
					<Notice title={text.now.houseNone} />
				{/if}
			{/if}
		</div>
	</section>
</div>

<style>
	.page { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; padding-top: 16px }
	.page[aria-busy="true"] .body { opacity: .6; transition: opacity 120ms ease-out }
	.top { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 8px 16px; padding-bottom: 8px; border-bottom: 1px solid var(--color-divider) }
	.heading { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 24px }
	.legendrow { display: flex; flex-wrap: wrap; align-items: center; gap: 0 16px; margin-bottom: 8px }
	.legend { display: flex; flex-wrap: wrap; gap: 0 16px }
	.legend li { display: flex; align-items: center; min-width: 0 }
	.legend .name { display: flex; align-items: center; gap: 8px; min-width: 0; min-height: var(--control); font: var(--font-label); font-weight: 500 }
	.legend .name :global(svg) { flex: none }
	.legend .name:hover .clip { text-decoration: underline; text-underline-offset: 3px }
	.legend .off .name { opacity: .5 }
	.legend .off .clip { text-decoration: line-through }
	.x { display: inline-flex; flex: none; align-items: center; justify-content: center; width: 32px; height: var(--control); color: var(--color-muted); font-size: 18px }
	.x:hover { color: var(--color-text) }
	.reset { font: var(--font-label); font-weight: 500; line-height: var(--control) }
	.history { border-bottom: 1px solid var(--color-divider); padding-bottom: 16px }
	/* As high as the chart with its table closed, so that the tabs below stay in place. */
	.blank { min-height: calc(308px + var(--space-control)); display: grid; align-items: center }
	.controls { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 16px }
	.search { margin-left: auto; flex: 0 1 280px; min-width: 130px }
	.body { margin-top: 8px }
	.asof { padding: 4px 0 8px }
	.stale { padding: 10px 12px; margin-bottom: 8px; background: var(--color-raised); border-left: 3px solid var(--color-primary); border-radius: var(--radius-sm); font: var(--font-caption); color: var(--color-text) }
	@media (max-width: 767px) {
		.controls { gap: 8px 12px }
		.controls > :global(.switch) { flex-basis: 100% }
		.search { flex: 1 1 130px; margin-left: 0 }
		/* Without ×, which the expanded row also offers, three names fit side by side. */
		.legend { display: grid; grid-template-columns: repeat(3, minmax(0, auto)); column-gap: 8px; width: 100% }
		.legend .name { gap: 6px; width: 100%; font-size: 13px }
		.legend .reset { font-size: 13px }
		.x { display: none }
	}
</style>
