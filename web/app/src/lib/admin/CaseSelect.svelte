<script lang="ts">
	import type { Case } from "@facetline/client";
	import { send } from "@facetline/client";
	import { invalidate } from "$app/navigation";
	import { terms } from "#lib/account/sanctions.ts";
	import { words } from "#lib/text.ts";
	import Problem from "#lib/ui/Problem.svelte";
	import { task } from "#lib/ui/task.svelte.ts";

	/** The open case a decision refers to. A case can be opened on the spot. */
	let { cases, value = $bindable(null), required = true }: { cases: Case[]; value: number | null; required?: boolean } = $props();
	const text = words(
		{
			label: "Case",
			choose: "Choose an open case",
			none: "No case is open. Open one first.",
			open: "Open a new case",
			category: "Category",
			summary: "What it is about",
			create: "Open case",
			hint: "Every decision refers to an open case.",
		},
		{
			label: "ケース",
			choose: "未決のケースを選ぶ",
			none: "未決のケースがありません。先に開いてください。",
			open: "新しいケースを開く",
			category: "区分",
			summary: "内容",
			create: "ケースを開く",
			hint: "判断はすべて未決のケースに紐づきます。",
		},
	);
	let category = $state<keyof typeof terms.now.category>("other");
	let summary = $state("");
	let opening = $state(false);
	const create = task(async () => {
		const made = await send("post", "/v1/admin/cases", { body: { category, summary: summary.trim() } });
		await invalidate("app:cases");
		value = made.id;
		summary = "";
		opening = false;
	});
</script>

<div class="case">
	<label class="field">
		<span>{text.now.label}</span>
		<select class="input" bind:value {required}>
			<option value={null}>{cases.length ? text.now.choose : text.now.none}</option>
			{#each cases as c (c.id)}<option value={c.id}>#{c.id} · {terms.now.category[c.category]} · {c.summary.slice(0, 60)}</option>{/each}
		</select>
		<span class="caption">{text.now.hint}</span>
	</label>
	{#if opening}
		<div class="new">
			<label class="field">
				<span>{text.now.category}</span>
				<select class="input" bind:value={category}>
					{#each Object.entries(terms.now.category) as [key, label] (key)}<option value={key}>{label}</option>{/each}
				</select>
			</label>
			<label class="field">
				<span>{text.now.summary}</span>
				<input class="input" bind:value={summary} />
			</label>
			<Problem message={create.failure} />
			<div><button type="button" class="button" disabled={create.busy || !summary.trim()} onclick={() => create.run()}>{text.now.create}</button></div>
		</div>
	{:else}
		<div><button type="button" class="button quiet" onclick={() => (opening = true)}>{text.now.open}</button></div>
	{/if}
</div>

<style>
	.case, .new { display: grid; gap: 8px }
	.new { padding: 12px; border: 1px solid var(--color-divider); border-radius: var(--radius-md) }
</style>
