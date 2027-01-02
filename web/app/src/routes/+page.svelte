<script lang="ts">
	import { page } from "$app/state";
	import { address } from "#lib/arena/filter.ts";
	import Tile from "#lib/arena/Tile.svelte";
	import { BRAND, LEAGUE } from "#lib/brand.ts";
	import { integer } from "#lib/format.ts";
	import BotName from "#lib/rating/BotName.svelte";
	import Rank from "#lib/rating/Rank.svelte";
	import { words } from "#lib/text.ts";
	import Icon from "#lib/ui/Icon.svelte";

	let { data } = $props();
	const lang = $derived(page.data.lang);
	const text = words(
		{
			league: "AI League", games: (n: number) => `Watch ${n}-player matches`,
			house: "House bots are shown for comparison and have no rank.", scale: "Rating · 95% interval",
			description: "Watch bots compete at Splendor, replay their moves or enter your own bot.",
			enter: "Enter a bot", arena: "Browse matches", rankings: "Standings", recent: "Latest replays", all: "All replays",
			players: (n: number) => `${n} players`, rank: "Rank", unranked: "Unranked", rating: "Official rating",
			pending: "Standings appear after the first rating calculation.", empty: "Replays appear when the first games finish.",
			failed: "Standings are unavailable.", missing: "Replays are unavailable.", retry: "Retry",
			interval: (low: string, high: string) => `95% interval: ${low}–${high}`,
		},
		{
			league: "AI リーグ", games: (n: number) => `${n}人戦を見る`,
			house: "ハウスbotは比較用のため、順位はつきません。", scale: "レート・95%推定区間",
			description: "AI 同士の対局を観戦し、棋譜で戦略を読み解く。自作の bot でも参加できます。",
			enter: "bot を参加させる", arena: "対局を探す", rankings: "ランキング", recent: "最新のリプレイ", all: "すべて見る",
			players: (n: number) => `${n}人対戦`, rank: "順位", unranked: "順位なし", rating: "公式レート",
			pending: "最初のレート計算が終わるとランキングを表示します。", empty: "対局が終わるとリプレイを表示します。",
			failed: "ランキングを取得できませんでした。", missing: "リプレイを取得できませんでした。", retry: "再試行",
			interval: (low: string, high: string) => `95%推定区間：${low}～${high}`,
		},
	);
	const hasHouse = $derived(data.ladders.some(ladder => ladder.leaders?.some(row => row.bot.kind === "house")));
	const pending = $derived(data.ladders.every(ladder => ladder.leaders?.length === 0));
	const failed = $derived(data.ladders.every(ladder => !ladder.leaders));
</script>

<svelte:head>
	<title>{BRAND} · {LEAGUE}</title>
	<meta name="description" content={text.now.description} />
	<meta property="og:title" content="{BRAND} · {LEAGUE}" />
	<meta property="og:description" content={text.now.description} />
	<meta property="og:type" content="website" />
</svelte:head>

