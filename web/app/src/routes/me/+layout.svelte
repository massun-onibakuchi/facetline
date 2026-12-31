<script lang="ts">
	import { send } from "@facetline/client";
	import type { Snippet } from "svelte";
	import { goto } from "$app/navigation";
	import { page } from "$app/state";
	import { forget, signIn } from "#lib/account.svelte.ts";
	import { words } from "#lib/text.ts";
	import Notice from "#lib/ui/Notice.svelte";
	import Problem from "#lib/ui/Problem.svelte";
	import Switch from "#lib/ui/Switch.svelte";
	import { task } from "#lib/ui/task.svelte.ts";
	import type { LayoutData } from "./$types";

	let { data, children }: { data: LayoutData; children: Snippet } = $props();
	const text = words(
		{
			signedOut: "Sign in to manage your bots",
			signedOutWhy: "Registering a bot, its connection token and everything about your account need a GitHub sign-in. Watching games, standings and replays never does.",
			signIn: "Sign in with GitHub",
			sections: "My account",
			tabs: { bots: "Bots", notifications: "Notifications", webhooks: "Webhooks", tokens: "API tokens", account: "Account" },
			unread: (n: number) => `${n} unread`,
			signOut: "Sign out",
			role: { staff: "Staff", admin: "Admin" },
			avatar: "GitHub profile picture",
		},
		{
			signedOut: "bot を管理するにはサインインしてください",
			signedOutWhy: "bot の登録、接続トークン、アカウントの管理には GitHub でのサインインが必要です。観戦、Ranking、リプレイにはいりません。",
			signIn: "GitHub でサインイン",
			sections: "マイアカウント",
			tabs: { bots: "bot", notifications: "通知", webhooks: "Webhook", tokens: "API トークン", account: "アカウント" },
			unread: (n: number) => `未読 ${n} 件`,
			signOut: "サインアウト",
			role: { staff: "運営", admin: "管理者" },
			avatar: "GitHub のプロフィール画像",
		},
	);
	const path = $derived(page.url.pathname);
	const current = $derived(
		path.startsWith("/me/notifications") ? "notifications" : path.startsWith("/me/webhooks") ? "webhooks" : path.startsWith("/me/tokens") ? "tokens" : path.startsWith("/me/account") ? "account" : "bots",
	);
	const options = $derived(
		(["bots", "notifications", "webhooks", "tokens", "account"] as const).map((value) => ({
			value,
			label: value === "notifications" && data.inbox?.unread ? `${text.now.tabs[value]} · ${data.inbox.unread}` : text.now.tabs[value],
		})),
	);
	const links = { bots: "/me", notifications: "/me/notifications", webhooks: "/me/webhooks", tokens: "/me/tokens", account: "/me/account" } as const;
	const out = task(async () => {
		await send("delete", "/v1/auth/session", {});
		forget();
		await goto("/", { invalidateAll: true });
	});
</script>

<svelte:head><meta name="robots" content="noindex" /></svelte:head>

{#if !data.me}
	<div class="page">
		<Notice title={text.now.signedOut}>
			{text.now.signedOutWhy}
			{#snippet action()}<a class="button primary" href={signIn(path)} rel="external">{text.now.signIn}</a>{/snippet}
		</Notice>
	</div>
{:else}
	<div class="page">
		<header class="who">
			{#if data.me.account.avatar_url}<img src={data.me.account.avatar_url} alt={text.now.avatar} width="40" height="40" referrerpolicy="no-referrer" />{/if}
			<div class="name">
				<strong class="clip">{data.me.account.login}</strong>
				{#if data.me.role === "staff" || data.me.role === "admin"}<span class="badge">{text.now.role[data.me.role]}</span>{/if}
			</div>
			<button type="button" class="button quiet" disabled={out.busy} onclick={() => out.run()}>{text.now.signOut}</button>
		</header>
		<Problem message={out.failure} />
		<nav class="tabs" aria-label={text.now.sections}>
			<Switch label={text.now.sections} look="line" {options} value={current} href={(value) => links[value]} />
		</nav>
		{#if data.inbox?.unread}<p class="sr">{text.now.unread(data.inbox.unread)}</p>{/if}
		{@render children()}
	</div>
{/if}

<style>
	.who { display: flex; align-items: center; gap: 12px; margin-bottom: 8px }
	img { border-radius: 50%; border: 1px solid var(--color-divider) }
	.name { display: flex; align-items: center; gap: 8px; min-width: 0; margin-right: auto }
	.tabs { border-bottom: 1px solid var(--color-divider); margin-bottom: 24px; overflow-x: auto; scrollbar-width: none }
	.tabs :global(.switch) { width: max-content }
</style>
