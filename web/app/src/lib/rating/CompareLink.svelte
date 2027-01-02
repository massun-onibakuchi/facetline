<script lang="ts" module>
	export type Comparison = { href: string; on: boolean; blocked: boolean };
</script>

<script lang="ts">
	import { words } from "#lib/text.ts";

	/** Adds a bot to the chart above a list, or removes it. A compact one is only a symbol on phones. */
	let { to, quiet = false, compact = false }: { to: Comparison; quiet?: boolean; compact?: boolean } = $props();

	const text = words(
		{ add: "Add to the chart", remove: "Remove from the chart", full: "The chart is full: remove a bot first", last: "The chart needs at least one bot" },
		{ add: "グラフに追加", remove: "グラフから外す", full: "グラフがいっぱいです。先に1つ外してください", last: "グラフには1つ以上のbotが必要です" },
	);
</script>

{#snippet label()}
	{#if compact}<span class="symbol" aria-hidden="true">{to.on ? "×" : "+"}</span>{/if}<span class={[compact && "words"]}>{to.on ? text.now.remove : text.now.add}</span>
{/snippet}

{#if to.blocked}
	<span class={["button", quiet && "quiet", compact && "compact"]} aria-disabled="true" title={to.on ? text.now.last : text.now.full}>{@render label()}</span>
{:else}
	<a class={["button", quiet && "quiet", compact && "compact"]} href={to.href}>{@render label()}</a>
{/if}

<style>
	.button[aria-disabled="true"] { opacity: .5; cursor: default }
	.symbol { display: none }
	@media (max-width: 767px) {
		.compact { width: var(--space-control); padding: 0 }
		.symbol { display: inline; font-size: 18px }
		.words { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); white-space: nowrap }
	}
</style>
