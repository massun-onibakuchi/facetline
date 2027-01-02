<script lang="ts">
	import { page } from "$app/state";
	import { integer } from "#lib/format.ts";
	import { words } from "#lib/text.ts";

	/**
	 * Page links for a list the API serves by cursor: each page is addressed by the cursors that led to it,
	 * so that going back is as possible as going on. Where the API does not count the list, there is no total.
	 */
	let { total, shown, size, trail, next, href, label }: {
		total?: number;
		/** Rows on this page. */
		shown: number;
		size: number;
		trail: string[];
		next: string | null;
		href: (trail: string[]) => string;
		label: string;
	} = $props();

	const text = words(
		{ range: (from: string, to: string, all?: string) => `${from}–${to}${all ? ` of ${all}` : ""}`, previous: "Previous page", next: "Next page", first: "First page", at: (n: string, of?: string) => `Page ${n}${of ? ` of ${of}` : ""}` },
		{ range: (from: string, to: string, all?: string) => `${all ? `${all}件中 ` : ""}${from}–${to}件`, previous: "前のページ", next: "次のページ", first: "最初のページ", at: (n: string, of?: string) => of ? `${of}ページ中 ${n}ページ` : `${n}ページ` },
	);
	const lang = $derived(page.data.lang);
	const from = $derived(trail.length * size + 1);
	const all = $derived(total === undefined ? undefined : integer(lang, total));
	const at = $derived(integer(lang, trail.length + 1));
	const pages = $derived(total === undefined ? undefined : integer(lang, Math.max(1, Math.ceil(total / size))));
</script>

{#if shown > 0}
	<nav class="pager" aria-label={label} data-sveltekit-reset="false">
		<span class="range num">{text.now.range(integer(lang, from), integer(lang, from + shown - 1), all)}</span>
		{#if trail.length || next}
			<span class="links">
				{#if trail.length}
					<a class="button" href={href([])} aria-label={text.now.first}>«</a>
					<a class="button" href={href(trail.slice(0, -1))} aria-label={text.now.previous} rel="prev">‹</a>
				{/if}
				<span class="at num" aria-label={text.now.at(at, pages)}>{at}{#if pages} / {pages}{/if}</span>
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
