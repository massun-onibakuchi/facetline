<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { tick } from "svelte";
	import { type Game, read } from "@facetline/client";
	import { goto } from "$app/navigation";
	import { words } from "#lib/text.ts";
	import Notice from "#lib/ui/Notice.svelte";
	import Switch from "#lib/ui/Switch.svelte";
	import Archives from "#lib/arena/Archives.svelte";
	import GameTable from "#lib/arena/GameTable.svelte";
	import Picker, { type Pick } from "#lib/arena/Picker.svelte";
	import { ENDS, HIGHLIGHTS, LADDERS, LIMIT, type Search, active, address, change, named, query } from "#lib/arena/search.ts";

	let { data } = $props();

	const text = words(
		{
			title: `Replays · ${BRAND}`, about: "Finished Splendor AI games: filter by ladder, bot or owner, day, ending and place, and open any one as a replay.",
			h1: "Replays",
			filters: "Filters", ladder: "Ladder", all: "All", highlight: "Highlight", end: "Ended by", place: "Place of the bot or owner", from: "From", to: "To",
			any: "Any", upset: "Upsets", comeback: "Comebacks", target_score: "Target score", turn_cap: "Turn limit", arena_end: "Arena ended",
			placeN: (n: number) => (n === 1 ? "1st" : n === 2 ? "2nd" : n === 3 ? "3rd" : "4th"), placeNeeds: "Choose a bot or an owner first.", utc: "Days are UTC days.",
			chips: "Active filters", remove: (what: string) => `Remove filter: ${what}`, reset: "Reset",
			chipLadder: (l: string) => `Ladder ${l}`, chipBot: (n: string) => `Bot ${n}`, chipOwner: (n: string) => `Owner ${n}`, chipName: (n: string) => `Name “${n}”`,
			chipFrom: (d: string) => `From ${d}`, chipTo: (d: string) => `To ${d}`, chipEnd: (e: string) => `Ended by: ${e}`, chipPlace: (p: string) => `Place ${p}`, chipHighlight: (h: string) => `Highlight: ${h}`,
			shown: (n: number, more: boolean) => (more ? `Showing ${n} games, more below` : n === 1 ? "1 game" : `${n} games`),
			none: "No finished game matches these filters", noneWhy: "Remove a filter, or reset them all to see every finished game.", noneAll: "No game has finished yet",
			more: "Load more", again: "Try again", failed: "The next games could not be loaded.", loaded: (n: number) => `${n} more games loaded`,
		},
		{
			title: `リプレイ · ${BRAND}`, about: "終局した Splendor AI の対局を、部門、bot・オーナー、日付、終局の理由、順位で絞り込み、リプレイで開けます。",
			h1: "リプレイ",
			filters: "絞り込み", ladder: "部門", all: "すべて", highlight: "注目局", end: "終局の理由", place: "bot・オーナーの順位", from: "開始日", to: "終了日",
			any: "指定なし", upset: "番狂わせ", comeback: "逆転", target_score: "目標点に到達", turn_cap: "ターン上限", arena_end: "運営側で対局を終了",
			placeN: (n: number) => `${n}位`, placeNeeds: "先に bot かオーナーを選んでください。", utc: "日付は UTC です。",
			chips: "適用中の絞り込み", remove: (what: string) => `絞り込みを外す:${what}`, reset: "リセット",
			chipLadder: (l: string) => `部門 ${l}`, chipBot: (n: string) => `bot ${n}`, chipOwner: (n: string) => `オーナー ${n}`, chipName: (n: string) => `名前「${n}」`,
			chipFrom: (d: string) => `${d} から`, chipTo: (d: string) => `${d} まで`, chipEnd: (e: string) => `終局の理由:${e}`, chipPlace: (p: string) => `順位 ${p}`, chipHighlight: (h: string) => `注目局:${h}`,
			shown: (n: number, more: boolean) => (more ? `${n} 件を表示中(続きあり)` : `${n} 件`),
			none: "この条件に合う終局済みの対局はありません", noneWhy: "絞り込みを外すか、すべてリセットすると終局した対局がすべて見えます。", noneAll: "まだ終局した対局がありません",
			more: "さらに読み込む", again: "もう一度試す", failed: "続きの対局を読み込めませんでした。", loaded: (n: number) => `${n} 件の対局を追加しました`,
		},
	);

	let expanded = $state(false);
	const search = $derived(data.search);
	const go = (by: Partial<Search>): void => void goto(address(change(search, by)), { reset: false });

	const ladders = $derived([{ value: "" as string, label: text.now.all }, ...LADDERS.map((l) => ({ value: l as string, label: l.toUpperCase() }))]);
	const without = (by: Partial<Search>): string => address(change(search, by));

	const chips = $derived.by(() => {
		const all: { key: string; label: string; href: string }[] = [];
		const t = text.now;
		if (search.ladder) all.push({ key: "ladder", label: t.chipLadder(search.ladder.toUpperCase()), href: without({ ladder: null }) });
		for (const bot of data.names.bots) all.push({ key: `bot${bot.id}`, label: t.chipBot(bot.name), href: without({ bots: search.bots.filter((b) => b !== bot.id) }) });
		for (const owner of data.names.owners) all.push({ key: `owner${owner.id}`, label: t.chipOwner(owner.name), href: without({ owners: search.owners.filter((o) => o !== owner.id) }) });
		if (search.q) all.push({ key: "q", label: t.chipName(search.q), href: without({ q: "" }) });
		if (search.from) all.push({ key: "from", label: t.chipFrom(search.from), href: without({ from: null }) });
		if (search.to) all.push({ key: "to", label: t.chipTo(search.to), href: without({ to: null }) });
		if (search.end) all.push({ key: "end", label: t.chipEnd(t[search.end]), href: without({ end: null }) });
		if (search.place) all.push({ key: "place", label: t.chipPlace(t.placeN(search.place)), href: without({ place: null }) });
		if (search.highlight) all.push({ key: "highlight", label: t.chipHighlight(t[search.highlight]), href: without({ highlight: null }) });
		return all;
	});

	function picked(chosen: Pick): void {
		if (chosen.kind === "bot") { if (!search.bots.includes(chosen.bot.id) && search.bots.length < LIMIT) go({ bots: [...search.bots, chosen.bot.id] }); }
		else if (chosen.kind === "owner") { if (!search.owners.includes(chosen.owner.id) && search.owners.length < LIMIT) go({ owners: [...search.owners, chosen.owner.id] }); }
		else go({ q: chosen.text });
	}

	let seen: typeof data | undefined;
	let games = $state.raw<Game[]>([]);
	let next = $state<string | null>(null);
	let loading = $state(false), failed = $state(false), loaded = $state("");
	function seed(): void {
		if (data === seen) return;
		seen = data;
		games = data.list.games; next = data.list.next; failed = false; loaded = "";
	}
	seed();
	$effect.pre(seed);

	let table = $state<HTMLElement>();
	async function more(): Promise<void> {
		const at = data, cursor = next;
		if (!cursor || loading) return;
		loading = true; failed = false; loaded = "";
		try {
			const found = await read(fetch, "/v1/games", { query: { ...query(search), cursor } });
			if (at !== data) return;
			const before = games.length, have = new Set(games.map((g) => g.id));
			games = [...games, ...found.games.filter((g) => !have.has(g.id))];
			next = found.next;
			loaded = text.now.loaded(games.length - before);
			await tick();
			table?.querySelectorAll<HTMLElement>("tbody tr")[before]?.querySelector<HTMLElement>("a")?.focus();
		} catch {
			failed = true;
		} finally {
			loading = false;
		}
	}
