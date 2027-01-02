<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { onMount, tick } from "svelte";
	import { read, watchArena } from "@facetline/client";
	import { snapshot } from "$app/navigation";
	import { words } from "#lib/text.ts";
	import Notice from "#lib/ui/Notice.svelte";
	import Activity from "#lib/arena/Activity.svelte";
	import { Feed } from "#lib/arena/Feed.svelte.ts";
	import Tile from "#lib/arena/Tile.svelte";
	import Toolbar from "#lib/arena/Toolbar.svelte";
	import { address, query } from "#lib/arena/filter.ts";

	let { data } = $props();

	const text = words(
		{
			title: `Arena · ${BRAND}`, about: "Splendor AI matches as they are played, and the games that just ended.",
			now: "Updating live", polling: "Refreshing every few seconds", reconnecting: "Reconnecting. What you see may be out of date.",
			waiting: (n: number) => (n === 1 ? "1 new table" : `${n} new tables`), more: "Load more", again: "Try again", failed: "The next tables could not be loaded.",
			loaded: (n: number) => `${n} more tables loaded`, reset: "Reset filters", grid: "Tables",
			none: "There are no tables yet", noneLive: "No live tables right now", noneFinished: "No finished games yet",
			recent: "See finished games",
			noneSeats: (n: number) => `${n}P`, noName: (q: string) => `No finished game has “${q}” in a bot or owner name`,
			nameOnly: "Names are searched in finished games only, never in live ones.", otherFilter: "Nothing matches this combination. Reset the filters to see every table.",
		},
		{
			title: `対局一覧 · ${BRAND}`, about: "進行中の Splendor AI の対局と、終了したばかりの対局",
			now: "リアルタイムで更新中", polling: "数秒ごとに更新中", reconnecting: "再接続しています。表示が古い可能性があります。",
			waiting: (n: number) => `新しい対局 ${n} 件`, more: "さらに読み込む", again: "もう一度試す", failed: "続きの対局を読み込めませんでした。",
			loaded: (n: number) => `${n} 件の対局を追加しました`, reset: "絞り込みをリセット", grid: "対局一覧",
			none: "まだ対局がありません", noneLive: "進行中の対局はありません", noneFinished: "終局した対局はまだありません",
			recent: "終局した対局を見る",
			noneSeats: (n: number) => `${n}P`, noName: (q: string) => `bot 名・オーナー名に「${q}」を含む終局済みの対局はありません`,
			nameOnly: "名前で検索できるのは終局した対局だけです。", otherFilter: "条件に合う対局がありません。絞り込みをリセットすると、すべての対局が表示されます。",
		},
	);

	const feed = new Feed();
	let shown: typeof data | undefined;
	function seed(): void {
		if (data === shown) return;
		shown = data;
		feed.load(data.arena, data.filter);
	}
	seed();
	$effect.pre(seed);

	let list = $state<HTMLElement>();
	let focused = false, hovered = false;
	function settle(): void {
		feed.calm = window.scrollY <= 16 && !focused && !hovered;
		if (feed.calm) feed.release();
	}
	onMount(() => {
		settle();
		if (filtered) void feed.refresh(); // the stream knows the newest tables, not those of a filter
		return watchArena({ sync: feed.sync, tile: feed.tile, activity: feed.counts, link: (state) => (feed.link = state) });
	});

	async function show(): Promise<void> {
		feed.release();
		await tick();
		list?.querySelector<HTMLElement>("a.tile")?.focus({ preventScroll: false });
	}

	let loading = $state(false), failed = $state(false), loaded = $state("");
	async function more(): Promise<void> {
		const at = feed.generation, cursor = feed.next;
		if (!cursor || loading) return;
		loading = true; failed = false; loaded = "";
		try {
			const arena = await read(fetch, "/v1/arena", { query: { ...query(feed.filter), cursor } });
			const before = feed.tiles.length;
			if (feed.append(arena, at)) {
				loaded = text.now.loaded(feed.tiles.length - before);
				await tick();
				list?.querySelectorAll<HTMLElement>("a.tile")[before]?.focus();
			}
		} catch {
			failed = true;
		} finally {
			loading = false;
		}
	}

	snapshot({
		capture: () => ({ tiles: feed.tiles, next: feed.next, focus: Number((document.activeElement as HTMLElement | null)?.dataset?.tile) || null }),
		restore: ({ tiles, next, focus }) => {
			feed.restore(tiles, next);
			if (focus) void tick().then(() => list?.querySelector<HTMLElement>(`[data-tile="${focus}"]`)?.focus({ preventScroll: true }));
		},
	});

	const filtered = $derived(data.filter.status !== "all" || data.filter.seats !== null || data.filter.q !== "");
	const empty = $derived.by(() => {
		const { status, seats, q } = data.filter;
		const n = seats ? ` ${text.now.noneSeats(seats)}` : "";
		if (q) return { title: text.now.noName(q) + n, why: text.now.nameOnly };
		if (status === "live") return { title: text.now.noneLive + (n ? ` (${n.trim()})` : ""), why: "" };
		if (status === "finished") return { title: text.now.noneFinished + (n ? ` (${n.trim()})` : ""), why: text.now.otherFilter };
		return seats ? { title: text.now.none + ` (${n.trim()})`, why: text.now.otherFilter } : { title: text.now.none, why: "" };
	});
