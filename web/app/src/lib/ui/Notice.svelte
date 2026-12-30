<script lang="ts">
	import type { Snippet } from "svelte";

	/** Says why there is nothing to see, and what can be done about it. */
	let { title, children, action }: { title: string; children?: Snippet; action?: Snippet } = $props();
</script>

<div class="notice" role="status">
	<h2>{title}</h2>
	{#if children}<p class="secondary">{@render children()}</p>{/if}
	{#if action}{@render action()}{/if}
</div>

<style>
	.notice { display: grid; gap: 12px; justify-items: center; text-align: center; padding: 56px 16px }
	p { max-width: 52ch }
</style>
