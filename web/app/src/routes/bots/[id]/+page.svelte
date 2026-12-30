<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { page } from "$app/state";
	import LineChart, { type Line, type Point } from "#lib/charts/LineChart.svelte";
	import { integer, percent } from "#lib/format.ts";
	import GamesTable from "#lib/rating/GamesTable.svelte";
	import PeriodSwitch from "#lib/rating/PeriodSwitch.svelte";
	import Placements from "#lib/rating/Placements.svelte";
	import { withQuery } from "#lib/rating/url.ts";
	import { vocab } from "#lib/rating/vocab.ts";
	import { words } from "#lib/text.ts";
	import Notice from "#lib/ui/Notice.svelte";
	import When from "#lib/ui/When.svelte";

	let { data } = $props();
	const bot = $derived(data.profile.bot);
	const profile = $derived(data.profile);

	const text = words(
		{
			history: "Rating history", official: "Official", band: "95% range", quick: "Quick · per game", seatShare: "1st share by seat", place: "Placement distribution",
			recent: "Recent games", all: "View all", details: "Bot details", selfReported: "Self-reported", sanctions: "Sanction history", none: "None",
			description: "Description", url: "Website", created: "Registered", status: "Status", noDescription: "No description", noUrl: "None",
			noGames: "No completed games for these filters", noGamesWhy: "No valid ranked games finished in this period.", wider: "Show the last year",
			noRatings: "No ratings in this period", noRatingsWhy: "Neither an official estimate nor a rated game falls in this window.",
			label: (period: string) => `Rating history of ${bot.name}, ${period}`, scope: (period: string, games: string) => `${period} · ${games}`,
			of: (a: string, b: string) => `${a} of ${b}`, quickGames: (n: number) => `Quick rating after ${n} games`, game: (id: number) => `Game #${id}`,
			seatLabel: (seat: string, share: string, games: string) => `${seat}: ${share} first, ${games}`, level: { warning: "Warning", ranked_ban: "Ranked ban", permanent_ban: "Permanent ban" },
			title: "Overview", inForce: "in force", 
			statusName: { pending: "Not yet active", active: "Active", paused: "Paused", revalidate: "Awaiting re-validation", suspended: "Suspended", retired: "Retired" },
		},
		{
			history: "レートの推移", official: "公式", band: "95%区間", quick: "速報・対局ごと", seatShare: "席別の1位の割合", place: "順位の分布",
			recent: "最近の対局", all: "すべて見る", details: "botの詳細", selfReported: "Botの自己申告", sanctions: "処分歴", none: "なし",
			description: "説明", url: "ウェブサイト", created: "登録日", status: "状態", noDescription: "説明はありません", noUrl: "なし",
			noGames: "この条件に合う完了した対局はありません", noGamesWhy: "この期間に終了した有効なランク対局がありません。", wider: "過去1年を表示",
			noRatings: "この期間のレートはありません", noRatingsWhy: "この期間には公式の推定値も、レート対象の対局もありません。",
			label: (period: string) => `${bot.name}のレートの推移（${period}）`, scope: (period: string, games: string) => `${period}・${games}`,
			of: (a: string, b: string) => `${b}局中${a}局`, quickGames: (n: number) => `${n}局後の速報レート`, game: (id: number) => `対局#${id}`,
			seatLabel: (seat: string, share: string, games: string) => `${seat}：1位の割合${share}、${games}`, level: { warning: "警告", ranked_ban: "ランク停止", permanent_ban: "永久停止" },
			title: "概要", inForce: "処分中", 
			statusName: { pending: "稼働前", active: "稼働中", paused: "休止中", revalidate: "再検証待ち", suspended: "停止中", retired: "引退済み" },
		},
	);
	const lang = $derived(page.data.lang);
	const here = (changes: Record<string, string | null>) => withQuery(page.url, changes, { period: "30d" });
	const gamesHref = (extra: Record<string, string>) => withQuery(new URL(`/bots/${bot.id}/games`, page.url.origin), { period: data.period, ...extra }, { period: "30d" });

	const HOUR = 3_600_000, DAY = 24 * HOUR;
	const span = $derived(data.window.to - data.window.from);
	const lines = $derived.by<Line[]>(() => {
		let before: number | undefined;
		const official: Point[] = data.ratings.official.map((p) => {
			const t = Date.parse(p.as_of);
			const gap = before !== undefined && t - before > (data.window.to - before > 30 * DAY ? 36 * HOUR : 6 * HOUR);
			before = t;
			return { t, y: p.rating, low: p.low, high: p.high, gap, note: p.rank === null ? undefined : `#${p.rank}` };
		});
		let last: number | undefined;
		const quick: Point[] = data.ratings.quick.map((q) => {
			const t = Date.parse(q.finished_at);
			const gap = last !== undefined && t - last > span / 4;
			last = t;
			return { t, y: q.rating, low: q.rating - 2 * q.sigma, high: q.rating + 2 * q.sigma, gap, note: text.now.game(q.game_id), href: `/games/${q.game_id}` };
		});
		return [
			{ id: "official", name: text.now.official, color: "var(--color-primary)", shape: 0, points: official, band: true, dots: true },
			{ id: "quick", name: text.now.quick, color: "var(--color-series-two)", shape: 3, points: quick, dots: data.ratings.quick.length < 120 },
		];
	});
	const drawn = $derived(lines.some((l) => l.points.length));
	const describe = (line: Line, p: Point) =>
		line.id === "official" ? `${integer(lang, p.y)} (${integer(lang, p.low!)}–${integer(lang, p.high!)})` : `${integer(lang, p.y)} ± ${integer(lang, (p.high! - p.low!) / 2)}`;

	const periodName = $derived(vocab.now.periodName[data.period]);
	const stats = $derived(data.stats);
	const seats = $derived(stats.seats);
