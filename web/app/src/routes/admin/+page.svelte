<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { page } from "$app/state";
	import Resolve from "#lib/admin/Resolve.svelte";
	import Who from "#lib/admin/Who.svelte";
	import { terms } from "#lib/account/sanctions.ts";
	import { decimal } from "#lib/format.ts";
	import { words } from "#lib/text.ts";
	import Code from "#lib/ui/Code.svelte";
	import When from "#lib/ui/When.svelte";
	import type { PageData } from "./$types";

	let { data }: { data: PageData } = $props();
	const lang = $derived(page.data.lang);
	const text = words(
		{
			title: "Queue",
			intro: "Everything that waits for a decision, oldest work first within each list. A decision closes the item; the audit log keeps what was decided.",
			flags: "Flags",
			flagsWhy: "Raised by the checks of the rating runs. A flag alone never sanctions anybody.",
			reports: "Reports",
			listing: "Listing reviews",
			listingWhy: "Bots whose results against house bots contradict their official rating stay off the standings until staff decide.",
			appeals: "Appeals",
			empty: "Nothing waits here.",
			score: "Score",
			evidence: "Evidence",
			what: "evidence",
			houseZ: "Against house bots (z)",
			opened: "Opened",
			submitted: "Submitted",
			by: "By",
			about: "About",
			sanction: "Sanction",
			kinds: {
				pair_residual: "A pair does better together than their ratings say",
				house_residual: "Results against house bots do not fit the rating",
				strength_swing: "Strength swings up and down",
				shared_origin: "Bots share an origin",
				coplay_placement: "Places differ when they sit together",
				revalidations: "Many revalidations",
			},
			targets: { bot: "Bot", game: "Game", account: "Account" },
			from: "from",
			until: "until",
			noEnd: "no end",
			bot: "Bot",
			other: "Other bot",
			account: "Account",
		},
		{
			title: "キュー",
			intro: "判断を待つものの一覧です。判断すると項目は閉じ、決定の内容は監査ログに残ります。",
			flags: "フラグ",
			flagsWhy: "レーティング計算の検査が立てたものです。フラグだけで処分することはありません。",
			reports: "通報",
			listing: "掲載の確認",
			listingWhy: "ハウス bot 相手の成績が公式レートと食い違う bot は、運営が判断するまで Ranking に載りません。",
			appeals: "異議申し立て",
			empty: "待っているものはありません。",
			score: "スコア",
			evidence: "根拠",
			what: "根拠",
			houseZ: "ハウス bot 相手 (z)",
			opened: "開始",
			submitted: "提出",
			by: "通報者",
			about: "対象",
			sanction: "処分",
			kinds: {
				pair_residual: "二者のとき、レートの予測より成績が良い",
				house_residual: "ハウス bot 相手の成績がレートと合わない",
				strength_swing: "強さが急落と回復を繰り返している",
				shared_origin: "bot の出どころが共通している",
				coplay_placement: "同卓のときだけ順位が違う",
				revalidations: "再検証が多い",
			},
			targets: { bot: "bot", game: "対局", account: "アカウント" },
			from: "開始",
			until: "終了",
			noEnd: "期限なし",
			bot: "bot",
			other: "相手の bot",
			account: "アカウント",
		},
	);
	const queue = $derived(data.queue);
	const cases = $derived(data.cases);
	const target = (t: { kind: "bot" | "game" | "account"; id: number }) => (t.kind === "account" ? `/admin/accounts?account=${t.id}` : t.kind === "bot" ? `/bots/${t.id}` : `/games/${t.id}`);
</script>

<svelte:head><title>{text.now.title} · {BRAND} staff</title></svelte:head>

<h1>{text.now.title}</h1>
<p class="secondary intro">{text.now.intro}</p>