</script>

<svelte:head>
	<title>{text.now.title}</title>
	<meta name="description" content={text.now.about} />
	<meta property="og:title" content={text.now.title} />
	<meta property="og:description" content={text.now.about} />
	<meta property="og:type" content="website" />
</svelte:head>
<svelte:window onscroll={settle} />

<Activity ladders={feed.activity} />
<div class="toolbar"><Toolbar filter={data.filter} /></div>

<div class="page">
	<div class="stream caption">
		<span>{#if feed.waiting.length}<button class="button primary" type="button" onclick={show}>{text.now.waiting(feed.waiting.length)}</button>{/if}</span>
		<span role="status">
			{#if feed.link === "live"}{text.now.now}{:else if feed.link === "polling"}{text.now.polling}{:else if feed.link === "reconnecting"}<b>{text.now.reconnecting}</b>{/if}
		</span>
	</div>

	{#if feed.tiles.length}
		<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
		<ul
			bind:this={list} class="grid" aria-label={text.now.grid}
			onfocusin={() => { focused = true; settle(); }}
			onfocusout={(e) => { focused = e.currentTarget.contains(e.relatedTarget as Node | null); settle(); }}
			onpointerenter={() => { hovered = true; settle(); }}
			onpointerleave={() => { hovered = false; settle(); }}
		>
			{#each feed.tiles as game (game.id)}
				<li><Tile {game} /></li>
			{/each}
		</ul>
		<div class="more">
			{#if feed.next}
				<button class="button" type="button" onclick={more} disabled={loading} aria-busy={loading}>{failed ? text.now.again : text.now.more}</button>
			{/if}
			{#if failed}<p class="secondary" role="alert">{text.now.failed}</p>{/if}
			<p class="sr" role="status">{loaded}</p>
		</div>
	{:else}
		<Notice title={empty.title}>
			{empty.why}
			{#snippet action()}
				{#if data.filter.status === "live"}
					<a class="button primary" href={address({ chosen: "finished", seats: data.filter.seats, q: "" })}>{text.now.recent}</a>
					<a class="button quiet" href="/arena">{text.now.reset}</a>
				{:else if filtered}
					<a class="button primary" href="/arena">{text.now.reset}</a>
				{/if}
			{/snippet}
		</Notice>
	{/if}
</div>

<style>
	.toolbar { border-bottom: 1px solid var(--color-divider) }
	.page { padding-top: 0 }
	.stream { display: flex; align-items: center; justify-content: space-between; gap: 12px; min-height: 48px }
	.stream b { color: var(--color-text); font-weight: 600 }
	.stream .button { min-height: 36px }
	.grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 20px }
	.grid > li { min-width: 0; container-type: inline-size }
	.more { display: grid; justify-items: center; gap: 8px; margin-top: 24px }
	@media (max-width: 1199px) { .grid { grid-template-columns: repeat(2, minmax(0, 1fr)) } }
	@media (max-width: 767px) { .grid { gap: 8px } .stream { min-height: 40px } }
	@media (max-width: 339px) { .grid { grid-template-columns: minmax(0, 1fr) } }
</style>
