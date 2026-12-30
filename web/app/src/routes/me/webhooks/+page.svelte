<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { type Notification, send } from "@facetline/client";
	import { invalidate } from "$app/navigation";
	import { page } from "$app/state";
	import Token from "#lib/account/Token.svelte";
	import { labels } from "#lib/account/notices.ts";
	import { words } from "#lib/text.ts";
	import Code from "#lib/ui/Code.svelte";
	import Confirm from "#lib/ui/Confirm.svelte";
	import Notice from "#lib/ui/Notice.svelte";
	import Problem from "#lib/ui/Problem.svelte";
	import When from "#lib/ui/When.svelte";
	import { task } from "#lib/ui/task.svelte.ts";
	import type { PageData } from "./$types";

	let { data }: { data: PageData } = $props();
	const lang = $derived(page.data.lang);
	const text = words(
		{
			title: "Webhooks",
			intro: "A webhook receives the notifications of your account as signed JSON, so that a bot's own tooling can react. An account has at most 3.",
			none: "No webhook yet",
			noneWhy: "Add an https address below to receive notifications there.",
			add: "Add a webhook",
			url: "Address",
			urlHint: "https on port 443, at a public address. Redirects are not followed.",
			kinds: "Send these notifications",
			all: "Select all",
			submit: "Add webhook",
			disabled: "Disabled after repeated delivery failures on",
			delete: "Remove",
			deleteConfirm: "Remove webhook",
			deleteWhat: (url: string) => `This removes the webhook to ${url}. Deliveries stop at once and its secret is gone.`,
			created: "Added",
			secretTitle: "Signing secret",
			secretNote: "This is the only time the secret is shown. Use it to check the signature of every delivery; if it is lost, remove the webhook and add it again.",
			secretDone: "I have saved the secret",
			verify: "Check the signature",
			verifyIntro: "Every delivery is a POST with the notification as its JSON body and this header:",
			verifyHeader: "t is the time of sending in Unix seconds; v1 is the hexadecimal HMAC-SHA256, with the secret as key, of the text t, a dot, and the raw body, byte for byte.",
			verifySteps: "Compute it from the raw bytes before parsing the JSON, compare in constant time, and refuse a t that is more than a few minutes old. Answer with a 2xx status within 10 seconds; anything else counts as a failure, and a webhook that keeps failing is disabled.",
			sample: "Python",
			what: { header: "the header format", code: "the verification code" },
		},
		{
			title: "Webhook",
			intro: "Webhook は、アカウントの通知を署名付き JSON で受け取る仕組みです。bot 自身のツールから反応できます。1 アカウントにつき 3 つまでです。",
			none: "Webhook はまだありません",
			noneWhy: "下で https のアドレスを追加すると、通知がそこへ届きます。",
			add: "Webhook を追加する",
			url: "アドレス",
			urlHint: "公開アドレスの 443 番ポートの https。リダイレクトには従いません。",
			kinds: "送る通知",
			all: "すべて選ぶ",
			submit: "Webhook を追加",
			disabled: "配信の失敗が続いたため無効になりました：",
			delete: "削除",
			deleteConfirm: "Webhook を削除する",
			deleteWhat: (url: string) => `${url} への Webhook を削除します。配信は直ちに止まり、シークレットも失われます。`,
			created: "追加日",
			secretTitle: "署名シークレット",
			secretNote: "シークレットが表示されるのはこの 1 回だけです。配信のたびに署名を確かめるのに使います。なくした場合は、Webhook を削除して追加し直してください。",
			secretDone: "シークレットを保存しました",
			verify: "署名の確かめ方",
			verifyIntro: "配信はすべて POST で、本文は通知の JSON、ヘッダーは次の形です。",
			verifyHeader: "t は送信時刻（Unix 秒）、v1 は、シークレットを鍵にして「t、ドット、本文そのままのバイト列」をつないだ文字列の HMAC-SHA256 を 16 進で表したものです。",
			verifySteps: "JSON に解析する前の生のバイト列から計算し、定数時間で比較し、数分以上前の t は拒否してください。10 秒以内に 2xx で応答してください。それ以外は失敗と数えられ、失敗が続く Webhook は無効になります。",
			sample: "Python",
			what: { header: "ヘッダーの形式", code: "検証のコード" },
		},
	);
	const kinds: Notification["kind"][] = ["bot_validated", "bot_revalidate", "bot_cooldown", "bot_listed", "bot_unlisted", "rank_changed", "sanction", "appeal_decided", "games_voided", "rules_change", "maintenance"];
	const header = "X-Facetline-Signature: t=<unix seconds>,v1=<hex HMAC-SHA256 of \"<t>.<body>\">";
	const sample = `import hashlib, hmac, time

def verify(body: bytes, header: str, secret: str, tolerance: int = 300) -> bool:
    fields = dict(part.split("=", 1) for part in header.split(","))
    if abs(time.time() - int(fields["t"])) > tolerance:
        return False
    signed = fields["t"].encode() + b"." + body
    expected = hmac.new(secret.encode(), signed, hashlib.sha256).hexdigest()
    return hmac.compare_digest(expected, fields["v1"])`;
	let url = $state("");
	let chosen = $state<Notification["kind"][]>([...kinds]);
	let secret = $state<string | null>(null);
	const add = task(async () => {
		const made = await send("post", "/v1/me/webhooks", { body: { url: url.trim(), kinds: chosen } });
		secret = made.secret;
		url = "";
		await invalidate("app:webhooks");
	});
	async function remove(id: number) {
		await send("delete", "/v1/me/webhooks/{webhook_id}", { params: { webhook_id: id } });
		await invalidate("app:webhooks");
	}
	const names = $derived(labels(lang));
