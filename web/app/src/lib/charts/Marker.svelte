<script lang="ts">
	import { markerPath } from "./marker.ts";

	/** A line's color and shape, for a legend. */
	let { shape, color, size = 14 }: { shape: number; color: string; size?: number } = $props();
</script>

<svg width={size} height={size} viewBox="-8 -8 16 16" aria-hidden="true"><path d={markerPath(shape, 5)} fill={color} /></svg>