</script>

<svelte:head>
	<title>{bot.name} · {text.now.title} · {BRAND}</title>
</svelte:head>

<div class="overview">
	<section class="chart panel flat" aria-labelledby="history">
		<div class="head">
			<h2 id="history">{text.now.history}</h2>
			<ul class="key">
				<li><i class="line" style="background: var(--color-primary)"></i>{text.now.official}</li>
				<li><i class="swatch"></i>{text.now.band}</li>
				<li><i class="line" style="background: var(--color-series-two)"></i>{text.now.quick}</li>
			</ul>
			<span class="period"><PeriodSwitch value={data.period} href={(p) => here({ period: p })} /></span>
		</div>
		{#if drawn}
			<LineChart {lines} from={data.window.from} to={data.window.to} label={text.now.label(periodName)} {describe} height={320} />
		{:else}
			<Notice title={text.now.noRatings}>{text.now.noRatingsWhy}</Notice>
		{/if}
		<p class="caption">{periodName} · {text.now.quickGames(data.ratings.quick_games)}</p>
	</section>

	<section class="side flat" aria-labelledby="place">
		<h2 id="place">{text.now.place}</h2>
		{#if stats.games > 0}
			<Placements {stats} scope={periodName} label={text.now.place} href={(place) => gamesHref({ credited_place: String(place) })} />
			<h3 class="seats">{text.now.seatShare} <span class="caption">· {periodName}</span></h3>
			<ul class="shares">
				{#each seats as s (s.seat)}
					<li>
						<a href={gamesHref({ seat: String(s.seat) })} aria-label={text.now.seatLabel(vocab.now.seat(s.seat), percent(lang, s.first_credits, s.games), vocab.now.games(s.games))}>
							<span class="s">{vocab.now.seatShort(s.seat)}</span>
							<strong class="num">{percent(lang, s.first_credits, s.games)}</strong>
							<span class="caption num">{vocab.now.games(s.games)}</span>
						</a>
					</li>
				{/each}
			</ul>
		{:else}
			<Notice title={text.now.noGames}>
				{text.now.noGamesWhy}
				{#snippet action()}{#if data.period !== "1y"}<a class="button" href={here({ period: "1y" })}>{text.now.wider}</a>{/if}{/snippet}
			</Notice>
		{/if}
	</section>

	<section class="recent" aria-labelledby="recent">
		<div class="head">
			<h2 id="recent">{text.now.recent}</h2>
			<a class="link" href="/bots/{bot.id}/games">{text.now.all}</a>
		</div>
		{#if data.recent.games.length}
			<GamesTable games={data.recent.games} columns={["game", "ended", "opponents", "seat", "place", "prestige", "delta", "replay"]} caption={text.now.recent} />
		{:else}
			<Notice title={text.now.noGames}>{text.now.noGamesWhy}</Notice>
		{/if}
	</section>

	<div class="disclosures">
		<details>
			<summary><strong>{text.now.details}</strong> <span class="muted">· {text.now.selfReported}</span></summary>
			<dl>
				<div><dt>{text.now.description}</dt><dd>{profile.description || text.now.noDescription}</dd></div>
				<div><dt>{text.now.url}</dt><dd>{#if profile.url}<a class="link" href={profile.url} rel="nofollow noopener ugc" target="_blank">{profile.url}</a>{:else}{text.now.noUrl}{/if}</dd></div>
				<div><dt>{text.now.created}</dt><dd><When at={profile.created_at} as="date" /></dd></div>
				<div><dt>{text.now.status}</dt><dd>{text.now.statusName[profile.status]}</dd></div>
			</dl>
		</details>
		<details>
			<summary><strong>{text.now.sanctions}</strong> <span class="muted">· {profile.sanctions.length ? integer(lang, profile.sanctions.length) : text.now.none}</span></summary>
			{#if profile.sanctions.length}
				<ul class="sanctions">
					{#each profile.sanctions as s (s.id)}
						<li>
							<strong>{text.now.level[s.level]}</strong> · {s.category}{#if s.in_force} · <span class="loss">{text.now.inForce}</span>{/if}
							<span class="caption block"><When at={s.starts_at} as="date" /> – {#if s.ends_at}<When at={s.ends_at} as="date" />{/if}{#if s.public_note} · {s.public_note}{/if}</span>
						</li>
					{/each}
				</ul>
			{/if}
		</details>
	</div>
</div>

<style>
	.overview { display: grid; grid-template-columns: minmax(0, 2fr) minmax(0, 1fr); gap: 24px 32px; align-items: start }
	.flat { background: none; border: 0; padding: 0 }
	.head { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 20px; margin-bottom: 8px }
	.key { display: flex; flex-wrap: wrap; gap: 4px 16px; font: var(--font-caption); color: var(--color-secondary) }
	.key li { display: inline-flex; align-items: center; gap: 6px }
	.line { width: 18px; height: 3px; border-radius: 2px }
	.swatch { width: 18px; height: 10px; border-radius: 3px; background: color-mix(in srgb, var(--color-primary) 24%, transparent) }
	.period { margin-left: auto }
	.side { border-left: 1px solid var(--color-divider); padding-left: 24px }
	.side h2 { margin-bottom: 12px }
	.seats { margin: 20px 0 8px; padding-top: 16px; border-top: 1px solid var(--color-divider) }
	.shares { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)) }
	.shares li + li { border-left: 1px solid var(--color-divider) }
	.shares a { display: grid; justify-items: center; gap: 2px; min-height: 64px; padding: 6px 4px; border-radius: var(--radius-md) }
	.shares a:hover { background: var(--color-hover) }
	.shares strong { font: var(--font-data); font-weight: 700; font-size: 17px }
	.s { color: var(--color-muted); font: var(--font-caption) }
	.recent { grid-column: 1 / -1; border-top: 1px solid var(--color-divider); padding-top: 16px }
	.recent .head { justify-content: space-between }
	.disclosures { grid-column: 1 / -1; display: grid; grid-template-columns: 1fr 1fr; gap: 16px }
	details { border: 1px solid var(--color-divider); border-radius: var(--radius-md); background: var(--color-background) }
	summary { min-height: 52px; padding: 0 16px; display: flex; align-items: center; gap: 8px; cursor: pointer; list-style-position: outside }
	details > :not(summary) { padding: 0 16px 16px }
	dl { display: grid; gap: 10px }
	dl div { display: grid; grid-template-columns: 120px minmax(0, 1fr); gap: 12px }
	dt { color: var(--color-muted); font: var(--font-caption) }
	dd { overflow-wrap: anywhere }
	.sanctions { display: grid; gap: 10px }
	.block { display: block }
	@media (max-width: 1199px) { .overview { grid-template-columns: minmax(0, 1fr) } .side { border-left: 0; padding-left: 0; border-top: 1px solid var(--color-divider); padding-top: 16px } .disclosures { grid-template-columns: 1fr } }
	@media (max-width: 767px) { .period { margin-left: 0; width: 100% } .period :global(.switch) { overflow-x: auto } dl div { grid-template-columns: 1fr; gap: 2px } }
</style>
