<script lang="ts">
	import type { Snippet } from "svelte";
	import { page } from "$app/state";
	import { signIn } from "#lib/account.svelte.ts";
	import { words } from "#lib/text.ts";
	import Notice from "#lib/ui/Notice.svelte";
	import Switch from "#lib/ui/Switch.svelte";
	import type { LayoutData } from "./$types";

	let { data, children }: { data: LayoutData; children: Snippet } = $props();
	const text = words(
		{
			signedOut: "Sign in to use the staff tools",
			signIn: "Sign in with GitHub",
			denied: "The staff tools need the edge's sign-in too",
			deniedWhy: "Staff sessions are checked at the edge before they reach the tools. Sign in there, then reload this page.",
			sections: "Staff tools",
			tabs: { queue: "Queue", cases: "Cases", games: "Voids", accounts: "Accounts", content: "Names and text", arena: "Arena", settings: "Settings", announcements: "Announcements", audit: "Audit log" },
			admin: "Admin",
			staff: "Staff",
		},
		{
			signedOut: "運営ツールを使うにはサインインしてください",
			signIn: "GitHub でサインイン",
			denied: "運営ツールにはエッジのサインインも必要です",
			deniedWhy: "運営のセッションは、ツールに届く前にエッジで確認されます。そこでサインインしてから、このページを読み込み直してください。",
			sections: "運営ツール",
			tabs: { queue: "キュー", cases: "ケース", games: "無効化", accounts: "アカウント", content: "名前と文面", arena: "アリーナ", settings: "設定", announcements: "お知らせ", audit: "監査ログ" },
			admin: "管理者",
			staff: "運営",
		},
	);
	const sections = ["queue", "cases", "games", "accounts", "content", "arena", "settings", "announcements", "audit"] as const;
	const links = { queue: "/admin", cases: "/admin/cases", games: "/admin/games", accounts: "/admin/accounts", content: "/admin/content", arena: "/admin/arena", settings: "/admin/settings", announcements: "/admin/announcements", audit: "/admin/audit" } as const;
	const current = $derived(sections.find((s) => s !== "queue" && page.url.pathname.startsWith(links[s])) ?? "queue");
	const options = $derived(sections.map((value) => ({ value, label: text.now.tabs[value] })));
</script>

<svelte:head><meta name="robots" content="noindex" /></svelte:head>

<div class="page">
	{#if !data.me}
		<Notice title={text.now.signedOut}>
			{#snippet action()}<a class="button primary" href={signIn(page.url.pathname)} rel="external">{text.now.signIn}</a>{/snippet}
		</Notice>
	{:else if data.denied}
		<Notice title={text.now.denied}>{text.now.deniedWhy}</Notice>
	{:else}
		<nav class="tabs" aria-label={text.now.sections}>
			<Switch label={text.now.sections} look="line" {options} value={current} href={(value) => links[value]} />
			<span class="badge role">{data.me.role === "admin" ? text.now.admin : text.now.staff}</span>
		</nav>
		{@render children()}
	{/if}
</div>

<style>
	.tabs { display: flex; align-items: center; gap: 12px; border-bottom: 1px solid var(--color-divider); margin-bottom: 20px; overflow-x: auto; scrollbar-width: none }
	.tabs :global(.switch) { width: max-content }
	.role { margin-left: auto; flex: none }
</style>
