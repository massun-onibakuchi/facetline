<script lang="ts">
	import Match from "#lib/viewer/Match.svelte";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();
</script>

<Match game={data.game} source="public" embedded />
