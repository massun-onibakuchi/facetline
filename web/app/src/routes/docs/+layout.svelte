<script lang="ts">
	import type { Snippet } from "svelte";
	import { tick } from "svelte";
	import { page } from "$app/state";
	import { docs } from "#lib/docs/pages.ts";
	import { words } from "#lib/text.ts";

	let { children }: { children: Snippet } = $props();
	const text = words(
		{ nav: "Documentation", onPage: "On this page", menu: "Documentation menu", contracts: "Contract files" },
		{ nav: "ドキュメント", onPage: "このページの内容", menu: "ドキュメントのメニュー", contracts: "契約ファイル" },
	);
	const lang = $derived(page.data.lang);
	const current = $derived(page.url.pathname.replace(/^\/docs\/?/, "").replace(/\/$/, ""));
	let menu = $state(false);
	let headings = $state<{ id: string; title: string }[]>([]);
	$effect(() => {
		void current;
		void lang;
		void tick().then(() => {
			headings = [...document.querySelectorAll<HTMLElement>("#doc h2[id], #doc section[id] > h2")]
				.map((h) => ({ id: h.closest("section")?.id ?? h.id, title: (h.textContent ?? "").replace(/#$/, "").trim() }))
				.filter((h) => h.id);
		});
	});
</script>

<div class="page docs">
	<aside>
		<button type="button" class="button menu" aria-expanded={menu} aria-controls="docs-nav" onclick={() => (menu = !menu)}>{text.now.menu}</button>
		<div id="docs-nav" class={["navs", menu && "shown"]}>
			<nav aria-label={text.now.nav}>
				<ul>
					{#each docs as doc (doc.slug)}
						<li>
							<a href={doc.slug ? `/docs/${doc.slug}` : "/docs"} onclick={() => (menu = false)} aria-current={doc.slug === current ? "page" : undefined}>{doc.title[lang]}</a>
							{#if doc.slug === current && headings.length}
								<ul class="toc" aria-label={text.now.onPage}>
									{#each headings as h (h.id)}<li><a href="#{h.id}">{h.title}</a></li>{/each}
								</ul>
							{/if}
						</li>
					{/each}
				</ul>
			</nav>
			<p class="caption files">
				{text.now.contracts}:
				<a class="link" href="/contracts/openapi.yaml" rel="external">openapi.yaml</a>,
				<a class="link" href="/contracts/bot-protocol.schema.yaml" rel="external">bot-protocol.schema.yaml</a>,
				<a class="link" href="/contracts/bot-wire.layout.yaml" rel="external">bot-wire.layout.yaml</a>
			</p>
		</div>
	</aside>
	<div id="doc" class="doc">{@render children()}</div>
</div>

<style>
	.docs { display: grid; grid-template-columns: 260px minmax(0, 1fr); gap: 48px; align-items: start }
	aside { position: sticky; top: 16px; max-height: calc(100dvh - 32px); overflow-y: auto }
	.menu { display: none; width: 100%; justify-content: space-between }
	.menu::after { content: "▾" }
	nav ul { display: grid; gap: 2px }
	nav > ul > li > a { display: flex; align-items: center; min-height: 40px; padding: 0 12px; border-radius: var(--radius-md); color: var(--color-secondary); font: var(--font-label) }
	nav > ul > li > a:hover { background: var(--color-hover); color: var(--color-text) }
	nav a[aria-current="page"] { background: var(--color-raised); color: var(--color-text); box-shadow: inset 3px 0 0 var(--color-primary) }
	.toc { margin: 2px 0 8px 12px; padding-left: 12px; border-left: 1px solid var(--color-divider) }
	.toc a { display: block; padding: 6px 8px; color: var(--color-muted); font: var(--font-caption); border-radius: var(--radius-sm) }
	.toc a:hover { color: var(--color-text) }
	.files { margin-top: 16px; padding: 0 12px; line-height: 1.7 }
	.doc { max-width: 820px; min-width: 0 }
	@media (max-width: 899px) {
		.docs { grid-template-columns: minmax(0, 1fr); gap: 16px }
		aside { position: static; max-height: none }
		.menu { display: flex }
		.navs { display: none; margin-top: 8px }
		.navs.shown { display: block }
	}
</style>
