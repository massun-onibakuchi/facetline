<script lang="ts">
  import { MediaQuery } from "svelte/reactivity";
  import { words } from "#lib/text.ts";
  import { BOX, CUTS, OUTLINES, SIGNAL, outline } from "./cuts.ts";
  import type { Facets } from "./facets.ts";

  /**
   * The cuts at both edges of the hero, which must be its positioned parent. The server draws them still; where
   * there is room and the reader accepts motion, a canvas takes over from the same picture and sets them moving.
   */
  const text = words({ pause: "Pause animation", play: "Play animation" }, { pause: "アニメーションを停止", play: "アニメーションを再生" });
  const still = Array.from({ length: OUTLINES }, (_, i) => outline(CUTS[0]!, (i + 0.5) / OUTLINES));
  const moves = new MediaQuery("(min-width: 780px) and (prefers-reduced-motion: no-preference)", false);

  let art = $state<SVGSVGElement>();
  let scene = $state.raw<Facets | null>(null);
  let paused = $state(false);
  $effect(() => scene?.run(!paused));

  function paint(canvas: HTMLCanvasElement): () => void {
    let gone = false;
    import("./facets.ts").then(({ facets }) => {
      if (!gone) scene = facets(canvas, art!, () => { scene = null; });
    }, () => {}); // not loaded: the still picture stays
    return () => { gone = true; scene?.dispose(); scene = null; };
  }
</script>

{#snippet edge()}
  {#each still as path, i}<path d={path} stroke={i < SIGNAL ? "var(--color-primary)" : "var(--color-divider)"} />{/each}
{/snippet}
<svg bind:this={art} class={["art", scene && "covered"]} viewBox="0 0 {BOX[0]} {BOX[1]}" preserveAspectRatio="none" aria-hidden="true">{@render edge()}</svg>
<svg class={["art right", scene && "covered"]} viewBox="0 0 {BOX[0]} {BOX[1]}" preserveAspectRatio="none" aria-hidden="true">{@render edge()}</svg>
{#if moves.current}
  <canvas class={[scene && "shown"]} aria-hidden="true" {@attach paint}></canvas>
{/if}
{#if scene}
  <button type="button" aria-label={paused ? text.now.play : text.now.pause} title={paused ? text.now.play : text.now.pause} onclick={() => { paused = !paused; }}>
    <svg viewBox="0 0 24 24" aria-hidden="true"><path d={paused ? "M8 5v14l11-7Z" : "M7 5h3v14H7Zm7 0h3v14h-3Z"} /></svg>
  </button>
{/if}

<style>
  /* The widest row of the copy is the Japanese buttons, 444px; the rest of the 580px is room to lean in. */
  .art { position: absolute; top: 0; left: 0; width: min(50% - 290px, 27%, 520px); height: 100%; pointer-events: none; fill: none; stroke-width: 1.1; transition: opacity 600ms ease-out }
  .art path { vector-effect: non-scaling-stroke }
  .right { left: auto; right: 0; transform: scaleX(-1) }
  .covered { opacity: 0 }
  /* The renderer reads both colors from here. */
  canvas { position: absolute; inset: 0; width: 100%; height: 100%; pointer-events: none; color: var(--color-primary); border-color: var(--color-divider); opacity: 0; transition: opacity 600ms ease-out }
  .shown { opacity: 1 }
  button { position: absolute; z-index: 2; right: 12px; bottom: 12px; display: grid; place-items: center; width: var(--space-control); height: var(--space-control); border-radius: var(--radius-md); background: var(--color-background); color: var(--color-muted) }
  button:hover { color: var(--color-text); background: var(--color-hover) }
  button svg { width: 18px; height: 18px; fill: currentColor }
  @media (max-width: 779px) { .art { display: none } }
</style>
