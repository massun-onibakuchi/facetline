<script lang="ts">
	import { svgPath } from "@facetline/table/gems";

	/** The mark of a gem color, 0 to 5 in the order white, blue, green, red, black, gold: every color has a cut of its own. */
	let { color, size = 16 }: { color: number; size?: number } = $props();
	const names = ["white", "blue", "green", "red", "black", "gold"];
</script>

<svg width={size} height={size} viewBox="0 0 24 24" aria-hidden="true">
	<path d={svgPath(color)} fill="var(--color-gem-{names[color]})" stroke={color === 4 ? "var(--color-secondary)" : "rgb(0 0 0 / .45)"} stroke-width="1.6" stroke-linejoin="round" />
</svg>
