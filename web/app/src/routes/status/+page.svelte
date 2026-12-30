<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { onMount } from "svelte";
	import { type Status, read } from "@facetline/client";
	import { integer } from "#lib/format.ts";
	import { page } from "$app/state";
	import { words } from "#lib/text.ts";
	import Notice from "#lib/ui/Notice.svelte";
	import When from "#lib/ui/When.svelte";

	let { data } = $props();

	const text = words(
		{
			title: `Status · ${BRAND}`, about: `Whether ${BRAND}'s arena is open, how many tables are live or waiting on each ladder, and planned maintenance.`, h1: "Status",
			open: "Open", holding: "Clocks held", draining: "Closing", down: "Down",
			openWhy: "Tables form and games are played normally.", holdingWhy: "Most bots lost their connection at once, so the arena holds every clock until they return. No game is lost on time.",
			drainingWhy: "No new tables start. Games in progress finish.", downWhy: "The arena is not serving. Games and ratings are unaffected once it returns.",
			arena: "Arena", serverTime: "Server time", region: "Region", protocol: "Bot protocol", build: "Build", ladders: "Ladders", ladder: "Ladder", live: "Live tables", waiting: "Waiting for a table",
			unknown: "Unavailable", maintenance: "Planned maintenance", from: "From", checked: "Checked", refresh: "This page refreshes every 15 seconds.",
			stale: "The latest check failed. This is the state as of the last successful one.", failedTitle: "The status could not be read", failedWhy: "The arena or this site's connection to it is not answering. That does not by itself mean games have stopped.", again: "Try again",
		},
		{
			title: `稼働状況 · ${BRAND}`, about: `${BRAND} のアリーナが稼働中か、ラダーごとのライブ卓数と待機数、メンテナンスの予定を確認できます。`, h1: "稼働状況",
			open: "稼働中", holding: "時計を停止中", draining: "終了準備中", down: "停止中",
			openWhy: "卓が組まれ、対局は通常どおり進みます。", holdingWhy: "多くの bot が同時に接続を失ったため、再接続まですべての時計を止めています。時間切れの負けにはなりません。",
			drainingWhy: "新しい卓は始まりません。進行中の対局は最後まで続きます。", downWhy: "アリーナは応答していません。復旧後も対局とレートに影響はありません。",
			arena: "アリーナ", serverTime: "サーバー時刻", region: "リージョン", protocol: "bot プロトコル", build: "ビルド", ladders: "ラダー", ladder: "ラダー", live: "ライブの卓", waiting: "卓の待機数",
			unknown: "取得できません", maintenance: "メンテナンスの予定", from: "開始", checked: "確認", refresh: "このページは 15 秒ごとに更新されます。",
			stale: "直近の確認に失敗しました。表示は最後に成功した時点の状態です。", failedTitle: "稼働状況を読み込めませんでした", failedWhy: "アリーナ、またはこのサイトからアリーナへの接続が応答していません。対局が止まっているとは限りません。", again: "もう一度試す",
		},
	);
	const lang = $derived(page.data.lang);

	let seen: typeof data | undefined;
	let status = $state.raw<Status | null>(null);
	let readAt = $state("");
	let stale = $state(false);
	function seed(): void {
		if (data === seen) return;
		seen = data;
		status = data.status; stale = false;
		if (data.status) readAt = new Date().toISOString();
	}
	seed();
	$effect.pre(seed);

	async function check(): Promise<void> {
		try {
			status = await read(fetch, "/v1/status");
			readAt = new Date().toISOString(); stale = false;
		} catch {
			stale = true;
		}
	}
	onMount(() => {
		const tick = setInterval(() => void check(), 15_000);
		return () => clearInterval(tick);
	});

	const count = (n: number | null): string => (n === null ? text.now.unknown : integer(lang, n));
	const tone = { open: "var(--color-positive)", holding: "var(--color-series-three)", draining: "var(--color-series-three)", down: "var(--color-negative)" } as const;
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

	{#if status}
		<section class="panel state" aria-labelledby="arena-state">
			<span class="mark" style:background={tone[status.arena]} aria-hidden="true"></span>
			<div>
				<p class="caption">{text.now.arena}</p>
				<h2 id="arena-state">{text.now[status.arena]}</h2>
				<p class="secondary">{status.arena === "open" ? text.now.openWhy : status.arena === "holding" ? text.now.holdingWhy : status.arena === "draining" ? text.now.drainingWhy : text.now.downWhy}</p>
			</div>
		</section>

		{#if status.maintenance}
			<section class="panel maintenance" role="status" aria-label={text.now.maintenance}>
				<h2>{text.now.maintenance}</h2>
				{#if status.maintenance.starts_at}<p>{text.now.from} <When at={status.maintenance.starts_at} /></p>{/if}
				{#if status.maintenance.note}<p class="secondary note">{status.maintenance.note}</p>{/if}
			</section>
		{/if}

		<section>
			<h2>{text.now.ladders}</h2>
			<div class="scroll panel flush">
				<table class="table">
					<thead><tr><th scope="col">{text.now.ladder}</th><th scope="col" class="num">{text.now.live}</th><th scope="col" class="num">{text.now.waiting}</th></tr></thead>
					<tbody>
						{#each status.ladders as ladder (ladder.ladder)}
							<tr>
								<th scope="row">{ladder.ladder.toUpperCase()}</th>
								<td class={["num", ladder.live === null && "muted"]}>{count(ladder.live)}</td>
								<td class={["num", ladder.waiting === null && "muted"]}>{count(ladder.waiting)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		</section>

		<section>
			<dl class="facts panel">
				<div><dt class="caption">{text.now.serverTime}</dt><dd><When at={status.server_time} as="minute" /></dd></div>
				<div><dt class="caption">{text.now.region}</dt><dd>{status.region}</dd></div>
				<div><dt class="caption">{text.now.protocol}</dt><dd><code>{status.protocol}</code></dd></div>
				{#if status.build}<div><dt class="caption">{text.now.build}</dt><dd><code class="clip build" title={status.build}>{status.build}</code></dd></div>{/if}
			</dl>
		</section>

		<p class="caption" role="status">
			{#if stale}<b class="loss">{text.now.stale}</b> {/if}{text.now.checked} {#if readAt}<When at={readAt} as="time" />{/if}. {text.now.refresh}
		</p>
	{:else}
		<Notice title={text.now.failedTitle}>
			{text.now.failedWhy}
			{#snippet action()}<button class="button primary" type="button" onclick={() => location.reload()}>{text.now.again}</button>{/snippet}
		</Notice>
	{/if}
</div>

<style>
	.page { display: grid; gap: 20px; align-content: start }
	.page > * { max-width: 960px }
	.state { display: flex; gap: 16px; align-items: flex-start }
	.mark { width: 14px; height: 14px; border-radius: 50%; margin-top: 30px; flex: none }
	.maintenance { border-color: var(--color-outline) }
	.note { white-space: pre-line }
	section > h2 { margin-bottom: 12px }
	.flush { padding: 0; overflow: hidden }
	tbody th { font: var(--font-data); text-align: left; padding: 6px 12px; border-bottom: 1px solid var(--color-divider) }
	tbody tr:last-child :is(th, td) { border-bottom: 0 }
	.facts { display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 16px }
	dd { font: var(--font-data); margin: 2px 0 0; min-width: 0 }
	.build { display: block; max-width: 28ch }
</style>
