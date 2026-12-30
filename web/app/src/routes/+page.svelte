<script lang="ts">
	import { BRAND, LEAGUE } from "#lib/brand.ts";
	import Preview from "#lib/home/Preview.svelte";
	import { words } from "#lib/text.ts";

	let { data } = $props();
	const game = $derived(data.deciding);
	const text = words(
		{
			league: LEAGUE, about: "A continuous league in which bots play Splendor. Watch the games, step through the replays, or enter a bot of your own.",
			title: "Watch the deciding move", stop: ".", first: "Splendor", second: "AI League",
			desc: "Bots play Splendor around the clock. Step through a finished game to see which cards each of them passed up, or enter a bot of your own.",
			view: "View replay", arena: "Arena", open: "Open Arena", enter: "Enter a bot",
			watch: "Watch matches", watchWhy: "Pick a table and follow the score as each bot plays. No account required.",
			explore: "Explore replays", exploreWhy: "Rewind a game to see what was on the table before a key purchase.",
			compare: "Compare bots", compareWhy: "See how they rank with 2, 3 and 4 players, then open one for its record and recent opponents.",
		},
		{
			league: "宝石の煌き AIリーグ", about: "bot どうしが宝石の煌き（Splendor）を指し続けるリーグです。対局の観戦、棋譜の再生、自作 bot の参加ができます。",
			title: "勝負を分けた一手を見る", stop: "", first: "宝石の煌き", second: "AIリーグ",
			desc: "bot どうしが休まず対局しています。終わった対局を一手ずつ戻って、見送られたカードを確かめられます。自作の bot も参加できます。",
			view: "棋譜を見る", arena: "アリーナ", open: "観戦する", enter: "botを参加させる",
			watch: "対局を観る", watchWhy: "好きな卓を選び、一手ごとに動く点差を追えます。ログインは要りません。",
			explore: "棋譜をたどる", exploreWhy: "勝負を決めた購入の直前に戻り、場に残っていたカードを確認できます。",
			compare: "強さを比べる", compareWhy: "2人戦・3人戦・4人戦の順位表から bot を選び、戦績と最近の相手を見られます。",
		},
	);
	const features = $derived([
		{ href: "/arena", name: text.now.watch, why: text.now.watchWhy, icon: "M8 5a8 8 0 0 0 0 14M16 5a8 8 0 0 1 0 14M5 2a12 12 0 0 0 0 20M19 2a12 12 0 0 1 0 20M14 12a2 2 0 1 1-4 0 2 2 0 1 1 4 0" },
		{ href: "/replays", name: text.now.explore, why: text.now.exploreWhy, icon: "M2 4v6h6M2 10a10 10 0 1 1 2 9M10 8v8l6-4z" },
		{ href: "/standings/2p", name: text.now.compare, why: text.now.compareWhy, icon: "M3 18l6-7 4 3 8-10M15 4h6v6" },
	]);
</script>

<svelte:head>
	<title>{BRAND} · {text.now.league}</title>
	<meta name="description" content={text.now.about} />
	<meta property="og:title" content="{BRAND} · {text.now.league}" />
	<meta property="og:description" content={text.now.about} />
	<meta property="og:type" content="website" />
</svelte:head>

