<script lang="ts">
	/** Why something failed, announced when it appears. */
	let { message }: { message: string } = $props();
</script>

{#if message}<p class="problem" role="alert">{message}</p>{/if}

<style>
	.problem { color: var(--color-negative); font: var(--font-data) }
</style>
