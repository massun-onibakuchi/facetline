<script lang="ts">
	import { signed } from "#lib/format.ts";

	/** A rating change with its sign; nothing where there is no change to report. */
	let { value }: { value: number | null } = $props();
	const rounded = $derived(value === null ? 0 : Math.round(value));
</script>

{#if value === null}<span class="muted">–</span>{:else}<span class={["num", rounded > 0 && "gain", rounded < 0 && "loss"]}>{signed(value)}</span>{/if}
