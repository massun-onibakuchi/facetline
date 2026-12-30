<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { send } from "@facetline/client";
	import { invalidate } from "$app/navigation";
	import { page } from "$app/state";
	import { time } from "#lib/format.ts";
	import { words } from "#lib/text.ts";
	import Code from "#lib/ui/Code.svelte";
	import Confirm from "#lib/ui/Confirm.svelte";
	import When from "#lib/ui/When.svelte";
	import type { PageData } from "./$types";

	let { data }: { data: PageData } = $props();
	const text = words(
		{
			title: "Settings",
			intro: "The numbers that decide competition and limits, with their history. A change is announced as it is scheduled: it is public at once and takes effect at the time given.",
			notice: "Competition settings take effect no sooner than 7 days after the announcement, and ruleset changes no sooner than 14 days. Other limits may take effect sooner. The server refuses a time that is too early and says how long the notice has to be.",
			key: "Setting",
			value: "Value",
			since: "In force since",
			history: "History",
			change: "Change",
			adminOnly: "Only an admin can change settings. Staff can read them.",
			newValue: "New value (JSON)",
			effective: "Takes effect",
			note: "Note",
			noteHint: "Shown in the public history.",
			invalid: "This is not valid JSON.",
			schedule: "Schedule the change",
			scheduleConfirm: "Schedule",
			scheduleWhat: (key: string, when: string) => `This announces a new value of ${key} now, publicly, and puts it in force on ${when}.`,
			done: "Scheduled.",
			announced: "Announced",
			effectiveAt: "In force",
			none: "No earlier change.",
			custom: "Another setting, by its key (for example a non-public threshold)",
			current: "Current value",
		},
		{
			title: "設定",
			intro: "競技条件と上限を決める数値と、その履歴です。変更は予約した時点で告知され、公開され、指定した日時に効力を持ちます。",
			notice: "競技条件の設定は告知から 7 日以上あと、ルールの変更は 14 日以上あとにしか効力を持ちません。それ以外の上限はもっと早くても構いません。早すぎる日時はサーバーが拒否し、必要な告知期間を伝えます。",
			key: "設定",
			value: "値",
			since: "適用開始",
			history: "履歴",
			change: "変更",
			adminOnly: "設定を変更できるのは管理者だけです。運営は読めます。",
			newValue: "新しい値（JSON）",
			effective: "効力を持つ日時",
			note: "メモ",
			noteHint: "公開される履歴に載ります。",
			invalid: "JSON として読めません。",
			schedule: "変更を予約する",
			scheduleConfirm: "予約する",
			scheduleWhat: (key: string, when: string) => `${key} の新しい値を今すぐ公開して告知し、${when} から適用します。`,
			done: "予約しました。",
			announced: "告知",
			effectiveAt: "適用",
			none: "以前の変更はありません。",
			custom: "ほかの設定（公開されていない閾値など）はキーで指定",
			current: "現在の値",
		},
	);
	const admin = $derived(data.me?.role === "admin");
	const week = () => new Date(Date.now() + 7 * 86_400_000 + 3_600_000).toISOString().slice(0, 16);
	let key = $state("");
	let value = $state("");
	let when = $state(week());
	let note = $state("");
	let done = $state(false);
	const current = $derived(data.settings.find((s) => s.key === key));
	const parsed = $derived.by(() => {
		try {
			return { ok: true as const, value: JSON.parse(value) as unknown };
		} catch {
			return { ok: false as const };
		}
	});
	function choose(k: string, v: unknown) {
		key = k;
		value = JSON.stringify(v, null, 2);
		when = week();
		done = false;
	}
	async function schedule() {
		if (!parsed.ok) return;
		await send("put", "/v1/admin/settings/{key}", { params: { key }, body: { value: parsed.value, effective_at: new Date(when).toISOString(), ...(note.trim() ? { note: note.trim() } : {}) } });
		done = true;
		note = "";
		await invalidate("app:settings");
	}
	const compact = (v: unknown) => JSON.stringify(v);
</script>

<svelte:head><title>{text.now.title} · {BRAND} staff</title></svelte:head>

