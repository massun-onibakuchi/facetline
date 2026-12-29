<script lang="ts">
	import { status } from "./status.ts";

	/** A bot's state: the word says it, the dot only helps to find it. */
	let { value }: { value: keyof typeof status.now.label } = $props();
	const tone: Record<string, string> = { active: "var(--color-positive)", pending: "var(--color-series-three)", revalidate: "var(--color-series-three)", suspended: "var(--color-negative)", paused: "var(--color-muted)", retired: "var(--color-muted)" };
</script>

<span class="badge"><span class="mark" style:background={tone[value]}></span>{status.now.label[value]}</span>

<style>
	.mark { width: 8px; height: 8px; border-radius: 50%; flex: none }
</style>
