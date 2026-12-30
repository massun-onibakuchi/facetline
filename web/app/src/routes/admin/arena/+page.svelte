<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { type BotProfile, send } from "@facetline/client";
	import { invalidate } from "$app/navigation";
	import { page } from "$app/state";
	import BotPick from "#lib/admin/BotPick.svelte";
	import CaseSelect from "#lib/admin/CaseSelect.svelte";
	import { integer } from "#lib/format.ts";
	import { words } from "#lib/text.ts";
	import Confirm from "#lib/ui/Confirm.svelte";
	import When from "#lib/ui/When.svelte";
	import type { PageData } from "./$types";

	let { data }: { data: PageData } = $props();
	const lang = $derived(page.data.lang);
	const text = words(
		{
			title: "Arena",
			intro: "What the arena is doing, and the orders staff can give it. An order is queued and the arena carries it out within about a second; every order is in the audit log.",
			state: "State",
			states: { open: "Open: tables form", holding: "Holding: clocks are held because most bots lost their connection", draining: "Draining: no new tables, games in progress run on", down: "Down" },
			serverTime: "Server time",
			region: "Region",
			build: "Build",
			protocol: "Protocol",
			ladders: "Ladders",
			waiting: "Waiting",
			live: "Live",
			unknown: "unknown",
			maintenance: "Maintenance announced for",
			refresh: "Refresh",
			stateTitle: "Stop or resume forming tables",
			adminOnly: "Only an admin can do this.",
			drain: "Stop forming tables",
			drainConfirm: "Stop forming tables",
			drainWhat: "No new table forms. Games in progress run to their end. Bots stay connected and wait.",
			resume: "Resume forming tables",
			resumeConfirm: "Resume",
			resumeWhat: "Tables form again.",
			queued: (id: number) => `Queued as command #${id}.`,
			disqualifyTitle: "Disqualify a seat of a live game",
			disqualifyWhy: "Nobody here sees who sits in a live ranked game, the person who decides included. That is the safeguard: this names a game and a seat only.",
			game: "Game number",
			seat: "Seat",
			seatHint: "As printed on the live page, from 1.",
			disqualify: "Disqualify the seat",
			disqualifyConfirm: "Disqualify",
			disqualifyWhat: (game: number, seat: number) => `This eliminates seat ${seat} of game #${game} as disqualified. A 2-player game ends with it; in 3 and 4 players the stand-in plays on. It cannot be undone.`,
			dropTitle: "Drop a bot's connection",
			dropWhy: "Closes the bot's connection. In a game in progress it counts as a disconnect, and the bot can connect again.",
			drop: "Drop the connection",
			dropConfirm: "Drop the connection",
			dropWhat: (name: string) => `This closes the connection of ${name} now.`,
		},
		{
			title: "アリーナ",
			intro: "アリーナの稼働状況と、運営が出せる命令です。命令は予約され、アリーナが 1 秒ほどで実行します。命令はすべて監査ログに残ります。",
			state: "状態",
			states: { open: "稼働中：卓が組まれています", holding: "時計を保留中：多くの bot が接続を失ったため", draining: "停止準備中：新しい卓は組まず、進行中の対局は続きます", down: "停止中" },
			serverTime: "サーバー時刻",
			region: "リージョン",
			build: "ビルド",
			protocol: "プロトコル",
			ladders: "ラダー",
			waiting: "待機",
			live: "対局中",
			unknown: "不明",
			maintenance: "メンテナンスの予定：",
			refresh: "更新",
			stateTitle: "卓の編成を止める・再開する",
			adminOnly: "管理者だけが行えます。",
			drain: "卓の編成を止める",
			drainConfirm: "編成を止める",
			drainWhat: "新しい卓を組みません。進行中の対局は最後まで続きます。bot は接続したまま待ちます。",
			resume: "卓の編成を再開する",
			resumeConfirm: "再開する",
			resumeWhat: "卓が再び組まれます。",
			queued: (id: number) => `命令 #${id} として予約しました。`,
			disqualifyTitle: "進行中の対局の席を失格にする",
			disqualifyWhy: "進行中のランク戦で誰がどの席にいるかは、判断する本人を含めて、ここでは誰にも見えません。それが安全策で、この操作が指すのは対局と席だけです。",
			game: "対局番号",
			seat: "席",
			seatHint: "ライブ画面の表記どおり、1 から数えます。",
			disqualify: "席を失格にする",
			disqualifyConfirm: "失格にする",
			disqualifyWhat: (game: number, seat: number) => `対局 #${game} の席 ${seat} を失格として脱落させます。2 人対局はそこで終局し、3 人・4 人では代打ちが続けます。取り消せません。`,
			dropTitle: "bot の接続を切る",
			dropWhy: "bot の接続を閉じます。進行中の対局では切断として扱われ、bot は再び接続できます。",
			drop: "接続を切る",
			dropConfirm: "接続を切る",
			dropWhat: (name: string) => `${name} の接続を今すぐ閉じます。`,
		},
	);
	const admin = $derived(data.me?.role === "admin");
	const status = $derived(data.status);
	let queued = $state("");
	let game = $state<number | null>(null);
	let seat = $state(1);
	let dqCase = $state<number | null>(null);
	let dropped = $state<BotProfile | null>(null);
	let dropCase = $state<number | null>(null);
	async function setState(state: "open" | "draining") {
		const answer = await send("put", "/v1/admin/arena/state", { body: { state } });
		queued = text.now.queued(answer.command_id);
		await invalidate("app:arena");
	}
	async function disqualify() {
		const answer = await send("post", "/v1/admin/arena/commands", { body: { kind: "disqualify", game_id: game ?? 0, seat: seat - 1, case_id: dqCase ?? 0 } });
		queued = text.now.queued(answer.command_id);
	}
	async function drop() {
		const answer = await send("post", "/v1/admin/arena/commands", { body: { kind: "drop_bot", bot_id: dropped?.bot.id ?? 0, case_id: dropCase ?? 0 } });
		queued = text.now.queued(answer.command_id);
		dropped = null;
	}
	const count = (n: number | null) => (n === null ? text.now.unknown : integer(lang, n));
