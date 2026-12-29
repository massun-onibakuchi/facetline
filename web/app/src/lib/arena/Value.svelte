<script lang="ts">
	import { integer } from "#lib/format.ts";
	import { page } from "$app/state";
	import { words } from "#lib/text.ts";
	import Value from "./Value.svelte";

	/** A setting's value as it reads: numbers with their unit, lists one entry to a line, records as name and value pairs. */
	let { value, unit = "" }: { value: unknown; unit?: string } = $props();

	const text = words({ yes: "Yes", no: "No" }, { yes: "はい", no: "いいえ" });
	const lang = $derived(page.data.lang);
	const record = (v: unknown): v is Record<string, unknown> => typeof v === "object" && v !== null && !Array.isArray(v);
	const scalar = (v: unknown): boolean => v === null || typeof v !== "object";
</script>

{#if value === null || value === undefined}
	<span class="muted">–</span>
{:else if typeof value === "boolean"}
	{value ? text.now.yes : text.now.no}
{:else if typeof value === "number"}
	<span class="num-text">{Number.isInteger(value) ? integer(lang, value) : String(value)}{#if unit}<span class="muted unit">{unit}</span>{/if}</span>
{:else if Array.isArray(value)}
	{#if value.every(scalar)}
		{value.join(", ")}
	{:else}
		<ul class="items">{#each value as item, i (i)}<li><Value value={item} /></li>{/each}</ul>
	{/if}
{:else if record(value)}
	<span class="pairs">{#each Object.entries(value) as [key, item] (key)}<span class="pair"><span class="muted">{key}</span> <b><Value value={item} /></b></span>{/each}</span>
{:else}
	{String(value)}
{/if}

<style>
	.unit { margin-left: 4px }
	.num-text { font-variant-numeric: tabular-nums }
	.items { display: grid; gap: 4px }
	.pairs { display: flex; flex-wrap: wrap; gap: 4px 14px }
	.pair { white-space: nowrap }
	b { font-weight: 600 }
</style>
