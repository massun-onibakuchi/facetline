<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { type Game, send } from "@facetline/client";
	import { invalidate } from "$app/navigation";
	import CaseSelect from "#lib/admin/CaseSelect.svelte";
	import { byId, numbers, recent, together } from "#lib/admin/preview.ts";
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
			title: "Voids",
			intro: "A void takes finished games out of statistics, listing conditions and official ratings, and out of the quick ratings too while their result is not final. Ratings are never edited: they are computed again without the games. Look at what is meant first.",
			voidTitle: "Void games",
			kind: "Reason",
			kinds: { violation: "A violation: the penalties and eliminations of these games still count", fault: "A fault of the arena: nobody pays for it, and the penalties of these games end" },
			mode: "Which games",
			byIds: "These games",
			byTogether: "Games in which accounts sat together",
			ids: "Game numbers",
			idsHint: "Up to 50, separated by spaces or commas.",
			accounts: "Account numbers",
			accountsHint: "Every game in the range in which a bot of each of these accounts sat.",
			ladder: "Ladder",
			anyLadder: "Any",
			from: "From",
			to: "Until",
			preview: "Show what is meant",
			previewing: "Looking…",
			meant: (n: number) => `${n} game${n === 1 ? "" : "s"} would be voided`,
			recentOf: (n: number, days: number) => `${n} finished less than ${days} days ago: they leave the quick ratings too, which are computed again from the earliest of them.`,
			finalOf: (n: number, days: number) => `${n} finished ${days} days ago or earlier: their result is final for quick ratings and stays in them.`,
			noFinality: "The finality period of quick ratings could not be read, so the split is left to the server.",
			notMeant: "Not meant: already void, still playing or aborted.",
			missing: (ids: string) => `No such game: ${ids}.`,
			more: "More games match than are shown here; narrow the range.",
			nothing: "No valid finished game is meant.",
			void: (n: number) => `Void ${n} game${n === 1 ? "" : "s"}`,
			voidConfirm: "Void",
			voidWhat: (n: number, kind: string) => `This marks ${n} game${n === 1 ? "" : "s"} void (${kind}) and queues the recomputation. The owners are notified. A wrong void is taken back below.`,
			done: (voided: number, final: number, runs: string) => `${voided} voided, ${final} of them final for quick ratings. Recomputation: ${runs}.`,
			noRuns: "none needed",
			table: { game: "Game", ladder: "Ladder", mode: "Mode", finished: "Finished", players: "Seats", state: "State", quick: "Quick ratings" },
			state: { valid: "Valid", live: "Playing", aborted: "Aborted" },
			quick: { leaves: "Leaves them", final: "Final, stays", unknown: "–", returns: "Returns to them", stays: "Stays as it is" },
			reverseTitle: "Reverse voids",
			reverseIntro: "The games return to statistics, listing conditions and official ratings. The same deadline governs the reversal: a game returns to the quick ratings only while its result is not final; after that it stays in or out as it is.",
			reverseIds: "Void game numbers",
			reversePreview: "Show what returns",
			reverseResult: (n: number) => `${n} game${n === 1 ? "" : "s"} would return`,
			reverseQuick: (n: number) => `${n} of them return to the quick ratings as well.`,
			reverseStays: (n: number) => `${n} stay as they are in the quick ratings.`,
			reverseWhy: "Case of the reversal",
			reverse: (n: number) => `Reverse ${n} void${n === 1 ? "" : "s"}`,
			reverseConfirm: "Reverse",
			reverseWhat: (n: number) => `This takes ${n} void${n === 1 ? "" : "s"} back and queues the recomputation.`,
			reversed: (runs: string) => `Reversed. Recomputation: ${runs}.`,
			recentVoids: "Recently voided games",
			add: "Add",
			none: "No void games.",
		},
		{
			title: "無効化",
			intro: "無効にした終局済みの対局は、統計、掲載条件、公式レートから外れ、結果が確定する前なら速報レートからも外れます。レートを書き換えることはなく、その対局を除いて計算し直します。先に、何が対象になるかを確かめてください。",
			voidTitle: "対局を無効にする",
			kind: "理由",
			kinds: { violation: "違反：これらの対局の脱落とペナルティは数えたままにします", fault: "アリーナ側の障害：誰の責任でもなく、これらの対局のペナルティは終わります" },
			mode: "対象の指定",
			byIds: "対局を指定",
			byTogether: "アカウントが同卓した対局",
			ids: "対局番号",
			idsHint: "50 件まで。空白かカンマで区切ります。",
			accounts: "アカウント番号",
			accountsHint: "期間内に、これらのアカウントの bot がそろって座った対局すべて。",
			ladder: "ラダー",
			anyLadder: "すべて",
			from: "開始",
			to: "終了",
			preview: "対象を確認する",
			previewing: "確認中…",
			meant: (n: number) => `${n} 局が無効になります`,
			recentOf: (n: number, days: number) => `${n} 局は終局から ${days} 日未満です。速報レートからも外れ、その最も早い対局から計算し直します。`,
			finalOf: (n: number, days: number) => `${n} 局は終局から ${days} 日以上たち、速報レートでは結果が確定済みです。速報レートには残ります。`,
			noFinality: "速報レートの確定までの日数を読めなかったため、内訳はサーバーが決めます。",
			notMeant: "対象外：すでに無効、対局中、または中断。",
			missing: (ids: string) => `存在しない対局：${ids}`,
			more: "ここに出せる数より多く一致しています。期間を絞ってください。",
			nothing: "無効にできる、有効な終局済みの対局がありません。",
			void: (n: number) => `${n} 局を無効にする`,
			voidConfirm: "無効にする",
			voidWhat: (n: number, kind: string) => `${n} 局を無効（${kind}）にして、再計算を予約します。オーナーに通知されます。誤った無効化は、下で取り消せます。`,
			done: (voided: number, final: number, runs: string) => `${voided} 局を無効にしました（うち ${final} 局は速報レートで確定済み）。再計算：${runs}。`,
			noRuns: "不要",
			table: { game: "対局", ladder: "ラダー", mode: "種別", finished: "終局", players: "席", state: "状態", quick: "速報レート" },
			state: { valid: "有効", live: "対局中", aborted: "中断" },
			quick: { leaves: "外れる", final: "確定済み、残る", unknown: "–", returns: "戻る", stays: "今のまま" },
			reverseTitle: "無効化を取り消す",
			reverseIntro: "対局は統計、掲載条件、公式レートに戻ります。取り消しにも同じ期限が適用されます。速報レートに戻るのは、結果が確定する前の対局だけで、それ以後は今のまま（入っているか外れているか）です。",
			reverseIds: "無効な対局の番号",
			reversePreview: "戻るものを確認する",
			reverseResult: (n: number) => `${n} 局が戻ります`,
			reverseQuick: (n: number) => `うち ${n} 局は速報レートにも戻ります。`,
			reverseStays: (n: number) => `${n} 局は速報レートでは今のままです。`,
			reverseWhy: "取り消しのケース",
			reverse: (n: number) => `${n} 局の無効化を取り消す`,
			reverseConfirm: "取り消す",
			reverseWhat: (n: number) => `${n} 局の無効化を取り消し、再計算を予約します。`,
			reversed: (runs: string) => `取り消しました。再計算：${runs}。`,
			recentVoids: "最近無効にした対局",
			add: "追加",
			none: "無効な対局はありません。",
		},
	);
	let caseId = $state<number | null>(null);
	let kind = $state<"violation" | "fault">("violation");
	let mode = $state<"ids" | "together">("ids");
	let idsText = $state("");
	let accountsText = $state("");
	let ladder = $state("");
	let from = $state("");
	let to = $state("");
	let shown = $state<{ games: Game[]; missing: number[]; more: boolean } | null>(null);
	let outcome = $state("");

	const look = task(async () => {
		shown = null;
		outcome = "";
		if (mode === "ids") shown = { ...(await byId(numbers(idsText).slice(0, 50))), more: false };
		else shown = { ...(await together(numbers(accountsText), ladder, new Date(from).toISOString(), new Date(to).toISOString())), missing: [] };
	});
	const valid = (g: Game) => g.status === "finished" && !g.void;
	const meant = $derived(shown?.games.filter(valid) ?? []);
	const open = $derived(data.finality === null ? [] : meant.filter((g) => recent(g, data.finality ?? 0)));
	const voidNow = async () => {
		// Those that were shown, whatever else may have come to match since.
		const answer = await send("post", "/v1/admin/voids", { body: { case_id: caseId ?? 0, kind, game_ids: meant.map((g) => g.id) } });
		outcome = text.now.done(answer.games_voided, answer.games_final, answer.recomputations.length ? answer.recomputations.map((id) => `#${id}`).join(", ") : text.now.noRuns);
		shown = null;
		await invalidate("app:voids");
	};

	let reverseText = $state("");
	let reverseCase = $state<number | null>(null);
	let back = $state<{ games: Game[]; missing: number[] } | null>(null);
	let reversed = $state("");
	const lookBack = task(async () => {
		back = null;
		reversed = "";
		back = await byId(numbers(reverseText).slice(0, 50));
	});
	const voidGames = $derived(back?.games.filter((g) => !!g.void) ?? []);
	const returning = $derived(data.finality === null ? [] : voidGames.filter((g) => recent(g, data.finality ?? 0)));
	const reverseNow = async () => {
		const answer = await send("post", "/v1/admin/voids/reversals", { body: { case_id: reverseCase ?? 0, game_ids: voidGames.map((g) => g.id) } });
		reversed = text.now.reversed(answer.recomputations.length ? answer.recomputations.map((id) => `#${id}`).join(", ") : text.now.noRuns);
		back = null;
		await invalidate("app:voids");
	};
	const add = (id: number) => { reverseText = numbers(`${reverseText} ${id}`).join(" "); back = null; };
	const names = (g: Game) => g.players.map((p) => (p.bot ? `${p.bot.name} (${p.bot.owner.login})` : `#${p.seat + 1}`)).join(", ");
	const quick = (g: Game, reversal: boolean) =>
		data.finality === null ? text.now.quick.unknown : recent(g, data.finality) ? (reversal ? text.now.quick.returns : text.now.quick.leaves) : reversal ? text.now.quick.stays : text.now.quick.final;
	const stateOf = (g: Game) => (g.void ? terms.now.void[g.void] : text.now.state[g.status === "finished" ? "valid" : g.status]);
