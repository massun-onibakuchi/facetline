<script lang="ts">
	import type { Catalog } from "@gemgate/client";
	import type { Inspected, Table } from "@gemgate/table";
	import type { Hidden, Viewer, ViewerState } from "@gemgate/viewer";
	import { page } from "$app/state";
	import { text } from "./words.ts";

	let { viewer, st, catalog, cinematic, oninspect }: {
		viewer: Viewer | null;
		st: ViewerState | null;
		catalog: Catalog | null;
		cinematic: boolean;
		oninspect: (target: Inspected | null) => void;
	} = $props();
	const lang = $derived(page.data.lang);

	let host = $state<HTMLDivElement>();
	let table: Table | null = null;
	let ready = $state(false);
	let renderer = $state<"webgl" | "dom" | null>(null);
	let busy: Promise<void> | null = null;
	let shown: { id: number; observation: unknown; hidden: Hidden[]; rev: number } = { id: -1, observation: null, hidden: [], rev: -1 };

	const same = (a: Hidden[], b: Hidden[]): boolean => a.length === b.length && a.every((h, i) => h.seat === b[i]!.seat && h.card === b[i]!.card);

	// The table is its own chunk, fetched once the page has been painted.
	$effect(() => {
		if (!host || !catalog) return;
		let gone = false, made: Table | null = null;
		const el = host, cards = catalog;
		requestAnimationFrame(() => requestAnimationFrame(async () => {
			const { createTable } = await import("@gemgate/table");
			if (gone) return;
			made = createTable(el, { catalog: cards, locale: page.data.lang, onInspect: oninspect, onRenderer: (kind) => { renderer = kind; } });
			table = made;
			shown = { id: -1, observation: null, hidden: [], rev: -1 };
			ready = true;
		}));
		return () => { gone = true; ready = false; busy = null; table = null; made?.destroy(); };
	});

	$effect(() => { if (viewer) viewer.settle = () => busy; });
	// What is asked for is read before the table is there, so that a later change is noticed.
	$effect(() => { const locale = lang; if (ready) table?.setLocale(locale); });
	$effect(() => { const on = cinematic; if (ready) table?.setCinematic(on); });

	$effect(() => {
		const s = st;
		if (!ready || !table || !s?.position) return;
		const hidden = s.hidden;
		const fresh = shown.id !== s.arrival.id;
		if (!fresh && shown.observation === s.position.observation && same(shown.hidden, hidden)) return;
		const view = { observation: s.position.observation, reveal: hidden, ...(s.previous ? { lastStep: s.previous } : {}) };
		const step = s.arrival.step;
		if (fresh && s.arrival.how === "play" && step && shown.rev === step.rev - 1 && shown.id >= 0) {
			const motion = table.play(step, view, s.playing ? s.speed : 1);
			busy = motion;
			void motion.then(() => { if (busy === motion) busy = null; });
		} else {
			busy = null;
			table.show(view);
		}
		shown = { id: s.arrival.id, observation: s.position.observation, hidden, rev: s.position.rev };
	});
</script>

<div class="board" role="group" aria-label={text.now.boardLabel} aria-roledescription={renderer ?? undefined}>
	<div class="host" bind:this={host}></div>
	{#if !ready}<div class="wait" aria-hidden="true"><span class="felt"></span></div>{/if}
</div>

<style>
	.board { position: relative; width: 100%; height: 100%; min-height: 0; background: var(--color-table-felt); border-radius: var(--radius-lg); overflow: hidden }
	.host { position: absolute; inset: 0 }
	.wait { position: absolute; inset: 0; display: grid; place-items: center; background: radial-gradient(ellipse at 50% 40%, #2c2a2f, var(--color-table-felt)) }
	.felt { width: 38%; height: 56%; border: 2px solid var(--color-table-wood); border-radius: 14px; opacity: .45 }
</style>
