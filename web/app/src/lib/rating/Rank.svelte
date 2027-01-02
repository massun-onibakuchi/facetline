<script lang="ts">
	let { rank }: { rank: number | null } = $props();
</script>

<span class="rank" data-rank={rank}>{rank ?? "–"}</span>

<style>
	.rank { display: inline-grid; place-items: center; min-width: 28px; height: 30px; font: 650 16px/1 var(--sans); font-variant-numeric: tabular-nums; color: var(--medal, var(--color-secondary)) }
	[data-rank="1"] { --medal: var(--color-medal-gold) }
	[data-rank="2"] { --medal: var(--color-medal-silver) }
	[data-rank="3"] { --medal: var(--color-medal-bronze) }
	:is([data-rank="1"], [data-rank="2"], [data-rank="3"]) { background: color-mix(in srgb, var(--medal) 13%, transparent); clip-path: polygon(50% 0, 100% 25%, 100% 75%, 50% 100%, 0 75%, 0 25%) }
</style>
