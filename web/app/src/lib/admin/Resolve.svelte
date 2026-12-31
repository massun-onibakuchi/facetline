<script lang="ts">
	import { type Case, send } from "@facetline/client";
	import { invalidate } from "$app/navigation";
	import { words } from "#lib/text.ts";
	import Problem from "#lib/ui/Problem.svelte";
	import { task } from "#lib/ui/task.svelte.ts";
	import CaseSelect from "./CaseSelect.svelte";

	type Outcome = "dismissed" | "escalated" | "cleared" | "upheld" | "reduced" | "revoked";
	let { kind, id, cases }: { kind: "flag" | "report" | "listing-review" | "appeal"; id: number; cases: Case[] } = $props();
	const text = words(
		{
			outcomes: {
				dismissed: "Dismiss",
				escalated: "Escalate",
				cleared: "Clear",
				uphold_listing: "Keep unlisted",
				upheld: "Uphold",
				reduced: "Shorten",
				revoked: "Revoke",
			},
			effect: {
				dismissed: "Closes the item without action.",
				escalated: "Closes the item and links it to the case chosen below.",
				cleared: "Lists the bot on the standings again at the next rating run.",
				uphold_listing: "Keeps the bot off the standings.",
				upheld: "Keeps the sanction as it is. The account is told.",
				reduced: "The ban ends at the time given below instead. The account is told, and the old terms stay in the audit log.",
				revoked: "Revokes the sanction at once. The account is told.",
			},
			note: "Note",
			noteHint: "Kept in the audit log; the account sees it for appeals.",
			ends: "New end of the ban",
			submit: "Decide",
			decide: "Decision",
		},
		{
			outcomes: {
				dismissed: "却下",
				escalated: "ケース化",
				cleared: "掲載を回復",
				uphold_listing: "非掲載を維持",
				upheld: "処分を維持",
				reduced: "短縮",
				revoked: "取り消し",
			},
			effect: {
				dismissed: "何もせず、この項目を閉じます。",
				escalated: "この項目を閉じ、下で選ぶケースに紐づけます。",
				cleared: "次のレーティング計算で、bot を Ranking に戻します。",
				uphold_listing: "bot を Ranking に載せないままにします。",
				upheld: "処分をそのままにします。本人に知らせます。",
				reduced: "停止の終了を下の日時にします。本人に知らせ、元の内容は監査ログに残ります。",
				revoked: "処分を直ちに取り消します。本人に知らせます。",
			},
			note: "メモ",
			noteHint: "監査ログに残ります。異議申し立てでは本人にも見えます。",
			ends: "停止の新しい終了日時",
			submit: "決定する",
			decide: "判断",
		},
	);
	const choices: Record<typeof kind, Outcome[]> = {
		flag: ["dismissed", "escalated"],
		report: ["dismissed", "escalated"],
		"listing-review": ["cleared", "upheld"],
		appeal: ["upheld", "reduced", "revoked"],
	};
	let outcome = $state<Outcome | null>(null);
	let note = $state("");
	let caseId = $state<number | null>(null);
	let ends = $state("");
	const name = (o: Outcome) => (kind === "listing-review" && o === "upheld" ? "uphold_listing" : o);
	const decide = task(async () => {
		if (!outcome) return;
		await send("put", "/v1/admin/queue/{kind}/{item_id}", {
			params: { kind, item_id: id },
			body: { outcome, ...(outcome === "escalated" ? { case_id: caseId ?? 0 } : {}), ...(outcome === "reduced" ? { ends_at: new Date(ends).toISOString() } : {}), ...(note.trim() ? { note: note.trim() } : {}) },
		});
		await invalidate("app:queue");
	});
</script>

<div class="resolve">
	<div class="choices" role="group" aria-label={text.now.decide}>
		{#each choices[kind] as o (o)}
			<button type="button" class="button" aria-pressed={outcome === o} onclick={() => (outcome = o)}>{text.now.outcomes[name(o)]}</button>
		{/each}
	</div>
	{#if outcome}
		<form onsubmit={(event) => { event.preventDefault(); void decide.run(); }}>
			<p class="secondary">{text.now.effect[name(outcome)]}</p>
			{#if outcome === "escalated"}<CaseSelect {cases} bind:value={caseId} />{/if}
			{#if outcome === "reduced"}
				<label class="field"><span>{text.now.ends}</span><input class="input" type="datetime-local" bind:value={ends} required /></label>
			{/if}
			<label class="field">
				<span>{text.now.note}</span>
				<input class="input" bind:value={note} aria-describedby="note-{kind}-{id}" />
				<span class="caption" id="note-{kind}-{id}">{text.now.noteHint}</span>
			</label>
			<Problem message={decide.failure} />
			<div><button type="submit" class="button primary" disabled={decide.busy}>{text.now.outcomes[name(outcome)]} · {text.now.submit}</button></div>
		</form>
	{/if}
</div>

<style>
	.resolve { display: grid; gap: 12px }
	.choices { display: flex; flex-wrap: wrap; gap: 8px }
	.choices .button[aria-pressed="true"] { background: var(--color-selected); border-color: var(--color-primary) }
	form { display: grid; gap: 12px; max-width: 520px }
</style>
