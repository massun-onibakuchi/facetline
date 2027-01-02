<script lang="ts">
	import type { LadderCounts } from "@facetline/client";
	import { integer } from "#lib/format.ts";
	import { page } from "$app/state";
	import { words } from "#lib/text.ts";
	import { address, LADDERS } from "./filter.ts";

	let { ladders }: { ladders: LadderCounts[] } = $props();

	const text = words(
		{ label: "Activity on each ladder", waiting: (n: string) => n + " waiting", live: (n: string) => n + " live", unknown: "unavailable" },
		{ label: "部門ごとの状況", waiting: (n: string) => "待機 " + n, live: (n: string) => "対局中 " + n, unknown: "取得できません" },
	);
	const lang = $derived(page.data.lang);
	const count = (n: number | null): string => (n === null ? "–" : integer(lang, n));
</script>

<section class="strip" aria-label={text.now.label}>
	<ul>
		{#each ladders as ladder (ladder.ladder)}
			<li>
				{const table = LADDERS.find(({ id }) => id === ladder.ladder)}
				{#snippet counts()}
					<b>{ladder.ladder.toUpperCase()}</b>
					<span class={[ladder.live && "live"]} title={ladder.live === null ? text.now.unknown : undefined}>
						{#if ladder.live}<i class="dot"></i>{/if}{text.now.live(count(ladder.live))}
					</span>
					<span title={ladder.waiting === null ? text.now.unknown : undefined}>{text.now.waiting(count(ladder.waiting))}</span>
				{/snippet}
				{#if table && ladder.live}
					<a class="counts" href={address({ chosen: "live", seats: table.seats, q: "" })}>{@render counts()}</a>
				{:else}
					<div class="counts">{@render counts()}</div>
				{/if}
			</li>
		{/each}
	</ul>
</section>

<style>
	ul { display: grid; grid-auto-flow: column; grid-auto-columns: minmax(0, 1fr); border-radius: var(--radius-lg); border: 1px solid var(--color-divider); background: var(--color-surface) }
	li + li { border-left: 1px solid var(--color-divider) }
	.counts { display: flex; align-items: center; justify-content: center; flex-wrap: wrap; gap: 4px 18px; padding: 14px 6px; font: var(--font-data); font-variant-numeric: tabular-nums; color: var(--color-muted); border-radius: var(--radius-lg) }
	a:hover { background: var(--color-hover) }
	b { color: var(--color-text); font-size: 20px }
	.live { display: inline-flex; align-items: center; gap: 6px; color: var(--color-live) }
	@media (max-width: 820px) {
		.counts { flex-direction: column; font-size: 13px; padding: 8px 2px; gap: 2px }
		b { font-size: 16px }
	}
</style>