<h1>{text.now.title}</h1>
<p class="secondary intro">{text.now.intro}</p>
<p class="caption intro">{text.now.notice}</p>

<div class="columns">
	<section class="panel list">
		<div class="scroll">
			<table class="table">
				<thead><tr><th>{text.now.key}</th><th>{text.now.value}</th><th>{text.now.since}</th><th></th></tr></thead>
				<tbody>
					{#each data.settings as s (s.key)}
						<tr>
							<td><code>{s.key}</code></td>
							<td class="value">{compact(s.value)}</td>
							<td><When at={s.effective_at} /></td>
							<td>{#if admin}<button type="button" class="button quiet" onclick={() => choose(s.key, s.value)}>{text.now.change}</button>{/if}</td>
						</tr>
						{#if s.history.length > 1}
							<tr class="past"><td colspan="4">
								<details>
									<summary>{text.now.history} ({s.history.length})</summary>
									<ul>
										{#each s.history as h (h.effective_at)}
											<li><code>{compact(h.value)}</code> <span class="caption">{text.now.announced} <When at={h.announced_at} /> · {text.now.effectiveAt} <When at={h.effective_at} />{#if h.note} · {h.note}{/if}</span></li>
										{/each}
									</ul>
								</details>
							</td></tr>
						{/if}
					{/each}
				</tbody>
			</table>
		</div>
	</section>

	<section class="panel">
		<h2>{text.now.change}</h2>
		{#if !admin}
			<p class="secondary">{text.now.adminOnly}</p>
		{:else}
			<form onsubmit={(event) => event.preventDefault()}>
				<label class="field">
					<span>{text.now.key}</span>
					<input class="input" list="keys" bind:value={key} required aria-describedby="key-hint" />
					<datalist id="keys">{#each data.settings as s (s.key)}<option value={s.key}></option>{/each}</datalist>
					<span class="caption" id="key-hint">{text.now.custom}</span>
				</label>
				{#if current}<div class="field"><span>{text.now.current}</span><Code code={JSON.stringify(current.value, null, 2)} what={text.now.current} json height={160} /></div>{/if}
				<label class="field">
					<span>{text.now.newValue}</span>
					<textarea class="input mono" rows="6" bind:value required spellcheck="false"></textarea>
					{#if value && !parsed.ok}<span class="loss caption" role="alert">{text.now.invalid}</span>{/if}
				</label>
				<label class="field"><span>{text.now.effective}</span><input class="input" type="datetime-local" bind:value={when} required /></label>
				<label class="field">
					<span>{text.now.note}</span>
					<input class="input" bind:value={note} aria-describedby="setting-note" />
					<span class="caption" id="setting-note">{text.now.noteHint}</span>
				</label>
				{#if done}<p role="status" class="gain">{text.now.done}</p>{/if}
				<div>
					<Confirm label={text.now.schedule} confirm={text.now.scheduleConfirm} disabled={!key || !parsed.ok || !when} onconfirm={schedule}>
						{text.now.scheduleWhat(key, time(page.data.lang, new Date(when || Date.now()), "minute"))}
					</Confirm>
				</div>
			</form>
		{/if}
	</section>
</div>

<style>
	.intro { max-width: 76ch; margin: 8px 0 12px }
	.columns { display: grid; gap: 24px; align-items: start; grid-template-columns: minmax(0, 3fr) minmax(0, 2fr); margin-top: 16px }
	section { display: grid; gap: 12px; align-content: start }
	form { display: grid; gap: 16px }
	code, .mono { font: 500 13px/1.5 ui-monospace, "SF Mono", Menlo, Consolas, monospace }
	.value { max-width: 320px; overflow-wrap: anywhere; font: 500 13px/1.5 ui-monospace, "SF Mono", Menlo, Consolas, monospace; color: var(--color-secondary) }
	.past td { height: auto; padding-top: 0 }
	.past ul { display: grid; gap: 6px; padding: 8px 0 }
	summary { cursor: pointer; color: var(--color-muted); min-height: 28px }
	textarea.input { resize: vertical }
	@media (max-width: 1023px) { .columns { grid-template-columns: minmax(0, 1fr) } }
</style>
