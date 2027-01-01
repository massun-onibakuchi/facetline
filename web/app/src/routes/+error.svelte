<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { page } from "$app/state";
	import { words } from "#lib/text.ts";
	import Notice from "#lib/ui/Notice.svelte";

	const text = words(
		{ missing: "There is nothing here", missingWhy: "The address is wrong, or what it named is gone.", down: "This page could not be loaded", downWhy: "The service may be out of reach for a moment.", again: "Try again", home: "Back to the home page" },
		{ missing: "ページが見つかりません", missingWhy: "アドレスが違うか、すでに削除されています。", down: "ページを読み込めませんでした", downWhy: "サービスに一時的に接続できない可能性があります。", again: "再読み込み", home: "トップページへ戻る" },
	);
	const missing = $derived(page.status === 404);
</script>

<svelte:head><title>{missing ? text.now.missing : text.now.down} · {BRAND}</title></svelte:head>

<Notice title={missing ? text.now.missing : text.now.down}>
	{missing ? text.now.missingWhy : text.now.downWhy}
	{#snippet action()}
		{#if missing}<a class="button" href="/">{text.now.home}</a>{:else}<button class="button" onclick={() => location.reload()}>{text.now.again}</button>{/if}
	{/snippet}
</Notice>
