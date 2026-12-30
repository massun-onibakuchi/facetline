<script lang="ts">
	import type { Replay, Series, ViewerState } from "@facetline/viewer";
	import { reading } from "@facetline/viewer";
	import { percent } from "#lib/format.ts";
	import { page } from "$app/state";
	import Pip from "./Pip.svelte";
	import { text } from "./words.ts";

	let { replay, series, st, label, onseek, ontarget }: {
		replay: Replay;
		series: Series[];
		st: ViewerState;
		/** Who a seat is: a bot's name once names are public. */
		label: (seat: number) => string;
		onseek: (at: number) => void;
		ontarget: (seat: number | null) => void;
	} = $props();
	const lang = $derived(page.data.lang);

	const H = 150, L = 40, R = 12, T = 10, B = 26;
	let width = $state(480);
	const last = $derived(Math.max(replay.decisions - 1, 1));
	const px = (decision: number): number => L + (Math.min(decision, last) / last) * (width - L - R);
	const py = (value: number): number => T + (1 - value) * (H - T - B);
	const step = $derived([1, 2, 5, 10, 20, 25, 50, 100, 200].find((s) => last / s <= 8) ?? 500);
	const ticks = $derived(Array.from({ length: Math.floor(last / step) + 1 }, (_, i) => i * step));
	const atOf = $derived(new Map(replay.rows.flatMap((row, at) => (row.decision === null ? [] : [[row.decision, at] as const]))));
	const cursor = $derived(Math.min(st.x, last));
	const marked = $derived(st.marked?.decision != null);
	const decisionNow = $derived(replay.decisionAt(Math.min(st.at, replay.length - 1)));
	const readings = $derived(series.map((s) => ({ s, r: reading(s, decisionNow, marked) })));
	const path = (run: { decision: number; value: number }[]): string => run.map((p, i) => `${i ? "L" : "M"}${px(p.decision).toFixed(1)} ${py(p.value).toFixed(1)}`).join("");
	const seats = $derived(Array.from({ length: replay.seats }, (_, i) => i));
	const rowsOfTable = $derived([...new Set(series.flatMap((s) => s.points.map((p) => p.decision)))].sort((a, b) => a - b));

	const colorOf = (seat: number): string => `var(--color-series-${["one", "two", "three", "four"][seat % 4]})`;
	const valueAt = (s: Series, d: number): string => { const p = s.points.find((q) => q.decision === d); return p ? percent(lang, p.value, 1, 0) : "–"; };

	let dragging = false;
	function seekAt(e: PointerEvent): void {
		const box = (e.currentTarget as SVGElement).getBoundingClientRect();
		const decision = Math.round(((e.clientX - box.left - L) / (box.width - L - R)) * last);
		const nearest = Math.min(Math.max(decision, 0), replay.decisions - 1);
		const at = atOf.get(nearest);
		if (at !== undefined) onseek(at);
	}
</script>