</script>

<svelte:head><title>{text.now.title} · {BRAND} staff</title></svelte:head>

<h1>{text.now.title}</h1>
<p class="secondary intro">{text.now.intro}</p>

{#snippet table(games: Game[], reversal: boolean)}
	<div class="scroll">
		<table class="table">
			<thead><tr><th>{text.now.table.game}</th><th>{text.now.table.ladder}</th><th>{text.now.table.mode}</th><th>{text.now.table.finished}</th><th>{text.now.table.players}</th><th>{text.now.table.state}</th><th>{text.now.table.quick}</th></tr></thead>
			<tbody>
				{#each games as g (g.id)}
					<tr>
						<td><a class="link" href="/games/{g.id}">#{g.id}</a></td>
						<td>{g.ladder.toUpperCase()}</td>
						<td>{g.mode}</td>
						<td>{#if g.finished_at}<When at={g.finished_at} />{:else}–{/if}</td>
						<td class="seats">{names(g)}</td>
						<td>{stateOf(g)}</td>
						<td>{g.status === "finished" ? quick(g, reversal) : "–"}</td>
					</tr>
				{/each}
			</tbody>
		</table>
	</div>
{/snippet}

<div class="stack">
	<section class="panel" aria-labelledby="void-title">
		<h2 id="void-title">{text.now.voidTitle}</h2>
		<form oninput={() => (shown = null)} onsubmit={(event) => { event.preventDefault(); void look.run(); }}>
			<div class="grid">
				<div class="field wide">
					<span>{text.now.mode}</span>
					<Switch label={text.now.mode} options={[{ value: "ids", label: text.now.byIds }, { value: "together", label: text.now.byTogether }]} value={mode} choose={(value) => { mode = value; shown = null; }} />
				</div>
				<label class="field">
					<span>{text.now.kind}</span>
					<select class="input" bind:value={kind}>
						<option value="violation">{terms.now.void.violation}</option>
						<option value="fault">{terms.now.void.fault}</option>
					</select>
					<span class="caption">{text.now.kinds[kind]}</span>
				</label>
				{#if mode === "ids"}
					<label class="field wide">
						<span>{text.now.ids}</span>
						<textarea class="input" rows="2" bind:value={idsText} required></textarea>
						<span class="caption">{text.now.idsHint}</span>
					</label>
				{:else}
					<label class="field">
						<span>{text.now.accounts}</span>
						<input class="input" bind:value={accountsText} required />
						<span class="caption">{text.now.accountsHint}</span>
					</label>
					<label class="field">
						<span>{text.now.ladder}</span>
						<select class="input" bind:value={ladder}>
							<option value="">{text.now.anyLadder}</option>
							<option value="2p">2P</option><option value="3p">3P</option><option value="4p">4P</option>
						</select>
					</label>
					<label class="field"><span>{text.now.from}</span><input class="input" type="datetime-local" bind:value={from} required /></label>
					<label class="field"><span>{text.now.to}</span><input class="input" type="datetime-local" bind:value={to} required /></label>
				{/if}
			</div>
			<Problem message={look.failure} />
			<div><button type="submit" class="button" disabled={look.busy}>{look.busy ? text.now.previewing : text.now.preview}</button></div>
		</form>

		{#if shown}
			<div class="preview" aria-live="polite">
				{#if shown.missing.length}<p class="loss">{text.now.missing(shown.missing.map((id) => `#${id}`).join(", "))}</p>{/if}
				{#if shown.more}<p class="loss">{text.now.more}</p>{/if}
				{#if shown.games.length}{@render table(shown.games, false)}{/if}
				{#if meant.length === 0}
					<p class="secondary">{text.now.nothing}</p>
				{:else}
					<p><strong>{text.now.meant(meant.length)}</strong></p>
					{#if data.finality === null}
						<p class="caption">{text.now.noFinality}</p>
					{:else}
						{#if open.length}<p class="secondary">{text.now.recentOf(open.length, data.finality)}</p>{/if}
						{#if meant.length - open.length}<p class="secondary">{text.now.finalOf(meant.length - open.length, data.finality)}</p>{/if}
					{/if}
					{#if shown.games.length > meant.length}<p class="caption">{text.now.notMeant}</p>{/if}
					<CaseSelect cases={data.cases} bind:value={caseId} />
					<div>
						<Confirm label={text.now.void(meant.length)} confirm={text.now.voidConfirm} disabled={caseId === null || shown.more} onconfirm={voidNow}>
							{text.now.voidWhat(meant.length, terms.now.void[kind])}
						</Confirm>
					</div>
				{/if}
			</div>
		{/if}
		{#if outcome}<p role="status" class="gain">{outcome}</p>{/if}
	</section>

	<section class="panel" aria-labelledby="reverse-title">
		<h2 id="reverse-title">{text.now.reverseTitle}</h2>
		<p class="secondary">{text.now.reverseIntro}</p>
		<form oninput={() => (back = null)} onsubmit={(event) => { event.preventDefault(); void lookBack.run(); }}>
			<label class="field wide">
				<span>{text.now.reverseIds}</span>
				<textarea class="input" rows="2" bind:value={reverseText} required></textarea>
			</label>
			<Problem message={lookBack.failure} />
			<div><button type="submit" class="button" disabled={lookBack.busy}>{text.now.reversePreview}</button></div>
		</form>
		{#if back}
			<div class="preview" aria-live="polite">
				{#if back.missing.length}<p class="loss">{text.now.missing(back.missing.map((id) => `#${id}`).join(", "))}</p>{/if}
				{#if back.games.length}{@render table(back.games, true)}{/if}
				{#if voidGames.length === 0}
					<p class="secondary">{text.now.nothing}</p>
				{:else}
					<p><strong>{text.now.reverseResult(voidGames.length)}</strong></p>
					{#if data.finality !== null}
						<p class="secondary">{text.now.reverseQuick(returning.length)} {text.now.reverseStays(voidGames.length - returning.length)}</p>
					{/if}
					<CaseSelect cases={data.cases} bind:value={reverseCase} />
					<div>
						<Confirm label={text.now.reverse(voidGames.length)} confirm={text.now.reverseConfirm} disabled={reverseCase === null} onconfirm={reverseNow}>
							{text.now.reverseWhat(voidGames.length)}
						</Confirm>
					</div>
				{/if}
			</div>
		{/if}
		{#if reversed}<p role="status" class="gain">{reversed}</p>{/if}

		<h3>{text.now.recentVoids}</h3>
		{#if data.voided.length === 0}
			<p class="caption">{text.now.none}</p>
		{:else}
			<div class="scroll">
				<table class="table">
					<thead><tr><th>{text.now.table.game}</th><th>{text.now.table.ladder}</th><th>{text.now.table.finished}</th><th>{text.now.table.players}</th><th>{text.now.table.state}</th><th></th></tr></thead>
					<tbody>
						{#each data.voided as g (g.id)}
							<tr>
								<td><a class="link" href="/games/{g.id}">#{g.id}</a></td>
								<td>{g.ladder.toUpperCase()}</td>
								<td>{#if g.finished_at}<When at={g.finished_at} />{/if}</td>
								<td class="seats">{names(g)}</td>
								<td>{stateOf(g)}</td>
								<td><button type="button" class="button quiet" onclick={() => add(g.id)}>{text.now.add}</button></td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		{/if}
	</section>
</div>

<style>
	.intro { max-width: 72ch; margin: 8px 0 20px }
	.stack { display: grid; gap: 24px }
	section { display: grid; gap: 16px; align-content: start }
	form { display: grid; gap: 16px }
	.grid { display: grid; gap: 16px; grid-template-columns: repeat(auto-fill, minmax(260px, 1fr)); align-items: start }
	.wide { grid-column: 1 / -1 }
	.wide :global(.switch) { width: fit-content; max-width: 100% }
	.preview { display: grid; gap: 12px; padding-top: 8px; border-top: 1px solid var(--color-divider) }
	.seats { max-width: 420px; overflow-wrap: anywhere }
	textarea.input { resize: vertical }
</style>
