<script lang="ts">
	import type { LadderCounts } from "@facetline/client";
	import { integer } from "#lib/format.ts";
	import { page } from "$app/state";
	import { words } from "#lib/text.ts";

	let { ladders }: { ladders: LadderCounts[] } = $props();

	const text = words(
		{ label: "Activity on each ladder", waiting: "waiting", live: "live", unknown: "unavailable" },
		{ label: "部門ごとの状況", waiting: "待機中", live: "ライブ", unknown: "取得できません" },
	);
	const lang = $derived(page.data.lang);
	const count = (n: number | null): string => (n === null ? "–" : integer(lang, n));
</script>

<section class="strip" aria-label={text.now.label}>
	<ul>
		{#each ladders as ladder (ladder.ladder)}
			<li>
				<b>{ladder.ladder.toUpperCase()}</b>
				<span class="secondary" title={ladder.waiting === null ? text.now.unknown : undefined}>{count(ladder.waiting)} {text.now.waiting}</span>
				<span class={ladder.live ? "live" : "secondary"} title={ladder.live === null ? text.now.unknown : undefined}>{#if ladder.live}<i class="dot"></i>{/if}{count(ladder.live)} {text.now.live}</span>
			</li>
		{/each}
	</ul>
</section>

<style>
	.strip { border-bottom: 1px solid var(--color-divider) }
	ul { display: grid; grid-auto-flow: column; grid-auto-columns: minmax(0, 1fr); max-width: 1680px; margin: 0 auto; padding: 0 var(--gutter) }
	li { display: flex; flex-wrap: wrap; align-items: center; justify-content: center; gap: 2px 14px; min-height: 52px; padding: 6px 8px; font: var(--font-label); font-size: 16px; border-left: 1px solid var(--color-divider) }
	li:first-child { border-left: 0 }
	b { font-size: 20px; font-weight: 700 }
	.secondary { font-weight: 500 }
	.live { display: inline-flex; align-items: center; gap: 6px; color: var(--color-primary); white-space: nowrap; font-variant-numeric: tabular-nums }
	.secondary { white-space: nowrap; font-variant-numeric: tabular-nums }
	@media (max-width: 767px) {
		li { display: grid; grid-template-columns: auto auto; gap: 0 6px; min-height: 0; padding: 5px 0; font: var(--font-caption) }
		b { grid-row: span 2; font-size: 16px }
	}
</style>
