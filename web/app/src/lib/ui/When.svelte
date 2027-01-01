<script lang="ts" module>
	import { createSubscriber } from "svelte/reactivity";

	// One timer for all visible relative times, stopped when the last reader leaves.
	const tick = createSubscriber((update) => {
		const timer = setInterval(update, 15_000);
		return () => clearInterval(timer);
	});
</script>

<script lang="ts">
	import { onMount } from "svelte";
	import { page } from "$app/state";
	import { type TimeStyle, ago, time } from "#lib/format.ts";

	/** A moment in the reader's time zone, or how long ago it was. The server, which does not know the zone, writes UTC. */
	let { at, as = "minute" }: { at: string; as?: TimeStyle | "ago" } = $props();
	const lang = $derived(page.data.lang);
	let mounted = $state(false);
	onMount(() => { mounted = true; });
	const exact = $derived(mounted ? time(lang, at, "minute") : `${time(lang, at, "minute", "UTC")} UTC`);
	const text = $derived.by(() => {
		if (as === "minute") return exact;
		if (as === "ago") {
			if (!mounted) return exact;
			tick();
			return ago(lang, at);
		}
		return mounted ? time(lang, at, as) : time(lang, at, as, "UTC") + (as === "date" ? "" : " UTC");
	});
</script>

<time datetime={at} title={exact}>{text}</time>