</script>

<svelte:head><title>{text.now.title} · {BRAND}</title></svelte:head>

<div class="intro">
	<h1>{text.now.title}</h1>
	<p class="secondary">{text.now.intro}</p>
</div>

<div class="stack">
	{#if secret}
		<Token token={secret} title={text.now.secretTitle} note={text.now.secretNote} done={text.now.secretDone} close={() => (secret = null)} />
	{/if}

	{#if data.webhooks.length === 0}
		<Notice title={text.now.none}>{text.now.noneWhy}</Notice>
	{:else}
		<ul class="hooks">
			{#each data.webhooks as hook (hook.id)}
				<li class="panel hook">
					<div class="line">
						<strong class="clip url">{hook.url}</strong>
						<Confirm label={text.now.delete} confirm={text.now.deleteConfirm} onconfirm={() => remove(hook.id)}>
							{text.now.deleteWhat(hook.url)}
						</Confirm>
					</div>
					<p class="tags">{#each hook.kinds as kind (kind)}<span class="badge">{names[kind]}</span>{/each}</p>
					<p class="caption">{text.now.created} <When at={hook.created_at} />{#if hook.disabled_at} · <span class="loss">{text.now.disabled} <When at={hook.disabled_at} /></span>{/if}</p>
				</li>
			{/each}
		</ul>
	{/if}

	<div class="columns">
		<section class="panel" aria-labelledby="add-title">
			<h2 id="add-title">{text.now.add}</h2>
			<form onsubmit={(event) => { event.preventDefault(); void add.run(); }}>
				<label class="field">
					<span>{text.now.url}</span>
					<input class="input" type="url" bind:value={url} required pattern="https://.*" placeholder="https://" autocomplete="off" aria-describedby="hook-url" />
					<span class="caption" id="hook-url">{text.now.urlHint}</span>
				</label>
				<fieldset>
					<legend class="label">{text.now.kinds}</legend>
					<div class="kinds">
						{#each kinds as kind (kind)}
							<label class="check"><input type="checkbox" bind:group={chosen} value={kind} /> <span>{names[kind]}</span></label>
						{/each}
					</div>
					<button type="button" class="button quiet" onclick={() => (chosen = chosen.length === kinds.length ? [] : [...kinds])}>{text.now.all}</button>
				</fieldset>
				<Problem message={add.failure} />
				<div><button type="submit" class="button primary" disabled={add.busy || chosen.length === 0 || data.webhooks.length >= 3}>{text.now.submit}</button></div>
			</form>
		</section>

		<section class="panel" aria-labelledby="verify-title">
			<h2 id="verify-title">{text.now.verify}</h2>
			<p class="secondary">{text.now.verifyIntro}</p>
			<Code code={header} what={text.now.what.header} />
			<p class="secondary">{text.now.verifyHeader}</p>
			<Code code={sample} what={text.now.what.code} />
			<p class="secondary">{text.now.verifySteps}</p>
		</section>
	</div>
</div>

<style>
	.intro { display: grid; gap: 8px; max-width: 64ch; margin-bottom: 16px }
	.stack { display: grid; gap: 16px }
	.hooks { display: grid; gap: 12px }
	.hook { display: grid; gap: 10px }
	.line { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 8px 16px }
	.url { flex: 1 1 240px }
	.tags { display: flex; flex-wrap: wrap; gap: 6px }
	.columns { display: grid; gap: 24px; align-items: start; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) }
	section { display: grid; gap: 12px; align-content: start }
	form { display: grid; gap: 16px }
	fieldset { display: grid; gap: 4px }
	.label { font: var(--font-label); margin-bottom: 4px }
	.kinds { display: grid; gap: 0 16px; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)) }
	.check { display: flex; align-items: center; gap: 12px; min-height: 40px; cursor: pointer }
	.check input { width: 18px; height: 18px; accent-color: var(--color-action) }
	fieldset .button { justify-self: start }
	@media (max-width: 1023px) { .columns { grid-template-columns: minmax(0, 1fr) } }
</style>
