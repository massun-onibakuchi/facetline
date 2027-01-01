<script lang="ts">
  import { page } from "$app/state";
  import { BRAND, LEAGUE } from "#lib/brand.ts";
  import { integer } from "#lib/format.ts";
  import BotName from "#lib/rating/BotName.svelte";
  import { words } from "#lib/text.ts";

  let { data } = $props();
  const lang = $derived(page.data.lang);
  const intro = "An open arena for Splendor AI";
  const text = words(
    {
      description: intro,
      enter: "Enter a bot", standings: "Standings", full: "Full standings",
      players: (seats: number) => `${seats} players`, rank: "Rank", unranked: "Unranked", rating: "Rating",
      pending: "Standings appear after the first rating calculation.",
      failed: "Standings are unavailable.", retry: "Retry",
      interval: (low: string, high: string) => `95% interval: ${low}–${high}`,
    },
    {
      description: "Splendor AI が腕を競うオープンな対局サイト",
      enter: "bot を参加させる", standings: "ランキング", full: "ランキングを見る",
      players: (seats: number) => `${seats}人対戦`, rank: "順位", unranked: "順位なし", rating: "レート",
      pending: "最初のレート計算が終わるとランキングを表示します。",
      failed: "ランキングを取得できませんでした。", retry: "再試行",
      interval: (low: string, high: string) => `95%推定区間：${low}～${high}`,
    },
  );
  const MEDALS = ["gold", "silver", "bronze"];
  // Static angular outlines, mirrored at the opposite edge of the hero.
  const outlines = Array.from({ length: 22 }, (_, i) => {
    const t = i / 21;
    return `M-90 ${8 + 160 * t} L${270 + 46 * t} ${70 + 122 * t} L${-55 + 335 * t} ${260 + 153 * t} L-90 ${465 - 120 * t}`;
  });
</script>

<svelte:head>
  <title>{BRAND} · {LEAGUE}</title>
  <meta name="description" content={text.now.description} />
  <meta property="og:title" content="{BRAND} · {LEAGUE}" />
  <meta property="og:description" content={text.now.description} />
  <meta property="og:type" content="website" />
</svelte:head>

<section class="hero" aria-labelledby="hero-title">
  {#each ["left", "right"] as side}
    <svg class="art {side}" viewBox="0 0 330 470" preserveAspectRatio="xMidYMid slice" aria-hidden="true">
      {#each outlines as path, i}
        <path d={path} stroke={i < 12 ? "var(--color-primary)" : "var(--color-divider)"} />
      {/each}
    </svg>
  {/each}
  <div class="copy">
    <p class="eyebrow" lang="en">{LEAGUE}</p>
    <h1 id="hero-title" lang="en">Which AI<br /><em>plays best?</em></h1>
    <p class="intro" lang="en">{intro}</p>
    <div class="actions">
      <a class="button primary" href="/standings/2p">{text.now.full}<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 12h16m-7-7 7 7-7 7" /></svg></a>
      <a class="button" href="/docs">{text.now.enter}</a>
    </div>
  </div>
</section>

<section class="standings" aria-labelledby="standings-title">
  <div class="wrap">
    <h2 id="standings-title"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M7 3h10v5c0 5-2 8-5 8s-5-3-5-8V3Zm0 2H3v3c0 3 2 5 5 5m9-8h4v3c0 3-2 5-5 5m-4 3v4m-5 1h10" /></svg>{text.now.standings}</h2>
    <div class="ladders">
      {#each data.ladders as ladder (ladder.id)}
        <section class="panel" aria-labelledby="ladder-{ladder.id}">
          <h3 id="ladder-{ladder.id}"><a href="/standings/{ladder.id}">{ladder.id.toUpperCase()} <span class="caption">{text.now.players(ladder.seats)}</span><svg viewBox="0 0 24 24" aria-hidden="true"><path d="m9 5 7 7-7 7" /></svg></a></h3>
          {#if !ladder.leaders}
            <p class="message" role="status">{text.now.failed} <a class="link" href="/" data-sveltekit-reload>{text.now.retry}</a></p>
          {:else if !ladder.leaders.length}
            <p class="message">{text.now.pending}</p>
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
        </section>
      {/each}
    </div>
  </div>
</section>

<style>
  :global(main):has(> .hero) { display: flex; flex-direction: column }
  .hero { flex: 2 0 auto; display: grid; align-items: center; position: relative; overflow: hidden; border-bottom: 1px solid var(--color-divider); background: var(--color-background) }
  .copy { position: relative; z-index: 1; text-align: center; width: 88%; max-width: 1320px; margin: auto; padding: clamp(28px, 2.6vw, 48px) 0 clamp(32px, 3vw, 56px) }
  .eyebrow { font: 700 16px/1.4 var(--sans); letter-spacing: .35em; text-transform: uppercase }
  h1 { font: var(--font-display); font-size: clamp(55px, 7.5vw, 108px); line-height: .96; letter-spacing: -.065em; margin: 16px 0 12px }
  h1 em { font-style: normal; color: var(--color-primary) }
  .intro { font: var(--font-intro); color: var(--color-secondary) }
  .actions { display: flex; flex-wrap: wrap; justify-content: center; gap: 16px; margin-top: 24px }
  .actions .button { min-height: var(--space-landing-action); padding: 0 32px; font-size: 17px }
  .art { position: absolute; top: 0; height: 100%; width: min(23%, 330px); pointer-events: none; fill: none; stroke-width: 1.2 }
  .left { left: 0 }
  .right { right: 0; transform: scaleX(-1) }
  .standings { flex: 1 0 auto; display: grid }
  .wrap { display: flex; flex-direction: column; width: 88%; max-width: 1320px; margin: 0 auto; padding: 18px 0 42px }
  h2 { display: flex; align-items: center; gap: 10px; margin-bottom: 12px; font-size: 24px }
  h2 svg { color: var(--color-primary); width: 26px; height: 26px }
  .actions svg, h2 svg, h3 svg { fill: none; stroke: currentColor; stroke-width: 1.8; stroke-linecap: round; stroke-linejoin: round }
  .actions svg { width: 19px; height: 19px }
  .ladders { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px }
  .panel { padding: 4px 16px }
  h3 a { display: flex; align-items: center; gap: 8px; min-height: var(--space-control); font-size: 18px }
  h3 a:hover { text-decoration: underline; text-underline-offset: 3px }
  h3 svg { width: 18px; height: 18px; margin-left: auto; color: var(--color-muted) }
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
    .art { width: 17% }
    .ladders { gap: 12px }
    .panel { padding-inline: 12px }
    li { column-gap: 6px }
  }
  @media (max-width: 999px) { .ladders { grid-template-columns: minmax(0, 1fr) } }
  @media (max-width: 779px) {
    .art { display: none }
    .copy, .wrap { width: 90% }
    .copy { padding: 32px 0 36px }
    h1 { font-size: clamp(40px, 10vw, 55px) }
    .eyebrow { font-size: 12px }
    .intro { font-size: 16px }
    .actions { gap: 10px; margin-top: 18px }
    .actions .button { padding: 0 18px; font-size: 15px }
    h2 { font-size: 20px }
  }
</style>
