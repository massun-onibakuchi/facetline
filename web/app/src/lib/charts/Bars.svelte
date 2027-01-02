<script lang="ts" module>
	export type Bar = {
		label: string;
		/** The length of the bar; null where there is nothing to measure. */
		value: number | null;
		/** What is printed at the bar's end. */
		text: string;
		color?: string;
		href?: string;
	};
</script>

<script lang="ts">
	/** Horizontal bars that share one zero and one scale, every one labelled with its value. */
	let { bars, max, label }: { bars: Bar[]; max?: number; label: string } = $props();
	const scale = $derived(max ?? Math.max(0, ...bars.map((b) => b.value ?? 0)));
</script>

<ul class="bars" aria-label={label}>
	{#each bars as bar (bar.label)}
		<li>
			{#if bar.href}<a class="name link" href={bar.href}>{bar.label}</a>{:else}<span class="name">{bar.label}</span>{/if}
			<svg class="track" height="10" aria-hidden="true">
				<rect width="100%" height="10" rx="3" fill="var(--color-divider)" />
				{#if bar.value}<rect width="{Math.min(100, (100 * bar.value) / (scale || 1))}%" height="10" rx="3" fill={bar.color ?? "var(--color-primary)"} />{/if}
			</svg>
			<span class="value num">{bar.text}</span>
		</li>
	{/each}
</ul>

<style>
	.bars { display: grid; grid-template-columns: minmax(96px, 30%) minmax(0, 1fr) auto; column-gap: 12px }
	li { display: grid; grid-column: 1 / -1; grid-template-columns: subgrid; align-items: center; min-height: 40px; border-bottom: 1px solid var(--color-divider) }
	li:last-child { border-bottom: 0 }
	.name { color: var(--color-secondary); min-width: 0; overflow-wrap: anywhere }
	.track { width: 100%; display: block }
	.value { font: var(--font-data); min-width: 3ch; white-space: nowrap; text-align: right }
	@media (max-width: 767px) { li { grid-template-columns: minmax(0, 1fr) auto; gap: 2px 12px; padding: 6px 0 } .track { grid-column: 1 / -1; grid-row: 2 } }
</style>
