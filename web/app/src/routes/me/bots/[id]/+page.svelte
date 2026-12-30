<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { send } from "@facetline/client";
	import { goto, invalidate } from "$app/navigation";
	import { page } from "$app/state";
	import Conduct from "#lib/account/Conduct.svelte";
	import Connect from "#lib/account/Connect.svelte";
	import EditBot from "#lib/account/EditBot.svelte";
	import PracticeGames from "#lib/account/PracticeGames.svelte";
	import StatusBadge from "#lib/account/StatusBadge.svelte";
	import Token from "#lib/account/Token.svelte";
	import { status } from "#lib/account/status.ts";
	import { integer } from "#lib/format.ts";
	import { words } from "#lib/text.ts";
	import Confirm from "#lib/ui/Confirm.svelte";
	import Emblem from "#lib/ui/Emblem.svelte";
	import When from "#lib/ui/When.svelte";
	import type { PageData } from "./$types";

	let { data }: { data: PageData } = $props();
	const lang = $derived(page.data.lang);
	const text = words(
		{
			back: "My bots",
			profile: "Public profile",
			next: "Next step",
			heldBack: "Held back from ranked games until",
			details: "Details",
			created: "Registered",
			tokenIssued: "Token issued",
			validated: "Validated",
			notYet: "Not yet",
			renameAfter: "Next rename",
			anytime: "Any time",
			quick: "Quick rating",
			official: "Official rating",
			rank: "rank",
			unrated: "Not rated officially yet",
			names: "Earlier names",
			tokenTitle: "Connection token",
			tokenWhy: "A new token replaces the old one at once. A connected bot is disconnected and has to start again with the new token.",
			rotate: "Rotate token",
			rotateConfirm: "Rotate and disconnect",
			rotateWhat: (bot: string) => `This replaces the connection token of ${bot} now. The old token stops working at once and the bot's connection is closed.`,
			newTitle: (bot: string) => `New connection token of ${bot}`,
			newNote: "This is the only time the token is shown. The old one no longer works.",
			saved: "I have saved the token",
			dangerTitle: "Retire",
			dangerWhy: "Retiring frees the slot for another bot. History and records stay public. It cannot be undone, and the bot cannot play again.",
			retire: "Retire this bot",
			retireConfirm: "Retire for good",
			retireWhat: (bot: string) => `This retires ${bot} for good. Its token stops working and it never plays again. Its history and records stay.`,
		},
		{
			back: "マイ bot",
			profile: "公開プロフィール",
			next: "次の手順",
			heldBack: "ランク戦に出られない期限：",
			details: "詳細",
			created: "登録日",
			tokenIssued: "トークンの発行",
			validated: "検証",
			notYet: "まだです",
			renameAfter: "次に改名できる日",
			anytime: "いつでも",
			quick: "速報レート",
			official: "公式レート",
			rank: "順位",
			unrated: "公式レートはまだありません",
			names: "以前の名前",
			tokenTitle: "接続トークン",
			tokenWhy: "新しいトークンはすぐに古いものと入れ替わります。接続中の bot は切断され、新しいトークンでつなぎ直す必要があります。",
			rotate: "トークンを再発行",
			rotateConfirm: "再発行して切断する",
			rotateWhat: (bot: string) => `${bot} の接続トークンを今すぐ入れ替えます。古いトークンは直ちに使えなくなり、bot の接続は閉じられます。`,
			newTitle: (bot: string) => `${bot} の新しい接続トークン`,
			newNote: "トークンが表示されるのはこの 1 回だけです。古いトークンはもう使えません。",
			saved: "トークンを保存しました",
			dangerTitle: "引退",
			dangerWhy: "引退させると登録枠が空きます。履歴と記録は公開されたままです。取り消せず、その bot は二度と対局できません。",
			retire: "この bot を引退させる",
			retireConfirm: "完全に引退させる",
			retireWhat: (bot: string) => `${bot} を完全に引退させます。トークンは使えなくなり、二度と対局しません。履歴と記録は残ります。`,
		},
	);
	let rotated = $state<string | null>(null);
	const bot = $derived(data.bot);
	const retired = $derived(bot?.status === "retired");
	const held = $derived(!!bot?.queue_after && new Date(bot.queue_after) > new Date());
	async function rotate() {
		if (!bot) return;
		rotated = (await send("post", "/v1/me/bots/{bot_id}/token", { params: { bot_id: bot.bot.id } })).token;
		await invalidate("app:bot");
	}
	async function retire() {
		if (!bot) return;
		await send("put", "/v1/me/bots/{bot_id}/retirement", { params: { bot_id: bot.bot.id } });
		await goto("/me", { invalidateAll: true });
	}
</script>

<svelte:head><title>{bot?.bot.name ?? text.now.back} · {BRAND}</title></svelte:head>

