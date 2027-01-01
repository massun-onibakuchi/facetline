<script lang="ts" module>
	/** One active filter, and the address of the list without it. */
	export interface Chip { key: string; label: string; href: string }
</script>

<script lang="ts">
	import { words } from "#lib/text.ts";

	/** The active filters of a list, each of which removes itself, then the link that removes them all. */
	let { chips, reset }: { chips: Chip[]; reset: string } = $props();

	const text = words(
		{ active: "Active filters", remove: (what: string) => `Remove filter: ${what}`, reset: "Reset" },
		{ active: "適用中の絞り込み", remove: (what: string) => `絞り込みを外す：${what}`, reset: "リセット" },
	);
</script>

{#if chips.length}
	<div class="active" data-sveltekit-reset="false">
		<ul aria-label={text.now.active}>
			{#each chips as chip (chip.key)}
				<li>
					<a class="chip" href={chip.href} aria-label={text.now.remove(chip.label)} title={text.now.remove(chip.label)}>
						<span class="clip">{chip.label}</span>
						<svg width="14" height="14" viewBox="0 0 14 14" aria-hidden="true"><path d="M3 3l8 8M11 3l-8 8" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" /></svg>
					</a>
				</li>
			{/each}
		</ul>
		<a class="reset link" href={reset}>{text.now.reset}</a>
	</div>
{/if}

<style>
	.active, ul { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; min-width: 0 }
	ul { display: contents }
	li { min-width: 0; max-width: 100% }
	.chip { display: inline-flex; align-items: center; gap: 8px; min-height: var(--space-control-compact); max-width: 100%; padding: 0 12px; background: var(--color-raised); border: 1px solid var(--color-divider); border-radius: var(--radius-md); font: var(--font-data); transition: background-color 120ms ease-out }
	.chip:hover { background: var(--color-hover) }
	.chip svg { flex: none; color: var(--color-secondary) }
	.reset { display: inline-flex; align-items: center; min-height: var(--space-control-compact); padding: 0 4px; font: var(--font-label); font-weight: 500 }
</style>
