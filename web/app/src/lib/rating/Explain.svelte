<script lang="ts">
	import type { Snippet } from "svelte";

	/** An info button whose explanation opens by click, focus and hover, and closes with Escape. */
	let { label, children }: { label: string; children: Snippet } = $props();
	let open = $state(false), hover = $state(false), focus = $state(false);
	let pop = $state<HTMLElement>();
	let shift = $state(0);
	const shown = $derived(open || hover || focus);
	const id = $props.id();

	// The note stays inside the screen however near its edge the button is.
	$effect(() => {
		if (!shown || !pop) return;
		const box = pop.getBoundingClientRect(), edge = 8;
		const now = shift;
		const left = box.left - now, right = box.right - now;
		shift = left < edge ? edge - left : right > innerWidth - edge ? innerWidth - edge - right : 0;
	});
</script>

<span
	class="explain" role="presentation" onpointerenter={() => (hover = true)} onpointerleave={() => (hover = false)}
	onfocusin={() => (focus = true)} onfocusout={(e) => { focus = false; if (!e.currentTarget.contains(e.relatedTarget as Node | null)) open = false; }}
>
	<button
		type="button" aria-label={label} aria-expanded={shown} aria-describedby={shown ? id : undefined}
		onclick={() => (open = !open)} onkeydown={(e) => { if (e.key === "Escape") { open = false; hover = false; } }}
	>
		<svg width="16" height="16" viewBox="0 0 16 16" aria-hidden="true"><circle cx="8" cy="8" r="7" fill="none" stroke="currentColor" stroke-width="1.4" /><path d="M8 7v4.5M8 4.5v1" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" /></svg>
	</button>
	{#if shown}<span class="pop" role="tooltip" {id} bind:this={pop} style="transform: translateX(calc(-50% + {shift}px))">{@render children()}</span>{/if}
</span>

<style>
	.explain { position: relative; display: inline-flex; vertical-align: middle }
	button { display: inline-flex; align-items: center; justify-content: center; width: 28px; height: 28px; color: var(--color-muted); border-radius: 50% }
	button:hover, button[aria-expanded="true"] { color: var(--color-text) }
	.pop {
		position: absolute; z-index: 5; top: 100%; left: 50%; width: 280px; max-width: calc(100vw - 16px); padding: 12px; margin-top: 4px;
		background: var(--color-raised); border: 1px solid var(--color-divider); border-radius: var(--radius-md); font: var(--font-caption); color: var(--color-text);
		white-space: normal; text-align: left; font-weight: 500
	}
</style>
