<script lang="ts">
	import type { BotRef, Owner } from "@gemgate/client";
	import Emblem from "#lib/ui/Emblem.svelte";

	/** Who is meant, as people and bots are named everywhere: with a link to what staff can look at. */
	let { owner, bot }: { owner?: Owner; bot?: BotRef } = $props();
</script>

{#if bot}
	<span class="who"><Emblem id={bot.id} house={bot.kind === "house"} size={18} /><a class="link" href="/bots/{bot.id}">{bot.name}</a><span class="caption">#{bot.id} · {bot.ladder.toUpperCase()}</span></span>
{:else if owner}
	<span class="who"><a class="link" href="/admin/accounts?account={owner.id}">{owner.login}</a><span class="caption">#{owner.id}</span></span>
{/if}

<style>
	.who { display: inline-flex; align-items: center; gap: 6px; min-width: 0; flex-wrap: wrap }
</style>
