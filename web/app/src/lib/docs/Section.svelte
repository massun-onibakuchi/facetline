<script lang="ts">
	import type { Snippet } from "svelte";
	import { page } from "$app/state";

	/** A section of a page of the docs, with an anchor to link to it. */
	let { id, title, level = 2, children }: { id: string; title: string; level?: 2 | 3; children: Snippet } = $props();
	const label = $derived(page.data.lang === "ja" ? `「${title}」へのリンク` : `Link to ${title}`);
</script>

<section {id} class="section">
	<svelte:element this={`h${level}`} class={["heading", level === 3 && "sub"]}>
		{title}<a class="anchor" href="#{id}" aria-label={label}>#</a>
	</svelte:element>
	{@render children()}
</section>

<style>
	.section { display: grid; gap: 12px; scroll-margin-top: 16px; min-width: 0 }
	.heading { display: flex; align-items: baseline; gap: 8px }
	.sub { font: 700 18px/1.4 var(--sans) }
	.anchor { color: var(--color-muted); opacity: 0; padding: 0 6px; font: var(--font-label); transition: opacity 120ms ease-out }
	.heading:hover .anchor, .anchor:focus-visible { opacity: 1 }
	@media (hover: none) { .anchor { opacity: .6 } }
</style>