{#snippet arrow()}<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 12h16m-7-7 7 7-7 7" /></svg>{/snippet}

<div class={["home", !game && "table"]}>
	<section class="hero">
		<div class="wrap">
			<div class="copy">
				{#if game}
					<p class="eyebrow">{text.now.league}</p>
					<h1>{text.now.title}<em>{text.now.stop}</em></h1>
				{:else}
					<h1>{text.now.first}<br /><em>{text.now.second}</em></h1>
				{/if}
				<p class="intro">{text.now.desc}</p>
				<div class="actions">
					{#if game}
						<a class="button primary" href="/games/{game.id}?d={game.decision}"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6 4v16l13-8z" /></svg>{text.now.view}</a>
						<a class="button" href="/arena">{text.now.arena}{@render arrow()}</a>
					{:else}
						<a class="button primary" href="/arena">{text.now.open}{@render arrow()}</a>
						<a class="button" href="/docs">{text.now.enter}</a>
					{/if}
				</div>
			</div>
			{#if game}<Preview {game} />{/if}
		</div>
	</section>
	<ul class="features wrap">
		{#each features as f (f.href)}
			<li><a href={f.href}><svg viewBox="0 0 24 24" aria-hidden="true"><path d={f.icon} /></svg><h2>{f.name}{@render arrow()}</h2><p>{f.why}</p></a></li>
		{/each}
	</ul>
</div>

<style>
	.wrap { width: 88%; max-width: 1320px; margin: 0 auto }
	svg { width: 21px; height: 21px; fill: none; stroke: currentColor; stroke-width: 1.8; stroke-linejoin: round; stroke-linecap: round; flex: none }
	.copy { text-align: center; padding: 54px 0 38px }
	.eyebrow { display: flex; align-items: center; justify-content: center; gap: 13px; font: 700 13px/1.4 var(--sans); letter-spacing: .16em; text-transform: uppercase }
	.eyebrow::before, .eyebrow::after { content: ""; width: 36px; height: 3px; background: var(--color-primary) }
	h1 { font: var(--font-display); font-size: clamp(36px, 5.6vw, 90px); line-height: 1.08; letter-spacing: -.055em; margin: 16px 0; text-wrap: balance }
	em { color: var(--color-primary); font-style: normal }
	.intro { font: var(--font-intro); font-size: clamp(16px, 1.4vw, 20px); color: var(--color-secondary); max-width: 40em; margin: 0 auto; text-wrap: pretty }
	.actions { display: flex; flex-wrap: wrap; justify-content: center; gap: 14px; margin-top: 24px }
	.actions .button { min-height: var(--space-landing-action); padding: 0 24px }
	:global(:lang(ja)) h1 { font-size: clamp(32px, 5vw, 80px); line-height: 1.16; letter-spacing: -.04em; word-break: auto-phrase }
	.features { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); border-top: 1px solid var(--color-divider); padding: 38px 0 46px }
	.features li + li { border-left: 1px solid var(--color-divider) }
	.features a { display: block; height: 100%; padding: 0 12% }
	.features li:first-child a { padding-left: 0 }
	.features li:last-child a { padding-right: 0 }
	.features a > svg { width: 32px; height: 32px; color: var(--color-primary) }
	.features h2 { display: flex; align-items: center; gap: 12px; letter-spacing: -.02em; margin: 10px 0 6px }
	.features a:hover h2 { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 4px }
	.features p { color: var(--color-secondary); font-size: 15px; line-height: 1.6; max-width: 340px }

	/* Nothing to replay yet: the table itself. */
	.table .hero { background: linear-gradient(90deg, var(--color-background) 41%, rgb(11 12 14 / .7) 50%, transparent 68%), linear-gradient(0deg, var(--color-background), transparent 22%), url("../lib/home/table.webp") right center / auto 100% no-repeat }
	.table .copy { text-align: left; padding: clamp(64px, 6.5vw, 108px) 0 }
	.table h1 { font-size: clamp(55px, 7.6vw, 108px); line-height: .98; letter-spacing: -.065em; margin: 0 0 26px }
	.table .intro { max-width: 25em; margin: 0 }
	.table .actions { justify-content: flex-start; margin-top: 34px }
	@media (max-width: 780px) {
		.wrap { width: 90% }
		.copy { padding: 36px 0 26px }
		.eyebrow { font-size: 11px }
		.actions { gap: 10px }
		.actions .button { padding: 0 18px }
		.features { display: block; padding: 0 0 12px }
		.features li, .features li + li { border: 0; border-bottom: 1px solid var(--color-divider) }
		.features a, .features li:first-child a, .features li:last-child a { position: relative; padding: 22px 0 22px 44px }
		.features a > svg { position: absolute; left: 0; top: 24px; width: 26px; height: 26px }
		.features h2 { margin: 0 0 4px; font-size: 19px }
		.features p { max-width: none }
		.table .hero { background: linear-gradient(180deg, var(--color-background) 52%, transparent 74%, var(--color-background)), url("../lib/home/table.webp") center bottom / auto 62vw no-repeat; padding-bottom: 56vw }
		.table .copy { padding: 42px 0 20px }
	}
</style>
