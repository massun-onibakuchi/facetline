<script lang="ts">
	import { refreshAll } from "$app/navigation";
	import { page } from "$app/state";
	import Icon from "./Icon.svelte";
	import { account, signIn } from "#lib/account.svelte.ts";
	import { BRAND, MARK } from "#lib/brand.ts";
	import { words } from "#lib/text.ts";

	const text = words(
		{ main: "Main", arena: "Arena", standings: "Standings", replays: "Replays", docs: "Docs", signIn: "Sign in", mine: "My bots", language: "Language", staff: "Staff" },
		{ main: "メイン", arena: "対局一覧", standings: "ランキング", replays: "リプレイ", docs: "ドキュメント", signIn: "サインイン", mine: "My bot", language: "言語", staff: "運営" },
	);
	const path = $derived(page.url.pathname);
	/** A page belongs to the section a reader comes from: a bot to the standings, a finished game to the replays. */
	const section = $derived(
		path === "/arena" ? "arena" : /^\/(standings|bots|owners)/.test(path) ? "standings" : /^\/replays/.test(path) ? "replays"
			: path.startsWith("/games/") ? (page.data.live ? "arena" : "replays") : path.startsWith("/docs") ? "docs" : "",
	);
	const links = [["arena", "/arena"], ["standings", "/standings/2p"], ["replays", "/replays"], ["docs", "/docs"]] as const;
	const home = $derived(path === "/");
	const staff = $derived(account.me?.role === "staff" || account.me?.role === "admin");

	function speak(lang: string) {
		document.cookie = `lang=${lang}; path=/; max-age=31536000; samesite=lax`;
		document.documentElement.lang = lang;
		void refreshAll();
	}
</script>

<header>
	<div class="bar">
		<a class="home" href="/" aria-label={BRAND} aria-current={home ? "page" : undefined}>
			<svg viewBox="0 0 42 36" width="35" height="30" aria-hidden="true"><path d={MARK} fill="var(--color-primary)" fill-rule="evenodd" /></svg>
			<span>{BRAND}</span>
		</a>
		<nav aria-label={text.now.main}>
			{#each links as [name, href] (name)}
				<a {href} aria-current={section === name ? "page" : undefined}><Icon {name} />{text.now[name]}</a>
			{/each}
		</nav>
		<label class="language">
			<Icon name="globe" /><span class="sr">{text.now.language}</span>
			<select value={page.data.lang} onchange={(e) => speak(e.currentTarget.value)}>
				<option value="en">EN</option>
				<option value="ja">日本語</option>
			</select>
		</label>
		{#if account.me}
			{#if staff}<a class="button quiet" href="/admin">{text.now.staff}</a>{/if}
			<a class="button" href="/me" aria-current={path.startsWith("/me") ? "page" : undefined}>{text.now.mine}</a>
		{:else}
			<a class="button" href={signIn(path)} rel="external">{text.now.signIn}</a>
		{/if}
	</div>
</header>

<style>
	header { border-bottom: 1px solid var(--color-divider); background: var(--color-background) }
	.bar { display: flex; align-items: center; gap: 12px; min-height: var(--space-header); max-width: var(--frame); margin: 0 auto; padding: 0 var(--gutter) }
	.home { display: flex; align-items: center; gap: 10px; font: 700 22px/1.2 var(--sans); letter-spacing: -0.02em; margin-right: 24px; min-height: 44px }
	nav { display: flex; align-self: stretch; gap: 8px; margin-right: auto }
	nav a { display: flex; gap: 8px; align-items: center; padding: 3px 14px 0; border-bottom: 3px solid transparent; font: var(--font-label); color: var(--color-secondary) }
	nav a:hover { color: var(--color-text) }
	nav [aria-current] { border-bottom-color: var(--color-primary); color: var(--color-primary) }
	select { min-height: 44px; background: var(--color-background); border: 0; font: var(--font-label); color: var(--color-secondary); padding: 0 4px }
	.button { min-height: 36px }
	.language { display: inline-flex; align-items: center; color: var(--color-muted) }
	@media (max-width: 960px) {
		nav :global(svg), .language :global(svg) { display: none }
		nav a { padding-inline: 7px }
		.home { margin-right: 0 }
	}
	@media (max-width: 800px) {
		.bar { flex-wrap: wrap; gap: 0 8px; padding-top: 4px }
		.home { margin-right: auto }
		.home span { font-size: 19px }
		.button { padding: 0 12px }
		nav { order: 9; width: calc(100% + 2 * var(--gutter)); margin: 0 calc(-1 * var(--gutter)); gap: 0; min-height: 44px }
		nav a { flex: 1 1 auto; justify-content: center; padding-inline: 4px; font-size: 14px; white-space: nowrap }
	}
	@media (max-width: 420px) {
		.bar { gap: 0 4px }
		.home { gap: 4px }
		.home svg { width: 26px }
		.button { padding-inline: 7px; font-size: 14px }
		select { padding: 0; font-size: 14px }
		.bar:has(a[href="/admin"]) .home span { display: none }
	}
</style>
