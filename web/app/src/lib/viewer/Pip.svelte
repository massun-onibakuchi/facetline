<script lang="ts">
	/** The colour and shape of a seat in every chart, legend and list: the two together tell seats apart. */
	let { seat, size = 12, hollow = false }: { seat: number; size?: number; hollow?: boolean } = $props();
	const colors = ["one", "two", "three", "four"];
	const color = $derived(`var(--color-series-${colors[seat % 4]})`);
</script>

<svg width={size} height={size} viewBox="-6 -6 12 12" aria-hidden="true" style="flex:none">
	{#if seat % 4 === 0}<circle r="5" fill={hollow ? "none" : color} stroke={color} stroke-width="1.6" />
	{:else if seat % 4 === 1}<rect x="-4.5" y="-4.5" width="9" height="9" fill={hollow ? "none" : color} stroke={color} stroke-width="1.6" />
	{:else if seat % 4 === 2}<path d="M0 -5.6 5.4 4.4H-5.4Z" fill={hollow ? "none" : color} stroke={color} stroke-width="1.6" stroke-linejoin="round" />
	{:else}<path d="M0 -6 6 0 0 6-6 0Z" fill={hollow ? "none" : color} stroke={color} stroke-width="1.6" stroke-linejoin="round" />{/if}
</svg>
