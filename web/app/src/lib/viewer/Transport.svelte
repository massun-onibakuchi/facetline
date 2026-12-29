<script lang="ts">
	import type { Viewer, ViewerState } from "@gemgate/viewer";
	import { SPEEDS } from "@gemgate/viewer";
	import { page } from "$app/state";
	import { text } from "./words.ts";

	let { viewer, st, dense = false }: { viewer: Viewer; st: ViewerState; dense?: boolean } = $props();
	const live = $derived(st.mode !== "replay");
	const span = $derived(Math.max(st.last - st.first, 1));
	const lastDecision = $derived(st.replay ? Math.max(st.replay.decisions - 1, 0) : 0);
	const counter = $derived(
		live ? text.now.turn(st.position?.observation.turn ?? 0)
			: st.marked ? (st.marked.decision !== null ? text.now.counter(st.marked.decision, lastDecision) : text.now.automatic)
				: st.at === 0 ? text.now.atStart : text.now.atEnd,
	);
	const canBack = $derived(st.at > st.first);
	const canForward = $derived(st.at < st.last);
</script>

<div class={["transport", dense && "dense"]} role="group" aria-label={text.now.transport}>
	{#if !live}
		<button type="button" class="btn" onclick={() => viewer.first()} disabled={!canBack} aria-label={text.now.first} title={text.now.first}>
			<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6 5h2v14H6zM20 5v14L9 12z" /></svg>
		</button>
	{/if}
	<button type="button" class="btn" onclick={() => viewer.step(-1)} disabled={!canBack} aria-label={live ? text.now.back : text.now.previous} title={live ? text.now.back : text.now.previous}>
		<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M17 5v14L6 12z" /></svg>
	</button>
	{#if !live}
		<button type="button" class="btn go" onclick={() => viewer.toggle()} aria-label={st.playing ? text.now.pause : text.now.play} title={st.playing ? text.now.pause : text.now.play} aria-pressed={st.playing}>
			{#if st.playing}<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M7 5h4v14H7zM13 5h4v14h-4z" /></svg>{:else}<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M8 5v14l11-7z" /></svg>{/if}
		</button>
	{/if}
	<button type="button" class="btn" onclick={() => viewer.step(1)} disabled={!canForward} aria-label={live ? text.now.forward : text.now.next} title={live ? text.now.forward : text.now.next}>
		<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M7 5v14l11-7z" /></svg>
	</button>
	{#if live}
		<button type="button" class={["btn follow", st.following && "on"]} onclick={() => viewer.last()} aria-pressed={st.following} title={text.now.following}>
			{#if st.mode === "live"}<span class="dot" aria-hidden="true"></span>{text.now.follow}{:else}{text.now.last}{/if}
		</button>
	{:else}
		<button type="button" class="btn" onclick={() => viewer.last()} disabled={!canForward} aria-label={text.now.last} title={text.now.last}>
			<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M16 5h2v14h-2zM4 5v14l11-7z" /></svg>
		</button>
		<input class="scrub" type="range" min={st.first} max={st.last} step="1" value={st.at} style="--p: {((st.at - st.first) / span) * 100}%"
			aria-label={text.now.position} aria-valuetext={counter} oninput={(e) => viewer.seek(Number(e.currentTarget.value))} />
	{/if}
	<span class="count num" aria-live="off">{counter}</span>
	{#if !live}
		<label class="speed">
			<span class="sr">{text.now.speed}</span>
			<select value={st.speed} onchange={(e) => viewer.setSpeed(Number(e.currentTarget.value))}>
				{#each SPEEDS as speed (speed)}<option value={speed}>{speed}×</option>{/each}
			</select>
		</label>
	{/if}
</div>

<style>
	.transport { display: flex; align-items: center; gap: 6px; background: var(--color-surface); border: 1px solid var(--color-divider); border-radius: var(--radius-lg); padding: 6px 8px; min-width: 0 }
	.btn { display: inline-flex; align-items: center; justify-content: center; gap: 6px; min-width: 44px; min-height: 44px; border: 1px solid var(--color-divider); border-radius: var(--radius-md); background: var(--color-raised); font: var(--font-label); transition: background-color 120ms ease-out }
	.btn:hover:not(:disabled) { background: var(--color-hover) }
	.btn:disabled { opacity: .4; cursor: default }
	.btn svg { width: 18px; height: 18px; fill: currentColor }
	.go { background: var(--color-action); border-color: var(--color-action); color: var(--color-on-action) }
	.go:hover:not(:disabled) { background: var(--color-action-hover) }
	.follow { padding: 0 12px }
	.follow.on { border-color: var(--color-primary) }
	.scrub { flex: 1; min-width: 60px; height: 44px; appearance: none; background: transparent; cursor: pointer; margin: 0 4px }
	.scrub::-webkit-slider-runnable-track { height: 6px; border-radius: 999px; background: linear-gradient(90deg, var(--color-primary) var(--p), var(--color-score-fill) var(--p)) }
	.scrub::-moz-range-track { height: 6px; border-radius: 999px; background: var(--color-score-fill) }
	.scrub::-moz-range-progress { height: 6px; border-radius: 999px; background: var(--color-primary) }
	.scrub::-webkit-slider-thumb { appearance: none; width: 16px; height: 16px; margin-top: -5px; border-radius: 50%; background: var(--color-text); border: 0 }
	.scrub::-moz-range-thumb { width: 16px; height: 16px; border-radius: 50%; background: var(--color-text); border: 0 }
	.count { font: var(--font-data); color: var(--color-secondary); white-space: nowrap; padding: 0 6px; text-align: center }
	.speed select { min-height: 44px; background: var(--color-raised); border: 1px solid var(--color-divider); border-radius: var(--radius-md); padding: 0 8px }
	.dense { padding: 4px 6px; gap: 4px }
	.dense .btn { min-width: 40px; min-height: 40px }
	@media (max-width: 520px) {
		.transport { flex-wrap: wrap; gap: 4px; padding: 4px }
		.speed { order: 1; margin-left: auto }
		.scrub { order: 2; flex: 1 1 140px }
		.count { order: 3 }
	}
</style>
