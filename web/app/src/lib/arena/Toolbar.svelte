<script lang="ts">
	import { onDestroy } from "svelte";
	import { goto } from "$app/navigation";
	import { words } from "#lib/text.ts";
	import Switch from "#lib/ui/Switch.svelte";
	import { type Filter, NAME_LIMIT, type Seats, type Status, address } from "./filter.ts";

	let { filter }: { filter: Filter } = $props();

	const text = words(
		{
			title: "Arena", status: "Status", seats: "Players per table", all: "All", live: "Live", finished: "Finished",
			search: "Search finished games by name",
		},
		{
			title: "対局一覧", status: "状態", seats: "卓の人数", all: "すべて", live: "進行中", finished: "終局",
			search: "終局した対局を名前で検索",
		},
	);

	const statuses = $derived([
		{ value: "all" as const, label: text.now.all },
		{ value: "live" as const, label: text.now.live },
		{ value: "finished" as const, label: text.now.finished },
	]);
	const counts = $derived([{ value: "0", label: text.now.all }, ...(["2", "3", "4"] as const).map((n) => ({ value: n as string, label: `${n}P` }))]);

	/** A status chosen drops the search where there is none to run: Live has no names, All has no search to keep. */
	const statusHref = (status: Status): string => address({ chosen: status, seats: filter.seats, q: status === "finished" ? filter.q : "" });
	const seatsHref = (seats: string): string => address({ chosen: filter.chosen, seats: (Number(seats) || null) as Seats | null, q: filter.q });

	let query = $state("");
	let pushed = "";
	let timer: ReturnType<typeof setTimeout> | undefined;
	onDestroy(() => clearTimeout(timer));
	$effect(() => {
		if (filter.q !== pushed) { query = filter.q; pushed = filter.q; }
	});

	function search(immediately: boolean): void {
		clearTimeout(timer);
		const q = query.trim().slice(0, NAME_LIMIT);
		const go = (): void => {
			if (q === pushed) return;
			pushed = q;
			void goto(address({ chosen: filter.chosen, seats: filter.seats, q }), { replace: true, reset: false });
		};
		if (immediately) go(); else timer = setTimeout(go, 300);
	}
</script>

<div class="bar">
	<h1>{text.now.title}</h1>
	<span class="rule" aria-hidden="true"></span>
	<Switch look="line" label={text.now.status} options={statuses.map((s) => ({ value: s.value, label: s.label }))} value={filter.status} href={statusHref} />
	<span class="rule" aria-hidden="true"></span>
	<Switch label={text.now.seats} options={counts} value={String(filter.seats ?? 0)} href={seatsHref} />
	{#if filter.status !== "live"}
		<form class="search" role="search" method="get" action="/arena" onsubmit={(e) => { e.preventDefault(); search(true); }}>
			{#if filter.chosen !== "all"}<input type="hidden" name="status" value={filter.chosen} />{/if}
			{#if filter.seats}<input type="hidden" name="seats" value={filter.seats} />{/if}
			<svg width="20" height="20" viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true"><circle cx="8.5" cy="8.5" r="5.5" /><path d="M13 13l4.5 4.5" stroke-linecap="round" /></svg>
			<input class="input" type="search" name="q" maxlength={NAME_LIMIT} autocomplete="off" enterkeyhint="search" placeholder={text.now.search} aria-label={text.now.search} bind:value={query} oninput={() => search(false)} />
		</form>
	{/if}
</div>

<style>
	.bar { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 16px; max-width: 1680px; margin: 0 auto; padding: 6px var(--gutter) }
	h1 { font: var(--font-h2); letter-spacing: -.01em; margin-right: 4px }
	.rule { align-self: stretch; margin: 10px 0; width: 1px; background: var(--color-divider) }
	.search { position: relative; margin-left: auto; flex: 0 1 380px; min-width: 240px }
	.search svg { position: absolute; left: 12px; top: 12px; color: var(--color-secondary); pointer-events: none }
	.search .input { padding-left: 40px }
	@media (max-width: 1199px) { .search { flex-basis: 300px } }
	@media (max-width: 767px) {
		.bar { justify-content: space-between; gap: 6px 4px }
		.bar :global(.switch) { gap: 0 }
		.bar :global(.switch a) { min-width: 38px; padding-inline: 6px }
		h1 { position: absolute; clip-path: inset(50%) }
		.rule { display: none }
		.search { flex: 1 0 100%; margin-left: 0 }
	}
</style>
