<script lang="ts">
  import { page } from "$app/state";
  import { BRAND, LEAGUE } from "#lib/brand.ts";
  import Sparkline from "#lib/home/Sparkline.svelte";
  import { LADDERS, sparkDomain } from "#lib/home/standings.ts";
  import { integer } from "#lib/format.ts";
  import BotName from "#lib/rating/BotName.svelte";
  import Switch from "#lib/ui/Switch.svelte";
  import { words } from "#lib/text.ts";

  let { data } = $props();
  const lang = $derived(page.data.lang);
  const text = words(
    {
      league: LEAGUE, title: "Which AI", best: "plays best?", intro: "Watch bots compete, study their moves, or enter your own.",
      open: "Open Arena", enter: "Enter a bot", standings: "Standings", full: "Full standings",
      ladder: "Ladder", rank: "Rank", bot: "Bot", history: "Last 30 days", rating: "Rating", games: "Games",
      empty: "No ranked bots yet", emptyWhy: "Bots appear once they meet the official listing conditions.",
      failed: "Standings are unavailable.", historyFailed: "Rating history is unavailable.", retry: "Retry",
      interval: (low: string, high: string) => `95% interval: ${low}–${high}`,
    },
    {
      league: "宝石の煌き AIリーグ", title: "どの AI が", best: "最強か？", intro: "bot の対局を観戦し、指し手を研究し、自分の bot を参加させましょう。",
      open: "アリーナを開く", enter: "bot を参加させる", standings: "順位表", full: "順位表をすべて見る",
      ladder: "ラダー", rank: "順位", bot: "bot", history: "直近30日", rating: "レート", games: "対局数",
      empty: "順位のある bot はまだいません", emptyWhy: "掲載条件を満たすと公式順位表に表示されます。",
      failed: "順位表を取得できませんでした。", historyFailed: "レート履歴を取得できませんでした。", retry: "再試行",
      interval: (low: string, high: string) => `95%推定区間：${low}～${high}`,
    },
  );
  const domain = $derived(sparkDomain(data.history));
  const series = $derived(new Map(data.history.map((s) => [s.bot.id, s.points])));
  const home = (ladder: string) => ladder === "2p" ? "/" : `/?ladder=${ladder}`;
  const retry = $derived(home(data.ladder));
  // Static angular outlines, mirrored at the opposite edge of the hero.
  const outlines = Array.from({ length: 22 }, (_, i) => {
    const t = i / 21;
    return `M-90 ${8 + 160 * t} L${270 + 46 * t} ${70 + 122 * t} L${-55 + 335 * t} ${260 + 153 * t} L-90 ${465 - 120 * t}`;
  });
</script>

<svelte:head>
  <title>{BRAND} · {text.now.league}</title>
  <meta name="description" content={text.now.intro} />
  <meta property="og:title" content="{BRAND} · {text.now.league}" />
  <meta property="og:description" content={text.now.intro} />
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
    <p class="eyebrow">{text.now.league}</p>
    <h1 id="hero-title">{text.now.title}<br /><em>{text.now.best}</em></h1>
    <p class="intro">{text.now.intro}</p>
    <div class="actions">
      <a class="button primary" href="/arena">{text.now.open}<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 12h16m-7-7 7 7-7 7" /></svg></a>
      <a class="button" href="/docs">{text.now.enter}</a>
    </div>
  </div>
</section>

