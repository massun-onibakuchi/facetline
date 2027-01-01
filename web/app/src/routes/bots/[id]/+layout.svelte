<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import type { Snippet } from "svelte";
	import { afterNavigate } from "$app/navigation";
	import { page } from "$app/state";
	import { integer, percent } from "#lib/format.ts";
	import Explain from "#lib/rating/Explain.svelte";
	import RangeMark from "#lib/rating/RangeMark.svelte";
	import { periodOf } from "#lib/rating/types.ts";
	import { unmet } from "#lib/rating/unmet.ts";
	import { withQuery } from "#lib/rating/url.ts";
	import { vocab } from "#lib/rating/vocab.ts";
	import { words } from "#lib/text.ts";
	import Emblem from "#lib/ui/Emblem.svelte";
	import Switch from "#lib/ui/Switch.svelte";
	import When from "#lib/ui/When.svelte";

	let { data, children }: { data: { profile: import("@facetline/client").BotProfile }; children: Snippet } = $props();

	const text = words(
		{
			back: "Standings", names: "Name history", until: "until", tabs: "Bot pages", overview: "Overview", activity: "Activity", statistics: "Statistics", history: "Game history",
			rank: "Rank", of: "of", rankRange: (a: number, b: number) => `Likely place ${a}–${b}`, asOf: "estimated", official: "Official rating", noOfficial: "No official rating yet",
			quick: "Quick rating", career: "Career games", lifetime: "All valid ranked games of this bot, lifetime", dropout: "Dropout", of2: (a: number, b: number) => `${integer(page.data.lang, a)} of ${integer(page.data.lang, b)} games`,
			house: "House bot", houseWhy: "No rank", provisional: "Provisional", unlisted: "Unlisted", suspended: "Suspended", review: "Held for review",
			status: { pending: "Not yet active", active: "Active", paused: "Paused", revalidate: "Awaiting re-validation", suspended: "Suspended", retired: "Retired" },
			sanction: "Sanction in force", sanctionEnds: "until", 
			description: (name: string, owner: string, ladder: string, rating: string, rank: string) => `${name} by @${owner} on the ${ladder} ladder of ${BRAND}${rating}${rank}.`,
		},
		{
			back: "ランキング", names: "名前の履歴", until: "まで", tabs: "botのページ", overview: "概要", activity: "アクティビティ", statistics: "統計", history: "対戦履歴",
			rank: "順位", of: "/", rankRange: (a: number, b: number) => `順位の推定範囲 ${a}–${b}位`, asOf: "推定時刻", official: "公式レート", noOfficial: "公式レートはまだありません",
			quick: "速報レート", career: "通算対局数", lifetime: "このbotの有効なランク対局すべて（通算）", dropout: "脱落率", of2: (a: number, b: number) => `${integer(page.data.lang, b)}局中${integer(page.data.lang, a)}局`,
			house: "ハウスbot", houseWhy: "順位なし", provisional: "暫定", unlisted: "掲載なし", suspended: "停止中", review: "確認中",
			status: { pending: "稼働前", active: "稼働中", paused: "休止中", revalidate: "再検証待ち", suspended: "停止中", retired: "引退済み" },
			sanction: "処分中", sanctionEnds: "まで", 
			description: (name: string, owner: string, ladder: string, rating: string, rank: string) => `${BRAND}の${ladder}部門の${name}（@${owner}）${rating}${rank}。`,
		},
	);
	const lang = $derived(page.data.lang);
	const p = $derived(data.profile);
	const bot = $derived(p.bot);
	const ladder = $derived(vocab.now.ladder(Number(bot.ladder[0])));
	const official = $derived(p.official);

	const standing = $derived.by(() => {
		if (bot.kind === "house") return "house";
		if (p.status === "suspended") return "suspended";
		if (official && official.rank !== null) return "ranked";
		if (p.status !== "active" || p.unmet.includes("inactive")) return "unlisted";
		if (p.unmet.includes("review")) return "review";
		return "provisional";
	});
	const reason = $derived(
		standing === "unlisted" && p.status !== "active" ? text.now.status[p.status] : p.unmet.map((u) => unmet.now[u]).join(" · "),
	);
	const rankHref = $derived(`/standings/${bot.ladder}${official && official.rank !== null && official.rank > 50 ? `?q=${encodeURIComponent(bot.name)}` : ""}#bot-${bot.id}`);

	const domain = $derived(official ? { min: official.low - (official.high - official.low) * 0.6 - 10, max: official.high + (official.high - official.low) * 0.6 + 10 } : { min: 0, max: 0 });
	const forced = $derived(p.sanctions.filter((s) => s.in_force));

	let back = $state<string | null>(null);
	afterNavigate(({ from }) => {
		if (from?.url.pathname === `/standings/${bot.ladder}`) back = `${from.url.pathname}${from.url.search}#bot-${bot.id}`;
	});

	const period = $derived(periodOf(page.url));
	const base = $derived(`/bots/${bot.id}`);
	const tab = $derived(page.url.pathname.endsWith("/activity") ? "activity" : page.url.pathname.endsWith("/statistics") ? "statistics" : page.url.pathname.endsWith("/games") ? "games" : "overview");
	const tabHref = (t: string) => withQuery(new URL(t === "overview" ? base : `${base}/${t}`, page.url.origin), { period: period === "30d" ? null : period });
	const tabs = $derived([
		{ value: "overview", label: text.now.overview }, { value: "activity", label: text.now.activity }, { value: "statistics", label: text.now.statistics }, { value: "games", label: text.now.history },
	]);

	const description = $derived(text.now.description(
		bot.name, bot.owner.login, ladder,
		official ? ` · ${integer(lang, official.rating)} (${integer(lang, official.low)}–${integer(lang, official.high)})` : "",
		official && official.rank !== null ? ` · #${official.rank}/${p.ranked}` : "",
	));
