<script lang="ts">
	import { onMount } from "svelte";
	import { goto } from "$app/navigation";
	import { page } from "$app/state";
	import { identify } from "#lib/account.svelte.ts";

	// GitHub sends people back here. The tab learns that somebody signed in, and goes where they were.
	onMount(async () => {
		const me = await identify(true).catch(() => null);
		const to = page.url.searchParams.get("to") ?? "/me";
		const next = !me ? "/" : me.terms.accepted === me.terms.current ? to : `/me/terms?to=${encodeURIComponent(to)}`;
		await goto(next.startsWith("/") && !next.startsWith("//") ? next : "/", { replace: true });
	});
</script>
