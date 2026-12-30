<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { type Notification, read, send } from "@facetline/client";
	import { invalidate } from "$app/navigation";
	import { page } from "$app/state";
	import { describe } from "#lib/account/notices.ts";
	import { words } from "#lib/text.ts";
	import Notice from "#lib/ui/Notice.svelte";
	import Problem from "#lib/ui/Problem.svelte";
	import When from "#lib/ui/When.svelte";
	import { task } from "#lib/ui/task.svelte.ts";
	import type { PageData } from "./$types";

	let { data }: { data: PageData } = $props();
	const lang = $derived(page.data.lang);
	const text = words(
		{
			title: "Notifications",
			intro: "What the arena tells you about your bots and your account, newest first. Webhooks receive the same notifications.",
			unread: (n: number) => `${n} unread`,
			allRead: "All read",
			mark: "Mark all as read",
			none: "Nothing yet",
			noneWhy: "Validations, rank changes, sanctions and announcements of rule changes appear here.",
			older: "Show older notifications",
			new: "Unread",
			open: "Open",
		},
		{
			title: "通知",
			intro: "bot とアカウントについて、アリーナからのお知らせを新しい順に並べます。Webhook にも同じ通知が届きます。",
			unread: (n: number) => `未読 ${n} 件`,
			allRead: "すべて既読",
			mark: "すべて既読にする",
			none: "まだ通知はありません",
			noneWhy: "検証、順位の変化、処分、ルール変更の告知がここに届きます。",
			older: "さらに古い通知を表示",
			new: "未読",
			open: "開く",
		},
	);
	let older = $state<Notification[]>([]);
	let later = $state<{ next: string | null } | null>(null);
	const inbox = $derived(data.inbox);
	const items = $derived([...(inbox?.notifications ?? []), ...older].map((note) => ({ note, said: describe(note, lang) })));
	const cursor = $derived(later ? later.next : (inbox?.next ?? null));
	const mark = task(async () => {
		const top = inbox?.notifications[0];
		if (!top) return;
		await send("put", "/v1/me/notifications/read", { body: { up_to: top.id } });
		older = older.map((n) => ({ ...n, read: true }));
		await invalidate("app:me");
	});
	const more = task(async () => {
		const answer = await read(fetch, "/v1/me/notifications", { query: { cursor: cursor ?? undefined } });
		older = [...older, ...answer.notifications];
		later = { next: answer.next };
	});
</script>

<svelte:head><title>{text.now.title} · {BRAND}</title></svelte:head>

<div class="head">
	<div>
		<h1>{text.now.title}</h1>
		<p class="secondary">{text.now.intro}</p>
	</div>
	{#if inbox}
		<div class="mark">
			<span role="status" class="muted">{inbox.unread ? text.now.unread(inbox.unread) : text.now.allRead}</span>
			<button type="button" class="button" disabled={mark.busy || inbox.unread === 0} onclick={() => mark.run()}>{text.now.mark}</button>
		</div>
	{/if}
</div>
<Problem message={mark.failure} />

{#if items.length === 0}
	<Notice title={text.now.none}>{text.now.noneWhy}</Notice>
{:else}
	<ul class="list">
		{#each items as { note, said } (note.id)}
			<li class={["panel item", !note.read && "unread"]}>
				<span class="mark-dot" aria-hidden="true">{#if !note.read}<span class="dot"></span>{/if}</span>
				<div class="body">
					<p class="title">
						{#if !note.read}<span class="sr">{text.now.new}: </span>{/if}{said.title}
					</p>
					{#if said.detail}<p class="secondary">{said.detail}</p>{/if}
					<p class="caption"><When at={note.created_at} as="ago" /></p>
				</div>
				{#if said.href}<a class="button quiet" href={said.href}>{text.now.open}</a>{/if}
			</li>
		{/each}
	</ul>
	<Problem message={more.failure} />
	{#if cursor}<div class="more"><button type="button" class="button" disabled={more.busy} onclick={() => more.run()}>{text.now.older}</button></div>{/if}
{/if}

<style>
	.head { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: end; gap: 12px 24px; margin-bottom: 16px }
	.head > div:first-child { display: grid; gap: 8px; max-width: 64ch }
	.mark { display: flex; align-items: center; gap: 12px }
	.list { display: grid; gap: 8px }
	.item { display: grid; grid-template-columns: 12px minmax(0, 1fr) auto; align-items: start; gap: 12px; padding: 12px 16px }
	.item.unread { border-color: var(--color-outline) }
	.mark-dot { padding-top: 7px }
	.body { display: grid; gap: 2px; min-width: 0 }
	.title { font: var(--font-label) }
	.more { margin-top: 16px }
</style>
