<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { read } from "@facetline/client";
	import { page } from "$app/state";
	import { words } from "#lib/text.ts";
	import Notice from "#lib/ui/Notice.svelte";
	import When from "#lib/ui/When.svelte";
	import Value from "#lib/arena/Value.svelte";

	let { data } = $props();

	const text = words(
		{
			title: `Notices · ${BRAND}`, about: `News, maintenance, rule changes and incidents of the ${BRAND} arena, and the competition settings in force with their history.`, h1: "Notices",
			news: "News", maintenance: "Maintenance", rules: "Rules", incident: "Incident", published: "Published", effective: "In effect from",
			none: "No announcements yet", noneWhy: "News, maintenance and rule changes will appear here.", more: "Load more", again: "Try again", failed: "The next announcements could not be loaded.", loaded: (n: number) => `${n} more announcements loaded`,
			settings: "Competition settings", settingsAbout: "The values in force now. A change is announced here before it takes effect, and the earlier values stay listed.",
			key: "Setting", value: "Value", since: "In force since", history: "History", changes: (n: number) => (n === 1 ? "1 earlier value" : `${n} earlier values`), noChanges: "Never changed",
			announced: "Announced", note: "Note", settingsNone: "No settings are published.",
		},
		{
			title: `お知らせ · ${BRAND}`, about: `${BRAND} アリーナのお知らせ、メンテナンス、ルール変更、障害情報と、現在の競技設定およびその履歴。`, h1: "お知らせ",
			news: "ニュース", maintenance: "メンテナンス", rules: "ルール", incident: "障害", published: "公開", effective: "適用開始",
			none: "お知らせはまだありません", noneWhy: "ニュース、メンテナンス、ルール変更がここに表示されます。", more: "さらに読み込む", again: "もう一度試す", failed: "続きのお知らせを読み込めませんでした。", loaded: (n: number) => `${n} 件のお知らせを追加しました`,
			settings: "競技設定", settingsAbout: "現在有効な値です。変更は適用前にここで告知され、以前の値も残ります。",
			key: "設定", value: "値", since: "適用開始", history: "履歴", changes: (n: number) => `以前の値 ${n} 件`, noChanges: "変更なし",
			announced: "告知", note: "メモ", settingsNone: "公開されている設定はありません。",
		},
	);
	const lang = $derived(page.data.lang);

	let seen: typeof data | undefined;
	let items = $state.raw<typeof data.news.announcements>([]);
	let next = $state<string | null>(null);
	let loading = $state(false), failed = $state(false), loaded = $state("");
	function seed(): void {
		if (data === seen) return;
		seen = data;
		items = data.news.announcements; next = data.news.next; failed = false;
	}
	seed();
	$effect.pre(seed);

	async function more(): Promise<void> {
		if (!next || loading) return;
		loading = true; failed = false; loaded = "";
		try {
			const found = await read(fetch, "/v1/announcements", { query: { cursor: next } });
			items = [...items, ...found.announcements];
			next = found.next;
			loaded = text.now.loaded(found.announcements.length);
		} catch {
			failed = true;
		} finally {
			loading = false;
		}
	}

	const unitOf = (key: string): string => (key.endsWith("_ms") ? "ms" : key.endsWith("_s") ? (lang === "ja" ? "秒" : "s") : key.endsWith("_days") && !key.includes("_per_") ? (lang === "ja" ? "日" : "days") : "");
	const either = (l: { en: string; ja: string }, which: "en" | "ja"): string => l[which] || l[which === "en" ? "ja" : "en"];
	const settings = $derived(data.settings.map((s) => ({ ...s, history: s.history.toSorted((a, b) => Date.parse(b.effective_at) - Date.parse(a.effective_at)) })));
</script>

<svelte:head>
	<title>{text.now.title}</title>
	<meta name="description" content={text.now.about} />
	<meta property="og:title" content={text.now.title} />
	<meta property="og:description" content={text.now.about} />
	<meta property="og:type" content="website" />
</svelte:head>

