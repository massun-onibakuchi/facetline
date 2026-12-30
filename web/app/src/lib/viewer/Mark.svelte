<script lang="ts">
	import { svgPath } from "@facetline/table/gems";

	/** A gem as a disc (a token that can be spent) or a square (a permanent bonus), cut in the gem's own shape. */
	let { color, shape, size = 22 }: { color: number; shape: "disc" | "square"; size?: number } = $props();
	const names = ["white", "blue", "green", "red", "black", "gold"];
	const dark = $derived(color === 0 || color === 5);
</script>

<svg width={size} height={size} viewBox="0 0 24 24" aria-hidden="true">
	{#if shape === "disc"}
		<circle cx="12" cy="12" r="11" fill="var(--color-gem-{names[color]})" stroke={color === 4 ? "var(--color-secondary)" : "rgb(0 0 0 / .4)"} stroke-width="1.2" />
	{:else}
		<rect x="1" y="1" width="22" height="22" rx="4" fill="var(--color-gem-{names[color]})" stroke={color === 4 ? "var(--color-secondary)" : "rgb(0 0 0 / .4)"} stroke-width="1.2" />
	{/if}
	<g transform="translate(12 12) scale(.56) translate(-12 -12)">
		<path d={svgPath(color)} fill={dark ? "var(--color-table-ink)" : "#fff"} />
	</g>
</svg>
