<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { send } from "@facetline/client";
	import { invalidate } from "$app/navigation";
	import { page } from "$app/state";
	import { words } from "#lib/text.ts";
	import Confirm from "#lib/ui/Confirm.svelte";
	import When from "#lib/ui/When.svelte";
	import type { PageData } from "./$types";

	let { data }: { data: PageData } = $props();
	const lang = $derived(page.data.lang);
	const text = words(
		{
			title: "Announcements",
			intro: "News, maintenance, rule changes and incidents, written in English and in Japanese. Both are required: a reader sees the one that fits their language.",
			kind: "Kind",
			kinds: { news: "News", maintenance: "Maintenance", rules: "Rules change", incident: "Incident" },
			effect: { news: "Appears in the notices.", maintenance: "Appears in the notices and tells every account.", rules: "Appears in the notices and tells every account.", incident: "Appears in the notices." },
			english: "English",
			japanese: "日本語",
			title1: "Title",
			body: "Text",
			effective: "Takes effect (optional)",
			effectiveHint: "For maintenance and rule changes: when it begins.",
			publish: "Publish",
			publishConfirm: "Publish",
			publishWhat: (kind: string) => `This publishes the ${kind.toLowerCase()} now, in both languages. It cannot be edited afterwards.`,
			done: "Published.",
			earlier: "Published so far",
			none: "No announcement yet.",
			effectiveAt: "Takes effect",
		},
		{
			title: "お知らせ",
			intro: "ニュース、メンテナンス、ルール変更、障害を、英語と日本語で書きます。両方が必須で、読む人には言語に合うほうが表示されます。",
			kind: "種類",
			kinds: { news: "ニュース", maintenance: "メンテナンス", rules: "ルール変更", incident: "障害" },
			effect: { news: "お知らせに載ります。", maintenance: "お知らせに載り、全アカウントに通知されます。", rules: "お知らせに載り、全アカウントに通知されます。", incident: "お知らせに載ります。" },
			english: "English",
			japanese: "日本語",
			title1: "タイトル",
			body: "本文",
			effective: "効力を持つ日時（任意）",
			effectiveHint: "メンテナンスやルール変更の開始日時です。",
			publish: "公開する",
			publishConfirm: "公開する",
			publishWhat: (kind: string) => `${kind}を、日英両方で今すぐ公開します。あとから編集できません。`,
			done: "公開しました。",
			earlier: "これまでのお知らせ",
			none: "お知らせはまだありません。",
			effectiveAt: "効力を持つ日時",
		},
	);
	let kind = $state<"news" | "maintenance" | "rules" | "incident">("news");
	let titleEn = $state("");
	let titleJa = $state("");
	let bodyEn = $state("");
	let bodyJa = $state("");
	let effective = $state("");
	let done = $state(false);
	const complete = $derived(!!titleEn.trim() && !!titleJa.trim() && !!bodyEn.trim() && !!bodyJa.trim());
	async function publish() {
		await send("post", "/v1/admin/announcements", {
			body: { kind, title: { en: titleEn.trim(), ja: titleJa.trim() }, body: { en: bodyEn.trim(), ja: bodyJa.trim() }, effective_at: effective ? new Date(effective).toISOString() : null },
		});
		done = true;
		titleEn = titleJa = bodyEn = bodyJa = effective = "";
		await invalidate("app:announcements");
	}
</script>

<svelte:head><title>{text.now.title} · {BRAND} staff</title></svelte:head>

<h1>{text.now.title}</h1>
<p class="secondary intro">{text.now.intro}</p>

<div class="columns">
	<section class="panel">
		<form onsubmit={(event) => { event.preventDefault(); done = false; }}>
			<label class="field">
				<span>{text.now.kind}</span>
				<select class="input" bind:value={kind}>
					{#each Object.entries(text.now.kinds) as [value, label] (value)}<option {value}>{label}</option>{/each}
				</select>
				<span class="caption">{text.now.effect[kind]}</span>
			</label>
			<div class="two">
				<fieldset>
					<legend>{text.now.english}</legend>
					<label class="field"><span>{text.now.title1}</span><input class="input" bind:value={titleEn} lang="en" required /></label>
					<label class="field"><span>{text.now.body}</span><textarea class="input" rows="8" bind:value={bodyEn} lang="en" required></textarea></label>
				</fieldset>
				<fieldset>
					<legend>{text.now.japanese}</legend>
					<label class="field"><span>{text.now.title1}</span><input class="input" bind:value={titleJa} lang="ja" required /></label>
					<label class="field"><span>{text.now.body}</span><textarea class="input" rows="8" bind:value={bodyJa} lang="ja" required></textarea></label>
				</fieldset>
			</div>
			<label class="field">
				<span>{text.now.effective}</span>
				<input class="input narrow" type="datetime-local" bind:value={effective} aria-describedby="eff-hint" />
				<span class="caption" id="eff-hint">{text.now.effectiveHint}</span>
			</label>
			{#if done}<p role="status" class="gain">{text.now.done}</p>{/if}
			<div><Confirm label={text.now.publish} confirm={text.now.publishConfirm} disabled={!complete} onconfirm={publish}>{text.now.publishWhat(text.now.kinds[kind])}</Confirm></div>
		</form>
	</section>

	<section class="panel" aria-labelledby="earlier-title">
		<h2 id="earlier-title">{text.now.earlier}</h2>
		{#if data.announced.length === 0}
			<p class="caption">{text.now.none}</p>
		{:else}
			<ul class="earlier">
				{#each data.announced as a (a.id)}
					<li>
						<div class="line"><span class="badge">{text.now.kinds[a.kind]}</span>{#if a.published_at}<span class="caption"><When at={a.published_at} /></span>{/if}</div>
						<strong>{a.title[lang]}</strong>
						<p class="secondary clamp">{a.body[lang]}</p>
						{#if a.effective_at}<p class="caption">{text.now.effectiveAt} <When at={a.effective_at} /></p>{/if}
					</li>
				{/each}
			</ul>
		{/if}
	</section>
</div>

<style>
	.intro { max-width: 70ch; margin: 8px 0 20px }
	.columns { display: grid; gap: 24px; align-items: start; grid-template-columns: minmax(0, 3fr) minmax(0, 2fr) }
	section { display: grid; gap: 12px; align-content: start }
	form { display: grid; gap: 16px }
	.two { display: grid; gap: 16px; grid-template-columns: repeat(2, minmax(0, 1fr)) }
	fieldset { display: grid; gap: 12px; align-content: start }
	legend { font: var(--font-label); margin-bottom: 8px }
	.narrow { max-width: 280px }
	.earlier { display: grid; gap: 16px }
	.earlier li { display: grid; gap: 4px; padding-top: 12px; border-top: 1px solid var(--color-divider) }
	.earlier li:first-child { padding-top: 0; border-top: 0 }
	.line { display: flex; align-items: center; gap: 8px }
	.clamp { display: -webkit-box; -webkit-line-clamp: 3; line-clamp: 3; -webkit-box-orient: vertical; overflow: hidden }
	textarea.input { resize: vertical }
	@media (max-width: 1023px) { .columns, .two { grid-template-columns: minmax(0, 1fr) } }
</style>