<div class="stack">
	<section aria-labelledby="flags-title">
		<h2 id="flags-title">{text.now.flags} <span class="count num">{queue.flags.length}</span></h2>
		<p class="caption">{text.now.flagsWhy}</p>
		{#each queue.flags as flag (flag.id)}
			<article class="panel item">
				<div class="head">
					<strong>{text.now.kinds[flag.kind]}</strong>
					{#if flag.ladder}<span class="badge">{flag.ladder.toUpperCase()}</span>{/if}
					<span class="caption">{text.now.score} <span class="num">{decimal(lang, flag.score, 2)}</span> · <When at={flag.created_at} /> · #{flag.id}</span>
				</div>
				<dl class="facts">
					{#if flag.bot}<div><dt>{text.now.bot}</dt><dd><Who bot={flag.bot} /></dd></div>{/if}
					{#if flag.other_bot}<div><dt>{text.now.other}</dt><dd><Who bot={flag.other_bot} /></dd></div>{/if}
					{#if flag.account}<div><dt>{text.now.account}</dt><dd><Who owner={flag.account} /></dd></div>{/if}
				</dl>
				<details>
					<summary>{text.now.evidence}</summary>
					<Code code={JSON.stringify(flag.evidence, null, 2)} what={text.now.what} json height={240} />
				</details>
				<Resolve kind="flag" id={flag.id} {cases} />
			</article>
		{:else}
			<p class="caption">{text.now.empty}</p>
		{/each}
	</section>

	<section aria-labelledby="reports-title">
		<h2 id="reports-title">{text.now.reports} <span class="count num">{queue.reports.length}</span></h2>
		{#each queue.reports as report (report.id)}
			<article class="panel item">
				<div class="head">
					<strong>{terms.now.category[report.category as keyof typeof terms.now.category] ?? report.category}</strong>
					<span class="caption"><When at={report.created_at} /> · #{report.id}</span>
				</div>
				<dl class="facts">
					<div><dt>{text.now.by}</dt><dd><Who owner={report.reporter} /></dd></div>
					<div><dt>{text.now.about}</dt><dd><a class="link" href={target(report.target)}>{text.now.targets[report.target.kind]} #{report.target.id}</a></dd></div>
				</dl>
				<p class="body">{report.body}</p>
				<Resolve kind="report" id={report.id} {cases} />
			</article>
		{:else}
			<p class="caption">{text.now.empty}</p>
		{/each}
	</section>

	<section aria-labelledby="listing-title">
		<h2 id="listing-title">{text.now.listing} <span class="count num">{queue.listing_reviews.length}</span></h2>
		<p class="caption">{text.now.listingWhy}</p>
		{#each queue.listing_reviews as review (review.id)}
			<article class="panel item">
				<div class="head">
					<Who bot={review.bot} />
					<span class="caption">{text.now.houseZ} <span class="num">{decimal(lang, review.house_z, 2)}</span> · {text.now.opened} <When at={review.opened_at} /> · #{review.id}</span>
				</div>
				<Resolve kind="listing-review" id={review.id} {cases} />
			</article>
		{:else}
			<p class="caption">{text.now.empty}</p>
		{/each}
	</section>

	<section aria-labelledby="appeals-title">
		<h2 id="appeals-title">{text.now.appeals} <span class="count num">{queue.appeals.length}</span></h2>
		{#each queue.appeals as appeal (appeal.id)}
			<article class="panel item">
				<div class="head">
					<Who owner={appeal.account} />
					<span class="caption">{text.now.submitted} <When at={appeal.submitted_at} /> · #{appeal.id}</span>
				</div>
				<dl class="facts">
					<div>
						<dt>{text.now.sanction}</dt>
						<dd>
							{terms.now.level[appeal.sanction.level]} · {terms.now.category[appeal.sanction.category as keyof typeof terms.now.category] ?? appeal.sanction.category}
							<span class="caption">{text.now.from} <When at={appeal.sanction.starts_at} />, {appeal.sanction.ends_at ? text.now.until : text.now.noEnd}{#if appeal.sanction.ends_at} <When at={appeal.sanction.ends_at} />{/if}</span>
						</dd>
					</div>
				</dl>
				<p class="body">{appeal.body}</p>
				<Resolve kind="appeal" id={appeal.id} {cases} />
			</article>
		{:else}
			<p class="caption">{text.now.empty}</p>
		{/each}
	</section>
</div>

<style>
	.intro { max-width: 70ch; margin: 8px 0 20px }
	.stack { display: grid; gap: 32px }
	section { display: grid; gap: 12px; align-content: start }
	.count { color: var(--color-muted); font: var(--font-label) }
	.item { display: grid; gap: 12px }
	.head { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 16px }
	.facts { display: grid; gap: 6px }
	.facts div { display: flex; flex-wrap: wrap; gap: 4px 16px }
	.facts dt { color: var(--color-muted); min-width: 110px }
	.body { white-space: pre-wrap; overflow-wrap: anywhere; background: var(--color-background); border: 1px solid var(--color-divider); border-radius: var(--radius-md); padding: 10px 12px }
	summary { cursor: pointer; min-height: 32px; color: var(--color-secondary) }
	details { display: grid; gap: 8px }
</style>
