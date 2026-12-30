<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { send } from "@facetline/client";
	import { invalidate } from "$app/navigation";
	import { page } from "$app/state";
	import Token from "#lib/account/Token.svelte";
	import { integer } from "#lib/format.ts";
	import { words } from "#lib/text.ts";
	import Code from "#lib/ui/Code.svelte";
	import Confirm from "#lib/ui/Confirm.svelte";
	import Problem from "#lib/ui/Problem.svelte";
	import Switch from "#lib/ui/Switch.svelte";
	import When from "#lib/ui/When.svelte";
	import { task } from "#lib/ui/task.svelte.ts";
	import type { PageData } from "./$types";

	let { data }: { data: PageData } = $props();
	const lang = $derived(page.data.lang);
	const text = words(
		{
			title: "API tokens",
			intro: "A personal API token lets your own scripts use the management API as you: register and update bots, read conduct and practice games. It never plays games; that is the connection token of a bot. An account has at most 10.",
			none: "No token yet.",
			name: "Name",
			access: "Access",
			read: "Read",
			write: "Read and write",
			readWhy: "Reads everything under /v1/me except the list of tokens.",
			writeWhy: "Also the changes a token may make. Retiring a bot, deleting the account and managing tokens need your sign-in.",
			days: "Valid for (days)",
			daysHint: "1 to 365.",
			create: "Create token",
			created: "Created",
			used: "Last used",
			never: "Never",
			expires: "Expires",
			revoke: "Revoke",
			revokeConfirm: "Revoke token",
			revokeWhat: (name: string) => `This revokes the token ${name}. Whatever uses it stops working at once.`,
			title2: "Your tokens",
			newTitle: "New API token",
			newNote: "This is the only time the token is shown. Send it as a bearer token; keep it out of repositories.",
			newDone: "I have saved the token",
			useTitle: "Use it",
			what: { use: "the request" },
			nameHint: "What it is for, up to 64 characters.",
			count: (n: number) => `${integer(lang, n)} of 10`,
		},
		{
			title: "API トークン",
			intro: "個人 API トークンを使うと、自分のスクリプトからあなたとして管理 API を使えます。bot の登録と更新、行動規範と練習対局の参照ができます。対局はできません。対局に使うのは bot の接続トークンです。1 アカウントにつき 10 個までです。",
			none: "トークンはまだありません。",
			name: "名前",
			access: "権限",
			read: "読み取り",
			write: "読み取りと書き込み",
			readWhy: "トークンの一覧を除く /v1/me の参照をすべて行えます。",
			writeWhy: "トークンに許される変更もできます。bot の引退、アカウントの削除、トークンの管理にはサインインが必要です。",
			days: "有効日数",
			daysHint: "1〜365 日。",
			create: "トークンを作成",
			created: "作成",
			used: "最終使用",
			never: "未使用",
			expires: "期限",
			revoke: "失効させる",
			revokeConfirm: "トークンを失効させる",
			revokeWhat: (name: string) => `トークン ${name} を失効させます。これを使っているものは直ちに動かなくなります。`,
			title2: "あなたのトークン",
			newTitle: "新しい API トークン",
			newNote: "トークンが表示されるのはこの 1 回だけです。Bearer トークンとして送ります。リポジトリには入れないでください。",
			newDone: "トークンを保存しました",
			useTitle: "使い方",
			what: { use: "リクエストの例" },
			nameHint: "用途を 64 文字以内で。",
			count: (n: number) => `${integer(lang, n)} / 10`,
		},
	);
	let name = $state("");
	let access = $state<"read" | "write">("read");
	let days = $state(90);
	let secret = $state<string | null>(null);
	const make = task(async () => {
		secret = (await send("post", "/v1/me/tokens", { body: { name: name.trim(), access, expires_in_days: days } })).secret;
		name = "";
		await invalidate("app:tokens");
	});
	async function revoke(id: number) {
		await send("delete", "/v1/me/tokens/{token_id}", { params: { token_id: id } });
		await invalidate("app:tokens");
	}
	const sample = $derived(`curl -H "Authorization: Bearer $FACETLINE_API_TOKEN" ${page.url.origin}/v1/me/bots`);
</script>

<svelte:head><title>{text.now.title} · {BRAND}</title></svelte:head>

<div class="intro">
	<h1>{text.now.title}</h1>
	<p class="secondary">{text.now.intro}</p>
</div>

<div class="stack">
	{#if secret}
		<Token token={secret} title={text.now.newTitle} note={text.now.newNote} done={text.now.newDone} close={() => (secret = null)} />
	{/if}
	<div class="columns">
		<section class="panel" aria-labelledby="list-title">
			<div class="line"><h2 id="list-title">{text.now.title2}</h2><span class="caption num">{text.now.count(data.tokens.length)}</span></div>
			{#if data.tokens.length === 0}
				<p class="caption">{text.now.none}</p>
			{:else}
				<div class="scroll">
					<table class="table">
						<thead><tr><th>{text.now.name}</th><th>{text.now.access}</th><th>{text.now.used}</th><th>{text.now.expires}</th><th></th></tr></thead>
						<tbody>
							{#each data.tokens as token (token.id)}
								<tr>
									<td class="clip name">{token.name}</td>
									<td>{token.access === "read" ? text.now.read : text.now.write}</td>
									<td>{#if token.last_used_at}<When at={token.last_used_at} as="ago" />{:else}<span class="muted">{text.now.never}</span>{/if}</td>
									<td><When at={token.expires_at} as="date" /></td>
									<td>
										<Confirm label={text.now.revoke} confirm={text.now.revokeConfirm} onconfirm={() => revoke(token.id)}>
											{text.now.revokeWhat(token.name)}
										</Confirm>
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			{/if}
		</section>

		<section class="panel" aria-labelledby="create-title">
			<h2 id="create-title">{text.now.create}</h2>
			<form onsubmit={(event) => { event.preventDefault(); void make.run(); }}>
				<label class="field">
					<span>{text.now.name}</span>
					<input class="input" bind:value={name} required maxlength="64" autocomplete="off" aria-describedby="token-name" />
					<span class="caption" id="token-name">{text.now.nameHint}</span>
				</label>
				<div class="field">
					<span>{text.now.access}</span>
					<Switch label={text.now.access} options={[{ value: "read", label: text.now.read }, { value: "write", label: text.now.write }]} value={access} choose={(value) => (access = value)} />
					<span class="caption">{access === "read" ? text.now.readWhy : text.now.writeWhy}</span>
				</div>
				<label class="field">
					<span>{text.now.days}</span>
					<input class="input" type="number" bind:value={days} min="1" max="365" required aria-describedby="token-days" />
					<span class="caption" id="token-days">{text.now.daysHint}</span>
				</label>
				<Problem message={make.failure} />
				<div><button type="submit" class="button primary" disabled={make.busy || data.tokens.length >= 10}>{text.now.create}</button></div>
			</form>
			<h3>{text.now.useTitle}</h3>
			<Code code={sample} what={text.now.what.use} />
		</section>
	</div>
</div>

<style>
	.intro { display: grid; gap: 8px; max-width: 64ch; margin-bottom: 16px }
	.stack { display: grid; gap: 16px }
	.columns { display: grid; gap: 24px; align-items: start; grid-template-columns: minmax(0, 3fr) minmax(0, 2fr) }
	section { display: grid; gap: 12px; align-content: start }
	.line { display: flex; justify-content: space-between; align-items: baseline }
	form { display: grid; gap: 16px }
	.name { max-width: 180px }
	@media (max-width: 1023px) { .columns { grid-template-columns: minmax(0, 1fr) } }
</style>