<div class="chart">
	<div class="head">
		<h2>{text.now.chart}</h2>
		<span class="badge">{text.now.selfReported}</span>
		<label class="pick">
			<span class="caption">{text.now.target}</span>
			<select value={st.target === null ? "own" : String(st.target)} onchange={(e) => ontarget(e.currentTarget.value === "own" ? null : Number(e.currentTarget.value))}>
				<option value="own">{text.now.targetOwn}</option>
				{#each seats as seat (seat)}<option value={String(seat)}>{text.now.targetSeat(seat + 1)}</option>{/each}
			</select>
		</label>
	</div>
	<div class="plot" bind:clientWidth={width}>
		<svg {width} height={H} role="img" aria-label={text.now.chartAlt(series.length)} onpointerdown={(e) => { dragging = true; (e.currentTarget as SVGElement).setPointerCapture(e.pointerId); seekAt(e); }}
			onpointermove={(e) => { if (dragging) seekAt(e); }} onpointerup={() => (dragging = false)} onpointercancel={() => (dragging = false)}>
			{#each [0, 0.25, 0.5, 0.75, 1] as v (v)}
				<line x1={L} x2={width - R} y1={py(v)} y2={py(v)} stroke="var(--color-divider)" stroke-width="1" opacity={v === 0 ? 1 : 0.55} />
				<text x={L - 6} y={py(v) + 4} text-anchor="end" class="axis">{Math.round(v * 100)}%</text>
			{/each}
			{#each ticks as t (t)}<text x={px(t)} y={H - 8} text-anchor="middle" class="axis">{t}</text>{/each}
			{#each series as s (s.reporter)}
				{#each s.runs as run, i (i)}
					{#if run.length === 1}<circle cx={px(run[0]!.decision)} cy={py(run[0]!.value)} r="2.5" fill={colorOf(s.reporter)} />{:else}<path d={path(run)} fill="none" stroke={colorOf(s.reporter)} stroke-width="1.8" stroke-linejoin="round" />{/if}
				{/each}
			{/each}
			<line x1={px(cursor)} x2={px(cursor)} y1={T} y2={H - B} stroke="var(--color-text)" stroke-width="1" stroke-dasharray="4 3" />
			{#each readings as { s, r } (s.reporter)}
				{#if r}
					<g transform="translate({px(r.decision) - 5} {py(r.value) - 5})" opacity={r.exact ? 1 : 0.8}><Pip seat={s.reporter} size={10} hollow={!r.exact} /></g>
				{/if}
			{/each}
			<g transform="translate({px(cursor)} {H - 14})"><rect x="-14" y="-10" width="28" height="18" rx="4" fill="var(--color-primary)" /><text y="3.5" text-anchor="middle" class="flag">{decisionNow ?? 0}</text></g>
		</svg>
	</div>
	<ul class="legend">
		{#each readings as { s, r } (s.reporter)}
			<li>
				<Pip seat={s.reporter} size={12} />
				<span class="clip">{label(s.reporter)}{#if st.target !== null} → {text.now.targetSeat(s.target + 1)}{/if}</span>
				<b class="num">{r ? percent(lang, r.value, 1, 0) : text.now.noReport}</b>
				{#if r && !r.exact}<span class="caption">{text.now.from(r.decision)}</span>{/if}
			</li>
		{/each}
	</ul>
	<details>
		<summary class="caption">{text.now.table}</summary>
		<p class="caption help">{text.now.chartHelp}</p>
		<div class="scroll tablebox">
			<table class="table">
				<thead><tr><th class="num">{text.now.byDecision}</th>{#each series as s (s.reporter)}<th class="num">{label(s.reporter)}</th>{/each}</tr></thead>
				<tbody>
					{#each rowsOfTable as d (d)}
						<tr><td class="num">{d}</td>{#each series as s (s.reporter)}<td class="num">{valueAt(s, d)}</td>{/each}</tr>
					{/each}
				</tbody>
			</table>
		</div>
	</details>
</div>

<style>
	.chart { display: grid; gap: 8px }
	.head { display: flex; align-items: center; gap: 10px; flex-wrap: wrap }
	.pick { margin-left: auto; display: flex; align-items: center; gap: 8px; min-width: 0 }
	.pick select { min-height: 36px; background: var(--color-raised); border: 1px solid var(--color-divider); border-radius: var(--radius-md); padding: 0 8px; max-width: 100% }
	.help { max-width: 70ch }
	.plot { min-width: 0; touch-action: pan-y }
	svg { display: block; cursor: crosshair; max-width: 100% }
	.axis { fill: var(--color-muted); font: var(--font-caption) }
	.flag { fill: #fff; font: 700 12px/1 var(--sans); font-variant-numeric: tabular-nums }
	.legend { display: flex; flex-wrap: wrap; gap: 6px }
	.legend li { display: inline-flex; align-items: center; gap: 6px; background: var(--color-raised); border-radius: var(--radius-md); padding: 4px 10px; min-width: 0; max-width: 100% }
	.tablebox { max-height: 220px }
	summary { cursor: pointer; min-height: 32px; display: flex; align-items: center }
</style>
