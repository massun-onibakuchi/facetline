<script lang="ts">
	import Code from "#lib/ui/Code.svelte";
	import { pretty } from "./contracts.ts";

	/** A message of the protocol exactly as the contract gives it, formatted for reading. */
	let { message, what, height }: { message: unknown; what: string; height?: number } = $props();
</script>

<Code code={pretty(message)} {what} json {height} />