<div class="page">
	<h1>{text.now.h1}</h1>

	<section class="feed">
		{#if items.length}
			<ol>
				{#each items as item, i (item.id ?? i)}
					<li>
						<article class="panel">
							<header>
								<span class={["badge", item.kind === "incident" && "loss"]}>{text.now[item.kind]}</span>
								<span class="caption">
									{#if item.published_at}{text.now.published} <When at={item.published_at} />{/if}
									{#if item.effective_at} · {text.now.effective} <When at={item.effective_at} />{/if}
								</span>
							</header>
							<h2>{either(item.title, lang)}</h2>
							<p class="body secondary">{either(item.body, lang)}</p>
						</article>
					</li>
				{/each}
			</ol>
			{#if next || failed}
				<div class="more">
					<button class="button" type="button" onclick={more} disabled={loading} aria-busy={loading}>{failed ? text.now.again : text.now.more}</button>
					{#if failed}<p class="secondary" role="alert">{text.now.failed}</p>{/if}
				</div>
			{/if}
			<p class="sr" role="status">{loaded}</p>
		{:else}
			<Notice title={text.now.none}>{text.now.noneWhy}</Notice>
		{/if}
	</section>

	<section class="settings">
		<h2>{text.now.settings}</h2>
		<p class="secondary">{text.now.settingsAbout}</p>
		{#if settings.length}
			<div class="scroll panel flush">
				<table class="table">
					<thead>
						<tr><th scope="col">{text.now.key}</th><th scope="col">{text.now.value}</th><th scope="col">{text.now.since}</th><th scope="col">{text.now.history}</th></tr>
					</thead>
					<tbody>
						{#each settings as setting (setting.key)}
							<tr>
								<th scope="row"><code>{setting.key}</code></th>
								<td class="val"><Value value={setting.value} unit={unitOf(setting.key)} /></td>
								<td class="since secondary"><When at={setting.effective_at} /></td>
								<td class="hist">
									{#if setting.history.length}
										<details>
											<summary>{text.now.changes(setting.history.length)}</summary>
											<table class="inner">
												<thead><tr><th scope="col">{text.now.value}</th><th scope="col">{text.now.announced}</th><th scope="col">{text.now.effective}</th></tr></thead>
												<tbody>
													{#each setting.history as entry, i (i)}
														<tr>
															<td><Value value={entry.value} unit={unitOf(setting.key)} />{#if entry.note}<span class="caption note"> {entry.note}</span>{/if}</td>
															<td class="secondary"><When at={entry.announced_at} /></td>
															<td class="secondary"><When at={entry.effective_at} /></td>
														</tr>
													{/each}
												</tbody>
											</table>
										</details>
									{:else}
										<span class="muted">{text.now.noChanges}</span>
									{/if}
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		{:else}
			<p class="secondary">{text.now.settingsNone}</p>
		{/if}
	</section>
</div>

<style>
	.page { display: grid; gap: 32px; align-content: start }
	.page > * { max-width: 1100px }
	ol { display: grid; gap: 12px }
	article { display: grid; gap: 8px }
	article header { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 12px }
	.body { white-space: pre-line; max-width: 75ch }
	.more { display: grid; justify-items: center; gap: 8px; margin-top: 16px }
	.settings { display: grid; gap: 12px }
	.flush { padding: 0; overflow: hidden }
	.table { min-width: 720px }
	.table :is(th, td) { vertical-align: top; padding-block: 12px }
	.table td { height: auto }
	tbody th { font: var(--font-data); text-align: left }
	.val { min-width: 220px }
	.since { white-space: nowrap }
	.hist { min-width: 220px }
	summary { cursor: pointer; min-height: 28px; color: var(--color-secondary) }
	.inner { border-collapse: collapse; margin-top: 8px; font: var(--font-data) }
	.inner th { font: var(--font-caption); color: var(--color-muted); text-align: left; padding: 4px 12px 4px 0 }
	.inner td { padding: 4px 12px 4px 0 }
	.note { display: block }
	tbody tr:last-child :is(th, td) { border-bottom: 0 }
</style>
