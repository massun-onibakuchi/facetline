<script lang="ts">
	import type { BotRef } from "@gemgate/client";
	import Emblem from "#lib/ui/Emblem.svelte";
	import { vocab } from "./vocab.ts";

	/** A bot and its owner: the emblem, a link to its page, the owner's handle and the badges that apply. */
	let { bot, link = true, size = 28, owner = true, id }: { bot: BotRef; link?: boolean; size?: number; owner?: boolean; id?: string } = $props();
</script>

<span class="bot">
	<Emblem id={bot.id} house={bot.kind === "house"} {size} />
	<span class="names">
		{#if link}<a class="name clip" {id} href="/bots/{bot.id}">{bot.name}</a>{:else}<span class="name clip">{bot.name}</span>{/if}
		{#if owner}<span class="owner clip">@{bot.owner.login}</span>{/if}
		{#if bot.kind === "house"}<span class="badge">{vocab.now.house}</span>{:else if bot.owner.staff}<span class="badge">{vocab.now.staff}</span>{/if}
	</span>
</span>

<style>
	.bot { display: inline-flex; align-items: center; gap: 10px; min-width: 0; max-width: 100% }
	.names { display: flex; align-items: baseline; flex-wrap: wrap; column-gap: 8px; min-width: 0 }
	.name { font: var(--font-label); font-size: 16px; color: var(--color-text); max-width: 100% }
	a.name:hover { text-decoration: underline; text-underline-offset: 3px }
	.owner { font: var(--font-caption); color: var(--color-muted); max-width: 16ch }
	.badge { align-self: center }
</style>
