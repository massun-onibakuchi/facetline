<script lang="ts">
	import type { Focus, Replay, Series, ViewerState } from "@facetline/viewer";
	import { reading } from "@facetline/viewer";
	import { decimal, percent } from "#lib/format.ts";
	import { page } from "$app/state";
	import Pip from "./Pip.svelte";
	import { text } from "./words.ts";

	let { replay, series, reporters, st, label, onseek, onfocus }: {
		replay: Replay;
		series: Series[];
		/** The seats whose bots reported. */
		reporters: number[];
		st: ViewerState;
		/** Who a seat is: a bot's name once names are public. */
		label: (seat: number) => string;
		onseek: (at: number) => void;
		onfocus: (focus: Focus | null) => void;
	} = $props();
	const lang = $derived(page.data.lang);

	const H = 150, L = 40, R = 12, T = 10, B = 26;
	let width = $state(480);
	const last = $derived(Math.max(replay.decisions - 1, 1));
	const px = (decision: number): number => L + (Math.min(decision, last) / last) * (width - L - R);
	// A game of two is won or lost; in a larger one every place counts, as it does for the rating.
	const duel = $derived(replay.seats === 2);
	const what = $derived(duel ? text.now.chance : text.now.expected);
	/** The marks of the value axis, from the best at the top to the worst. */
	const grid = $derived(duel ? [1, 0.75, 0.5, 0.25, 0] : Array.from({ length: replay.seats }, (_, i) => i + 1));
	const py = (value: number): number => T + ((value - grid[0]!) / (grid.at(-1)! - grid[0]!)) * (H - T - B);
	const shown = (value: number): string => (duel ? percent(lang, value, 1, 0) : decimal(lang, value, 2));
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
	const valueAt = (s: Series, d: number): string => { const p = s.points.find((q) => q.decision === d); return p ? shown(p.value) : "–"; };
	/** The seat that tells a line from the others. */
	const seatOf = (s: Series): number => (st.focus?.on === "reporter" ? s.target : s.reporter);
	/** Both the bot and the seat it speaks of, unless the selector already names the one they share. */
	const nameOf = (s: Series): string => {
		const seat = text.now.targetSeat(s.target + 1);
		return st.focus === null ? label(s.reporter) : st.focus.on === "reporter" ? seat : `${label(s.reporter)} → ${seat}`;
	};
	function choose(value: string): void {
		const [on, seat] = value.split(":");
		onfocus(on === "target" || on === "reporter" ? { on, seat: Number(seat) } : null);
	}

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
		<h2>{what}</h2>
		<span class="badge">{text.now.selfReported}</span>
		<label class="pick">
			<span class="caption">{text.now.focus}</span>
			<select value={st.focus ? `${st.focus.on}:${st.focus.seat}` : "own"} onchange={(e) => choose(e.currentTarget.value)}>
				<option value="own">{text.now.focusOwn}</option>
				{#each seats as seat (seat)}<option value="target:{seat}">{text.now.focusTarget(seat + 1)}</option>{/each}
				{#if !duel}{#each reporters as seat (seat)}<option value="reporter:{seat}">{text.now.focusReporter(label(seat))}</option>{/each}{/if}
			</select>
		</label>
	</div>
	<div class="plot" bind:clientWidth={width}>
		<svg {width} height={H} role="img" aria-label={text.now.chartAlt(what, series.length)} onpointerdown={(e) => { dragging = true; (e.currentTarget as SVGElement).setPointerCapture(e.pointerId); seekAt(e); }}
			onpointermove={(e) => { if (dragging) seekAt(e); }} onpointerup={() => (dragging = false)} onpointercancel={() => (dragging = false)}>
			{#each grid as v (v)}
				<line x1={L} x2={width - R} y1={py(v)} y2={py(v)} stroke="var(--color-divider)" stroke-width="1" opacity={v === grid.at(-1) ? 1 : 0.55} />
				<text x={L - 6} y={py(v) + 4} text-anchor="end" class="axis">{duel ? percent(lang, v, 1, 0) : text.now.place(v)}</text>
			{/each}
			{#each ticks as t (t)}<text x={px(t)} y={H - 8} text-anchor="middle" class="axis">{t}</text>{/each}
			{#each series as s (seatOf(s))}
				{#each s.runs as run, i (i)}
					{#if run.length === 1}<circle cx={px(run[0]!.decision)} cy={py(run[0]!.value)} r="2.5" fill={colorOf(seatOf(s))} />{:else}<path d={path(run)} fill="none" stroke={colorOf(seatOf(s))} stroke-width="1.8" stroke-linejoin="round" />{/if}
				{/each}
			{/each}
			<line x1={px(cursor)} x2={px(cursor)} y1={T} y2={H - B} stroke="var(--color-text)" stroke-width="1" stroke-dasharray="4 3" />
			{#each readings as { s, r } (seatOf(s))}
				{#if r}
					<g transform="translate({px(r.decision) - 5} {py(r.value) - 5})" opacity={r.exact ? 1 : 0.8}><Pip seat={seatOf(s)} size={10} hollow={!r.exact} /></g>
				{/if}
			{/each}
			<g transform="translate({px(cursor)} {H - 14})"><rect x="-14" y="-10" width="28" height="18" rx="4" fill="var(--color-primary)" /><text y="3.5" text-anchor="middle" class="flag">{decisionNow ?? 0}</text></g>
		</svg>
	</div>
	<ul class="legend">
		{#each readings as { s, r } (seatOf(s))}
			<li>
				<Pip seat={seatOf(s)} size={12} />
				<span class="clip">{nameOf(s)}</span>
				<b class="num">{r ? shown(r.value) : text.now.noReport}</b>
				{#if r && !r.exact}<span class="caption">{text.now.from(r.decision)}</span>{/if}
			</li>
		{/each}
	</ul>
	<details>
		<summary class="caption">{text.now.table}</summary>
		<p class="caption help">{duel ? text.now.chanceHelp : text.now.expectedHelp}</p>
		<div class="scroll tablebox">
			<table class="table">
				<thead><tr><th class="num">{text.now.byDecision}</th>{#each series as s (seatOf(s))}<th class="num">{nameOf(s)}</th>{/each}</tr></thead>
				<tbody>
					{#each rowsOfTable as d (d)}
						<tr><td class="num">{d}</td>{#each series as s (seatOf(s))}<td class="num">{valueAt(s, d)}</td>{/each}</tr>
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
	.flag { fill: var(--color-on-action); font: 700 12px/1 var(--sans); font-variant-numeric: tabular-nums }
	.legend { display: flex; flex-wrap: wrap; gap: 6px }
	.legend li { display: inline-flex; align-items: center; gap: 6px; background: var(--color-raised); border-radius: var(--radius-md); padding: 4px 10px; min-width: 0; max-width: 100% }
	.tablebox { max-height: 220px }
	summary { cursor: pointer; min-height: 32px; display: flex; align-items: center }
</style>
