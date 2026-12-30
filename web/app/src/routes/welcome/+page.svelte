<script lang="ts">
	import { onMount } from "svelte";
	import { goto } from "$app/navigation";
	import { page } from "$app/state";
	import { identify, within } from "#lib/account.svelte.ts";

	// GitHub sends people back here. The tab learns that somebody signed in, and goes where they were.
	onMount(async () => {
		const me = await identify(true).catch(() => null);
		const to = within(page.url.origin, page.url.searchParams.get("to"), "/me");
		const next = !me ? "/" : me.terms.accepted === me.terms.current ? to : `/me/terms?to=${encodeURIComponent(to)}`;
		await goto(next, { replace: true });
	});
</script>
