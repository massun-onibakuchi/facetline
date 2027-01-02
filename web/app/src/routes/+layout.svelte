<script lang="ts">
	import "virtual:tokens.css";
	import "../app.css";
	import type { Snippet } from "svelte";
	import { onMount } from "svelte";
	import { navigating, page } from "$app/state";
	import { identify } from "#lib/account.svelte.ts";
	import { SOURCE } from "#lib/brand.ts";
	import { words } from "#lib/text.ts";
	import Nav from "#lib/ui/Nav.svelte";

	let { children }: { children: Snippet } = $props();
	const text = words(
		{ skip: "Skip to the content", status: "Status", terms: "Terms", privacy: "Privacy", feed: "Notices", community: "Community", source: "Source code", note: "An unofficial fan project. Splendor is a trademark of its owner." },
		{ skip: "本文へ移動", status: "稼働状況", terms: "利用規約", privacy: "プライバシー", feed: "お知らせ", community: "コミュニティ", source: "ソースコード", note: "非公式のファンプロジェクトです。Splendor は権利者の商標です。" },
	);
	const embedded = $derived(page.route.id?.startsWith("/embed") ?? false);
	onMount(() => { if (!embedded) void identify().catch(() => {}); });
</script>

{#if navigating.to}<div class="pending" aria-hidden="true"></div>{/if}
{#if embedded}
	{@render children()}
{:else}
	<a class="skip" href="#content">{text.now.skip}</a>
	<Nav />
	<main id="content" tabindex="-1">{@render children()}</main>
	<footer class="caption">
		<a href="/status">{text.now.status}</a><a href="/news">{text.now.feed}</a><a href="/docs/terms">{text.now.terms}</a><a href="/docs/privacy">{text.now.privacy}</a><a href="{SOURCE}/discussions" rel="noopener">{text.now.community}</a><a href={SOURCE} rel="noopener">{text.now.source}</a>
		<span>{text.now.note}</span>
	</footer>
{/if}

<style>
	/* A page that opens at once shows no sign of waiting. */
	.pending { position: fixed; z-index: 10; inset: 0 0 auto; height: 3px; background: var(--color-primary); transform-origin: left; animation: appear 0s 120ms backwards, advance 8s 120ms cubic-bezier(.1, .7, .2, 1) both }
	@keyframes appear { from { opacity: 0 } }
	@keyframes advance { from { transform: scaleX(.08) } to { transform: scaleX(.95) } }
	.skip { position: absolute; left: -999px }
	.skip:focus { left: 8px; top: 8px; z-index: 9; background: var(--color-raised); padding: 12px 16px; border-radius: var(--radius-md) }
	main { min-height: calc(100dvh - var(--space-header) - 64px); outline: none }
	footer { display: flex; flex-wrap: wrap; gap: 8px 20px; max-width: var(--frame); margin: 0 auto; padding: 20px var(--gutter) 28px; border-top: 1px solid var(--color-divider) }
	footer a:hover { color: var(--color-text) }
	footer span { margin-left: auto }
</style>
