<script lang="ts">
	import { onMount } from "svelte";
	import { page } from "$app/state";
	import { type TimeStyle, ago, time } from "#lib/format.ts";

	/** A moment in the reader's time zone, or how long ago it was. The server, which does not know the zone, writes UTC. */
	let { at, as = "minute" }: { at: string; as?: TimeStyle | "ago" } = $props();
	const lang = $derived(page.data.lang);
	let now = $state(0);
	onMount(() => {
		now = Date.now();
		if (as !== "ago") return;
		const tick = setInterval(() => (now = Date.now()), 15_000);
		return () => clearInterval(tick);
	});
	const exact = $derived(now ? time(lang, at, "minute") : `${time(lang, at, "minute", "UTC")} UTC`);
	const text = $derived(as === "ago" ? (now ? ago(lang, at, now) : exact) : now ? time(lang, at, as) : `${time(lang, at, as, "UTC")}${as === "date" ? "" : " UTC"}`);
</script>

<time datetime={at} title={exact}>{text}</time>
