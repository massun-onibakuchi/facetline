<script lang="ts" module>
	export type Column = {
		/** What the column stands for, as the readout and the table name it. */
		name: string;
		/** A short label for the axis. */
		tick: string;
		/** Null where the count is unavailable, which is not the same as zero. */
		value: number | null;
		partial: boolean;
		selected: boolean;
		/** Selects the column; the selected one leads back out of the selection. */
		href: string;
	};
</script>

<script lang="ts">
	import { goto } from "$app/navigation";
	import { page } from "$app/state";
	import { integer } from "#lib/format.ts";
	import { words } from "#lib/text.ts";
	import { niceScale } from "./axis.ts";
	import { scrub } from "./scrub.svelte.ts";

	/** Counts in columns with one readout for pointer, touch and keyboard, and the same counts as a list of links. */
	let { columns, label, count, height = 220 }: { columns: Column[]; label: string; count: (n: number) => string; height?: number } = $props();

	const text = words(
		{ table: "Counts as a list", unavailable: "Not recorded", partial: "partial", keys: "Arrow keys move along the chart, Enter selects.", name: "Period", games: "Games" },
		{ table: "件数を一覧で見る", unavailable: "記録なし", partial: "途中", keys: "矢印キーで移動し、Enterで選択します。", name: "期間", games: "対局数" },
	);
	const lang = $derived(page.data.lang);

	let width = $state(960);
	const left = 40, top = 8, bottom = 26, right = 8;
	const w = $derived(Math.max(80, width - left - right)), h = $derived(height - top - bottom);
	const scale = $derived.by(() => {
		const high = Math.max(0, ...columns.map((c) => c.value ?? 0));
		if (high <= 5) return { max: Math.max(high, 1), ticks: Array.from({ length: Math.max(high, 1) + 1 }, (_, i) => i) };
		const nice = niceScale(0, high, 5);
		return { max: nice.max, ticks: nice.ticks };
	});
	const y = (v: number) => top + (1 - v / scale.max) * h;
	const slot = $derived(w / Math.max(1, columns.length));
	const bar = $derived(Math.max(2, slot * 0.72));
	const bx = (i: number) => left + i * slot + (slot - bar) / 2;
	const every = $derived(Math.max(1, Math.ceil(64 / slot)));

	const cursor = scrub({
		count: () => columns.length,
		at: (event) => {
			const box = (event.currentTarget as SVGSVGElement).getBoundingClientRect();
			return Math.floor((((event.clientX - box.left) * (width / box.width) - left) / w) * columns.length);
		},
		start: () => { const chosen = columns.findIndex((c) => c.selected); return chosen >= 0 ? chosen : columns.length - 1; },
		open: (i) => { if (columns[i]!.value) void goto(columns[i]!.href, { reset: false }); },
		page: () => 7,
	});
	const readout = (c: Column) => `${c.name} · ${c.value === null ? text.now.unavailable : count(c.value)}${c.partial ? ` · ${text.now.partial}` : ""}`;
	const at = $derived(cursor.index === null ? null : columns[cursor.index]!);
</script>

<div class="chart" bind:clientWidth={width}>
	<!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
	<svg viewBox="0 0 {width} {height}" {height} role="group" tabindex="0" aria-label="{label}. {text.now.keys}" style="touch-action: pan-y" {...cursor.events}>
		<defs>
			<pattern id="gaps" width="6" height="6" patternUnits="userSpaceOnUse" patternTransform="rotate(45)"><rect width="2" height="6" fill="var(--color-divider)" /></pattern>
		</defs>
		{#each scale.ticks as v (v)}
			<line class="grid" x1={left} x2={left + w} y1={y(v)} y2={y(v)} />
			<text class="axis" x={left - 8} y={y(v) + 4} text-anchor="end">{integer(lang, v)}</text>
		{/each}
		{#each columns as c, i (i)}
			{#if c.value === null}
				<rect x={bx(i)} y={top} width={bar} height={h} fill="url(#gaps)" />
			{:else if c.value > 0}
				<rect
					x={bx(i)} y={y(c.value)} width={bar} height={h + top - y(c.value)} rx="2"
					class={["bar", c.selected && "selected", c.partial && "partial", cursor.index === i && "at"]}
				/>
			{:else}
				<rect x={bx(i)} y={top + h - 1.5} width={bar} height="1.5" fill="var(--color-outline)" />
			{/if}
			{#if c.selected}<rect x={bx(i) - 2} y={top + h + 2} width={bar + 4} height="3" rx="1.5" fill="var(--color-primary)" />{/if}
			{#if i % every === 0}<text class="axis" x={bx(i) + bar / 2} y={top + h + 20} text-anchor="middle">{c.tick}</text>{/if}
		{/each}
		<line class="base" x1={left} x2={left + w} y1={top + h} y2={top + h} />
	</svg>
	{#if at && cursor.index !== null}
		<div class="tip" style="left: {Math.min(Math.max(left + (cursor.index + 0.5) * slot, 90), width - 90)}px">{readout(at)}</div>
	{/if}
	<div class="sr" aria-live="polite">{cursor.focused && at ? readout(at) : ""}</div>
</div>

<details class="data">
	<summary>{text.now.table}</summary>
	<div class="scroll">
		<table class="table">
			<caption class="caption">{label}</caption>
			<thead><tr><th scope="col">{text.now.name}</th><th scope="col" class="num">{text.now.games}</th></tr></thead>
			<tbody>
				{#each columns as c (c.name)}
					<tr>
						<th scope="row">{c.name}{#if c.partial} <span class="caption">({text.now.partial})</span>{/if}</th>
						<td class="num">
							{#if c.value === null}{text.now.unavailable}
							{:else if c.value > 0}<a class="link" href={c.href} aria-current={c.selected ? "true" : undefined} data-sveltekit-reset="false">{integer(lang, c.value)}</a>
							{:else}0{/if}
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
	</div>
</details>

<style>
	.chart { position: relative; width: 100%; min-width: 0 }
	svg { width: 100%; overflow: visible; cursor: pointer }
	svg:focus-visible { outline-offset: 4px }
	.grid { stroke: var(--color-divider); stroke-width: 1; opacity: .55 }
	.base { stroke: var(--color-outline); stroke-width: 1 }
	.axis { fill: var(--color-muted); font: var(--font-caption); font-variant-numeric: tabular-nums }
	.bar { fill: color-mix(in srgb, var(--color-primary) 58%, var(--color-background)) }
	.bar.partial { fill: color-mix(in srgb, var(--color-primary) 30%, var(--color-background)); stroke: var(--color-primary); stroke-dasharray: 3 2 }
	.bar.selected, .bar.at { fill: var(--color-primary) }
	.tip {
		position: absolute; top: -8px; transform: translate(-50%, -100%); z-index: 2; padding: 6px 12px; white-space: nowrap; pointer-events: none;
		background: var(--color-raised); border: 1px solid var(--color-divider); border-radius: var(--radius-md); font: var(--font-caption); color: var(--color-text);
	}
	.data { margin-top: 8px }
	summary { min-height: var(--space-control); display: inline-flex; align-items: center; color: var(--color-secondary); font: var(--font-caption); cursor: pointer }
	summary:hover { color: var(--color-text) }
	.data .scroll { max-height: 320px; overflow-y: auto }
	caption { text-align: left; padding: 6px 12px }
	th[scope="row"] { font-weight: 500; color: var(--color-secondary); text-align: left }
</style>
