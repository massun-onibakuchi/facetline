<script lang="ts">
	import Switch from "#lib/ui/Switch.svelte";
	import { type Period, periods } from "./types.ts";
	import { vocab } from "./vocab.ts";

	/** 7D, 30D, 90D and 1Y as links, for pages that keep their period in the address. */
	let { value, href, label }: { value: Period; href: (period: Period) => string; label?: string } = $props();
	const options = $derived(periods.map((p) => ({ value: p, label: vocab.now.period[p] })));
</script>

<Switch label={label ?? vocab.now.periodLabel} {options} {value} {href} />
