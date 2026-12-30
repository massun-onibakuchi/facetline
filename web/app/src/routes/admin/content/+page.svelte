<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { type BotProfile, send } from "@facetline/client";
	import BotPick from "#lib/admin/BotPick.svelte";
	import CaseSelect from "#lib/admin/CaseSelect.svelte";
	import { words } from "#lib/text.ts";
	import Confirm from "#lib/ui/Confirm.svelte";
	import Switch from "#lib/ui/Switch.svelte";
	import type { PageData } from "./$types";

	let { data }: { data: PageData } = $props();
	const text = words(
		{
			title: "Names and text",
			intro: "Replace a name that is not acceptable, and remove text that an owner or a bot published. Each action names a case and is written to the audit log.",
			renameTitle: "Rename a bot",
			renameWhy: "The old name stays in the bot's name history.",
			name: "New name",
			nameHint: "3 to 24 letters, digits, spaces or . _ -.",
			rename: "Rename",
			renamed: "Renamed.",
			renameConfirm: "Rename",
			renameWhat: (from: string, to: string) => `This renames ${from} to ${to} now. It appears in the name history.`,
			redactTitle: "Remove text",
			what: "What to remove",
			whats: { description: "A bot's description", url: "A bot's address", report_notes: "The notes of a seat in a game's reports" },
			effect: {
				description: "Clears the self-reported description of the chosen bot.",
				url: "Clears the self-reported address of the chosen bot.",
				report_notes: "Rewrites the published reports file of the game without the notes of the seat, and purges the old copy from the CDN. A job does it, usually within a minute. This is the only way a published file changes.",
			},
			game: "Game number",
			seat: "Seat",
			seatHint: "As printed on the game page, from 1.",
			file: "Open the reports file",
			redact: "Remove",
			redactConfirm: "Remove",
			redactWhat: (what: string) => `This removes: ${what.toLowerCase()}. It cannot be restored from here.`,
			removed: "Removed, or queued for the published file.",
		},
		{
			title: "名前と文面",
			intro: "不適切な名前を置き換え、オーナーや bot が公開した文面を取り除きます。操作はケースに紐づき、監査ログに残ります。",
			renameTitle: "bot を改名する",
			renameWhy: "古い名前は名前の履歴に残ります。",
			name: "新しい名前",
			nameHint: "3〜24 文字の文字、数字、空白、. _ - が使えます。",
			rename: "改名する",
			renamed: "改名しました。",
			renameConfirm: "改名する",
			renameWhat: (from: string, to: string) => `${from} を ${to} に今すぐ改名します。名前の履歴に載ります。`,
			redactTitle: "文面を取り除く",
			what: "取り除くもの",
			whats: { description: "bot の説明", url: "bot のアドレス", report_notes: "対局の思考レポートにある、ある席のメモ" },
			effect: {
				description: "選んだ bot の自己申告の説明を消します。",
				url: "選んだ bot の自己申告のアドレスを消します。",
				report_notes: "公開済みのレポートのファイルを、その席のメモなしで作り直し、CDN の古い複製を破棄します。ジョブが行い、通常は 1 分以内です。公開済みのファイルが変わるのは、この方法だけです。",
			},
			game: "対局番号",
			seat: "席",
			seatHint: "対局ページの表記どおり、1 から数えます。",
			file: "レポートのファイルを開く",
			redact: "取り除く",
			redactConfirm: "取り除く",
			redactWhat: (what: string) => `${what}を取り除きます。ここからは元に戻せません。`,
			removed: "取り除きました（公開済みのファイルは予約されました）。",
		},
	);
	let renaming = $state<BotProfile | null>(null);
	let name = $state("");
	let renameCase = $state<number | null>(null);
	let done = $state("");
	async function rename() {
		if (!renaming) return;
		await send("put", "/v1/admin/bots/{bot_id}/name", { params: { bot_id: renaming.bot.id }, body: { name: name.trim(), case_id: renameCase ?? 0 } });
		done = text.now.renamed;
		renaming = null;
		name = "";
	}
	let what = $state<"description" | "url" | "report_notes">("description");
	let target = $state<BotProfile | null>(null);
	let game = $state<number | null>(null);
	let seat = $state(1);
	let redactCase = $state<number | null>(null);
	let removed = $state("");
	const ready = $derived(redactCase !== null && (what === "report_notes" ? game !== null : target !== null));
	async function redact() {
		await send("post", "/v1/admin/redactions", {
			body: { case_id: redactCase ?? 0, what, ...(what === "report_notes" ? { game_id: game ?? 0, seat: seat - 1 } : { bot_id: target?.bot.id ?? 0 }) },
		});
		removed = text.now.removed;
		target = null;
	}
