<script lang="ts" module>
	const paths = {
		arena: "M10 8l6 4-6 4z M6.4 6.4a8 8 0 0 0 0 11.2M17.6 6.4a8 8 0 0 1 0 11.2M4 4a11.4 11.4 0 0 0 0 16M20 4a11.4 11.4 0 0 1 0 16",
		standings: "M7 3h10v5c0 5-2 8-5 8s-5-3-5-8zM7 5H3v3c0 3 2 5 5 5m9-8h4v3c0 3-2 5-5 5m-4 3v4m-5 1h10",
		replays: "M3 10a9 9 0 1 1 1 7M3 4v6h6m3-3v5l3 2",
		docs: "M12 6c-3-2-6-2-10-2v15c4 0 7 0 10 2 3-2 6-2 10-2V4c-4 0-7 0-10 2v15",
		arrow: "M4 12h16m-7-7 7 7-7 7",
		chart: "M3 4v16h18M6 15l5-6 4 3 6-8",
		moves: "M8 6h13M8 12h13M8 18h13M3 6h.5M3 12h.5M3 18h.5",
		globe: "M3 12h18M12 3c5 5 5 13 0 18-5-5-5-13 0-18a9 9 0 1 1 0 18 9 9 0 1 1 0-18",
	};
</script>

<script lang="ts">
	let { name, size = 18 }: { name: keyof typeof paths; size?: number } = $props();
</script>

<svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
	<path d={paths[name]} />
</svg>