</script>

<svelte:head>
	<meta name="description" content={description} />
	<meta property="og:title" content="{bot.name} · {ladder} · {BRAND}" />
	<meta property="og:description" content={description} />
	<meta property="og:type" content="profile" />
</svelte:head>

<div class="page">
	<header class="identity">
		<a class="back" href={back ?? `/standings/${bot.ladder}`}>
			<svg width="18" height="18" viewBox="0 0 18 18" aria-hidden="true"><path d="M15 9H3M8 4L3 9l5 5" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" /></svg>
			<span class="label">{text.now.back}</span>
		</a>
		<Emblem bot={bot} size={44} />
		<h1 class="name clip">{bot.name}</h1>
		<span class="owner">@{bot.owner.login}{#if bot.owner.staff && bot.kind !== "house"} <span class="badge">{vocab.now.staff}</span>{/if}</span>
		<span class="badge ladder" title={bot.ladder}>{ladder}</span>
		{#if p.name_history.length}
			<details class="names">
				<summary class="link">{text.now.names}</summary>
				<ul>
					{#each p.name_history as old (old.until)}
						<li><span>{old.name}</span> <span class="muted">{text.now.until} <When at={old.until} as="date" /></span></li>
					{/each}
				</ul>
			</details>
		{/if}
	</header>
	{#each forced as s (s.id)}
		<p class="sanction" role="status">
			<strong>{text.now.sanction}</strong> · {s.category}{#if s.ends_at} · {text.now.sanctionEnds} <When at={s.ends_at} as="date" />{/if}{#if s.public_note} · {s.public_note}{/if}
		</p>
	{/each}

	<dl class="metrics">
		<div class="metric">
			<dt>{text.now.rank}</dt>
			<dd>
				{#if standing === "ranked" && official}
					<a class="big" href={rankHref}>#{official.rank}</a> <span class="of">{text.now.of} {integer(lang, p.ranked)} · {ladder}</span>
					<span class="note">{text.now.rankRange(official.rank_low ?? 0, official.rank_high ?? 0)}{" "}<span class="detail">· {text.now.asOf} <When at={official.as_of} /></span></span>
				{:else if standing === "house"}
					<span class="big word">{text.now.house}</span> <span class="note">{text.now.houseWhy}</span>
				{:else}
					<span class="big word">{standing === "suspended" ? text.now.suspended : standing === "unlisted" ? text.now.unlisted : standing === "review" ? text.now.review : text.now.provisional}</span>
					<span class="note">{reason}</span>
				{/if}
			</dd>
		</div>
		<div class="metric">
			<dt>{text.now.official} <Explain label={vocab.now.range}>{vocab.now.rangeHelp}</Explain></dt>
			<dd class="rate">
				{#if official}
					<span class="big num">{integer(lang, official.rating)}</span>
					<span class="interval">
						<span class="num secondary">{integer(lang, official.low)} – {integer(lang, official.high)}</span>
						<RangeMark rating={official.rating} low={official.low} high={official.high} {domain} text={false} />
					</span>
				{:else}
					<span class="big muted">–</span> <span class="note">{text.now.noOfficial}</span>
				{/if}
			</dd>
		</div>
		<div class="metric">
			<dt>{text.now.quick}</dt>
			<dd>
				<span class="big num">{integer(lang, p.quick.rating)}</span><span class="pm num"> ± {integer(lang, 2 * p.quick.sigma)}</span>
				{#if p.quick.provisional}<span class="badge" title={vocab.now.provisional}>{vocab.now.provisional} ?</span>{/if}
			</dd>
		</div>
		<div class="metric">
			<dt>{text.now.career}</dt>
			<dd><span class="big num">{integer(lang, p.career.games)}</span> <span class="note detail">{text.now.lifetime}</span></dd>
		</div>
		<div class="metric">
			<dt>{text.now.dropout}</dt>
			<dd><span class="big num">{percent(lang, p.career.eliminations, p.career.games)}</span> <span class="note detail">{text.now.of2(p.career.eliminations, p.career.games)}</span></dd>
		</div>
	</dl>

	<nav class="tabs" aria-label={text.now.tabs} data-sveltekit-reset="false">
		<Switch label={text.now.tabs} look="line" options={tabs} value={tab} href={tabHref} />
	</nav>

	{@render children()}
</div>

<style>
	.page { display: grid; grid-template-columns: minmax(0, 1fr); gap: 0; padding-top: 12px; align-content: start }
	.identity { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 12px; padding-bottom: 12px; position: relative }
	.back { display: inline-flex; align-items: center; gap: 8px; min-height: 44px; padding-right: 12px; color: var(--color-secondary); font: var(--font-label); font-weight: 500 }
	.back:hover { color: var(--color-text) }
	.name { font: var(--font-h1); letter-spacing: -0.02em; max-width: 100% }
	.owner { color: var(--color-muted); font: var(--font-label); font-weight: 500 }
	.ladder { border: 1px solid var(--color-outline); background: transparent; color: var(--color-text); padding: 3px 10px; font: var(--font-label); font-weight: 500 }
	.names { margin-left: auto }
	.names summary { min-height: 44px; display: inline-flex; align-items: center; cursor: pointer }
	.names ul { position: absolute; right: 0; z-index: 4; min-width: 240px; padding: 12px; display: grid; gap: 6px; background: var(--color-raised); border: 1px solid var(--color-divider); border-radius: var(--radius-md); font: var(--font-caption) }
	.sanction { padding: 10px 12px; margin-bottom: 8px; background: var(--color-selected); border-radius: var(--radius-md); font: var(--font-caption); color: var(--color-text) }
	.metrics { display: grid; grid-template-columns: 1.1fr 1.3fr 1fr 1fr .8fr; border-top: 1px solid var(--color-divider) }
	.metric { padding: 12px 16px; border-left: 1px solid var(--color-divider); min-width: 0 }
	.metric:first-child { border-left: 0; padding-left: 0 }
	dt { font: var(--font-label); font-weight: 500; color: var(--color-secondary); display: flex; align-items: center; gap: 4px; min-height: 28px }
	dd { display: flex; flex-wrap: wrap; align-items: baseline; gap: 2px 10px }
	.big { font: var(--font-h1); font-size: 32px; font-variant-numeric: tabular-nums; letter-spacing: -0.02em; line-height: 1.2 }
	.big.word { font-size: 22px }
	a.big:hover { text-decoration: underline; text-underline-offset: 4px }
	.of, .pm { color: var(--color-secondary); font: var(--font-data) }
	.note { flex-basis: 100%; font: var(--font-caption); color: var(--color-muted) }
	.rate { align-items: center }
	.interval { display: grid; gap: 4px; min-width: 120px; flex: 1 1 120px; max-width: 170px }
	.tabs { border-top: 1px solid var(--color-divider); border-bottom: 1px solid var(--color-divider); margin-bottom: 20px; overflow-x: auto }
	@media (max-width: 1199px) {
		.metrics { grid-template-columns: repeat(3, minmax(0, 1fr)) }
		.metric:nth-child(4) { border-left: 0; padding-left: 0 }
		.metric { border-bottom: 1px solid var(--color-divider) }
	}
	@media (max-width: 767px) {
		.page { padding-top: 4px }
		.identity { gap: 4px 8px; padding-bottom: 4px }
		.back { padding-right: 4px }
		.back .label { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%) }
		.identity > :global(:nth-child(2)) { width: 32px; height: 32px }
		.name { font-size: 22px }
		.names { margin-left: 0 }
		.names ul { left: 0; right: auto }
		/* Three ratings side by side, then the two career figures on one line each. */
		.metrics { grid-template-columns: repeat(24, minmax(0, 1fr)) }
		.metric, .metric:nth-child(4) { grid-column: span 8; padding: 8px 0 8px 10px; border-left: 1px solid var(--color-divider) }
		.metric:nth-child(3n + 1) { padding-left: 0; border-left: 0 }
		.metric:nth-child(1) { grid-column: span 7 }
		.metric:nth-child(2) { grid-column: span 9 }
		.metric:nth-child(n + 4) { grid-column: span 12; display: flex; align-items: center; justify-content: space-between; padding-block: 4px; border-bottom: 0 }
		.metric:nth-child(4) { padding-right: 10px }
		dt { font: var(--font-caption); height: 24px; min-height: 0; gap: 0; white-space: nowrap }
		dd { gap: 0 6px }
		.big { font-size: 24px }
		.big.word { font-size: 17px }
		.metric:nth-child(n + 4) .big { font-size: 18px }
		.of, .pm, .interval { font: var(--font-caption) }
		.interval { min-width: 0; flex-basis: 100% }
		.detail { display: none }
		.tabs { margin-bottom: 12px }
	}
</style>