</script>

<svelte:head><title>{text.now.title} · {BRAND} staff</title></svelte:head>

<h1>{text.now.title}</h1>
<p class="secondary intro">{text.now.intro}</p>

<div class="columns">
	<section class="panel" aria-labelledby="rename-title">
		<h2 id="rename-title">{text.now.renameTitle}</h2>
		<p class="secondary">{text.now.renameWhy}</p>
		<form onsubmit={(event) => event.preventDefault()}>
			<BotPick bind:value={renaming} />
			<label class="field">
				<span>{text.now.name}</span>
				<input class="input" bind:value={name} minlength="3" maxlength="24" aria-describedby="rename-hint" />
				<span class="caption" id="rename-hint">{text.now.nameHint}</span>
			</label>
			<CaseSelect cases={data.cases} bind:value={renameCase} />
			{#if done}<p role="status" class="gain">{done}</p>{/if}
			<div>
				<Confirm label={text.now.rename} confirm={text.now.renameConfirm} disabled={!renaming || name.trim().length < 3 || renameCase === null} onconfirm={rename}>
					{text.now.renameWhat(renaming?.bot.name ?? "", name.trim())}
				</Confirm>
			</div>
		</form>
	</section>

	<section class="panel" aria-labelledby="redact-title">
		<h2 id="redact-title">{text.now.redactTitle}</h2>
		<form onsubmit={(event) => event.preventDefault()}>
			<div class="field">
				<span>{text.now.what}</span>
				<Switch
					label={text.now.what}
					options={(["description", "url", "report_notes"] as const).map((value) => ({ value, label: text.now.whats[value] }))}
					value={what}
					choose={(value) => (what = value)}
				/>
				<span class="caption">{text.now.effect[what]}</span>
			</div>
			{#if what === "report_notes"}
				<div class="pair">
					<label class="field"><span>{text.now.game}</span><input class="input" type="number" min="1" bind:value={game} /></label>
					<label class="field">
						<span>{text.now.seat}</span>
						<input class="input" type="number" min="1" max="4" bind:value={seat} aria-describedby="seat-hint" />
						<span class="caption" id="seat-hint">{text.now.seatHint}</span>
					</label>
				</div>
				{#if game}<a class="link" href="/v1/games/{game}/reports" rel="external" target="_blank">{text.now.file}</a>{/if}
			{:else}
				<BotPick bind:value={target} />
			{/if}
			<CaseSelect cases={data.cases} bind:value={redactCase} />
			{#if removed}<p role="status" class="gain">{removed}</p>{/if}
			<div>
				<Confirm label={text.now.redact} confirm={text.now.redactConfirm} disabled={!ready} onconfirm={redact}>
					{text.now.redactWhat(text.now.whats[what])}
				</Confirm>
			</div>
		</form>
	</section>
</div>

<style>
	.intro { max-width: 70ch; margin: 8px 0 20px }
	.columns { display: grid; gap: 24px; align-items: start; grid-template-columns: repeat(2, minmax(0, 1fr)) }
	section { display: grid; gap: 12px; align-content: start }
	form { display: grid; gap: 16px }
	.pair { display: grid; gap: 12px; grid-template-columns: repeat(2, minmax(0, 1fr)) }
	@media (max-width: 1023px) { .columns { grid-template-columns: minmax(0, 1fr) } }
</style>
