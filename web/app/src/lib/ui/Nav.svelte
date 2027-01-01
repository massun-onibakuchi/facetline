<script lang="ts">
	import { onMount } from "svelte";
	import { preloadCode, preloadData, refreshAll } from "$app/navigation";
	import { navigating, page } from "$app/state";
	import { account, signIn } from "#lib/account.svelte.ts";
	import { BRAND, MARK } from "#lib/brand.ts";
	import { words } from "#lib/text.ts";

	const text = words(
		{ main: "Main", arena: "Arena", standings: "Standings", replays: "Replays", docs: "Docs", signIn: "Sign in", mine: "My bots", guide: "Enter a bot", language: "Language", staff: "Staff" },
		{ main: "メイン", arena: "対局一覧", standings: "ランキング", replays: "リプレイ", docs: "ドキュメント", signIn: "サインイン", mine: "My bot", guide: "bot を参加させる", language: "言語", staff: "運営" },
	);
	const path = $derived(page.url.pathname);
	/** A page belongs to the section a reader comes from: a bot to the standings, a finished game to the replays. */
	const section = $derived(
		path === "/arena" ? "arena" : /^\/(standings|bots|owners)/.test(path) ? "standings" : /^\/replays/.test(path) ? "replays"
			: path.startsWith("/games/") ? (page.data.live ? "arena" : "replays") : path.startsWith("/docs") ? "docs" : "",
	);
	const links = $derived([["arena", "/arena"], ["standings", "/standings/2p"], ["replays", "/replays"], ["docs", "/docs"]] as const);
	const home = $derived(path === "/");
	const staff = $derived(account.me?.role === "staff" || account.me?.role === "admin");

	/**
	 * Reads the sections ahead, and the code of the pages their lists lead to, so that a tap opens them at once. It
	 * waits for the page the reader came for and asks for one page at a time: a slow line has room for no more.
	 */
	onMount(() => {
		const line = (navigator as { connection?: { saveData?: boolean; effectiveType?: string } }).connection;
		if (line?.saveData || line?.effectiveType?.endsWith("2g")) return;
		let gone = false;
		const ahead = async (): Promise<void> => {
			for (const [name, href] of links) {
				while (navigating.to) await new Promise((done) => setTimeout(done, 50));
				if (gone) return;
				if (name !== section) await preloadData(href).catch(() => {});
			}
			for (const route of ["/games/[id]", "/bots/[id]"] as const) if (!gone) await preloadCode(route).catch(() => {});
		};
		if (document.readyState === "complete") void ahead();
		else addEventListener("load", ahead, { once: true });
		return () => { gone = true; removeEventListener("load", ahead); };
	});

	function speak(lang: string) {
		document.cookie = `lang=${lang}; path=/; max-age=31536000; samesite=lax`;
		document.documentElement.lang = lang;
		void refreshAll();
	}
</script>

<header class={[home && "wide"]}>
	<div class="bar">
		<a class="home" href="/" aria-label={BRAND} aria-current={home ? "page" : undefined}>
			<svg viewBox="0 0 42 36" width="35" height="30" aria-hidden="true"><path d={MARK} fill="var(--color-primary)" fill-rule="evenodd" /></svg>
			<span>{BRAND}</span>
		</a>
		<nav aria-label={text.now.main}>
			{#each links as [name, href] (name)}
				<a {href} aria-current={section === name ? "page" : undefined}>{text.now[name]}</a>
			{/each}
		</nav>
		<label class="language">
			<span class="sr">{text.now.language}</span>
			<select value={page.data.lang} onchange={(e) => speak(e.currentTarget.value)}>
				<option value="en">EN</option>
				<option value="ja">日本語</option>
			</select>
		</label>
		{#if account.me}
			{#if staff}<a class="button quiet" href="/admin">{text.now.staff}</a>{/if}
			<a class="button" href="/me" aria-current={path.startsWith("/me") ? "page" : undefined}>{text.now.mine}</a>
		{:else}
			{#if home}
				<a class="button guide" href="/docs">{text.now.guide}</a>
			{:else}
				<a class="button" href={signIn(path)} rel="external">{text.now.signIn}</a>
			{/if}
		{/if}
	</div>
</header>

<style>
	header { border-bottom: 1px solid var(--color-divider); background: var(--color-background) }
	.bar { display: flex; align-items: center; gap: 12px; min-height: var(--space-header); max-width: 1680px; margin: 0 auto; padding: 0 var(--gutter) }
	.home { display: flex; align-items: center; gap: 10px; font: 700 22px/1.2 var(--sans); letter-spacing: -0.02em; margin-right: 24px; min-height: 44px }
	nav { display: flex; align-self: stretch; gap: 8px; margin-right: auto }
	nav a { display: flex; align-items: center; padding: 3px 14px 0; border-bottom: 3px solid transparent; font: var(--font-label); color: var(--color-secondary) }
	nav a:hover { color: var(--color-text) }
	nav [aria-current] { border-bottom-color: var(--color-primary); color: var(--color-text) }
	select { min-height: 44px; background: var(--color-background); border: 0; font: var(--font-label); color: var(--color-secondary); padding: 0 4px }
	.button { min-height: 36px }
	.wide .bar { min-height: var(--space-landing-header); width: 88%; max-width: 1320px; padding: 0 }
	.guide { min-height: 44px }
	@media (max-width: 767px) {
		.wide .bar { width: 100%; padding: 4px var(--gutter) 0 }
		.bar { flex-wrap: wrap; gap: 0 8px; padding-top: 4px }
		.home { margin-right: auto }
		.home span { font-size: 19px }
		.button { padding: 0 12px }
		nav { order: 9; width: calc(100% + 2 * var(--gutter)); margin: 0 calc(-1 * var(--gutter)); gap: 0; min-height: 44px }
		nav a { flex: 1 1 auto; justify-content: center; padding-inline: 4px; font-size: 14px; white-space: nowrap }
	}
</style>
