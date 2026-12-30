<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { type Sanction, send } from "@facetline/client";
	import { goto } from "$app/navigation";
	import { forget } from "#lib/account.svelte.ts";
	import { terms } from "#lib/account/sanctions.ts";
	import { words } from "#lib/text.ts";
	import Confirm from "#lib/ui/Confirm.svelte";
	import Problem from "#lib/ui/Problem.svelte";
	import Switch from "#lib/ui/Switch.svelte";
	import When from "#lib/ui/When.svelte";
	import { task } from "#lib/ui/task.svelte.ts";
	import type { PageData } from "./$types";

	let { data }: { data: PageData } = $props();
	const text = words(
		{
			title: "Account",
			github: "GitHub account",
			githubCreated: "Created",
			rankedFrom: "Ranked play from",
			termsTitle: "Terms",
			termsAccepted: (v: string) => `You accepted version ${v}.`,
			termsNone: "You have not accepted the current terms.",
			termsRead: "Read the terms",
			termsAccept: "Accept",
			sanctionsTitle: "Sanctions",
			noSanctions: "No sanction on your account.",
			inForce: "In force",
			ended: "Ended",
			from: "From",
			until: "until",
			noEnd: "no end",
			note: "Note from staff",
			appeal: "Appeal",
			appealWhy: "You can appeal within 14 days of the notice. Say what is wrong with the decision; staff review it and record the result.",
			appealBody: "What is wrong with the decision",
			appealSend: "Send appeal",
			appealSent: "Your appeal was sent. You get a notification with the result.",
			reportTitle: "Report to the staff",
			reportIntro: "Tell the staff about a bot, a game or an account: thrown games, several accounts, collusion, unacceptable text. They look at the matter and decide.",
			kind: "About",
			kinds: { bot: "A bot", game: "A game", account: "An account" },
			id: "Number",
			idHint: "The number in the address of the bot or game, or of the owner.",
			category: "What happened",
			categories: { thrown_games: "Thrown games", multi_account: "Several accounts", collusion: "Collusion", content: "Unacceptable text", other: "Other" },
			details: "Details",
			detailsHint: "Up to 2000 characters.",
			send: "Send report",
			reportSent: "Your report was sent to the staff.",
			dangerTitle: "Delete the account",
			dangerWhy: "Your bots are retired and their names anonymised, and tokens, sessions, webhooks and notifications are deleted. Game records stay public. A keyed hash of your GitHub id and the sanction history stay, so that a sanction cannot be shed by deleting the account.",
			delete: "Delete my account",
			deleteConfirm: "Delete for good",
			deleteWhat: (login: string) => `This deletes the account ${login}. It cannot be undone.`,
		},
		{
			title: "アカウント",
			github: "GitHub アカウント",
			githubCreated: "作成日",
			rankedFrom: "ランク戦に出られる日",
			termsTitle: "規約",
			termsAccepted: (v: string) => `版 ${v} に同意済みです。`,
			termsNone: "現在の規約にはまだ同意していません。",
			termsRead: "規約を読む",
			termsAccept: "同意する",
			sanctionsTitle: "処分",
			noSanctions: "アカウントへの処分はありません。",
			inForce: "有効中",
			ended: "終了",
			from: "開始",
			until: "終了",
			noEnd: "期限なし",
			note: "運営からのメモ",
			appeal: "異議を申し立てる",
			appealWhy: "通知から 14 日以内に申し立てられます。決定のどこがおかしいかを書いてください。運営が再審査し、結果を記録します。",
			appealBody: "決定のおかしい点",
			appealSend: "申し立てを送る",
			appealSent: "異議申し立てを送りました。結果は通知でお知らせします。",
			reportTitle: "運営への通報",
			reportIntro: "bot、対局、アカウントについて運営に知らせられます。故意の敗北、複数アカウント、結託、不適切な文面などです。運営が確認して判断します。",
			kind: "対象",
			kinds: { bot: "bot", game: "対局", account: "アカウント" },
			id: "番号",
			idHint: "bot や対局のアドレスにある番号、またはオーナーの番号です。",
			category: "内容",
			categories: { thrown_games: "意図的な敗北", multi_account: "複数アカウント", collusion: "結託", content: "不適切な文面", other: "その他" },
			details: "詳細",
			detailsHint: "2000 文字までです。",
			send: "通報する",
			reportSent: "通報を運営に送りました。",
			dangerTitle: "アカウントの削除",
			dangerWhy: "bot は引退して名前は匿名化され、トークン、セッション、Webhook、通知は削除されます。対局の記録は公開されたままです。処分を削除で逃れられないよう、GitHub ID の鍵付きハッシュと処分歴は残ります。",
			delete: "アカウントを削除する",
			deleteConfirm: "完全に削除する",
			deleteWhat: (login: string) => `アカウント ${login} を削除します。取り消せません。`,
		},
	);
	const me = $derived(data.me);
	const done = $derived(me?.terms.accepted === me?.terms.current);
	let appealing = $state<number | null>(null);
	let appeal = $state("");
	let appealed = $state(false);
	const sendAppeal = task(async (sanction: Sanction) => {
		await send("put", "/v1/me/sanctions/{sanction_id}/appeal", { params: { sanction_id: sanction.id }, body: { body: appeal.trim() } });
		appealed = true;
		appealing = null;
		appeal = "";
	});
	let kind = $state<"bot" | "game" | "account">("bot");
	let target = $state<number | null>(null);
	let category = $state<"thrown_games" | "multi_account" | "collusion" | "content" | "other">("thrown_games");
	let body = $state("");
	let reported = $state(false);
	const report = task(async () => {
		await send("post", "/v1/me/reports", { body: { target: { kind, id: target ?? 0 }, category, body: body.trim() } });
		reported = true;
		body = "";
		target = null;
	});
	async function remove() {
		await send("delete", "/v1/me", {});
		forget();
		await goto("/", { invalidateAll: true });
	}
