<script lang="ts">
	import type { Conduct } from "@facetline/client";
	import { page } from "$app/state";
	import { integer } from "#lib/format.ts";
	import { words } from "#lib/text.ts";
	import When from "#lib/ui/When.svelte";
	import { terms } from "./sanctions.ts";

	let { conduct }: { conduct: Conduct } = $props();
	const lang = $derived(page.data.lang);
	const text = words(
		{
			title: "Conduct",
			intro: "Eliminations count toward automatic penalties; they come off as the bot plays games to the end. A practice game never counts.",
			held: "May queue for ranked games again after",
			free: "Nothing holds this bot back from ranked games.",
			eliminations: "Eliminations",
			noEliminations: "No eliminations on record.",
			penalties: "Automatic penalties",
			noPenalties: "No penalties on record.",
			game: "Game",
			when: "When",
			reason: "Reason",
			decision: "Decision",
			kind: "Penalty",
			from: "From",
			until: "Until",
			kinds: { requeue_delay: "Short wait after an elimination", cooldown: "Cool-down", revalidate: "Revalidation needed", ready_check: "Missed ready checks" },
		},
		{
			title: "行動規範",
			intro: "脱落は自動ペナルティの数え方に入ります。対局を最後まで打てば、数え方から外れていきます。練習対局は数えません。",
			held: "ランク戦の待機列に再び入れる時刻：",
			free: "ランク戦への参加を止めるものはありません。",
			eliminations: "脱落",
			noEliminations: "脱落の記録はありません。",
			penalties: "自動ペナルティ",
			noPenalties: "ペナルティの記録はありません。",
			game: "対局",
			when: "日時",
			reason: "理由",
			decision: "判断番号",
			kind: "ペナルティ",
			from: "開始",
			until: "終了",
			kinds: { requeue_delay: "脱落後の短い待機", cooldown: "クールダウン", revalidate: "再検証が必要", ready_check: "ready_check の不応答" },
		},
	);
	const held = $derived(!!conduct.queue_after && new Date(conduct.queue_after) > new Date());
</script>

<section class="panel" aria-labelledby="conduct-title">
	<h2 id="conduct-title">{text.now.title}</h2>
	<p class="secondary">{text.now.intro}</p>
	<p>{#if held && conduct.queue_after}{text.now.held} <strong><When at={conduct.queue_after} /></strong>{:else}{text.now.free}{/if}</p>

	<h3>{text.now.eliminations}</h3>
	{#if conduct.eliminations.length === 0}
		<p class="caption">{text.now.noEliminations}</p>
	{:else}
		<div class="scroll">
			<table class="table">
				<thead><tr><th>{text.now.game}</th><th>{text.now.when}</th><th>{text.now.reason}</th><th class="num">{text.now.decision}</th></tr></thead>
				<tbody>
					{#each conduct.eliminations as e (e.game_id + ":" + e.decision)}
						<tr>
							<td><a class="link" href="/games/{e.game_id}">#{e.game_id}</a></td>
							<td><When at={e.at} /></td>
							<td>{terms.now.elimination[e.reason]}</td>
							<td class="num">{integer(lang, e.decision)}</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}

	<h3>{text.now.penalties}</h3>
	{#if conduct.penalties.length === 0}
		<p class="caption">{text.now.noPenalties}</p>
	{:else}
		<div class="scroll">
			<table class="table">
				<thead><tr><th>{text.now.kind}</th><th>{text.now.from}</th><th>{text.now.until}</th><th>{text.now.game}</th></tr></thead>
				<tbody>
					{#each conduct.penalties as p (p.kind + p.at)}
						<tr>
							<td>{text.now.kinds[p.kind]}</td>
							<td><When at={p.at} /></td>
							<td><When at={p.until} /></td>
							<td>{#if p.game_id}<a class="link" href="/games/{p.game_id}">#{p.game_id}</a>{:else}–{/if}</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
</section>

<style>
	section { display: grid; gap: 12px }
	h3 { margin-top: 8px }
</style>
