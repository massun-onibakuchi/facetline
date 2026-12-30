<script lang="ts">
	import { type MyBot, send } from "@facetline/client";
	import { invalidate } from "$app/navigation";
	import { words } from "#lib/text.ts";
	import Problem from "#lib/ui/Problem.svelte";
	import When from "#lib/ui/When.svelte";
	import { task } from "#lib/ui/task.svelte.ts";

	let { bot }: { bot: MyBot } = $props();
	const text = words(
		{
			title: "Name and description",
			name: "Name",
			nameLocked: "A bot changes its name at most once in 30 days. Next change on",
			nameHint: "3 to 24 letters, digits, spaces or . _ -. Old names stay public.",
			description: "Description",
			descriptionHint: "One line, self-reported.",
			url: "Address",
			urlHint: "Starts with https://. Empty removes it.",
			save: "Save",
			saved: "Saved",
			pause: "Pause",
			resume: "Resume",
			pauseWhy: "A paused bot does not queue for ranked games. Games in progress run on.",
			resumeWhy: "The bot queues for ranked games again.",
			state: "Play",
		},
		{
			title: "名前と説明",
			name: "名前",
			nameLocked: "名前の変更は 30 日に 1 回までです。次に変更できる日：",
			nameHint: "3〜24 文字の文字、数字、空白、. _ - が使えます。以前の名前は公開されたままです。",
			description: "説明",
			descriptionHint: "1 行で書きます。自己申告として表示されます。",
			url: "アドレス",
			urlHint: "https:// で始めてください。空にすると削除されます。",
			save: "保存する",
			saved: "保存しました",
			pause: "停止する",
			resume: "再開する",
			pauseWhy: "停止中の bot はランク戦の待機列に入りません。進行中の対局は最後まで続きます。",
			resumeWhy: "bot が再びランク戦の待機列に入ります。",
			state: "対局",
		},
	);
	let name = $derived(bot.bot.name);
	let description = $derived(bot.description);
	let url = $derived(bot.url ?? "");
	let saved = $state(false);
	const locked = $derived(!!bot.rename_after && new Date(bot.rename_after) > new Date());
	const retired = $derived(bot.status === "retired");
	const changes = $derived({
		...(name.trim() !== bot.bot.name ? { name: name.trim() } : {}),
		...(description.trim() !== bot.description ? { description: description.trim() } : {}),
		...(url.trim() !== (bot.url ?? "") ? { url: url.trim() || null } : {}),
	});
	const save = task(async () => {
		await send("patch", "/v1/me/bots/{bot_id}", { params: { bot_id: bot.bot.id }, body: changes });
		await invalidate("app:bot");
		saved = true;
	});
	const pause = task(async (paused: boolean) => {
		await send("patch", "/v1/me/bots/{bot_id}", { params: { bot_id: bot.bot.id }, body: { paused } });
		await invalidate("app:bot");
	});
</script>

<section class="panel" aria-labelledby="edit-title">
	<h2 id="edit-title">{text.now.title}</h2>
	<form onsubmit={(event) => { event.preventDefault(); void save.run(); }} oninput={() => (saved = false)}>
		<label class="field">
			<span>{text.now.name}</span>
			<input class="input" bind:value={name} required minlength="3" maxlength="24" disabled={locked || retired} autocomplete="off" spellcheck="false" aria-describedby="edit-name" />
			<span class="caption" id="edit-name">{#if locked && bot.rename_after}{text.now.nameLocked} <When at={bot.rename_after} />{:else}{text.now.nameHint}{/if}</span>
		</label>
		<label class="field">
			<span>{text.now.description}</span>
			<input class="input" bind:value={description} maxlength="140" disabled={retired} autocomplete="off" aria-describedby="edit-description" />
			<span class="caption" id="edit-description">{text.now.descriptionHint} <span class="num">{description.length}/140</span></span>
		</label>
		<label class="field">
			<span>{text.now.url}</span>
			<input class="input" type="url" bind:value={url} pattern="https://.*" placeholder="https://" disabled={retired} autocomplete="off" aria-describedby="edit-url" />
			<span class="caption" id="edit-url">{text.now.urlHint}</span>
		</label>
		<Problem message={save.failure} />
		<div class="row">
			<button type="submit" class="button primary" disabled={save.busy || retired || Object.keys(changes).length === 0}>{text.now.save}</button>
			<span role="status" class="caption">{saved ? text.now.saved : ""}</span>
		</div>
	</form>
	{#if bot.status === "active" || bot.status === "paused"}
		<div class="pause">
			<h3>{text.now.state}</h3>
			<p class="secondary">{bot.status === "active" ? text.now.pauseWhy : text.now.resumeWhy}</p>
			<Problem message={pause.failure} />
			<div><button type="button" class="button" disabled={pause.busy} onclick={() => pause.run(bot.status === "active")}>{bot.status === "active" ? text.now.pause : text.now.resume}</button></div>
		</div>
	{/if}
</section>

<style>
	section { display: grid; gap: 16px }
	form { display: grid; gap: 16px }
	.row { display: flex; align-items: center; gap: 12px }
	.pause { display: grid; gap: 8px; border-top: 1px solid var(--color-divider); padding-top: 16px }
</style>
