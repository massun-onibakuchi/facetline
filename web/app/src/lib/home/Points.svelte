<script lang="ts">
	import { COLORS } from "./series.ts";

	/** Each seat's points through a game, with the shown moment marked. */
	let { points, rev }: { points: number[][]; rev: number } = $props();
	const W = 360, H = 150, L = 22, T = 8, B = 8;
	const last = $derived(points[0]!.length - 1);
	const top = $derived(Math.max(15, ...points.flat()));
	const x = (i: number): number => L + (i / last) * (W - L - 8);
	const y = (v: number): number => H - B - (v / top) * (H - T - B);
	const line = (seat: number[]): string => seat.map((v, i) => (i === 0 ? `M${x(0)} ${y(v)}` : v === seat[i - 1] && i < last ? "" : `H${x(i).toFixed(1)}V${y(v).toFixed(1)}`)).join("");
</script>

<svg viewBox="0 0 {W} {H}">
	{#each [0, 5, 10, 15] as v (v)}
		<path d="M{L} {y(v)}H{W}" class="grid" /><text x={L - 6} y={y(v) + 4}>{v}</text>
	{/each}
	<path d="M{x(rev - 1)} {T}V{H - B}" class="now" />
	{#each points as seat, i (i)}<path d={line(seat)} stroke="var(--color-series-{COLORS[i]})" class="line" /><circle cx={x(rev - 1)} cy={y(seat[rev - 1]!)} r="4" fill="var(--color-series-{COLORS[i]})" />{/each}
</svg>

<style>
	svg { width: 100%; height: auto }
	.grid { stroke: var(--color-divider); stroke-width: 1 }
	.now { stroke: var(--color-text); stroke-dasharray: 3 3 }
	.line { fill: none; stroke-width: 2; stroke-linejoin: round }
	circle { stroke: var(--color-surface); stroke-width: 1.5 }
	text { fill: var(--color-muted); font: 500 11px var(--sans); text-anchor: end }
</style>
