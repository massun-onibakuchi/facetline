<script lang="ts">
	import { type LadderId, type Me, type MyBot, send } from "@facetline/client";
	import { integer } from "#lib/format.ts";
	import { page } from "$app/state";
	import { words } from "#lib/text.ts";
	import Problem from "#lib/ui/Problem.svelte";
	import Switch from "#lib/ui/Switch.svelte";
	import { task } from "#lib/ui/task.svelte.ts";

	let { ladders, limits, created }: {
		ladders: { id: LadderId; seats: number }[];
		limits: Me["limits"];
		created: (bot: MyBot, token: string) => void;
	} = $props();
	const text = words(
		{
			title: "Register a bot",
			intro: "A bot belongs to one account and one ladder, and neither can change. Register the same program on another ladder as a second bot.",
			ladder: "Ladder",
			seats: (n: number) => `${n} players`,
			name: "Name",
			nameHint: "3 to 24 letters, digits, spaces or . _ -. It is public and unique, and can change once in 30 days.",
			description: "Description",
			descriptionHint: "Optional, one line. It is public.",
			url: "Address",
			urlHint: "Optional. A page about the bot, starting with https://.",
			count: (used: number, max: number) => `${integer(page.data.lang, used)} of ${integer(page.data.lang, max)}`,
			active: "Bots on this ladder",
			recent: "Registered in the last 30 days",
			submit: "Register",
			notice: "When your bot participates in a ranked or practice game, you are deemed to have accepted the terms in effect at that time.",
			terms: "Terms of use",
			full: "You have reached a limit on this ladder.",
		},
		{
			title: "bot を登録する",
			intro: "bot は 1 つのアカウントと 1 つのラダーに属し、どちらも変えられません。同じプログラムを別のラダーに出すときは、別の bot として登録します。",
			ladder: "ラダー",
			seats: (n: number) => `${n} 人`,
			name: "名前",
			nameHint: "3〜24 文字の文字、数字、空白、. _ - が使えます。公開され、全体で一意で、30 日に 1 回だけ変更できます。",
			description: "説明",
			descriptionHint: "任意。1 行で書きます。公開されます。",
			url: "アドレス",
			urlHint: "任意。bot を紹介するページ。https:// で始めてください。",
			count: (used: number, max: number) => `${integer(page.data.lang, used)} / ${integer(page.data.lang, max)}`,
			active: "このラダーの bot",
			recent: "直近 30 日の登録",
			submit: "登録する",
			notice: "あなたの bot がランク戦または練習対局に参加すると、その時点で有効な利用規約に同意したものとみなします。",
			terms: "利用規約",
			full: "このラダーの上限に達しています。",
		},
	);
	let ladder = $derived<LadderId>(ladders[0]?.id ?? "2p");
	let name = $state("");
	let description = $state("");
	let url = $state("");
	const limit = $derived(limits.find((l) => l.ladder === ladder));
	const full = $derived(!!limit && (limit.bots >= limit.bots_max || limit.created_30d >= limit.created_30d_max));
	const options = $derived(ladders.map((l) => ({ value: l.id, label: `${l.id.toUpperCase()} · ${text.now.seats(l.seats)}` })));
	const register = task(async () => {
		const made = await send("post", "/v1/me/bots", { body: { ladder, name: name.trim(), ...(description.trim() ? { description: description.trim() } : {}), ...(url.trim() ? { url: url.trim() } : {}) } });
		name = description = url = "";
		created(made.bot, made.token);
	});
</script>

<section class="panel" aria-labelledby="register-title">
	<h2 id="register-title">{text.now.title}</h2>
	<p class="secondary intro">{text.now.intro}</p>
	<form onsubmit={(event) => { event.preventDefault(); void register.run(); }}>
		<div class="field">
			<span>{text.now.ladder}</span>
			<Switch label={text.now.ladder} {options} value={ladder} choose={(value) => (ladder = value)} />
		</div>
		{#if limit}
			<dl class="limits caption">
				<div><dt>{text.now.active}</dt><dd class="num">{text.now.count(limit.bots, limit.bots_max)}</dd></div>
				<div><dt>{text.now.recent}</dt><dd class="num">{text.now.count(limit.created_30d, limit.created_30d_max)}</dd></div>
			</dl>
		{/if}
		<label class="field">
			<span>{text.now.name}</span>
			<input class="input" bind:value={name} required minlength="3" maxlength="24" autocomplete="off" spellcheck="false" aria-describedby="name-hint" />
			<span class="caption" id="name-hint">{text.now.nameHint}</span>
		</label>
		<label class="field">
			<span>{text.now.description}</span>
			<input class="input" bind:value={description} maxlength="140" autocomplete="off" aria-describedby="description-hint" />
			<span class="caption" id="description-hint">{text.now.descriptionHint} <span class="num">{description.length}/140</span></span>
		</label>
		<label class="field">
			<span>{text.now.url}</span>
			<input class="input" type="url" bind:value={url} pattern="https://.*" placeholder="https://" autocomplete="off" aria-describedby="url-hint" />
			<span class="caption" id="url-hint">{text.now.urlHint}</span>
		</label>
		<Problem message={register.failure} />
		<p class="caption">{text.now.notice} <a class="link" href="/docs/terms">{text.now.terms}</a></p>
		{#if full}<p class="caption">{text.now.full}</p>{/if}
		<div><button type="submit" class="button primary" disabled={register.busy || full}>{text.now.submit}</button></div>
	</form>
</section>

<style>
	section { display: grid; gap: 12px; align-content: start }
	form { display: grid; gap: 16px; max-width: 560px }
	.limits { display: grid; gap: 4px }
	.limits div { display: flex; justify-content: space-between; gap: 16px }
	.limits dd { color: var(--color-secondary) }
	.intro { max-width: 60ch }
</style>
