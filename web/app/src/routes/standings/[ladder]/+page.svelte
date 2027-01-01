<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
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
	import ProvisionalTable from "#lib/rating/ProvisionalTable.svelte";
	import { type Changes, joinTrail, withQuery } from "#lib/rating/url.ts";
	import { vocab } from "#lib/rating/vocab.ts";
	import { words } from "#lib/text.ts";
	import Notice from "#lib/ui/Notice.svelte";
	import Switch from "#lib/ui/Switch.svelte";
	import When from "#lib/ui/When.svelte";
	import type { Snapshot } from "./$types";

	let { data } = $props();

	const text = words(
		{
			title: "Standings", history: "Rating history", officialOnly: "Official ratings only", official: "Official", provisional: "Provisional", house: "House bots",
			search: "Search bots or owners…", searchLabel: "Search bots or owners", top: "Top bot per owner", ladder: "Ladder", view: "List",
			show: (name: string) => `Show the line of ${name}`, remove: (name: string) => `Remove ${name} from the chart`, reset: "Show the top eight",
			noHistory: "No official estimates in this period yet.", noHistoryWhy: "Official ratings are calculated from games in a rolling window; the chart fills as runs are published.",
			label: (ladder: string, period: string) => `Official rating history, ${ladder}, ${period}`,
			asOf: "Official ranking as of", window: "games since", stale: "The latest official calculation is old; the ranking may lag behind recent games.",
			emptyTitle: "Nobody is ranked on this ladder yet", emptyWhy: "A bot is listed once it has enough games, including some against house and general bots. Bots on their way are under Provisional.",
			seeProvisional: "See provisional bots", noMatch: "No bots match", noMatchWhy: "Nothing on this list fits the search.", clear: "Clear the search",
			firstOpen: "First place is open", topOpen: "The top eight has open places", join: "Enter a bot",
			joinWhy: "House bots are opponents run by Facetline, shown here to compare with. They are rated but not ranked.",
			coming: (n: string, one: boolean) => `${n} ${one ? "bot is" : "bots are"} on the way to a rank.`,
			noRun: "There is no official calculation on this ladder yet", noRunWhy: "The first one runs after the ladder has played its first games.",
			provNone: "No provisional bots", provNoneWhy: "Every bot that has played is either listed or inactive.", houseNone: "No house bots on this ladder",
			provNote: "Quick ratings, shown with their ±2σ uncertainty. Provisional bots have no rank.", houseNote: "House bots are the operator's own, with an official rating and interval but no rank.",
			description: (ladder: string, top: string) => `Official ${ladder} standings of the ${BRAND} Splendor AI league${top}.`,
			
		},
		{
			title: "ランキング", history: "レートの推移", officialOnly: "公式レートのみ", official: "公式", provisional: "暫定", house: "ハウスbot",
			search: "botやオーナーを検索…", searchLabel: "botやオーナーを検索", top: "オーナーごとの最上位のみ", ladder: "対戦人数", view: "一覧",
			show: (name: string) => `${name}の線を表示`, remove: (name: string) => `${name}をグラフから外す`, reset: "上位8つに戻す",
			noHistory: "この期間の公式推定値はまだありません。", noHistoryWhy: "公式レートは直近の対局から計算されます。計算が公開されるとグラフが埋まります。",
			label: (ladder: string, period: string) => `公式レートの推移（${ladder}、${period}）`,
			asOf: "公式順位の算出時刻", window: "以降の対局", stale: "公式レートの最新の計算が古くなっています。最近の対局が反映されていない可能性があります。",
			emptyTitle: "この部門にはまだ順位のあるbotがいません", emptyWhy: "対局数が十分で、ハウスbotと一般のbotの両方と対局したbotが掲載されます。途中のbotは「暫定」にあります。",
			seeProvisional: "暫定のbotを見る", noMatch: "該当するbotがありません", noMatchWhy: "検索条件に合うbotはこの一覧にいません。", clear: "検索を解除",
			firstOpen: "1位はまだ空いています", topOpen: "上位8位に空きがあります", join: "botを参加させる",
			joinWhy: "ハウスbotは運営が用意した対戦相手で、強さの目安として表示しています。レートは付きますが、順位は付きません。",
			coming: (n: string) => `順位の獲得を目指すbotが${n}つあります。`,
			noRun: "この部門にはまだ公式レートの計算がありません", noRunWhy: "最初の対局が終わると、最初の計算が行われます。",
			provNone: "暫定のbotはいません", provNoneWhy: "対局したbotはすべて掲載済みか、休止中です。", houseNone: "この部門にハウスbotはいません",
			provNote: "速報レートと±2σの不確かさを表示します。暫定のbotに順位はありません。", houseNote: "ハウスbotは運営のbotです。公式レートと区間を表示しますが、順位はありません。",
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
		{ value: "official", label: text.now.official }, { value: "provisional", label: text.now.provisional }, { value: "house", label: text.now.house },
	] as const);

	const HOUR = 3_600_000, DAY = 24 * HOUR;
	/** Bots whose line is switched off in the legend. One that leaves the chart comes back switched on. */
	let hidden = $state<number[]>([]);
	const flip = (id: number) => { hidden = hidden.includes(id) ? hidden.filter((x) => x !== id) : [...hidden, id]; };
	$effect(() => { const there = data.history.series.map((s) => s.bot.id); untrack(() => { if (hidden.some((id) => !there.includes(id))) hidden = hidden.filter((id) => there.includes(id)); }); });
	const lines = $derived<Line[]>(data.history.series.map((s, i) => {
		let before: number | undefined;
		const points: Point[] = s.points.map((p) => {
			const t = Date.parse(p.as_of);
			const gap = before !== undefined && t - before > (data.window.to - before > 30 * DAY ? 36 * HOUR : data.period === "7d" ? 6 * HOUR : 18 * HOUR);
			before = t;
			return { t, y: p.rating, gap, note: p.rank === null ? undefined : `#${p.rank}` };
		});
		return { id: s.bot.id, name: s.bot.name, color: SERIES[i]!, shape: i, points, hidden: hidden.includes(s.bot.id), quiet: s.bot.kind === "house" };
	}));
	const drawn = $derived(lines.some((l) => l.points.length));
	// A history shorter than the period fills the chart instead of its last few pixels.
	const since = $derived(Math.max(data.window.from, Math.min(data.window.to - DAY, ...lines.flatMap((l) => l.points[0]?.t ?? []))));
	const chosen = $derived(data.bots.length ? data.bots : data.history.series.map((s) => s.bot.id));
	const compare = (id: number) => {
		const on = chosen.includes(id);
		const next = on ? chosen.filter((b) => b !== id) : [...chosen, id];
		return { href: here({ bot: next.map(String) }), on, blocked: on ? chosen.length <= 1 : chosen.length >= SERIES.length };
	};

	let open = $state<number[]>([]);
	const toggle = (id: number) => { open = open.includes(id) ? open.filter((x) => x !== id) : [...open, id]; };
	$effect(() => { void data.current.id; untrack(() => { open = []; }); });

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
	/** House bots on a ranking too short to stand alone, in their place by rating. */
	const sought = $derived(data.q.toLowerCase());
	const fill = $derived(data.tab === "official" && data.house ? data.house.rows.flatMap((r) =>
		r.official && (r.bot.name.toLowerCase().includes(sought) || r.bot.owner.login.toLowerCase().includes(sought)) ? [{ ...r, official: r.official }] : []) : []);
	const listed = $derived(fill.length ? [...(data.official?.rows ?? []), ...fill].sort((a, b) => b.official.rating - a.official.rating) : (data.official?.rows ?? []));
	const domain = $derived.by(() => {
		const bounds = [data.official?.domain, ...fill.map((r) => ({ min: r.official.low, max: r.official.high }))].filter((d) => !!d);
		return { min: Math.min(...bounds.map((d) => d.min)), max: Math.max(...bounds.map((d) => d.max)) };
	});
	const coming = $derived(data.tab === "official" && data.provisional ? data.provisional.rows.filter((r) => r.listing === "provisional").length : 0);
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
	<header class="top">
		<div class="heading">
			<h1>{text.now.title}</h1>
			<Switch label={text.now.ladder} options={data.ladders.map((l) => ({ value: l.id, label: vocab.now.ladder(l.seats) }))} value={data.current.id} href={ladderHref} />
		</div>
		<PeriodSwitch value={data.period} href={(p) => here({ period: p })} />
	</header>

	<section class="history" aria-labelledby="history">
		<div class="legendrow">
			<h2 id="history">{text.now.history}</h2>
			<span class="badge">{text.now.officialOnly}</span>
			<ul class="legend" data-sveltekit-reset="false">
				{#each lines as line (line.id)}
					<li class={[line.hidden && "off"]}>
						<button type="button" class="name" aria-pressed={!line.hidden} aria-label={text.now.show(line.name)} title={line.name} onclick={() => flip(Number(line.id))}>
							<Marker shape={line.shape} color={line.color} /><span class="clip">{line.name}</span>
						</button>
						{#if lines.length > 1}<a class="x" href={here({ bot: chosen.filter((b) => b !== line.id).map(String) })} aria-label={text.now.remove(line.name)}>×</a>{/if}
					</li>
				{/each}
			</ul>
			{#if data.bots.length}<a class="link reset" href={here({ bot: null })} data-sveltekit-reset="false">{text.now.reset}</a>{/if}
		</div>
		{#if drawn}
			<LineChart {lines} from={since} to={data.window.to} label={text.now.label(ladder, periodName)} describe={(_, p) => integer(lang, p.y)} height={300} />
		{:else}
			<div class="blank"><Notice title={text.now.noHistory}>{text.now.noHistoryWhy}</Notice></div>
		{/if}
	</section>

	<section class="list" aria-label={text.now.view}>
		<div class="controls">
			<Switch label={text.now.view} look="line" options={[...tabs]} value={data.tab} href={(t) => here({ tab: t, after: null })} />
			{#if data.tab !== "house"}
				<form class="search" role="search" method="get" onsubmit={(e) => { e.preventDefault(); clearTimeout(timer); void goto(here({ q: query, after: null }), { reset: false }); }}>
					<input
						class="input" type="search" name="q" bind:this={field} bind:value={query} oninput={typed} maxlength="39"
						placeholder={text.now.search} aria-label={text.now.searchLabel} autocomplete="off"
					/>
					{#if data.tab !== "official"}<input type="hidden" name="tab" value={data.tab} />{/if}
					{#if data.period !== "30d"}<input type="hidden" name="period" value={data.period} />{/if}
				</form>
			{/if}
			{#if data.tab === "official"}
				<label class="check">
					<input type="checkbox" checked={data.top} onchange={(e) => void goto(here({ top: e.currentTarget.checked ? "1" : null, after: null }), { reset: false })} />
					<span>{text.now.top}</span>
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
					{#if fill.length && data.official && !data.q}
						<aside class="join">
							<div>
								<h3>{data.official.ranked ? text.now.topOpen : text.now.firstOpen}</h3>
								<p class="secondary">
									{text.now.joinWhy}
									{#if coming}<a class="link" href={here({ tab: "provisional", after: null })}>{text.now.coming(integer(lang, coming), coming === 1)}</a>{/if}
								</p>
							</div>
							<a class="button" href="/docs">{text.now.join}</a>
						</aside>
					{/if}
					{#if data.official && listed.length}
						{#key data.current.id}
							<OfficialTable rows={listed} {domain} seats={data.current.seats} {open} {toggle} {compare} />
						{/key}
						{#if !fill.length}<Pager total={data.official.total} size={data.size} trail={data.trail} next={data.official.next} label={text.now.official} href={(t) => here({ after: joinTrail(t) })} />{/if}
					{:else if data.q || (data.official && data.official.ranked > 0)}
						<Notice title={text.now.noMatch}>
							{text.now.noMatchWhy}
							{#snippet action()}<a class="button" href={here({ q: null, top: null, after: null })}>{text.now.clear}</a>{/snippet}
						</Notice>
					{:else}
						<Notice title={text.now.emptyTitle}>
							{text.now.emptyWhy}
							{#snippet action()}<a class="button" href={here({ tab: "provisional", after: null })}>{text.now.seeProvisional}</a>{/snippet}
						</Notice>
					{/if}
				{/if}
			{:else if data.tab === "provisional" && data.provisional}
				{#if data.provisional.rows.length}
					<p class="caption asof">{text.now.provNote}</p>
					<ProvisionalTable rows={data.provisional.rows} />
					<Pager total={data.trail.length * data.size + data.provisional.rows.length + (data.provisional.next ? 1 : 0)} size={data.size} trail={data.trail} next={data.provisional.next} label={text.now.provisional} href={(t) => here({ after: joinTrail(t) })} />
				{:else if data.q}
					<Notice title={text.now.noMatch}>
						{text.now.noMatchWhy}
						{#snippet action()}<a class="button" href={here({ q: null, after: null })}>{text.now.clear}</a>{/snippet}
					</Notice>
				{:else}
					<Notice title={text.now.provNone}>{text.now.provNoneWhy}</Notice>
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
	.legendrow { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 16px; margin-bottom: 8px }
	.legend { display: flex; flex-wrap: wrap; gap: 4px 16px }
	.legend li { display: inline-flex; align-items: center; max-width: 220px }
	.legend .name { display: inline-flex; align-items: center; gap: 8px; min-width: 0; min-height: 44px; font: var(--font-label); font-weight: 500 }
	.legend .name:hover .clip { text-decoration: underline; text-underline-offset: 3px }
	.legend .off .name { opacity: .5 }
	.legend .off .clip { text-decoration: line-through }
	.x { display: inline-flex; align-items: center; justify-content: center; width: 32px; height: 44px; color: var(--color-muted); font-size: 18px }
	.x:hover { color: var(--color-text) }
	.reset { padding: 12px 0 }
	.history { border-bottom: 1px solid var(--color-divider); padding-bottom: 16px }
	.blank { min-height: 220px; display: grid; align-items: center }
	.controls { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 16px }
	.search { margin-left: auto; flex: 0 1 360px; min-width: 200px }
	.search .input { padding-left: 12px }
	.check { display: inline-flex; align-items: center; gap: 10px; min-height: var(--space-control); font: var(--font-label); font-weight: 500; color: var(--color-secondary); cursor: pointer }
	.check input { width: 20px; height: 20px; accent-color: var(--color-action) }
	.body { margin-top: 8px }
	.asof { padding: 4px 0 8px }
	.join { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px 24px; padding: 12px 16px; margin-bottom: 8px; background: var(--color-surface); border: 1px solid var(--color-divider); border-radius: var(--radius-lg) }
	.join > div { flex: 1 1 320px }
	.stale { padding: 10px 12px; margin-bottom: 8px; background: var(--color-raised); border-left: 3px solid var(--color-primary); border-radius: var(--radius-sm); font: var(--font-caption); color: var(--color-text) }
	@media (max-width: 767px) {
		.search { flex-basis: 100%; margin-left: 0 }
		.legend li { max-width: 100% }
	}
</style>
