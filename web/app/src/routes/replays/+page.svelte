<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { tick } from "svelte";
	import { type Game, read } from "@facetline/client";
	import { goto } from "$app/navigation";
	import { words } from "#lib/text.ts";
	import Chips, { type Chip } from "#lib/ui/Chips.svelte";
	import Filters from "#lib/ui/Filters.svelte";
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
			ladder: "Ladder", all: "All", highlight: "Highlight", end: "Ended by", place: "Place", placeOf: "Place of the bot or owner", from: "From", to: "To",
			upset: "Upsets", comeback: "Comebacks", target_score: "Target score", turn_cap: "Turn limit", arena_end: "Arena ended",
			placeN: (n: number) => (n === 1 ? "1st" : n === 2 ? "2nd" : n === 3 ? "3rd" : "4th"), placeNeeds: "Choose a bot or an owner first.", utc: "Days are UTC days.",
			reset: "Reset",
			chipLadder: (l: string) => `Ladder ${l}`, chipBot: (n: string) => `Bot ${n}`, chipOwner: (n: string) => `Owner ${n}`, chipName: (n: string) => `Name “${n}”`,
			chipFrom: (d: string) => `From ${d}`, chipTo: (d: string) => `To ${d}`, chipEnd: (e: string) => `Ended by: ${e}`, chipPlace: (p: string) => `Place ${p}`, chipHighlight: (h: string) => `Highlight: ${h}`,
			shown: (n: number, more: boolean) => (more ? `Showing ${n} games, more below` : n === 1 ? "1 game" : `${n} games`),
			none: "No finished game matches these filters", noneWhy: "Remove a filter, or reset them all to see every finished game.", noneAll: "No game has finished yet",
			more: "Load more", again: "Try again", failed: "The next games could not be loaded.", loaded: (n: number) => `${n} more games loaded`,
		},
		{
			title: `リプレイ · ${BRAND}`, about: "終局した Splendor AI の対局を、部門、bot・オーナー、日付、終局の理由、順位で絞り込み、リプレイで開けます。",
			h1: "リプレイ",
			ladder: "部門", all: "すべて", highlight: "注目局", end: "終局の理由", place: "順位", placeOf: "bot・オーナーの順位", from: "開始日", to: "終了日",
			upset: "番狂わせ", comeback: "逆転", target_score: "目標点に到達", turn_cap: "ターン上限", arena_end: "運営側で対局を終了",
			placeN: (n: number) => `${n}位`, placeNeeds: "先に bot かオーナーを選んでください。", utc: "日付は UTC です。",
			reset: "リセット",
			chipLadder: (l: string) => `部門 ${l}`, chipBot: (n: string) => `bot ${n}`, chipOwner: (n: string) => `オーナー ${n}`, chipName: (n: string) => `名前「${n}」`,
			chipFrom: (d: string) => `${d} から`, chipTo: (d: string) => `${d} まで`, chipEnd: (e: string) => `終局の理由:${e}`, chipPlace: (p: string) => `順位 ${p}`, chipHighlight: (h: string) => `注目局:${h}`,
			shown: (n: number, more: boolean) => (more ? `${n} 件を表示中(続きあり)` : `${n} 件`),
			none: "この条件に合う終局済みの対局はありません", noneWhy: "絞り込みを外すか、すべてリセットすると終局した対局がすべて見えます。", noneAll: "まだ終局した対局がありません",
			more: "さらに読み込む", again: "もう一度試す", failed: "続きの対局を読み込めませんでした。", loaded: (n: number) => `${n} 件の対局を追加しました`,
		},
	);

	const search = $derived(data.search);
	const go = (by: Partial<Search>): void => void goto(address(change(search, by)), { reset: false });

	const ladders = $derived([{ value: "" as string, label: text.now.all }, ...LADDERS.map((l) => ({ value: l as string, label: l.toUpperCase() }))]);
	const without = (by: Partial<Search>): string => address(change(search, by));

	const chips = $derived.by(() => {
		const all: Chip[] = [];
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
	<Filters>
		{#snippet bar()}
			<h1>{text.now.h1}</h1>
			<Switch label={text.now.ladder} options={ladders} value={search.ladder ?? ""} href={(l) => without({ ladder: l || null })} />
		{/snippet}
		<div class="wide"><Picker ladder={search.ladder} pick={picked} /></div>
		<select class="input" aria-label={text.now.highlight} value={search.highlight ?? ""} onchange={(e) => go({ highlight: (HIGHLIGHTS.find((h) => h === e.currentTarget.value) ?? null) })}>
			<option value="">{text.now.highlight}</option>
			{#each HIGHLIGHTS as h (h)}<option value={h}>{text.now[h]}</option>{/each}
		</select>
		<select class="input" aria-label={text.now.end} value={search.end ?? ""} onchange={(e) => go({ end: ENDS.find((x) => x === e.currentTarget.value) ?? null })}>
			<option value="">{text.now.end}</option>
			{#each ENDS as end (end)}<option value={end}>{text.now[end]}</option>{/each}
		</select>
		<select class="input" aria-label={text.now.placeOf} value={String(search.place ?? "")} disabled={!named(search)} aria-describedby="place-why" onchange={(e) => go({ place: ([1, 2, 3, 4] as const).find((p) => String(p) === e.currentTarget.value) ?? null })}>
			<option value="">{text.now.place}</option>
			{#each [1, 2, 3, 4] as p (p)}<option value={String(p)}>{text.now.placeN(p)}</option>{/each}
		</select>
		<div class="dates">
			<label class="field">
				<span>{text.now.from}</span>
				<input class="input" type="date" value={search.from ?? ""} max={search.to ?? undefined} onchange={(e) => go({ from: e.currentTarget.value || null })} />
			</label>
			<label class="field">
				<span>{text.now.to}</span>
				<input class="input" type="date" value={search.to ?? ""} min={search.from ?? undefined} onchange={(e) => go({ to: e.currentTarget.value || null })} />
			</label>
		</div>
		<p id="place-why" class="caption whole">{named(search) ? "" : `${text.now.placeNeeds} `}{text.now.utc}</p>
	</Filters>

	<div class="summary">
		<Chips {chips} reset="/replays" />
		<p class={active(search) ? "count secondary" : "sr"} role="status">{text.now.shown(games.length, next !== null)}</p>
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
	h1 { margin-right: auto }
	.dates { display: flex; gap: 8px; flex: 0 1 290px }
	.dates .field { flex: 1 1 0; grid-template-columns: minmax(0, 1fr); min-width: 0 }
	.summary { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 12px; margin: 8px 0 }
	.count { margin-left: auto; font: var(--font-data) }
	.more { display: grid; justify-items: center; gap: 8px; margin: 24px 0 }
	:global(.archives) { margin-top: 32px }
	@media (max-width: 767px) {
		.page { padding-top: 8px }
		.page :global(.filters .switch a) { min-width: 36px; padding-inline: 6px }
		.dates { flex-basis: 100% }
	}
</style>
