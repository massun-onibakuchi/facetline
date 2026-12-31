<script lang="ts">
  import { page } from "$app/state";
  import { integer, time } from "#lib/format.ts";
  import { words } from "#lib/text.ts";
  import { sparkPaths, type Sample } from "./standings.ts";

  let { points, from, to, domain }: {
    points: Sample[]; from: number; to: number; domain: { min: number; max: number };
  } = $props();
  const plot = $derived(sparkPaths(points, from, to, domain));
  const lang = $derived(page.data.lang);
  const text = words(
    { none: "No rating history", range: (a: string, b: string, c: string, d: string) => `First estimate ${a} on ${b}; latest ${c} on ${d} (UTC).` },
    { none: "レート履歴なし", range: (a: string, b: string, c: string, d: string) => `最初の推定値 ${a}（${b}）、最新 ${c}（${d}、UTC）。` },
  );
</script>

{#if plot.end && plot.first && plot.last && plot.firstRating !== null && plot.lastRating !== null}
  <svg viewBox="0 0 200 28" role="img" aria-label={text.now.range(integer(lang, plot.firstRating), time(lang, plot.first, "date", "UTC"), integer(lang, plot.lastRating), time(lang, plot.last, "date", "UTC"))}>
    {#each plot.segments as segment}
      {#if segment.length > 1}
        <polyline points={segment.map((p) => `${p.x},${p.y}`).join(" ")} fill="none" stroke="var(--color-text)" stroke-width="1.5" stroke-linejoin="round" vector-effect="non-scaling-stroke" />
      {:else if segment[0]}
        <circle cx={segment[0].x} cy={segment[0].y} r="2" fill="var(--color-text)" />
      {/if}
    {/each}
    <circle cx={plot.end.x} cy={plot.end.y} r="3" fill="var(--color-primary)" />
  </svg>
{:else}
  <span class="empty" aria-label={text.now.none}>—</span>
{/if}

<style>
  svg { width: 200px; height: 28px; max-width: 100%; overflow: visible }
  .empty { color: var(--color-muted) }
</style>
