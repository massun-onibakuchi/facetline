<script lang="ts">
	import type { Snippet } from "svelte";
	import { words } from "#lib/text.ts";

	/** The filters of a list: `bar` holds what stays in view, and a button at its end opens the rest. */
	let { bar, children, open = $bindable(false) }: { bar: Snippet; children: Snippet; open?: boolean } = $props();

	const text = words({ filters: "Filters" }, { filters: "絞り込み" });
	const id = $props.id();
</script>

<div class="filters dense">
	{@render bar()}
	<button class="button" type="button" title={text.now.filters} aria-expanded={open} aria-controls={id} onclick={() => (open = !open)}>
		<svg width="18" height="18" viewBox="0 0 18 18" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" aria-hidden="true"><path d="M2 5h6M13 5h3M2 13h3M10 13h6" /><circle cx="10.5" cy="5" r="2.2" /><circle cx="7.5" cy="13" r="2.2" /></svg>
		<span class="word">{text.now.filters}</span>
	</button>
	<div {id} class="panel" role="group" aria-label={text.now.filters} hidden={!open}>{@render children()}</div>
</div>

<style>
	.filters { display: flex; flex-wrap: wrap; align-items: center; gap: 8px }
	.button { padding: 0 12px }
	.button[aria-expanded="true"] { background: var(--color-raised) }
	.panel { flex: 1 0 100%; display: flex; flex-wrap: wrap; align-items: end; gap: 8px; min-width: 0; padding: 12px }
	.panel > :global(*) { flex: 0 1 160px; min-width: 0 }
	.panel > :global(.wide) { flex-basis: 280px }
	.panel > :global(.check) { flex-basis: auto }
	.panel > :global(.whole) { flex: 1 0 100% }
	@media (max-width: 767px) {
		.button { width: var(--control); padding: 0 }
		.word { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%) }
		.panel > :global(*) { flex: 1 1 calc(50% - 4px) }
		.panel > :global(.wide), .panel > :global(.check) { flex-basis: 100% }
	}
</style>
