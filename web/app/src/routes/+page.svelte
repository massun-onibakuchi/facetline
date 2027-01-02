<script lang="ts">
  import { page } from "$app/state";
  import { BRAND, LEAGUE } from "#lib/brand.ts";
  import { integer } from "#lib/format.ts";
  import { address } from "#lib/arena/filter.ts";
  import BotName from "#lib/rating/BotName.svelte";
  import { words } from "#lib/text.ts";

  let { data } = $props();
  const lang = $derived(page.data.lang);
  const text = words(
    {
      title: LEAGUE, description: "Watch bots compete at two-, three- and four-player tables",
      watch: "Watch matches", enter: "Enter a bot", standings: "Standings", full: "Full standings",
      games: (n: number) => `Watch ${n}-player matches`,
      house: "House bots are shown for comparison and have no rank.",
      scale: "Rating · 95% interval",
      players: (seats: number) => `${seats} players`, rank: "Rank", unranked: "Unranked", rating: "Rating",
      pending: "Standings appear after the first rating calculation.",
      failed: "Standings are unavailable.", retry: "Retry",
      interval: (low: string, high: string) => `95% interval: ${low}–${high}`,
    },
    {
      title: "Splendor AI リーグ", description: "2人戦、3人戦、4人戦で競い合うbotの対局を観戦できます",
      watch: "対局を見る", enter: "bot を参加させる", standings: "ランキング", full: "全順位を見る",
      games: (n: number) => `${n}人戦を見る`,
      house: "ハウスbotは比較用のため、順位はつきません。",
      scale: "レート・95%推定区間",
      players: (seats: number) => `${seats}人対戦`, rank: "順位", unranked: "順位なし", rating: "レート",
      pending: "最初のレート計算が終わるとランキングを表示します。",
      failed: "ランキングを取得できませんでした。", retry: "再試行",
      interval: (low: string, high: string) => `95%推定区間：${low}～${high}`,
    },
  );
  const MEDALS = ["gold", "silver", "bronze"];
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

<section class="hero" aria-labelledby="hero-title">
  <div class="wrap">
    <h1 id="hero-title">{text.now.title}</h1>
    <p class="intro">{text.now.description}</p>
    <div class="actions">
      <a class="button primary" href="/arena"><svg viewBox="0 0 24 24" aria-hidden="true"><path fill="currentColor" stroke="none" d="M5 3v18l16-9Z" /></svg>{text.now.watch}</a>
      <a class="button" href="/docs">{text.now.enter}</a>
    </div>
  </div>
</section>