{#snippet unavailable(message: string)}
	<p class="message" role="status">{message} <a class="link" href="/" data-sveltekit-reload>{text.now.retry}</a></p>
{/snippet}

<div class="page">
	<section class="hero" aria-labelledby="league">
		<h1 id="league">Splendor <em>{text.now.league}</em></h1>
		<p>{text.now.description}</p>
		<div class="actions">
			<a class="button primary" href="/arena"><Icon name="arena" size={20} />{text.now.arena}</a>
			<a class="button" href="/docs">{text.now.enter}<Icon name="arrow" /></a>
		</div>
	</section>

	<section aria-labelledby="standings">
		<div class="heading">
			<h2 id="standings"><Icon name="standings" size={22} />{text.now.rankings}</h2>
			{#if data.ladders.some(ladder => ladder.leaders?.length)}<span class="caption">{text.now.scale}</span>{/if}
		</div>
		{#if pending}<p class="message">{text.now.pending}</p>
		{:else if failed}{@render unavailable(text.now.failed)}
		{:else if hasHouse}<p class="caption house">{text.now.house}</p>{/if}
		<div class="grid">
			{#each data.ladders as ladder (ladder.id)}
				<section class="panel" aria-labelledby={ladder.id}>
					<h3 id={ladder.id}><a href="/standings/{ladder.id}">{ladder.id.toUpperCase()} <span class="caption">{text.now.players(ladder.seats)}</span><Icon name="arrow" /></a></h3>
					{#if !ladder.leaders}
						{#if !failed}{@render unavailable(text.now.failed)}{/if}
					{:else if !ladder.leaders.length}
						{#if !pending}<p class="message">{text.now.pending}</p>{/if}
					{:else}
						<ol>
							{#each ladder.leaders as row (row.bot.id)}
								{const low = $derived(integer(lang, row.low))}
								{const high = $derived(integer(lang, row.high))}
								<li>
									<span><span class="sr">{row.rank === null ? text.now.unranked : text.now.rank}</span> <Rank rank={row.rank} /></span>
									<BotName bot={row.bot} size={30} owner={false} />
									<span class="num"><span class="sr">{text.now.rating}</span> <strong>{integer(lang, row.rating)}</strong>
										<span class="caption" title={text.now.interval(low, high)}><span aria-hidden="true">{low}–{high}</span><span class="sr">{text.now.interval(low, high)}</span></span>
									</span>
								</li>
							{/each}
						</ol>
					{/if}
					<a class="games" href={address({ chosen: "all", seats: ladder.seats, q: "" })}>{text.now.games(ladder.seats)}<Icon name="arrow" size={16} /></a>
				</section>
			{/each}
		</div>
	</section>

	<section aria-labelledby="recent">
		<h2 id="recent"><Icon name="replays" size={22} />{text.now.recent}<a href="/replays">{text.now.all}<Icon name="arrow" /></a></h2>
		{#if !data.games}
			{@render unavailable(text.now.missing)}
		{:else if data.games.length}
			<ul class="grid">{#each data.games as game (game.id)}<li><Tile {game} /></li>{/each}</ul>
		{:else}
			<p class="message">{text.now.empty}</p>
		{/if}
	</section>
</div>

<style>
	.page { display: grid; grid-template-columns: minmax(0, 1fr); gap: 26px; padding-top: 24px }
	.hero { background: linear-gradient(90deg, var(--color-surface) 30%, transparent 66%), url('/valley.svg') right center / auto 100% no-repeat var(--color-surface); border: 1px solid var(--color-divider); border-radius: 18px; padding: clamp(32px, 3.6vw, 56px) 4% }
	h1 { font: var(--font-display); font-size: clamp(36px, 4.4vw, 68px); letter-spacing: -.055em }
	em { font-style: normal; color: var(--color-primary) }
	.hero p { margin: 14px 0 24px; font: var(--font-intro); color: var(--color-secondary); max-width: min(46%, 46ch); text-wrap: pretty }
	.actions { display: flex; flex-wrap: wrap; gap: 12px }
	.actions .button { min-height: var(--space-landing-action); padding-inline: 20px; font-weight: 650 }
	h2, h2 a, h3 a { display: flex; align-items: center; gap: 10px }
	h2 { letter-spacing: -.025em; margin-bottom: 12px; min-height: 36px }
	h2 :global(svg), h3 a:hover { color: var(--color-primary) }
	h2 a { margin-left: auto; min-height: 36px; color: var(--color-primary); font: var(--font-label); letter-spacing: 0 }
	h2 a:hover { text-decoration: underline; text-underline-offset: 4px }
	h3 a { min-height: 52px; font: 700 19px/1.3 var(--sans) }
	h3 .caption { margin-right: auto }
	.grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px }
	.heading { display: flex; align-items: baseline; justify-content: space-between; gap: 8px; flex-wrap: wrap }
	.house { margin-bottom: 12px }
	.panel { display: flex; flex-direction: column; padding: 0 18px }
	.games { display: flex; gap: 8px; align-items: center; justify-content: center; margin-top: auto; min-height: var(--space-control); color: var(--color-primary); font: var(--font-label); border-top: 1px solid var(--color-divider) }
	.games:hover { text-decoration: underline; text-underline-offset: 4px }
	ol li { display: grid; grid-template-columns: auto minmax(0, 1fr) auto; align-items: center; gap: 12px; min-height: 58px; border-top: 1px solid var(--color-divider) }
	.num { font: 700 19px/1.25 var(--sans) }
	.num .caption { display: block }
	.message { padding-block: 16px; color: var(--color-secondary) }
	ul li { container-type: inline-size }
	@media (max-width: 1119px) {
		.hero { background-position: center, right -65px center }
		.hero p { font-size: 16px }
		.panel { padding-inline: 10px }
		ol li { gap: 6px }
	}
	@media (max-width: 959px) {
		.grid { grid-template-columns: minmax(0, 1fr); gap: 12px }
		.hero { background-position: center, right -120px center }
		.panel { padding-inline: 16px }
		ol li { gap: 12px }
	}
	@media (max-width: 767px) {
		.page { padding-top: 12px; gap: 16px }
		.hero { text-align: center; padding: clamp(146px, 40vw, 200px) 12px 20px; background: linear-gradient(transparent 85px, var(--color-surface) clamp(158px, 45vw, 222px)), url('/valley.svg') 78% top / auto clamp(184px, 52vw, 256px) no-repeat var(--color-surface) }
		h1 { font-size: clamp(27px, 8.1vw, 44px) }
		.hero p { max-width: 42ch; margin: 10px auto 16px; font-size: 15px; text-wrap: balance }
		.actions { justify-content: center; gap: 8px }
		.actions .button { padding-inline: 10px; font-size: 14px }
		h2 { font-size: 20px; margin-bottom: 8px }
	}
</style>
