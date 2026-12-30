<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { send } from "@facetline/client";
	import { invalidate } from "$app/navigation";
	import Who from "#lib/admin/Who.svelte";
	import { terms } from "#lib/account/sanctions.ts";
	import { words } from "#lib/text.ts";
	import Confirm from "#lib/ui/Confirm.svelte";
	import Problem from "#lib/ui/Problem.svelte";
	import Switch from "#lib/ui/Switch.svelte";
	import When from "#lib/ui/When.svelte";
	import { task } from "#lib/ui/task.svelte.ts";
	import type { PageData } from "./$types";

	let { data }: { data: PageData } = $props();
	const text = words(
		{
			title: "Cases",
			intro: "A case is the matter that voids, sanctions, renames and commands refer to. Open one before deciding; close it when it is settled.",
			filter: "Show",
			open: "Open",
			all: "All",
			none: "No case.",
			id: "Case",
			category: "Category",
			summary: "Summary",
			opener: "Opened by",
			opened: "Opened",
			closed: "Closed",
			stillOpen: "Open",
			close: "Close",
			closeConfirm: "Close case",
			closeWhat: (id: number) => `This closes case #${id}. No further decision can refer to it.`,
			newTitle: "Open a case",
			newCategory: "Category",
			newSummary: "What it is about",
			create: "Open case",
			older: "Older cases",
		},
		{
			title: "ケース",
			intro: "ケースは、無効化、処分、改名、命令が紐づく案件です。判断の前に開き、片づいたら閉じます。",
			filter: "表示",
			open: "未決",
			all: "すべて",
			none: "ケースはありません。",
			id: "ケース",
			category: "区分",
			summary: "概要",
			opener: "開いた人",
			opened: "開始",
			closed: "終了",
			stillOpen: "未決",
			close: "閉じる",
			closeConfirm: "ケースを閉じる",
			closeWhat: (id: number) => `ケース #${id} を閉じます。以後、判断をこのケースに紐づけられません。`,
			newTitle: "ケースを開く",
			newCategory: "区分",
			newSummary: "内容",
			create: "ケースを開く",
			older: "さらに古いケース",
		},
	);
	let category = $state<keyof typeof terms.now.category>("other");
	let summary = $state("");
	const create = task(async () => {
		await send("post", "/v1/admin/cases", { body: { category, summary: summary.trim() } });
		summary = "";
		await invalidate("app:cases");
	});
	async function close(id: number) {
		await send("put", "/v1/admin/cases/{case_id}/closure", { params: { case_id: id } });
		await invalidate("app:cases");
	}
</script>

<svelte:head><title>{text.now.title} · {BRAND} staff</title></svelte:head>

<h1>{text.now.title}</h1>
<p class="secondary intro">{text.now.intro}</p>

<div class="columns">
	<section class="panel list">
		<Switch
			label={text.now.filter}
			look="line"
			options={[{ value: "open", label: text.now.open }, { value: "all", label: text.now.all }]}
			value={data.show}
			href={(value) => `/admin/cases?show=${value}`}
		/>
		{#if data.cases.length === 0}
			<p class="caption">{text.now.none}</p>
		{:else}
			<div class="scroll">
				<table class="table">
					<thead><tr><th class="num">{text.now.id}</th><th>{text.now.category}</th><th>{text.now.summary}</th><th>{text.now.opener}</th><th>{text.now.opened}</th><th>{text.now.closed}</th><th></th></tr></thead>
					<tbody>
						{#each data.cases as c (c.id)}
							<tr>
								<td class="num">#{c.id}</td>
								<td>{terms.now.category[c.category]}</td>
								<td class="summary">{c.summary}</td>
								<td><Who owner={c.opened_by} /></td>
								<td><When at={c.opened_at} /></td>
								<td>{#if c.closed_at}<When at={c.closed_at} />{:else}{text.now.stillOpen}{/if}</td>
								<td>
									{#if !c.closed_at}
										<Confirm label={text.now.close} confirm={text.now.closeConfirm} onconfirm={() => close(c.id)}>{text.now.closeWhat(c.id)}</Confirm>
									{/if}
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		{/if}
		{#if data.next}<div><a class="button" href="/admin/cases?show={data.show}&cursor={encodeURIComponent(data.next)}">{text.now.older}</a></div>{/if}
	</section>

	<section class="panel">
		<h2>{text.now.newTitle}</h2>
		<form onsubmit={(event) => { event.preventDefault(); void create.run(); }}>
			<label class="field">
				<span>{text.now.newCategory}</span>
				<select class="input" bind:value={category}>
					{#each Object.entries(terms.now.category) as [key, label] (key)}<option value={key}>{label}</option>{/each}
				</select>
			</label>
			<label class="field"><span>{text.now.newSummary}</span><textarea class="input" rows="4" bind:value={summary} required></textarea></label>
			<Problem message={create.failure} />
			<div><button type="submit" class="button primary" disabled={create.busy}>{text.now.create}</button></div>
		</form>
	</section>
</div>

<style>
	.intro { max-width: 70ch; margin: 8px 0 20px }
	.columns { display: grid; gap: 24px; align-items: start; grid-template-columns: minmax(0, 3fr) minmax(0, 1fr) }
	section { display: grid; gap: 12px; align-content: start }
	form { display: grid; gap: 12px }
	.summary { max-width: 360px; overflow-wrap: anywhere }
	@media (max-width: 1023px) { .columns { grid-template-columns: minmax(0, 1fr) } }
</style>
