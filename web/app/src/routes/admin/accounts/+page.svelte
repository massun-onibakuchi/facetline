<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { send } from "@facetline/client";
	import { goto, invalidate } from "$app/navigation";
	import CaseSelect from "#lib/admin/CaseSelect.svelte";
	import Who from "#lib/admin/Who.svelte";
	import { terms } from "#lib/account/sanctions.ts";
	import { words } from "#lib/text.ts";
	import Confirm from "#lib/ui/Confirm.svelte";
	import Notice from "#lib/ui/Notice.svelte";
	import Problem from "#lib/ui/Problem.svelte";
	import Switch from "#lib/ui/Switch.svelte";
	import When from "#lib/ui/When.svelte";
	import { task } from "#lib/ui/task.svelte.ts";
	import type { PageData } from "./$types";

	let { data }: { data: PageData } = $props();
	const text = words(
		{
			title: "Accounts",
			intro: "Find an account by login or bot name, look at its bots and sanctions, and warn, ban from ranked play, or revoke. Nobody decides a matter of their own account.",
			search: "Search",
			searchLabel: "Login or bot name",
			owners: "Accounts",
			bots: "Bots",
			noResult: "Nothing found.",
			open: "Open",
			sanctions: "Sanctions",
			noSanctions: "No sanction on this account.",
			inForce: "In force",
			ended: "Ended",
			from: "from",
			until: "until",
			noEnd: "no end",
			revoke: "Revoke",
			revokeConfirm: "Revoke sanction",
			revokeWhat: (level: string) => `This revokes the sanction (${level}) now. Its bots are no longer suspended because of it, and the account is told.`,
			issue: "Warn or ban for a time",
			level: "Level",
			levels: { warning: "Warning", ranked_ban: "Ban from ranked play" },
			days: "Length in days",
			note: "Public note",
			noteHint: "Shown on the bots' profiles. Leave it empty for none.",
			issueEffect: { warning: "The account is notified with the reason and the games concerned.", ranked_ban: "The account's bots are suspended from ranked play for the time given. The account is notified." },
			submit: "Issue",
			issued: "Issued.",
			forever: "Ban for good",
			foreverWhy: "Admins only. The ban is on the GitHub account: its connections close, games in progress run to their end, and signing in again does not lift it.",
			foreverConfirm: "Ban for good",
			foreverWhat: (login: string) => `This bans ${login} for good. It cannot be undone from here other than by revoking the sanction.`,
			adminOnly: "Only an admin can do this.",
			staff: "Staff",
			noBots: "No bots, so no sanctions are listed here.",
			noBotsWhy: "Sanctions show on the profile of an account's bots. This account has none.",
		},
		{
			title: "アカウント",
			intro: "ログイン名か bot 名でアカウントを探し、bot と処分を確認して、警告、ランク戦停止、取り消しを行います。自分のアカウントに関わる案件は判断できません。",
			search: "検索",
			searchLabel: "ログイン名または bot 名",
			owners: "アカウント",
			bots: "bot",
			noResult: "見つかりません。",
			open: "開く",
			sanctions: "処分",
			noSanctions: "このアカウントへの処分はありません。",
			inForce: "有効中",
			ended: "終了",
			from: "開始",
			until: "終了",
			noEnd: "期限なし",
			revoke: "取り消す",
			revokeConfirm: "処分を取り消す",
			revokeWhat: (level: string) => `処分（${level}）を今すぐ取り消します。この処分による bot の停止は解け、本人に通知されます。`,
			issue: "警告またはランク戦停止",
			level: "段階",
			levels: { warning: "警告", ranked_ban: "ランク戦停止" },
			days: "停止の日数",
			note: "公開メモ",
			noteHint: "bot のプロフィールに表示されます。不要なら空にします。",
			issueEffect: { warning: "理由と対象の対局を添えて、本人に通知します。", ranked_ban: "指定した期間、アカウントの bot がランク戦から外れます。本人に通知します。" },
			submit: "実行する",
			issued: "実行しました。",
			forever: "永久停止",
			foreverWhy: "管理者のみ。GitHub アカウントに対する停止で、接続は閉じられ、進行中の対局は最後まで続き、サインインし直しても解けません。",
			foreverConfirm: "永久停止にする",
			foreverWhat: (login: string) => `${login} を永久停止にします。処分の取り消し以外に戻す方法はありません。`,
			adminOnly: "管理者だけが行えます。",
			staff: "運営",
			noBots: "bot がないため、処分は表示できません。",
			noBotsWhy: "処分はアカウントの bot のプロフィールに表示されます。このアカウントには bot がありません。",
		},
	);
	const admin = $derived(data.me?.role === "admin");
	let q = $derived(data.q);
	const subject = $derived(data.subject);
	let caseId = $state<number | null>(null);
	let level = $state<"warning" | "ranked_ban">("ranked_ban");
	let days = $state(7);
	let note = $state("");
	let issued = $state(false);
	const issue = task(async () => {
		if (!subject) return;
		await send("post", "/v1/admin/sanctions", { body: { account_id: subject.owner.id, case_id: caseId ?? 0, level, ...(level === "ranked_ban" ? { days } : {}), ...(note.trim() ? { public_note: note.trim() } : {}) } });
		issued = true;
		note = "";
		await invalidate("app:account");
	});
	async function ban() {
		if (!subject) return;
		await send("post", "/v1/admin/permanent-bans", { body: { account_id: subject.owner.id, case_id: caseId ?? 0, ...(note.trim() ? { public_note: note.trim() } : {}) } });
		await invalidate("app:account");
	}
	async function revoke(id: number) {
		await send("delete", "/v1/admin/sanctions/{sanction_id}", { params: { sanction_id: id } });
		await invalidate("app:account");
	}
	const go = (event: SubmitEvent) => {
		event.preventDefault();
		void goto(`/admin/accounts?q=${encodeURIComponent(q.trim())}`);
	};
