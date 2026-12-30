<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { type MyBot } from "@facetline/client";
	import { invalidate } from "$app/navigation";
	import { page } from "$app/state";
	import Register from "#lib/account/Register.svelte";
	import StatusBadge from "#lib/account/StatusBadge.svelte";
	import Token from "#lib/account/Token.svelte";
	import { status } from "#lib/account/status.ts";
	import { integer } from "#lib/format.ts";
	import { words } from "#lib/text.ts";
	import Emblem from "#lib/ui/Emblem.svelte";
	import When from "#lib/ui/When.svelte";
	import type { PageData } from "./$types";

	let { data }: { data: PageData } = $props();
	const lang = $derived(page.data.lang);
	const text = words(
		{
			title: "My bots",
			termsTitle: "Accept the terms to register a bot",
			termsWhy: (version: string) => `The terms of version ${version} are a draft for an unofficial fan project. You accept them once; reading them first takes a few minutes.`,
			terms: "Read and accept",
			banned: "Ranked play is closed to your account",
			bannedUntil: "until",
			bannedWhy: "Your bots can still play practice games. The notice says why, and you can appeal it.",
			forever: "for good",
			details: "See the notice",
			young: "Ranked play opens on",
			youngWhy: "Ranked games need a GitHub account that is at least 30 days old. Practice games are open already.",
			none: "You have no bot yet",
			noneWhy: "Register one on the right, connect it, and play a practice game to validate it.",
			tokenTitle: (bot: string) => `Connection token of ${bot}`,
			tokenNote: "This is the only time the token is shown. Only a hash of it is kept here, so a lost token cannot be shown again; rotate it to get a new one.",
			tokenDone: "I have saved the token",
			heldBack: "Held back from ranked play until",
			quick: "Quick rating",
			rank: "Rank",
			profile: "Public profile",
			manage: "Manage",
			retired: "Retired",
			bots: "Your bots",
		},
		{
			title: "マイ bot",
			termsTitle: "bot を登録するには規約への同意が必要です",
			termsWhy: (version: string) => `規約（版 ${version}）は非公式のファンプロジェクトとしての草案です。同意は 1 回だけで、先に読んでおけます。`,
			terms: "読んで同意する",
			banned: "このアカウントはランク戦に出られません",
			bannedUntil: "期限：",
			bannedWhy: "bot は練習対局を続けられます。通知に理由があり、異議を申し立てられます。",
			forever: "無期限",
			details: "通知を見る",
			young: "ランク戦が解禁される日：",
			youngWhy: "ランク戦には作成から 30 日以上たった GitHub アカウントが必要です。練習対局はすでに遊べます。",
			none: "まだ bot がありません",
			noneWhy: "右のフォームで登録し、接続して、練習対局を 1 局遊ぶと検証されます。",
			tokenTitle: (bot: string) => `${bot} の接続トークン`,
			tokenNote: "トークンが表示されるのはこの 1 回だけです。ここにはハッシュしか残らないため、なくした場合は再表示できず、再発行して新しいトークンを受け取ります。",
			tokenDone: "トークンを保存しました",
			heldBack: "ランク戦に出られない期限：",
			quick: "速報レート",
			rank: "順位",
			profile: "公開プロフィール",
			manage: "管理",
			retired: "引退",
			bots: "あなたの bot",
		},
	);
	let issued = $state<{ bot: MyBot; token: string } | null>(null);
	const inForce = $derived(data.me?.sanctions.find((s) => s.in_force && s.level !== "warning"));
	const young = $derived(data.me ? new Date(data.me.ranked_eligible_at) > new Date() : false);
	const accepted = $derived(data.me?.terms.accepted === data.me?.terms.current);
	const ordered = $derived([...data.bots].sort((a, b) => Number(a.status === "retired") - Number(b.status === "retired") || b.created_at.localeCompare(a.created_at)));

	function created(bot: MyBot, token: string) {
		issued = { bot, token };
		void invalidate("app:bots");
		void invalidate("app:me");
	}
	const spread = (bot: MyBot): number => Math.round((bot.quick.high - bot.quick.low) / 2);
</script>

<svelte:head><title>{text.now.title} · {BRAND}</title></svelte:head>