<section class="standings" aria-labelledby="standings-title">
  <div class="wrap">
    <h2 id="standings-title"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M7 3h10v5c0 5-2 8-5 8s-5-3-5-8V3Zm0 2H3v3c0 3 2 5 5 5m9-8h4v3c0 3-2 5-5 5m-4 3v4m-5 1h10" /></svg>{text.now.standings}</h2>
    {#snippet unavailable()}
      <span role="status">{text.now.failed} <a class="link" href="/" data-sveltekit-reload>{text.now.retry}</a></span>
    {/snippet}
    <div class="legend">
      {#if pending}
        <span>{text.now.pending}</span>
      {:else if failed}
        {@render unavailable()}
      {:else}
        {#if hasHouse}<span>{text.now.house}</span>{/if}
        {#if data.ladders.some(ladder => ladder.leaders?.length)}<span>{text.now.scale}</span>{/if}
      {/if}
    </div>
    <div class="ladders">
      {#each data.ladders as ladder (ladder.id)}
        <section class="panel" aria-labelledby="ladder-{ladder.id}">
          <h3 id="ladder-{ladder.id}"><a href="/standings/{ladder.id}">{text.now.players(ladder.seats)} <span>{text.now.full}</span><svg viewBox="0 0 24 24" aria-hidden="true"><path d="m9 5 7 7-7 7" /></svg></a></h3>
          {#if !ladder.leaders}
            {#if !failed}<p class="message">{@render unavailable()}</p>{/if}
          {:else if !ladder.leaders.length}
            {#if !pending}<p class="message">{text.now.pending}</p>{/if}
          {:else}
            <ul>
              {#each ladder.leaders as row (row.bot.id)}
                {const low = $derived(integer(lang, row.low))}
                {const high = $derived(integer(lang, row.high))}
                <li class={row.rank === null ? null : MEDALS[row.rank - 1]}>
                  <span class="rank">
                    {#if row.rank === null}<span aria-hidden="true">–</span><span class="sr">{text.now.unranked}</span>
                    {:else}<span class="sr">{text.now.rank}</span> {row.rank}{/if}
                  </span>
                  <BotName bot={row.bot} size={32} owner={false} />
                  <span class="rating"><span class="sr">{text.now.rating}</span> <strong>{integer(lang, row.rating)}</strong>
                    <span class="interval" title={text.now.interval(low, high)}>
                      <span aria-hidden="true">{low}–{high}</span>
                      <span class="sr">{text.now.interval(low, high)}</span>
                    </span>
                  </span>
                </li>
              {/each}
            </ul>
          {/if}
          <a class="games" href={address({ chosen: "all", seats: ladder.seats, q: "" })}>{text.now.games(ladder.seats)} <span aria-hidden="true">→</span></a>
        </section>
      {/each}
    </div>
  </div>
</section>

<style>
  .wrap { width: 88%; max-width: 1320px; margin: 0 auto }
  .hero { border-bottom: 1px solid var(--color-divider); background: radial-gradient(ellipse 38% 100% at 76% 60%, var(--color-selected), transparent) }
  .hero .wrap { padding-block: clamp(32px, 3vw, 54px); background: url(/stones.svg) right center / 42% 100% no-repeat }
  h1 { font: var(--font-display); font-size: clamp(40px, 4.65vw, 70px); line-height: 1.14; letter-spacing: -.055em }
  .intro { font: var(--font-intro); font-size: clamp(16px, 1.35vw, 20px); color: var(--color-secondary); margin-top: 10px; max-width: 59%; text-wrap: balance }
  .actions { display: flex; flex-wrap: wrap; gap: 12px; margin-top: 24px }
  .actions .button { min-height: var(--space-landing-action); padding: 0 24px; font-size: 16px }
  .standings .wrap { padding: 24px 0 40px }
  .legend { display: flex; justify-content: space-between; gap: 4px 16px; flex-wrap: wrap; font: var(--font-caption); color: var(--color-secondary); margin-bottom: 14px }
  h2 { display: flex; align-items: center; gap: 10px; margin-bottom: 6px; font-size: 24px }
  h2 svg { color: var(--color-primary); width: 26px; height: 26px }
  .actions svg, h2 svg, h3 svg { fill: none; stroke: currentColor; stroke-width: 1.8; stroke-linecap: round; stroke-linejoin: round }
  .actions svg { width: 19px; height: 19px }
  .ladders { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px }
  .panel { display: flex; flex-direction: column; padding: 0 16px }
  h3 a { display: flex; align-items: center; gap: 6px; min-height: 52px; font-size: 18px }
  h3 span { margin-left: auto; font: var(--font-caption); color: var(--color-secondary) }
  .games { display: flex; align-items: center; justify-content: center; gap: 8px; margin-top: auto; border-top: 1px solid var(--color-divider); min-height: 46px; font: var(--font-label) }
  .games:hover { color: var(--color-primary) }
  h3 a:hover { text-decoration: underline; text-underline-offset: 3px }
  h3 svg { width: 16px; height: 16px; color: var(--color-muted) }
  li { display: grid; grid-template-columns: 30px minmax(0, 1fr) auto; align-items: center; gap: 8px; min-height: 50px; padding: 2px 0; border-top: 1px solid var(--color-divider); font-variant-numeric: tabular-nums }
  .rank, .rating strong { font-size: 20px; line-height: 1.2; font-weight: 700 }
  .rank { display: grid; place-items: center; height: 34px }
  .gold { --medal: var(--color-medal-gold) }
  .silver { --medal: var(--color-medal-silver) }
  .bronze { --medal: var(--color-medal-bronze) }
  .gold, .silver, .bronze { background: linear-gradient(90deg, color-mix(in srgb, var(--medal) 16%, transparent), transparent 60%) }
  :is(.gold, .silver, .bronze) .rank { font-size: 17px; color: var(--color-background); background: linear-gradient(120deg, color-mix(in srgb, var(--medal), white 35%) 50%, var(--medal) 50%); clip-path: polygon(50% 0, 100% 25%, 100% 75%, 50% 100%, 0 75%, 0 25%) }
  .rating { text-align: right }
  .interval { display: block; font: var(--font-caption); color: var(--color-muted); white-space: nowrap }
  .message { padding: 20px 0; border-top: 1px solid var(--color-divider); color: var(--color-secondary) }
  @media (max-width: 1100px) {
    .ladders { gap: 12px }
    .panel { padding-inline: 12px }
    li { column-gap: 6px }
  }
  @media (max-width: 999px) { .ladders { grid-template-columns: minmax(0, 1fr) } }
  @media (max-width: 960px) {
    .wrap { width: auto; margin-inline: var(--gutter) }
    .hero .wrap { background-size: 38% auto }
    .actions .button { padding: 0 16px }
  }
  @media (max-width: 719px) {
    .hero { background: none }
    .hero .wrap { background: none; padding-block: 24px }
    h1 { font-size: clamp(28px, 8.7vw, 44px) }
    .intro { max-width: none }
    .actions { gap: 8px; margin-top: 16px }
    .actions .button { flex: auto; padding: 0 6px; min-height: 46px; font-size: 14px }
    .standings .wrap { padding-top: 16px }
    h2 { font-size: 20px }
  }
</style>
