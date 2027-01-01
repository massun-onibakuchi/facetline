<script lang="ts">
	import type { HTMLInputAttributes } from "svelte/elements";

	/** A box that searches by name. The magnifier says "search", so the placeholder only says for what. */
	let { label, value = $bindable(""), element = $bindable(), ...rest }: {
		label: string;
		value?: string;
		element?: HTMLInputElement;
	} & Omit<HTMLInputAttributes, "value" | "class" | "aria-label"> = $props();
</script>

<div class="search">
	<svg width="18" height="18" viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true"><circle cx="8.5" cy="8.5" r="5.5" /><path d="M13 13l4.5 4.5" stroke-linecap="round" /></svg>
	<input class="input" type="search" maxlength="39" autocomplete="off" enterkeyhint="search" {...rest} aria-label={label} bind:this={element} bind:value />
</div>

<style>
	.search { position: relative; min-width: 0 }
	svg { position: absolute; left: 10px; top: calc(50% - 9px); color: var(--color-secondary); pointer-events: none }
	.input { padding-left: 34px; text-overflow: ellipsis }
</style>