<section class="standings" aria-labelledby="standings-title">
  <div class="wrap">
    <header class="heading">
      <div class="controls">
        <h2 id="standings-title"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M7 3h10v5c0 5-2 8-5 8s-5-3-5-8V3Zm0 2H3v3c0 3 2 5 5 5m9-8h4v3c0 3-2 5-5 5m-4 3v4m-5 1h10" /></svg>{text.now.standings}</h2>
        <Switch label={text.now.ladder} options={LADDERS.map((l) => ({ value: l, label: l.toUpperCase() }))} value={data.ladder} href={home} />
      </div>
      <a class="full" href="/standings/{data.ladder}?period=30d">{text.now.full}<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M5 19 19 5M8 5h11v11" /></svg></a>
    </header>
    {#if data.status === "failed"}
      <p class="message" role="status">{text.now.failed} <a class="link" href={retry} data-sveltekit-reload>{text.now.retry}</a></p>
    {:else if !data.rows.length}
      <div class="message"><strong>{text.now.empty}</strong><p>{text.now.emptyWhy}</p></div>
    {:else}
      {#if data.historyFailed}
        <p class="message" role="status">{text.now.historyFailed} <a class="link" href={retry} data-sveltekit-reload>{text.now.retry}</a></p>
      {/if}
      <p class="mobileWindow caption">{text.now.history}</p>
      <table>
        <thead><tr>
          <th scope="col">{text.now.rank}</th><th scope="col">{text.now.bot}</th>
          <th scope="col" class="history">{text.now.history}</th>
          <th scope="col" class="rating">{text.now.rating}</th><th scope="col" class="games">{text.now.games}</th>
        </tr></thead>
        <tbody>
          {#each data.rows as row (row.bot.id)}
            <tr>
              <td class="rank">{row.official.rank}</td>
              <td class="identity">
                <BotName bot={row.bot} size={32} owner={false} />
                <div class="mobilePlot">
                  {#if !data.historyFailed}<Sparkline points={series.get(row.bot.id) ?? []} from={data.from} to={data.to} {domain} />{/if}
                </div>
              </td>
              <td class="history">
                {#if !data.historyFailed}<Sparkline points={series.get(row.bot.id) ?? []} from={data.from} to={data.to} {domain} />{:else}—{/if}
              </td>
              <td class="rating"><strong>{integer(lang, row.official.rating)}</strong>
                <span class="interval" title={text.now.interval(integer(lang, row.official.low), integer(lang, row.official.high))}>
                  <span aria-hidden="true">{integer(lang, row.official.low)}–{integer(lang, row.official.high)}</span>
                  <span class="sr">{text.now.interval(integer(lang, row.official.low), integer(lang, row.official.high))}</span>
                </span>
              </td>
              <td class="games">{integer(lang, row.games)}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    {/if}
  </div>
</section>

<style>
  .hero { position: relative; overflow: hidden; border-bottom: 1px solid var(--color-divider); background: var(--color-background) }
  .copy { position: relative; z-index: 1; text-align: center; width: 88%; max-width: 1320px; margin: auto; padding: clamp(30px, 3.2vw, 52px) 0 clamp(36px, 4vw, 64px) }
  .eyebrow { font: 700 16px/1.4 var(--sans); letter-spacing: .35em; text-transform: uppercase }
  h1 { font: var(--font-display); font-size: clamp(55px, 7.5vw, 108px); line-height: .96; letter-spacing: -.065em; margin: 16px 0 12px }
  h1 em { font-style: normal; color: var(--color-primary) }
  :global(:lang(ja)) h1 { line-height: 1.16; letter-spacing: -.04em; font-size: clamp(40px, 6vw, 90px); word-break: auto-phrase }
  .intro { font: var(--font-intro); color: var(--color-secondary) }
  .actions { display: flex; flex-wrap: wrap; justify-content: center; gap: 16px; margin-top: 24px }
  .actions .button { min-height: var(--space-landing-action); padding: 0 32px; font-size: 17px }
  .art { position: absolute; top: 0; height: 100%; width: min(23%, 330px); pointer-events: none; fill: none; stroke-width: 1.2 }
  .left { left: 0 }
  .right { right: 0; transform: scaleX(-1) }
  .wrap { width: 88%; max-width: 1320px; margin: 0 auto; padding: 18px 0 42px }
  .heading, .controls, h2, .full { display: flex; align-items: center }
  .heading { justify-content: space-between; gap: 12px; flex-wrap: wrap; margin-bottom: 12px }
  .controls { gap: 20px; flex-wrap: wrap }
  h2 { gap: 10px; font-size: 24px }
  h2 svg { color: var(--color-primary); width: 26px; height: 26px }
  .full { gap: 6px; font: var(--font-label); min-height: 44px }
  .full:hover { text-decoration: underline }
  .full svg, .actions svg, h2 svg { fill: none; stroke: currentColor; stroke-width: 1.8; stroke-linecap: round; stroke-linejoin: round }
  .full svg, .actions svg { width: 19px; height: 19px }
  table { width: 100%; border-collapse: collapse; table-layout: fixed; font-variant-numeric: tabular-nums }
  th { text-align: left; color: var(--color-muted); font: var(--font-caption); padding: 8px 10px; border-bottom: 1px solid var(--color-divider) }
  th:first-child { width: 12% }
  th:nth-child(2) { width: 25% }
  th.history { width: 28% }
  th.rating { width: 20% }
  th.games { width: 15% }
  td { height: 64px; padding: 6px 10px; border-bottom: 1px solid var(--color-divider); vertical-align: middle }
  .rank, .rating strong { font-size: 22px; font-weight: 700 }
  .rating, .games { text-align: right }
  td.games { font: var(--font-data); font-variant-numeric: tabular-nums }
  .interval { display: block; font: var(--font-caption); color: var(--color-muted); white-space: nowrap }
  .mobilePlot, .mobileWindow { display: none }
  .message { padding: 24px 0; color: var(--color-secondary) }
  @media (max-width: 1100px) { .art { width: 17% } }
  @media (max-width: 779px) {
    .art { display: none }
    .copy, .wrap { width: 90% }
    .copy { padding: 32px 0 36px }
    h1 { font-size: clamp(40px, 10vw, 55px) }
    .eyebrow { font-size: 12px }
    .intro { font-size: 16px }
    .actions { gap: 10px; margin-top: 18px }
    .actions .button { padding: 0 18px; font-size: 15px }
    .controls { gap: 8px; justify-content: space-between; width: 100% }
    .heading { gap: 0; margin-bottom: 4px }
    h2 { font-size: 20px }
    .full { margin-left: auto; font-size: 14px }
    .history { display: none }
    .mobilePlot { display: block; margin-top: 4px }
    .mobileWindow { display: block; margin-bottom: 4px }
    th:first-child { width: 12% }
    th:nth-child(2) { width: 49% }
    th.rating { width: 23% }
    th.games { width: 16% }
    th, td { padding-inline: 4px }
    .rank, .rating strong { font-size: 17px }
    .interval { font-size: 11px }
  }
  @media (max-width: 520px) {
    .games { display: none }
    th:first-child { width: 13% }
    th:nth-child(2) { width: 56% }
    th.rating { width: 31% }
  }
</style>
