<script lang="ts">
	import { type Archive, read } from "@facetline/client";
	import { decimal, integer, time } from "#lib/format.ts";
	import { page } from "$app/state";
	import { words } from "#lib/text.ts";

	let { first, ladder }: { first: { archives: Archive[]; next: string | null } | null; ladder: string | null } = $props();

	const text = words(
		{
			title: "Daily archives", about: "Every finished ranked game of a day, as records and metadata in one file per ladder. Days are UTC days.",
			day: "Day", ladder: "Ladder", games: "Games", size: "Size", file: "File", download: "Download", checksum: "SHA-256",
			none: "No archive has been published yet.", failed: "The archives could not be loaded.", more: "Load more days", again: "Try again", loaded: (n: number) => `${n} more days loaded`,
		},
		{
			title: "日次アーカイブ", about: "1 日分の終局したランク戦すべてを、ラダーごとに 1 ファイルの記録とメタデータにまとめたものです。日付は UTC です。",
			day: "日付", ladder: "ラダー", games: "対局数", size: "サイズ", file: "ファイル", download: "ダウンロード", checksum: "SHA-256",
			none: "公開済みのアーカイブはまだありません。", failed: "アーカイブを読み込めませんでした。", more: "さらに読み込む", again: "もう一度試す", loaded: (n: number) => `${n} 日分を追加しました`,
		},
	);
	const lang = $derived(page.data.lang);

	let seeded: typeof first | undefined;
	let list = $state.raw<Archive[]>([]);
	let next = $state<string | null>(null);
	let failed = $state(false);
	let loading = $state(false);
	let said = $state("");
	function seed(): void {
		if (first === seeded) return;
		seeded = first;
		list = first?.archives ?? []; next = first?.next ?? null; failed = first === null;
	}
	seed();
	$effect.pre(seed);

	function size(bytes: number): string {
		if (bytes < 1024) return `${integer(lang, bytes)} B`;
		const units = ["KB", "MB", "GB"];
		let value = bytes / 1024, unit = 0;
		while (value >= 1024 && unit < units.length - 1) { value /= 1024; unit++; }
		return `${decimal(lang, value, value < 10 ? 1 : 0)} ${units[unit]}`;
	}

	async function more(): Promise<void> {
		if (loading) return;
		loading = true; failed = false; said = "";
		try {
			const found = await read(fetch, "/v1/archives", { query: { ladder: ladder ?? undefined, cursor: next ?? undefined } });
			list = [...list, ...found.archives];
			next = found.next;
			said = text.now.loaded(found.archives.length);
		} catch {
			failed = true;
		} finally {
			loading = false;
		}
	}
</script>

<details class="archives">
	<summary>{text.now.title}</summary>
	<p class="secondary">{text.now.about}</p>
	{#if list.length}
		<div class="scroll">
			<table class="table">
				<thead>
					<tr>
						<th scope="col">{text.now.day}</th><th scope="col">{text.now.ladder}</th><th scope="col" class="num">{text.now.games}</th>
						<th scope="col" class="num">{text.now.size}</th><th scope="col">{text.now.checksum}</th><th scope="col"><span class="sr">{text.now.file}</span></th>
					</tr>
				</thead>
				<tbody>
					{#each list as archive (`${archive.ladder}${archive.day}`)}
						<tr>
							<th scope="row">{time(lang, `${archive.day}T00:00:00Z`, "date", "UTC")}</th>
							<td>{archive.ladder.toUpperCase()}</td>
							<td class="num">{integer(lang, archive.games)}</td>
							<td class="num">{size(archive.bytes)}</td>
							<td><code class="clip hash" title={archive.sha256}>{archive.sha256}</code></td>
							<td class="num"><a class="button" href={archive.url} rel="noreferrer">{text.now.download}<span class="sr"> {archive.ladder.toUpperCase()} {archive.day}</span></a></td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{:else if !failed}
		<p class="secondary">{text.now.none}</p>
	{/if}
	{#if failed}<p role="alert" class="secondary">{text.now.failed}</p>{/if}
	{#if next || failed}
		<button class="button" type="button" onclick={more} disabled={loading}>{failed ? text.now.again : text.now.more}</button>
	{/if}
	<p class="sr" role="status">{said}</p>
</details>

<style>
	.archives { border: 1px solid var(--color-divider); border-radius: var(--radius-lg); background: var(--color-surface); padding: 0 var(--space-lg) }
	.archives[open] { padding-bottom: var(--space-lg) }
	summary { display: flex; align-items: center; min-height: 52px; font: var(--font-label); cursor: pointer }
	.archives > * + * { margin-top: 12px }
	summary + * { margin-top: 0 }
	th { font: var(--font-data) }
	.hash { display: block; max-width: 18ch; font: var(--font-caption); color: var(--color-muted) }
</style>