</script>

<svelte:head><title>{text.now.title} · {BRAND} staff</title></svelte:head>

<div class="head">
	<h1>{text.now.title}</h1>
	<button type="button" class="button" onclick={() => invalidate("app:arena")}>{text.now.refresh}</button>
</div>
<p class="secondary intro">{text.now.intro}</p>
{#if queued}<p role="status" class="gain queued">{queued}</p>{/if}

<div class="columns">
	{#if status}
		<section class="panel" aria-labelledby="state-title">
			<h2 id="state-title">{text.now.state}</h2>
			<p><strong>{text.now.states[status.arena]}</strong></p>
			<dl class="facts">
				<div><dt>{text.now.serverTime}</dt><dd><When at={status.server_time} /></dd></div>
				<div><dt>{text.now.region}</dt><dd>{status.region}</dd></div>
				<div><dt>{text.now.build}</dt><dd class="clip">{status.build ?? "–"}</dd></div>
				<div><dt>{text.now.protocol}</dt><dd>{status.protocol}</dd></div>
				{#if status.maintenance?.starts_at}<div><dt>{text.now.maintenance}</dt><dd><When at={status.maintenance.starts_at} /></dd></div>{/if}
			</dl>
			<table class="table">
				<thead><tr><th>{text.now.ladders}</th><th class="num">{text.now.waiting}</th><th class="num">{text.now.live}</th></tr></thead>
				<tbody>
					{#each status.ladders as l (l.ladder)}
						<tr><td>{l.ladder.toUpperCase()}</td><td class="num">{count(l.waiting)}</td><td class="num">{count(l.live)}</td></tr>
					{/each}
				</tbody>
			</table>
		</section>
	{/if}

	<section class="panel" aria-labelledby="stop-title">
		<h2 id="stop-title">{text.now.stateTitle}</h2>
		{#if !admin}
			<p class="secondary">{text.now.adminOnly}</p>
		{:else if status?.arena === "draining"}
			<div><Confirm label={text.now.resume} confirm={text.now.resumeConfirm} onconfirm={() => setState("open")}>{text.now.resumeWhat}</Confirm></div>
		{:else}
			<div><Confirm label={text.now.drain} confirm={text.now.drainConfirm} onconfirm={() => setState("draining")}>{text.now.drainWhat}</Confirm></div>
		{/if}
	</section>

	<section class="panel" aria-labelledby="dq-title">
		<h2 id="dq-title">{text.now.disqualifyTitle}</h2>
		<p class="secondary">{text.now.disqualifyWhy}</p>
		<form onsubmit={(event) => event.preventDefault()}>
			<div class="pair">
				<label class="field"><span>{text.now.game}</span><input class="input" type="number" min="1" bind:value={game} /></label>
				<label class="field">
					<span>{text.now.seat}</span>
					<input class="input" type="number" min="1" max="4" bind:value={seat} aria-describedby="dq-seat" />
					<span class="caption" id="dq-seat">{text.now.seatHint}</span>
				</label>
			</div>
			<CaseSelect cases={data.cases} bind:value={dqCase} />
			<div><Confirm label={text.now.disqualify} confirm={text.now.disqualifyConfirm} disabled={!game || dqCase === null} onconfirm={disqualify}>{text.now.disqualifyWhat(game ?? 0, seat)}</Confirm></div>
		</form>
	</section>

	<section class="panel" aria-labelledby="drop-title">
		<h2 id="drop-title">{text.now.dropTitle}</h2>
		<p class="secondary">{text.now.dropWhy}</p>
		<form onsubmit={(event) => event.preventDefault()}>
			<BotPick bind:value={dropped} />
			<CaseSelect cases={data.cases} bind:value={dropCase} />
			<div><Confirm label={text.now.drop} confirm={text.now.dropConfirm} disabled={!dropped || dropCase === null} onconfirm={drop}>{text.now.dropWhat(dropped?.bot.name ?? "")}</Confirm></div>
		</form>
	</section>
</div>

<style>
	.head { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px }
	.intro { max-width: 70ch; margin: 8px 0 20px }
	.queued { margin-bottom: 16px }
	.columns { display: grid; gap: 24px; align-items: start; grid-template-columns: repeat(2, minmax(0, 1fr)) }
	section { display: grid; gap: 12px; align-content: start }
	form { display: grid; gap: 16px }
	.pair { display: grid; gap: 12px; grid-template-columns: repeat(2, minmax(0, 1fr)) }
	.facts { display: grid; gap: 8px }
	.facts div { display: flex; justify-content: space-between; gap: 16px }
	.facts dt { color: var(--color-muted) }
	@media (max-width: 1023px) { .columns { grid-template-columns: minmax(0, 1fr) } }
</style>
