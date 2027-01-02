<script lang="ts" generics="V extends string">
	/** One choice among a few, as links or buttons. `line` underlines the chosen one, `fill` fills it. */
	let { label, options, value, look = "fill", href, choose }: {
		label: string;
		options: { value: V; label: string }[];
		value: V;
		look?: "fill" | "line";
		href?: (value: V) => string;
		choose?: (value: V) => void;
	} = $props();
</script>

<div class="switch {look}" role="group" aria-label={label}>
	{#each options as option (option.value)}
		{#if href}
			<a href={href(option.value)} aria-current={option.value === value ? "true" : undefined} data-sveltekit-reset="false">{option.label}</a>
		{:else}
			<button type="button" aria-pressed={option.value === value} onclick={() => choose?.(option.value)}>{option.label}</button>
		{/if}
	{/each}
</div>

<style>
	.switch { display: flex; gap: 4px }
	a, button { display: inline-flex; align-items: center; justify-content: center; min-height: var(--control); min-width: 56px; padding: 0 14px; border-radius: var(--radius-md); font: var(--font-label); color: var(--color-secondary); white-space: nowrap; transition: background-color 120ms ease-out }
	:global(.dense) a, :global(.dense) button { min-width: 44px; padding-inline: 12px }
	a:hover, button:hover { color: var(--color-text); background: var(--color-hover) }
	.fill [aria-current], .fill [aria-pressed="true"] { background: var(--color-selected); color: var(--color-primary) }
	.fill { background: var(--color-surface); border: 1px solid var(--color-divider); padding: 2px; border-radius: var(--radius-md); gap: 0 }
	.fill a, .fill button { border-radius: 6px }
	.line a, .line button { border-radius: 0; border-bottom: 3px solid transparent; padding-top: 3px }
	.line [aria-current], .line [aria-pressed="true"] { border-bottom-color: var(--color-primary); color: var(--color-text) }
</style>
