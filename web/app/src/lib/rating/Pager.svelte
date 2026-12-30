<script lang="ts">
	import { page } from "$app/state";
	import { integer } from "#lib/format.ts";
	import { words } from "#lib/text.ts";

	/**
	 * Page links for a list the API serves by cursor: each page is addressed by the cursors that led to it,
	 * so that going back is as possible as going on.
	 */
	let { total, size, trail, next, href, label }: {
		total: number;
		size: number;
		trail: string[];
		next: string | null;
		href: (trail: string[]) => string;
		label: string;
	} = $props();

	const text = words(
		{ range: (from: string, to: string, all: string) => `${from}–${to} of ${all}`, previous: "Previous page", next: "Next page", first: "First page", at: (n: string, of: string) => `Page ${n} of ${of}` },
		{ range: (from: string, to: string, all: string) => `${all}件中 ${from}–${to}件`, previous: "前のページ", next: "次のページ", first: "最初のページ", at: (n: string, of: string) => `${of}ページ中 ${n}ページ` },
	);
	const lang = $derived(page.data.lang);
	const from = $derived(trail.length * size + 1);
	const to = $derived(Math.min(total, from + size - 1));
	const pages = $derived(Math.max(1, Math.ceil(total / size)));
</script>

{#if total > 0}
	<nav class="pager" aria-label={label} data-sveltekit-reset="false">
		<span class="range num">{text.now.range(integer(lang, from), integer(lang, to), integer(lang, total))}</span>
		{#if pages > 1}
			<span class="links">
				{#if trail.length}
					<a class="button" href={href([])} aria-label={text.now.first}>«</a>
					<a class="button" href={href(trail.slice(0, -1))} aria-label={text.now.previous} rel="prev">‹</a>
				{/if}
				<span class="at num" aria-label={text.now.at(integer(lang, trail.length + 1), integer(lang, pages))}>{integer(lang, trail.length + 1)} / {integer(lang, pages)}</span>
				{#if next}<a class="button" href={href([...trail, next])} aria-label={text.now.next} rel="next">›</a>{/if}
			</span>
		{/if}
	</nav>
{/if}

<style>
	.pager { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 8px 16px; padding-top: 16px }
	.range { color: var(--color-secondary); font: var(--font-data) }
	.links { display: inline-flex; align-items: center; gap: 8px }
	.button { min-width: 44px; padding: 0 }
	.at { min-width: 64px; text-align: center; color: var(--color-secondary); font: var(--font-data) }
</style>
