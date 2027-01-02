<script lang="ts" module>
	export type Point = {
		t: number;
		y: number;
		/** The ends of an interval, drawn as a band when the line asks for one. */
		low?: number;
		high?: number;
		/** There is no line from the point before. */
		gap?: boolean;
		/** What the readout adds about this point, such as the game it belongs to. */
		note?: string;
		href?: string;
	};
	export type Line = { id: string | number; name: string; color: string; shape: number; points: Point[]; band?: boolean; dots?: boolean; hidden?: boolean; /** There to compare the other lines with, so drawn lighter. */ quiet?: boolean };
</script>

<script lang="ts">
	import { goto } from "$app/navigation";
	import { page } from "$app/state";
	import { integer } from "#lib/format.ts";
	import { words } from "#lib/text.ts";
	import { dayKey, dayName, moment, niceScale, timeTicks } from "./axis.ts";
	import { markerPath } from "./marker.ts";
	import { scrub } from "./scrub.svelte.ts";
	import { useZone } from "./zone.svelte.ts";

	/**
	 * Lines over time on one scale, with a single readout for pointer, touch and keyboard, and the same
	 * values as a table. Missing estimates stay blank: a point marked `gap` starts a new stretch.
	 */
	let { lines, from, to, label, describe, grain = 0, height = 300, endLabels = true }: {
		lines: Line[];
		from: number;
		to: number;
		label: string;
		/** The value of a point as the readout and the table print it. */
		describe: (line: Line, point: Point) => string;
		/** Times closer than this read as one, for lines whose points do not fall on shared times. */
		grain?: number;
		height?: number;
		endLabels?: boolean;
	} = $props();

	const text = words(
		{ table: "Values as a table", day: "Date", last: "Last estimate of each day", none: "No estimate", from: "Estimated", keys: "Arrow keys move along the chart, Enter opens the game.", },
		{ table: "数値を表で見る", day: "日付", last: "各日の最後の推定値", none: "推定なし", from: "推定時刻", keys: "矢印キーで移動し、Enterで対局を開きます。", },
	);
	const lang = $derived(page.data.lang);
	const viewer = useZone();

	let width = $state(960);
	const left = 44, top = 10, bottom = 26;
	const right = $derived(endLabels ? 56 : 12);
	const inner = $derived({ w: Math.max(80, width - left - right), h: height - top - bottom });

	const filled = $derived(lines.filter((line) => line.points.length));
	const shown = $derived(filled.filter((line) => !line.hidden));
	const scale = $derived.by(() => {
		let low = Infinity, high = -Infinity;
		// With every line hidden the scale stays, so that the chart does not jump to an empty one.
		for (const line of shown.length ? shown : filled) for (const p of line.points) {
			low = Math.min(low, line.band && p.low !== undefined ? p.low : p.y);
			high = Math.max(high, line.band && p.high !== undefined ? p.high : p.y);
		}
		return niceScale(Number.isFinite(low) ? low : 0, Number.isFinite(high) ? high : 1, Math.max(3, Math.round(inner.h / 56)));
	});
	const x = (t: number) => left + ((t - from) / (to - from || 1)) * inner.w;
	const y = (v: number) => top + (1 - (v - scale.min) / (scale.max - scale.min || 1)) * inner.h;
	const xTicks = $derived(timeTicks(from, to, viewer.zone, lang, Math.max(2, Math.floor(inner.w / 96))));

	const stretches = (line: Line): Point[][] => {
		const all: Point[][] = [];
		for (const p of line.points) {
			if (!all.length || p.gap) all.push([p]);
			else all[all.length - 1]!.push(p);
		}
		return all;
	};
	const path = (part: Point[]) => part.map((p, i) => `${i ? "L" : "M"}${x(p.t).toFixed(1)} ${y(p.y).toFixed(1)}`).join("");
	const band = (part: Point[]) => {
		const edge = (pick: (p: Point) => number | undefined, points: Point[]) => points.map((p) => `${x(p.t).toFixed(1)} ${y(pick(p) ?? p.y).toFixed(1)}`);
		return `M${edge((p) => p.high, part).join("L")}L${edge((p) => p.low, [...part].reverse()).join("L")}Z`;
	};

	const times = $derived.by(() => {
		const all = [...new Set(shown.flatMap((line) => line.points.map((p) => p.t)))].sort((a, b) => a - b);
		if (!grain) return all;
		// From the latest time back, so that the readout ends on the values the lines end with.
		const kept: number[] = [];
		for (const t of all.reverse()) if (!kept.length || kept.at(-1)! - t >= grain) kept.push(t);
		return kept.reverse();
	});
	const cursor = scrub({
		count: () => times.length,
		at: (event) => {
			const box = (event.currentTarget as SVGSVGElement).getBoundingClientRect();
			const t = from + (((event.clientX - box.left) * (width / box.width) - left) / inner.w) * (to - from);
			let lo = 0, hi = times.length - 1;
			while (lo < hi) { const mid = (lo + hi) >> 1; if (times[mid]! < t) lo = mid + 1; else hi = mid; }
			return lo > 0 && t - times[lo - 1]! < times[lo]! - t ? lo - 1 : lo;
		},
		start: () => times.length - 1,
		open: (i) => { const href = reading(times[i]!).find((r) => r.point?.href)?.point?.href; if (href) void goto(href); },
		page: () => Math.max(5, Math.round(times.length / 10)),
	});

	/** The latest point of each line at or before a time. */
	function reading(t: number) {
		return shown.map((line) => {
			let lo = 0, hi = line.points.length;
			while (lo < hi) { const mid = (lo + hi) >> 1; if (line.points[mid]!.t <= t) lo = mid + 1; else hi = mid; }
			return { line, point: lo ? line.points[lo - 1] : undefined };
		});
	}
	const now = $derived(cursor.index === null ? null : times[cursor.index]!);
	const read = $derived(now === null ? [] : reading(now));
	const speech = $derived(now === null ? "" : `${moment(lang, now, viewer.zone)}. ${read.map(({ line, point }) => `${line.name} ${point ? describe(line, point) : text.now.none}`).join(". ")}`);

	const ends = $derived.by(() => {
		const raw = shown.map((line) => ({ line, at: y(line.points.at(-1)!.y), value: line.points.at(-1)!.y })).sort((a, b) => a.at - b.at);
		let floor = top + 9;
		for (const end of raw) { end.at = Math.max(end.at, floor); floor = end.at + 22; }
		const over = floor - 22 - (top + inner.h - 9);
		if (over > 0) for (const end of raw) end.at -= over;
		return raw;
	});

	const rows = $derived.by(() => {
		const byDay = new Map<string, { t: number; cells: (Point | undefined)[] }>();
		shown.forEach((line, i) => {
			for (const p of line.points) {
				const key = dayKey(p.t, viewer.zone), row = byDay.get(key) ?? { t: p.t, cells: [] };
				if (!row.cells[i] || row.cells[i]!.t < p.t) row.cells[i] = p;
				row.t = Math.max(row.t, p.t);
				byDay.set(key, row);
			}
		});
		return [...byDay.values()].sort((a, b) => b.t - a.t);
	});
	const tipLeft = $derived(now === null ? false : x(now) > left + inner.w / 2);
