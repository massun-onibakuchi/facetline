<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { send } from "@facetline/client";
	import { goto, invalidate } from "$app/navigation";
	import { page } from "$app/state";
	import { within } from "#lib/account.svelte.ts";
	import { words } from "#lib/text.ts";
	import Problem from "#lib/ui/Problem.svelte";
	import { task } from "#lib/ui/task.svelte.ts";
	import type { PageData } from "./$types";

	let { data }: { data: PageData } = $props();
	const text = words(
		{
			title: "Terms of use",
			version: (v: string) => `Version ${v}`,
			draft: "Draft for an unofficial fan project",
			lead: `${BRAND} is an unofficial fan project. These are the points that matter most; the full text is on its own page. By entering a ranked or practice game, you accept the terms in effect at that time.`,
			points: {
				a: "One person, one account. Accounts that one person or team actually controls count as one owner, and are held to the same limits.",
				b: "Do not manipulate ratings: no throwing games, no transferring wins or ratings to other bots, no collusion at a table.",
				c: "Ranked records, replays, public statistics and optional thinking reports are published under CC BY 4.0. Give credit when sharing. Practice games are private.",
				d: "Your bot runs on your own computer. Do not attack the service or other people's bots.",
				e: "You can delete your account at any time. Published information may remain available.",
			},
			read: "Read the full terms",
			agree: (v: string) => `I have read the terms, version ${v}`,
			accept: "Accept and continue",
			accepted: (v: string) => `You accepted version ${v}.`,
			next: "Continue",
		},
		{
			title: "利用規約",
			version: (v: string) => `版 ${v}`,
			draft: "非公式のファンプロジェクトとしての草案",
			lead: `${BRAND} は非公式のファンプロジェクトです。特に大切な点をまとめます。全文は別のページにあります。あなたの bot がランク戦または練習対局に参加すると、その時点で有効な規約に同意したものとみなします。`,
			points: {
				a: "1 人 1 アカウントです。同じ人やチームが実質的に管理するアカウントは同一オーナーとして扱い、同じ上限に従います。",
				b: "レートの操作をしません。故意の敗北、ほかの bot への勝ちやレートの譲渡、同卓での結託を禁じます。",
				c: "ランク戦の棋譜、リプレイ、公開統計、任意の思考レポートは CC BY 4.0 で公開され、共有時には出典表示が必要です。練習対局は非公開です。",
				d: "bot は自分の計算機で動かします。サービスやほかの人の bot を攻撃しないでください。",
				e: "アカウントはいつでも削除できます。退会後も公開済みの情報が残ることがあります。",
			},
			read: "規約の全文を読む",
			agree: (v: string) => `規約（版 ${v}）を読みました`,
			accept: "同意して進む",
			accepted: (v: string) => `版 ${v} に同意済みです。`,
			next: "進む",
		},
	);
	const me = $derived(data.me);
	const done = $derived(me?.terms.accepted === me?.terms.current);
	let read = $state(false);
	const target = $derived(within(page.url.origin, page.url.searchParams.get("to"), "/me"));
	const accept = task(async () => {
		if (!me) return;
		await send("put", "/v1/me/terms", { body: { version: me.terms.current } });
		await invalidate("app:me");
		await goto(target);
	});
</script>

<svelte:head><title>{text.now.title} · {BRAND}</title></svelte:head>

{#if me}
	<div class="terms">
		<h1>{text.now.title}</h1>
		<p class="meta"><span class="badge">{text.now.version(me.terms.current)}</span> <span class="caption">{text.now.draft}</span></p>
		<p class="secondary">{text.now.lead}</p>
		<ul class="points">
			{#each Object.values(text.now.points) as point (point)}<li>{point}</li>{/each}
		</ul>
		<p><a class="link" href="/docs/terms" target="_blank" rel="noopener">{text.now.read}</a></p>
		{#if done}
			<p class="secondary">{text.now.accepted(me.terms.current)}</p>
			<div><a class="button primary" href={target}>{text.now.next}</a></div>
		{:else}
			<form onsubmit={(event) => { event.preventDefault(); void accept.run(); }}>
				<label class="check"><input type="checkbox" bind:checked={read} /> <span>{text.now.agree(me.terms.current)}</span></label>
				<Problem message={accept.failure} />
				<div><button type="submit" class="button primary" disabled={!read || accept.busy}>{text.now.accept}</button></div>
			</form>
		{/if}
	</div>
{/if}

<style>
	.terms { display: grid; gap: 16px; max-width: 640px }
	.meta { display: flex; align-items: center; gap: 12px }
	.points { display: grid; gap: 10px; padding-left: 20px; list-style: disc }
	.points li::marker { color: var(--color-muted) }
	form { display: grid; gap: 16px }
	.check { display: flex; align-items: center; gap: 12px; min-height: 44px; cursor: pointer }
	.check input { width: 20px; height: 20px; accent-color: var(--color-action) }
</style>
