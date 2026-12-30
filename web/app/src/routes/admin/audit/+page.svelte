<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { goto } from "$app/navigation";
	import Who from "#lib/admin/Who.svelte";
	import { words } from "#lib/text.ts";
	import When from "#lib/ui/When.svelte";
	import type { PageData } from "./$types";

	let { data }: { data: PageData } = $props();
	const text = words(
		{
			title: "Audit log",
			intro: "Every staff action, newest first. Nothing in it can be changed or deleted.",
			kind: "Kind of target",
			kindHint: "For example case, game, bot, account, setting.",
			target: "Target",
			filter: "Filter",
			reset: "Reset",
			time: "When",
			actor: "By",
			action: "Action",
			on: "On",
			detail: "Detail",
			none: "No entry matches.",
			older: "Older entries",
		},
		{
			title: "監査ログ",
			intro: "運営のすべての操作を新しい順に並べます。変更も削除もできません。",
			kind: "対象の種類",
			kindHint: "例：case、game、bot、account、setting。",
			target: "対象",
			filter: "絞り込む",
			reset: "解除",
			time: "日時",
			actor: "操作した人",
			action: "操作",
			on: "対象",
			detail: "詳細",
			none: "該当する記録はありません。",
			older: "さらに古い記録",
		},
	);
	let kind = $derived(data.kind);
	let target = $derived(data.target);
	const address = (cursor?: string) => {
		const q = new URLSearchParams();
		if (data.kind) q.set("kind", data.kind);
		if (data.target) q.set("target", data.target);
		if (cursor) q.set("cursor", cursor);
		return `/admin/audit${q.size ? `?${q}` : ""}`;
	};
	function filter(event: SubmitEvent) {
		event.preventDefault();
		const q = new URLSearchParams();
		if (kind.trim()) q.set("kind", kind.trim());
		if (target.trim()) q.set("target", target.trim());
		void goto(`/admin/audit${q.size ? `?${q}` : ""}`);
	}
</script>

<svelte:head><title>{text.now.title} · {BRAND} staff</title></svelte:head>

<h1>{text.now.title}</h1>
<p class="secondary intro">{text.now.intro}</p>

<form class="filters" onsubmit={filter}>
	<label class="field">
		<span>{text.now.kind}</span>
		<input class="input" bind:value={kind} aria-describedby="audit-kind" />
		<span class="caption" id="audit-kind">{text.now.kindHint}</span>
	</label>
	<label class="field"><span>{text.now.target}</span><input class="input" bind:value={target} /></label>
	<div class="buttons">
		<button type="submit" class="button">{text.now.filter}</button>
		{#if data.kind || data.target}<a class="button quiet" href="/admin/audit">{text.now.reset}</a>{/if}
	</div>
</form>

{#if data.entries.length === 0}
	<p class="caption">{text.now.none}</p>
{:else}
	<div class="scroll panel flat">
		<table class="table">
			<thead><tr><th>{text.now.time}</th><th>{text.now.actor}</th><th>{text.now.action}</th><th>{text.now.on}</th><th>{text.now.detail}</th></tr></thead>
			<tbody>
				{#each data.entries as e (e.id)}
					<tr>
						<td><When at={e.at} /></td>
						<td><Who owner={e.actor} /></td>
						<td><code>{e.action}</code></td>
						<td><a class="link" href={`/admin/audit?kind=${encodeURIComponent(e.target_kind)}&target=${encodeURIComponent(e.target_id)}`}>{e.target_kind} {e.target_id}</a></td>
						<td class="detail">{JSON.stringify(e.detail)}</td>
					</tr>
				{/each}
			</tbody>
		</table>
	</div>
	{#if data.next}<div class="more"><a class="button" href={address(data.next)}>{text.now.older}</a></div>{/if}
{/if}

<style>
	.intro { max-width: 70ch; margin: 8px 0 20px }
	.filters { display: flex; flex-wrap: wrap; align-items: start; gap: 16px; margin-bottom: 16px }
	.filters .field { width: min(100%, 260px) }
	.buttons { display: flex; gap: 8px; padding-top: 26px }
	.flat { padding: 0 }
	code { font: 500 13px/1.5 ui-monospace, "SF Mono", Menlo, Consolas, monospace }
	.detail { max-width: 460px; overflow-wrap: anywhere; font: 500 12px/1.5 ui-monospace, "SF Mono", Menlo, Consolas, monospace; color: var(--color-secondary) }
	.more { margin-top: 16px }
</style>
