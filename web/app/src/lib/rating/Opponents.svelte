<script lang="ts">
	import type { GameSeat } from "@gemgate/client";
	import Emblem from "#lib/ui/Emblem.svelte";

	/** The other bots of a finished game, each linking to its page. */
	let { players, seat }: { players: GameSeat[]; seat: number } = $props();
	const others = $derived(players.filter((p) => p.seat !== seat && p.bot));
</script>

<ul class="opponents">
	{#each others as p (p.seat)}
		<li><Emblem id={p.bot!.id} house={p.bot!.kind === "house"} size={20} /><a class="clip" href="/bots/{p.bot!.id}">{p.bot!.name}</a></li>
	{/each}
</ul>

<style>
	.opponents { display: flex; flex-wrap: wrap; align-items: center; gap: 2px 14px }
	li { display: inline-flex; align-items: center; gap: 6px; min-width: 0; max-width: 100% }
	li:hover a { text-decoration: underline; text-underline-offset: 3px }
	a { padding: 6px 0 }
</style>