</script>

<div class="chart" bind:clientWidth={width}>
	<!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
	<svg
		viewBox="0 0 {width} {height}" {height} role="group" tabindex="0" aria-label="{label}. {text.now.keys}"
		style="touch-action: pan-y" {...cursor.events}
	>
		{#each scale.ticks as v (v)}
			<line class="grid" x1={left} x2={left + inner.w} y1={y(v)} y2={y(v)} />
			<text class="axis" x={left - 8} y={y(v) + 4} text-anchor="end">{integer(lang, v)}</text>
		{/each}
		<line class="base" x1={left} x2={left + inner.w} y1={top + inner.h} y2={top + inner.h} />
		{#each xTicks as tick (tick.t)}
			<line class="base" x1={x(tick.t)} x2={x(tick.t)} y1={top + inner.h} y2={top + inner.h + 5} />
			<text class="axis" x={x(tick.t)} y={top + inner.h + 19} text-anchor="middle">{tick.label}</text>
		{/each}

		{#each shown as line (line.id)}
			{#if line.band}
				{#each stretches(line) as part, i (i)}{#if part.length > 1}<path d={band(part)} fill={line.color} opacity=".16" />{/if}{/each}
			{/if}
		{/each}
		{#each shown as line (line.id)}
			{#each stretches(line) as part, i (i)}
				{#if part.length > 1}<path d={path(part)} fill="none" stroke={line.color} stroke-width={line.quiet ? 1.25 : 2} opacity={line.quiet ? 0.7 : 1} stroke-linejoin="round" stroke-linecap="round" />{/if}
			{/each}
			{#if line.dots}
				{#each line.points as p (p.t)}<circle cx={x(p.t)} cy={y(p.y)} r="2.6" fill={line.color} />{/each}
			{:else}
				{#each stretches(line) as part, i (i)}{#if part.length === 1}<circle cx={x(part[0]!.t)} cy={y(part[0]!.y)} r="2.6" fill={line.color} />{/if}{/each}
			{/if}
			<path d={markerPath(line.shape, 4.5)} transform="translate({x(line.points.at(-1)!.t)} {y(line.points.at(-1)!.y)})" fill={line.color} stroke="var(--color-background)" stroke-width="1.5" />
		{/each}

		{#if endLabels}
			{#each ends as end (end.line.id)}
				<rect x={left + inner.w + 8} y={end.at - 10} width="46" height="20" rx="4" fill={end.line.color} />
				<text class="end" x={left + inner.w + 31} y={end.at + 4.5} text-anchor="middle">{integer(lang, end.value)}</text>
			{/each}
		{/if}

		{#if now !== null}
			<line class="guide" x1={x(now)} x2={x(now)} y1={top} y2={top + inner.h} />
			{#each read as { line, point } (line.id)}
				{#if point}<circle cx={x(point.t)} cy={y(point.y)} r="4.5" fill={line.color} stroke="var(--color-text)" stroke-width="1.5" />{/if}
			{/each}
		{/if}
	</svg>

	{#if now !== null}
		<div class="tip" style="left: {tipLeft ? 'auto' : `${x(now) + 12}px`}; right: {tipLeft ? `${width - x(now) + 12}px` : 'auto'}">
			<strong>{moment(lang, now, viewer.zone)}</strong>
			{#each read as { line, point } (line.id)}
				<span class="row">
					<svg width="12" height="12" viewBox="-7 -7 14 14" aria-hidden="true"><path d={markerPath(line.shape, 4.5)} fill={line.color} /></svg>
					<span class="name">{line.name}</span>
					{#if point?.note}<span class="note num">{point.note}</span>{/if}
					<span class="value num">{point ? describe(line, point) : text.now.none}</span>
				</span>
				{#if point && now - point.t > grain}<span class="when">{text.now.from} {moment(lang, point.t, viewer.zone)}</span>{/if}
			{/each}
		</div>
	{/if}
	<div class="sr" aria-live="polite">{cursor.focused ? speech : ""}</div>
</div>

<details class="data">
	<summary>{text.now.table}</summary>
	<div class="scroll">
		<table class="table">
			<caption class="caption">{label} · {text.now.last}</caption>
			<thead><tr><th scope="col">{text.now.day}</th>{#each shown as line (line.id)}<th scope="col">{line.name}</th>{/each}</tr></thead>
			<tbody>
				{#each rows as row (row.t)}
					<tr>
						<th scope="row">{dayName(lang, row.t, viewer.zone)}</th>
						{#each shown as line, i (line.id)}
							<td class="num">
								{#if row.cells[i]}
									{#if row.cells[i]!.href}<a class="link" href={row.cells[i]!.href}>{describe(line, row.cells[i]!)}</a>{:else}{describe(line, row.cells[i]!)}{/if}
								{:else}–{/if}
							</td>
						{/each}
					</tr>
				{/each}
			</tbody>
		</table>
	</div>
</details>

<style>
	.chart { position: relative; width: 100%; min-width: 0 }
	svg { width: 100%; overflow: visible }
	svg:focus-visible { outline-offset: 4px }
	.grid { stroke: var(--color-divider); stroke-width: 1; opacity: .55 }
	.base { stroke: var(--color-outline); stroke-width: 1 }
	.guide { stroke: var(--color-secondary); stroke-width: 1; stroke-dasharray: 4 3 }
	.axis { fill: var(--color-muted); font: var(--font-caption); font-variant-numeric: tabular-nums }
	.end { fill: var(--color-background); font: 700 13px/1 var(--sans); font-variant-numeric: tabular-nums }
	.tip {
		position: absolute; top: 8px; z-index: 2; display: grid; gap: 4px; min-width: 188px; max-width: min(300px, 80%); padding: var(--space-md);
		background: var(--color-raised); border: 1px solid var(--color-divider); border-radius: var(--radius-md); font: var(--font-caption); pointer-events: none;
	}
	.tip strong { font: var(--font-label) }
	.row { display: flex; align-items: center; gap: 6px }
	.row svg { width: 12px; flex: none }
	.name { flex: 1; min-width: 0; margin-right: 8px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap }
	.value { font-weight: 700; white-space: nowrap }
	.note, .when { color: var(--color-muted) }
	.note { white-space: nowrap }
	.when { padding-left: 18px }
	.data { margin-top: 8px }
	summary { min-height: var(--space-control); display: inline-flex; align-items: center; color: var(--color-secondary); font: var(--font-caption); cursor: pointer }
	summary:hover { color: var(--color-text) }
	.data .scroll { max-height: 320px; overflow-y: auto }
	caption { text-align: left; padding: 6px 12px }
	th[scope="row"] { font-weight: 500; color: var(--color-secondary); text-align: left }
	.table thead th { position: sticky; top: 0; background: var(--color-surface) }
</style>
