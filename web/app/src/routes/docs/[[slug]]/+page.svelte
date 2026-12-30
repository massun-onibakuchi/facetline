<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import type { PageData } from "./$types";

	let { data }: { data: PageData } = $props();
</script>

<svelte:head>
	<title>{data.title} · {BRAND}</title>
	<meta name="description" content={data.summary} />
	<meta property="og:title" content="{data.title} · {BRAND}" />
	<meta property="og:description" content={data.summary} />
	<meta property="og:type" content="article" />
</svelte:head>

<article class="article">
	<h1>{data.title}</h1>
	<p class="lead secondary">{data.summary}</p>
	<data.Page facts={data.facts} />
</article>

<style>
	.article { display: grid; gap: 20px }
	.lead { font-size: 18px; line-height: 1.5; max-width: 64ch }
	/* Prose and tables of the pages, which they share. */
	.article :global(p), .article :global(li) { max-width: 68ch; overflow-wrap: anywhere }
	.article :global(.section > p), .article :global(.section > ul), .article :global(.section > ol) { color: var(--color-secondary) }
	.article :global(.section > ul) { display: grid; gap: 8px; padding-left: 20px; list-style: disc }
	.article :global(.section > ol) { display: grid; gap: 8px; padding-left: 22px; list-style: decimal }
	.article :global(code) { font: 500 .9em/1.4 ui-monospace, "SF Mono", Menlo, Consolas, monospace; background: var(--color-raised); padding: 1px 5px; border-radius: var(--radius-sm); color: var(--color-text); overflow-wrap: anywhere }
	.article :global(pre code) { background: none; padding: 0 }
	.article :global(.section) { padding-top: 12px }
	.article :global(.section > h2) { margin-top: 12px }
	.article :global(.scroll > .table) { min-width: 620px }
	.article :global(.table td), .article :global(.table th) { vertical-align: top }
	.article :global(.table td) { height: auto; padding-block: 10px }
	.article :global(.note) { background: var(--color-surface); border: 1px solid var(--color-divider); border-left: 3px solid var(--color-primary); border-radius: var(--radius-md); padding: 12px 16px; color: var(--color-secondary) }
	.article :global(.draft) { background: var(--color-surface); border: 1px solid var(--color-outline); border-radius: var(--radius-md); padding: 12px 16px }
</style>