</script>

<svelte:head><title>{text.now.title} · {BRAND}</title></svelte:head>

<h1>{text.now.title}</h1>

{#if me}
	<div class="columns">
		<div class="col">
			<section class="panel">
				<h2>{text.now.github}</h2>
				<dl class="facts">
					<div><dt>{text.now.githubCreated}</dt><dd><When at={me.github_created_at} as="date" /></dd></div>
					<div><dt>{text.now.rankedFrom}</dt><dd><When at={me.ranked_eligible_at} as="date" /></dd></div>
				</dl>
			</section>

			<section class="panel">
				<h2>{text.now.termsTitle}</h2>
				<p class="secondary">{done ? text.now.termsAccepted(me.terms.current) : text.now.termsNone}</p>
				<div class="row">
					<a class="button" href="/docs/terms">{text.now.termsRead}</a>
					{#if !done}<a class="button primary" href="/me/terms?to=/me/account">{text.now.termsAccept}</a>{/if}
				</div>
			</section>

			<section class="panel" id="sanctions" aria-labelledby="sanctions-title">
				<h2 id="sanctions-title">{text.now.sanctionsTitle}</h2>
				{#if appealed}<p role="status" class="gain">{text.now.appealSent}</p>{/if}
				{#if me.sanctions.length === 0}
					<p class="caption">{text.now.noSanctions}</p>
				{:else}
					<ul class="sanctions">
						{#each me.sanctions as s (s.id)}
							<li>
								<div class="line">
									<strong>{terms.now.level[s.level]}</strong>
									<span class="badge">{terms.now.category[s.category as keyof typeof terms.now.category] ?? s.category}</span>
									<span class="badge">{s.in_force ? text.now.inForce : text.now.ended}</span>
								</div>
								<p class="caption">
									{text.now.from} <When at={s.starts_at} />, {s.ends_at ? text.now.until : text.now.noEnd}{#if s.ends_at} <When at={s.ends_at} />{/if}
								</p>
								{#if s.public_note}<p class="secondary">{text.now.note}: {s.public_note}</p>{/if}
								{#if appealing === s.id}
									<form onsubmit={(event) => { event.preventDefault(); void sendAppeal.run(s); }}>
										<p class="secondary">{text.now.appealWhy}</p>
										<label class="field">
											<span>{text.now.appealBody}</span>
											<textarea class="input" rows="5" maxlength="4000" required bind:value={appeal}></textarea>
										</label>
										<Problem message={sendAppeal.failure} />
										<div class="row">
											<button type="submit" class="button primary" disabled={sendAppeal.busy}>{text.now.appealSend}</button>
											<button type="button" class="button quiet" onclick={() => (appealing = null)}>×</button>
										</div>
									</form>
								{:else}
									<div><button type="button" class="button" onclick={() => { appealing = s.id; appealed = false; sendAppeal.clear(); }}>{text.now.appeal}</button></div>
								{/if}
							</li>
						{/each}
					</ul>
				{/if}
			</section>
		</div>

		<div class="col">
			<section class="panel" aria-labelledby="report-title">
				<h2 id="report-title">{text.now.reportTitle}</h2>
				<p class="secondary">{text.now.reportIntro}</p>
				{#if reported}<p role="status" class="gain">{text.now.reportSent}</p>{/if}
				<form onsubmit={(event) => { event.preventDefault(); reported = false; void report.run(); }}>
					<div class="field">
						<span>{text.now.kind}</span>
						<Switch label={text.now.kind} options={(["bot", "game", "account"] as const).map((value) => ({ value, label: text.now.kinds[value] }))} value={kind} choose={(value) => (kind = value)} />
					</div>
					<label class="field">
						<span>{text.now.id}</span>
						<input class="input" type="number" min="1" required bind:value={target} aria-describedby="report-id" />
						<span class="caption" id="report-id">{text.now.idHint}</span>
					</label>
					<label class="field">
						<span>{text.now.category}</span>
						<select class="input" bind:value={category}>
							{#each Object.entries(text.now.categories) as [value, label] (value)}<option {value}>{label}</option>{/each}
						</select>
					</label>
					<label class="field">
						<span>{text.now.details}</span>
						<textarea class="input" rows="5" maxlength="2000" required bind:value={body} aria-describedby="report-body"></textarea>
						<span class="caption" id="report-body">{text.now.detailsHint} <span class="num">{body.length}/2000</span></span>
					</label>
					<Problem message={report.failure} />
					<div><button type="submit" class="button primary" disabled={report.busy}>{text.now.send}</button></div>
				</form>
			</section>

			<section class="panel" aria-labelledby="delete-title">
				<h2 id="delete-title">{text.now.dangerTitle}</h2>
				<p class="secondary">{text.now.dangerWhy}</p>
				<div>
					<Confirm label={text.now.delete} confirm={text.now.deleteConfirm} typed={me.account.login} onconfirm={remove}>
						{text.now.deleteWhat(me.account.login)}
					</Confirm>
				</div>
			</section>
		</div>
	</div>
{/if}

<style>
	h1 { margin-bottom: 16px }
	.columns { display: grid; gap: 24px; align-items: start; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) }
	.col { display: grid; gap: 16px; min-width: 0 }
	section { display: grid; gap: 12px; align-content: start }
	form { display: grid; gap: 16px }
	.row { display: flex; flex-wrap: wrap; gap: 8px; align-items: center }
	.facts { display: grid; gap: 10px }
	.facts div { display: flex; justify-content: space-between; gap: 16px }
	.facts dt { color: var(--color-muted) }
	.sanctions { display: grid; gap: 16px }
	.sanctions li { display: grid; gap: 8px; padding-top: 12px; border-top: 1px solid var(--color-divider) }
	.sanctions li:first-child { border-top: 0; padding-top: 0 }
	.line { display: flex; flex-wrap: wrap; align-items: center; gap: 8px }
	textarea.input { resize: vertical }
	@media (max-width: 1023px) { .columns { grid-template-columns: minmax(0, 1fr) } }
</style>