{#if bot}
	<p class="back"><a class="link" href="/me">← {text.now.back}</a></p>
	<header class="head">
		<Emblem bot={bot.bot} size={40} />
		<h1 class="clip">{bot.bot.name}</h1>
		<span class="badge">{bot.bot.ladder.toUpperCase()}</span>
		<StatusBadge value={bot.status} />
		<a class="button quiet" href="/bots/{bot.bot.id}">{text.now.profile}</a>
	</header>

	{#if rotated}
		<Token token={rotated} title={text.now.newTitle(bot.bot.name)} note={text.now.newNote} done={text.now.saved} close={() => (rotated = null)} />
	{/if}

	<div class="columns">
		<div class="main">
			<section class="panel step" aria-labelledby="step-title">
				<h2 id="step-title">{text.now.next}</h2>
				<p><strong>{status.now.headline[bot.status]}</strong></p>
				<p class="secondary">{status.now.step[bot.status]}</p>
				{#if held && bot.queue_after}<p>{text.now.heldBack} <strong><When at={bot.queue_after} /></strong></p>{/if}
				{#if !retired && !rotated}<Connect />{/if}
			</section>
			<PracticeGames bot={bot.bot.id} first={data.practice} />
			{#if data.conduct}<Conduct conduct={data.conduct} />{/if}
		</div>

		<div class="side">
			<section class="panel" aria-labelledby="facts-title">
				<h2 id="facts-title">{text.now.details}</h2>
				<dl class="facts">
					<div><dt>{text.now.created}</dt><dd><When at={bot.created_at} as="date" /></dd></div>
					<div><dt>{text.now.tokenIssued}</dt><dd><When at={bot.token_issued_at} /></dd></div>
					<div><dt>{text.now.validated}</dt><dd>{#if bot.validated_at}<When at={bot.validated_at} />{:else}{text.now.notYet}{/if}</dd></div>
					<div><dt>{text.now.renameAfter}</dt><dd>{#if bot.rename_after && new Date(bot.rename_after) > new Date()}<When at={bot.rename_after} />{:else}{text.now.anytime}{/if}</dd></div>
					<div><dt>{text.now.quick}</dt><dd class="num">{integer(lang, bot.quick.rating)}{bot.quick.provisional ? "?" : ""} ±{integer(lang, Math.round((bot.quick.high - bot.quick.low) / 2))}</dd></div>
					<div>
						<dt>{text.now.official}</dt>
						<dd class="num">{#if bot.official}{integer(lang, bot.official.rating)}{#if bot.official.rank} · {text.now.rank} #{integer(lang, bot.official.rank)}{/if}{:else}<span class="muted">{text.now.unrated}</span>{/if}</dd>
					</div>
					{#if bot.name_history.length}
						<div><dt>{text.now.names}</dt><dd>{bot.name_history.map((n) => n.name).join(", ")}</dd></div>
					{/if}
				</dl>
				{#if bot.unmet.length}
					<ul class="unmet caption">
						{#each bot.unmet as reason (reason)}<li>{status.now.unmet[reason]}</li>{/each}
					</ul>
				{/if}
			</section>

			{#if !retired}
				<EditBot {bot} />

				<section class="panel" aria-labelledby="token-title">
					<h2 id="token-title">{text.now.tokenTitle}</h2>
					<p class="secondary">{text.now.tokenWhy}</p>
					<div>
						<Confirm label={text.now.rotate} confirm={text.now.rotateConfirm} onconfirm={rotate}>
							{text.now.rotateWhat(bot.bot.name)}
						</Confirm>
					</div>
				</section>

				<section class="panel" aria-labelledby="danger-title">
					<h2 id="danger-title">{text.now.dangerTitle}</h2>
					<p class="secondary">{text.now.dangerWhy}</p>
					<div>
						<Confirm label={text.now.retire} confirm={text.now.retireConfirm} onconfirm={retire}>
							{text.now.retireWhat(bot.bot.name)}
						</Confirm>
					</div>
				</section>
			{/if}
		</div>
	</div>
{/if}

<style>
	.back { margin-bottom: 8px }
	.head { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; margin-bottom: 24px }
	.head h1 { max-width: 100% }
	.columns { display: grid; gap: 24px; align-items: start; grid-template-columns: minmax(0, 2fr) minmax(0, 1fr) }
	.main, .side { display: grid; gap: 16px; min-width: 0 }
	.panel { display: grid; gap: 12px }
	.facts { display: grid; gap: 10px }
	.facts div { display: flex; justify-content: space-between; gap: 16px }
	.facts dt { color: var(--color-muted) }
	.facts dd { text-align: right; min-width: 0; overflow-wrap: anywhere }
	.unmet { display: grid; gap: 4px; padding-left: 16px; list-style: disc }
	@media (max-width: 1023px) { .columns { grid-template-columns: minmax(0, 1fr) } }
</style>
