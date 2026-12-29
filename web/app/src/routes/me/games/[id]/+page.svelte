<script lang="ts">
	import Match from "#lib/viewer/Match.svelte";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();
</script>

{#if data.game}<Match game={data.game} source="mine" />{/if}