</script>

<svelte:head><title>{text.now.title} · {BRAND} staff</title></svelte:head>

<h1>{text.now.title}</h1>
<p class="secondary intro">{text.now.intro}</p>

<div class="columns">
	<section class="panel" aria-labelledby="find-title">
		<h2 id="find-title">{text.now.search}</h2>
		<form class="search" onsubmit={go}>
			<label class="field"><span class="sr">{text.now.searchLabel}</span><input class="input" bind:value={q} placeholder={text.now.searchLabel} minlength="2" required /></label>
			<button type="submit" class="button">{text.now.search}</button>
		</form>
		{#if data.found}
			{#if data.found.owners.length === 0 && data.found.bots.length === 0}
				<p class="caption">{text.now.noResult}</p>
			{/if}
			{#if data.found.owners.length}
				<h3>{text.now.owners}</h3>
				<ul class="results">
					{#each data.found.owners as owner (owner.id)}
						<li><Who {owner} /><a class="button quiet" href="/admin/accounts?account={owner.id}">{text.now.open}</a></li>
					{/each}
				</ul>
			{/if}
			{#if data.found.bots.length}
				<h3>{text.now.bots}</h3>
				<ul class="results">
					{#each data.found.bots as bot (bot.id)}
						<li><Who {bot} /><a class="button quiet" href="/admin/accounts?account={bot.owner.id}">{bot.owner.login}</a></li>
					{/each}
				</ul>
			{/if}
		{/if}
	</section>

	{#if subject}
		<div class="col">
			<section class="panel" aria-labelledby="who-title">
				<h2 id="who-title">{subject.owner.login} <span class="caption">#{subject.owner.id}</span></h2>
				{#if subject.owner.staff}<span class="badge">{text.now.staff}</span>{/if}
				<h3>{text.now.bots}</h3>
				{#if subject.bots.length}
					<ul class="results">{#each subject.bots as bot (bot.id)}<li><Who {bot} /></li>{/each}</ul>
				{:else}
					<Notice title={text.now.noBots}>{text.now.noBotsWhy}</Notice>
				{/if}
				<h3>{text.now.sanctions}</h3>
				{#if subject.sanctions.length === 0}
					<p class="caption">{text.now.noSanctions}</p>
				{:else}
					<ul class="sanctions">
						{#each subject.sanctions as s (s.id)}
							<li>
								<div class="line">
									<strong>{terms.now.level[s.level]}</strong>
									<span class="badge">{terms.now.category[s.category as keyof typeof terms.now.category] ?? s.category}</span>
									<span class="badge">{s.in_force ? text.now.inForce : text.now.ended}</span>
									<span class="caption">#{s.id} · {text.now.from} <When at={s.starts_at} />, {s.ends_at ? text.now.until : text.now.noEnd}{#if s.ends_at} <When at={s.ends_at} />{/if}</span>
								</div>
								{#if s.public_note}<p class="secondary">{s.public_note}</p>{/if}
								{#if s.in_force || s.level === "warning"}
									<Confirm label={text.now.revoke} confirm={text.now.revokeConfirm} onconfirm={() => revoke(s.id)}>{text.now.revokeWhat(terms.now.level[s.level])}</Confirm>
								{/if}
							</li>
						{/each}
					</ul>
				{/if}
			</section>

			<section class="panel" aria-labelledby="issue-title">
				<h2 id="issue-title">{text.now.issue}</h2>
				<form onsubmit={(event) => { event.preventDefault(); issued = false; void issue.run(); }}>
					<CaseSelect cases={data.cases} bind:value={caseId} />
					<div class="field">
						<span>{text.now.level}</span>
						<Switch label={text.now.level} options={[{ value: "warning", label: text.now.levels.warning }, { value: "ranked_ban", label: text.now.levels.ranked_ban }]} value={level} choose={(value) => (level = value)} />
						<span class="caption">{text.now.issueEffect[level]}</span>
					</div>
					{#if level === "ranked_ban"}
						<label class="field"><span>{text.now.days}</span><input class="input" type="number" min="1" bind:value={days} required /></label>
					{/if}
					<label class="field">
						<span>{text.now.note}</span>
						<input class="input" bind:value={note} aria-describedby="issue-note" />
						<span class="caption" id="issue-note">{text.now.noteHint}</span>
					</label>
					<Problem message={issue.failure} />
					{#if issued}<p role="status" class="gain">{text.now.issued}</p>{/if}
					<div><button type="submit" class="button primary" disabled={issue.busy || caseId === null}>{text.now.levels[level]} · {text.now.submit}</button></div>
				</form>
			</section>

			<section class="panel" aria-labelledby="ban-title">
				<h2 id="ban-title">{text.now.forever}</h2>
				<p class="secondary">{admin ? text.now.foreverWhy : text.now.adminOnly}</p>
				{#if admin}
					<p class="caption">{text.now.noteHint}</p>
					<div><Confirm label={text.now.forever} confirm={text.now.foreverConfirm} disabled={caseId === null} onconfirm={ban}>{text.now.foreverWhat(subject.owner.login)}</Confirm></div>
				{/if}
			</section>
		</div>
	{/if}
</div>

<style>
	.intro { max-width: 70ch; margin: 8px 0 20px }
	.columns { display: grid; gap: 24px; align-items: start; grid-template-columns: minmax(0, 1fr) minmax(0, 2fr) }
	.columns > section:only-child { grid-column: 1 / -1; max-width: 640px }
	.col { display: grid; gap: 16px; min-width: 0 }
	section { display: grid; gap: 12px; align-content: start }
	form { display: grid; gap: 16px }
	.search { grid-template-columns: minmax(0, 1fr) auto; align-items: end }
	.results { display: grid; gap: 4px }
	.results li { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 8px; min-height: 44px }
	.sanctions { display: grid; gap: 12px }
	.sanctions li { display: grid; gap: 8px; padding-top: 12px; border-top: 1px solid var(--color-divider) }
	.sanctions li:first-child { padding-top: 0; border-top: 0 }
	.line { display: flex; flex-wrap: wrap; align-items: center; gap: 8px }
	@media (max-width: 1023px) { .columns { grid-template-columns: minmax(0, 1fr) } }
</style>