</script>

<svelte:head>
	<title>{text.now.title}</title>
	<meta name="description" content={text.now.about} />
	<meta property="og:title" content={text.now.title} />
	<meta property="og:description" content={text.now.about} />
	<meta property="og:type" content="website" />
</svelte:head>

<div class="page">
	<header>
		<h1>{text.now.h1}</h1>
		<button class="button" type="button" aria-expanded={expanded} aria-controls="replay-filters" onclick={() => expanded = !expanded}>
			{text.now.filters}
			<svg width="12" height="8" viewBox="0 0 12 8" aria-hidden="true"><path d="M1 1l5 5 5-5" fill="none" stroke="currentColor" stroke-width="2" /></svg>
		</button>
	</header>

	<div class="ladder">
		<Switch label={text.now.ladder} options={ladders} value={search.ladder ?? ""} href={(l) => without({ ladder: l || null })} />
	</div>
	<section id="replay-filters" class="panel filters" aria-label={text.now.filters} hidden={!expanded}>
		<div class="who"><Picker ladder={search.ladder} pick={picked} /></div>
		<label class="field">
			<span>{text.now.highlight}</span>
			<select class="input" value={search.highlight ?? ""} onchange={(e) => go({ highlight: (HIGHLIGHTS.find((h) => h === e.currentTarget.value) ?? null) })}>
				<option value="">{text.now.any}</option>
				{#each HIGHLIGHTS as h (h)}<option value={h}>{text.now[h]}</option>{/each}
			</select>
		</label>
		<label class="field">
			<span>{text.now.end}</span>
			<select class="input" value={search.end ?? ""} onchange={(e) => go({ end: ENDS.find((x) => x === e.currentTarget.value) ?? null })}>
				<option value="">{text.now.any}</option>
				{#each ENDS as end (end)}<option value={end}>{text.now[end]}</option>{/each}
			</select>
		</label>
		<label class="field">
			<span>{text.now.place}</span>
			<select class="input" value={String(search.place ?? "")} disabled={!named(search)} aria-describedby="place-why" onchange={(e) => go({ place: ([1, 2, 3, 4] as const).find((p) => String(p) === e.currentTarget.value) ?? null })}>
				<option value="">{text.now.any}</option>
				{#each [1, 2, 3, 4] as p (p)}<option value={String(p)}>{text.now.placeN(p)}</option>{/each}
			</select>
		</label>
		<label class="field">
			<span>{text.now.from}</span>
			<input class="input" type="date" value={search.from ?? ""} max={search.to ?? undefined} onchange={(e) => go({ from: e.currentTarget.value || null })} />
		</label>
		<label class="field">
			<span>{text.now.to}</span>
			<input class="input" type="date" value={search.to ?? ""} min={search.from ?? undefined} onchange={(e) => go({ to: e.currentTarget.value || null })} />
		</label>
		<p id="place-why" class="caption note">{named(search) ? "" : `${text.now.placeNeeds} `}{text.now.utc}</p>
	</section>

	<div class="summary">
		<ul class="chips" aria-label={text.now.chips}>
			{#each chips as chip (chip.key)}
				<li>
					<a class="chip" href={chip.href} data-sveltekit-reset="false" aria-label={text.now.remove(chip.label)} title={text.now.remove(chip.label)}>
						<span class="clip">{chip.label}</span>
						<svg width="14" height="14" viewBox="0 0 14 14" aria-hidden="true"><path d="M3 3l8 8M11 3l-8 8" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" /></svg>
					</a>
				</li>
			{/each}
		</ul>
		<p class="count secondary" role="status">{text.now.shown(games.length, next !== null)}</p>
		{#if active(search) && games.length}<a class="button quiet" href="/replays" data-sveltekit-reset="false">{text.now.reset}</a>{/if}
	</div>

	{#if games.length}
		<div bind:this={table}><GameTable {games} /></div>
		<div class="more">
			{#if next || failed}<button class="button" type="button" onclick={more} disabled={loading} aria-busy={loading}>{failed ? text.now.again : text.now.more}</button>{/if}
			{#if failed}<p class="secondary" role="alert">{text.now.failed}</p>{/if}
			<p class="sr" role="status">{loaded}</p>
		</div>
	{:else}
		<Notice title={active(search) ? text.now.none : text.now.noneAll}>
			{#if active(search)}{text.now.noneWhy}{/if}
			{#snippet action()}{#if active(search)}<a class="button primary" href="/replays">{text.now.reset}</a>{/if}{/snippet}
		</Notice>
	{/if}

	<Archives first={data.archives} ladder={search.ladder} />
</div>

<style>
	header { display: flex; align-items: center; justify-content: space-between; gap: 8px; margin-bottom: 8px }
	[aria-expanded="true"] svg { transform: rotate(180deg) }
	.ladder { width: fit-content }
	.filters { margin-top: 8px }
	.filters { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px 16px; align-items: end; margin-bottom: 16px }
	.filters > :global(*) { min-width: 0 }
	.filters :global(.field) { grid-template-columns: minmax(0, 1fr) }
	.filters :global(.input) { min-width: 0 }
	.who { grid-column: auto }
	.note { grid-column: 1 / -1 }
	select.input { appearance: none; padding-right: 36px; background: var(--color-surface) url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='12' height='8' fill='none' stroke='%23C0C3CC' stroke-width='2'%3E%3Cpath d='M1 1l5 5 5-5'/%3E%3C/svg%3E") no-repeat right 14px center }
	select.input:disabled { opacity: .5 }
	.summary { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 12px; margin-bottom: 8px; min-height: 32px }
	.chips:empty { display: none }
	.chips, .chips li { min-width: 0; max-width: 100% }
	.chips { display: flex; flex-wrap: wrap; gap: 8px }
	.chip { display: inline-flex; align-items: center; gap: 8px; min-height: 36px; max-width: 100%; padding: 0 12px; background: var(--color-raised); border: 1px solid var(--color-divider); border-radius: var(--radius-md); font: var(--font-data); transition: background-color 120ms ease-out }
	.chip:hover { background: var(--color-hover) }
	.chip svg { flex: none; color: var(--color-secondary) }
	.count { margin-left: auto; font: var(--font-data) }
	.summary .button { min-height: 36px }
	.more { display: grid; justify-items: center; gap: 8px; margin: 24px 0 }
	:global(.archives) { margin-top: 32px }
	@media (max-width: 1199px) {
		.filters { grid-template-columns: repeat(2, minmax(0, 1fr)) }
		.who { grid-column: 1 / -1 }
	}
	@media (max-width: 767px) {
		.page { padding-top: 8px }
		.ladder { width: 100% }
		.ladder :global(a) { flex: 1; min-width: 0; padding-inline: 4px }
		.filters { padding: 12px; gap: 12px }
		.filters :global(.input) { width: 100% }
	}
	@media (max-width: 479px) { .filters { grid-template-columns: minmax(0, 1fr) } }
</style>