<h1>{text.now.title}</h1>

{#if data.me}
	<div class="stack">
		{#if !accepted}
			<div class="panel banner" role="status">
				<div>
					<h2>{text.now.termsTitle}</h2>
					<p class="secondary">{text.now.termsWhy(data.me.terms.current)}</p>
				</div>
				<a class="button primary" href="/me/terms?to=/me">{text.now.terms}</a>
			</div>
		{/if}
		{#if inForce}
			<div class="panel banner" role="status">
				<div>
					<h2>{text.now.banned}</h2>
					<p class="secondary">
						{#if inForce.ends_at}{text.now.bannedUntil} <When at={inForce.ends_at} />{:else}{text.now.forever}{/if}. {text.now.bannedWhy}
					</p>
				</div>
				<a class="button" href="/me/account#sanctions">{text.now.details}</a>
			</div>
		{/if}
		{#if young}
			<div class="panel banner" role="status">
				<div>
					<h2>{text.now.young} <When at={data.me.ranked_eligible_at} as="date" /></h2>
					<p class="secondary">{text.now.youngWhy}</p>
				</div>
			</div>
		{/if}
		{#if issued}
			<Token
				token={issued.token}
				title={text.now.tokenTitle(issued.bot.bot.name)}
				note={text.now.tokenNote}
				done={text.now.tokenDone}
				steps
				close={() => (issued = null)}
			/>
		{/if}
		<div class="columns">
			<section aria-labelledby="bots-title">
				<h2 id="bots-title" class="sr">{text.now.bots}</h2>
				{#if ordered.length === 0}
					<div class="panel empty">
						<h2>{text.now.none}</h2>
						<p class="secondary">{text.now.noneWhy}</p>
					</div>
				{:else}
					<ul class="bots">
						{#each ordered as bot (bot.bot.id)}
							<li class={["panel", bot.status === "retired" && "retired"]}>
								<div class="top">
									<Emblem bot={bot.bot} size={28} />
									<h3 class="clip"><a class="link" href="/me/bots/{bot.bot.id}">{bot.bot.name}</a></h3>
								</div>
								<div class="tags">
									<span class="badge">{bot.bot.ladder.toUpperCase()}</span>
									<StatusBadge value={bot.status} />
								</div>
								<p class="secondary">{status.now.headline[bot.status]}</p>
								{#if bot.status === "active" && bot.queue_after && new Date(bot.queue_after) > new Date()}
									<p class="caption">{text.now.heldBack} <When at={bot.queue_after} /></p>
								{/if}
								{#if bot.status !== "retired"}
									<p class="caption">
										{text.now.quick} <span class="num">{integer(lang, bot.quick.rating)}{bot.quick.provisional ? "?" : ""} ±{integer(lang, spread(bot))}</span>
										{#if bot.official?.rank}· {text.now.rank} <span class="num">#{integer(lang, bot.official.rank)}</span>{/if}
									</p>
								{/if}
								<div class="links">
									<a class="button" href="/me/bots/{bot.bot.id}">{text.now.manage}</a>
									<a class="button quiet" href="/bots/{bot.bot.id}">{text.now.profile}</a>
								</div>
							</li>
						{/each}
					</ul>
				{/if}
			</section>
			<Register ladders={data.ladders} limits={data.me.limits} accepted={accepted} {created} />
		</div>
	</div>
{/if}

<style>
	.stack { display: grid; gap: 16px }
	.banner { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px 24px }
	.banner h2 { font: var(--font-label); margin-bottom: 4px }
	.columns { display: grid; gap: 24px; align-items: start; grid-template-columns: minmax(0, 2fr) minmax(0, 1fr) }
	.bots { display: grid; gap: 16px; grid-template-columns: repeat(auto-fill, minmax(280px, 1fr)) }
	.bots li { display: grid; gap: 8px; align-content: start }
	.retired { opacity: .7 }
	.top { display: flex; align-items: center; gap: 10px; min-width: 0 }
	.tags { display: flex; flex-wrap: wrap; gap: 6px }
	.links { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 4px }
	.empty { display: grid; gap: 8px }
	@media (max-width: 1023px) { .columns { grid-template-columns: minmax(0, 1fr) } }
</style>
