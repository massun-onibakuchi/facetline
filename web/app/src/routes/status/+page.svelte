<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { onMount } from "svelte";
	import { invalidate } from "$app/navigation";
	import { integer } from "#lib/format.ts";
	import { page } from "$app/state";
	import { words } from "#lib/text.ts";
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
			outage: "The arena service is unavailable. Live table and queue counts cannot be checked.", unreachable: "Status unknown", unreachableWhy: "The status request was rejected.", again: "Try again",
		},
		{
			title: `稼働状況 · ${BRAND}`, about: `${BRAND} の稼働状況、部門ごとの進行中の対局数と待機数、メンテナンス予定`, h1: "稼働状況",
			open: "稼働中", holding: "時計を停止中", draining: "終了準備中", down: "停止中",
			openWhy: "卓が組まれ、対局は通常どおり進みます。", holdingWhy: "多くの bot が同時に接続を失ったため、再接続まですべての時計を止めています。時間切れの負けにはなりません。",
			drainingWhy: "新しい対局は始まりません。進行中の対局は最後まで続きます。", downWhy: "対局サーバーが応答していません。復旧後も対局とレートに影響はありません。",
			arena: "対局サーバー", serverTime: "サーバー時刻", region: "リージョン", protocol: "bot プロトコル", build: "ビルド", ladders: "部門", ladder: "部門", live: "進行中の対局", waiting: "卓の待機数",
			unknown: "取得できません", maintenance: "メンテナンスの予定", from: "開始", checked: "確認", refresh: "このページは 15 秒ごとに更新されます。",
			outage: "対局サーバーに接続できません。進行中の対局数と待機数は現在確認できません。", unreachable: "稼働状況は不明です", unreachableWhy: "稼働状況の確認リクエストが拒否されました。", again: "もう一度試す",
		},
	);
	const lang = $derived(page.data.lang);

	const status = $derived(data.status);
	const arena = $derived(data.arena);
	const check = () => invalidate("app:status");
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

	<section class="panel state" aria-labelledby="arena-state" aria-live="polite">
		<span class="mark" style:background={arena === "unreachable" ? "var(--color-series-three)" : tone[arena]} aria-hidden="true"></span>
		<div>
			<p class="caption">{text.now.arena}</p>
			<h2 id="arena-state">{text.now[arena]}</h2>
			<p class="secondary">{!status && arena === "down" ? text.now.outage : text.now[`${arena}Why`]}</p>
		</div>
	</section>

	{#if status}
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
	{:else}
		<div><button class="button primary" type="button" onclick={check}>{text.now.again}</button></div>
	{/if}
	<p class="caption">{text.now.checked} <When at={data.checked} as="time" />. {text.now.refresh}</p>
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
