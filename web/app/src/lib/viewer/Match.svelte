<script lang="ts">
	import type { GameDetail } from "@gemgate/client";
	import type { Inspected } from "@gemgate/table";
	import { type Perspective, bankOf, commandOf, parseQuery, series as seriesOf, summarize } from "@gemgate/viewer";
	import { onMount, untrack } from "svelte";
	import { invalidate, replaceState } from "$app/navigation";
	import { page } from "$app/state";
	import { signIn } from "#lib/account.svelte.ts";
	import Notice from "#lib/ui/Notice.svelte";
	import When from "#lib/ui/When.svelte";
	import Board from "./Board.svelte";
	import Chart from "./Chart.svelte";
	import Detail from "./Detail.svelte";
	import Moves from "./Moves.svelte";
	import Pip from "./Pip.svelte";
	import Seat from "./Seat.svelte";
	import Share from "./Share.svelte";
	import Transport from "./Transport.svelte";
	import { Session, type Source } from "./session.svelte.ts";
	import { clock } from "#lib/format.ts";
	import { sentence, text, turnOf } from "./words.ts";

	let { game, source, embedded = false }: { game: GameDetail; source: Source; embedded?: boolean } = $props();
	const lang = $derived(page.data.lang);

	const id = $derived(game.id);
	const session = $derived.by(() => { void id; return untrack(() => new Session(game, source)); });
	$effect(() => { const s = session; return untrack(() => s.start(parseQuery(page.url.search))); });

	const st = $derived(session.state);
	const viewer = $derived(st ? session.viewer : null);
	const now = $derived(session.game);
	let wasLive = false;
	$effect(() => { const m = st?.mode; if (m === "live") wasLive = true; else if (wasLive && source === "public") { wasLive = false; void invalidate(`/v1/games/${id}`); } });
	const live = $derived(st ? st.mode === "live" : game.status === "live");
	const named = $derived(!live);
	const seats = $derived(st?.seats ?? game.seats);
	const top = $derived(Array.from({ length: seats === 4 ? 2 : 1 }, (_, i) => i));
	const bottom = $derived(Array.from({ length: seats - top.length }, (_, i) => i + top.length));
	const observation = $derived(st?.position?.observation ?? null);

	const who = (seat: number): string => (named ? now.players[seat]?.bot?.name : undefined) ?? text.now.seat(seat + 1);
	const reasonOf = (seat: number) => st?.rows.find((r) => r.kind === "elimination" && r.seat === seat && r.rev <= st.at)?.events[0]?.reason ?? null;
	const bankFor = (seat: number): number | null => (st?.position ? bankOf(st, seat, session.now) : null);

	const reports = $derived(st?.replay ? seriesOf(st.replay, st.target) : []);
	const hasReports = $derived(reports.length > 0);

	const query = $derived(st?.mode === "replay" ? (viewer?.query() ?? "") : "");
	const here = $derived(`${page.url.origin}${page.url.pathname}`);
	const link = $derived(`${here}${query ? `?${query}` : ""}`);
	const embedCode = $derived(`<iframe src="${page.url.origin}/embed/games/${id}${query ? `?${query}` : ""}" width="720" height="540" title="${text.now.embedTitle(id)}" loading="lazy" style="border:0" allowfullscreen></iframe>`);

	// The address follows the cursor; a link or the back button moves the cursor.
	let writer: ReturnType<typeof setTimeout> | undefined;
	let known = untrack(() => page.url.search); // so that only a navigation counts as a wish, and not a refresh of the page
	$effect(() => {
		const q = query, s = st;
		if (!s || s.mode !== "replay") return;
		clearTimeout(writer);
		writer = setTimeout(() => {
			const want = q ? `?${q}` : "";
			known = want;
			if (page.url.search !== want) replaceState(`${page.url.pathname}${want}`, page.state);
		}, s.playing ? 400 : 120);
		return () => clearTimeout(writer);
	});
	$effect(() => {
		const search = page.url.search;
		untrack(() => {
			if (search === known) return;
			known = search;
			const v = session.viewer;
			if (v && v.state.mode === "replay" && search !== (v.query() ? `?${v.query()}` : "")) v.apply(parseQuery(search));
		});
	});

	function key(e: KeyboardEvent): void {
		const t = e.target as HTMLElement | null;
		if (!viewer || !t || inspected) return;
		if (t.closest("input, select, textarea, [contenteditable]") || (e.key === " " && t.closest("button, a, summary"))) return;
		if (t !== document.body && !t.closest(".match, .embed")) return;
		const c = commandOf(e);
		if (!c) return;
		e.preventDefault();
		if (c === "back") viewer.step(-1); else if (c === "forward") viewer.step(1); else if (c === "toggle") viewer.toggle(); else if (c === "first") viewer.first(); else viewer.last();
	}

	let inspected = $state<Inspected | null>(null);
	let cinematic = $state(false);
	let calm = $state(false);
	onMount(() => {
		cinematic = localStorage.getItem("gemgate.cinematic") === "1";
		calm = matchMedia("(prefers-reduced-motion: reduce)").matches;
	});
	function choose(on: "on" | "off"): void { cinematic = on === "on"; localStorage.setItem("gemgate.cinematic", cinematic ? "1" : "0"); }

	const caption = $derived.by(() => {
		if (!st) return "";
		const row = st.marked ?? (st.mode !== "replay" ? st.rows.at(-1) : null);
		if (!row) return st.replay ? text.now.atEnd : "";
		const act = sentence(lang, summarize(row, st.replay ? st.replay.revealed(row, st.view) : null), session.catalog);
		const head = row.decision !== null ? text.now.cursorAt(row.decision) : text.now.automatic;
		return `${st.mode === "replay" ? head : turnOf(st)} · ${who(row.seat)} · ${act}`;
	});

	const title = $derived(live ? `${text.now.game(id)} · ${text.now.ladder(game.ladder)} · ${text.now.live}` : `${text.now.game(id)} · ${text.now.ladder(game.ladder)} · ${now.players.map((p, i) => who(p.seat ?? i)).join(", ")}`);
	const about = $derived(live ? text.now.privateLive : `${text.now.finished} · ${now.termination ? text.now.termination(now.termination) : ""}`);
	const views = $derived([{ value: "public", label: text.now.viewPublic }, ...Array.from({ length: seats }, (_, i) => ({ value: `seat${i}`, label: text.now.viewSeat(i + 1) })), { value: "all", label: text.now.viewAll }]);
	const viewValue = $derived(st ? (typeof st.view === "number" ? `seat${st.view}` : st.view) : "public");
	function pick(value: string): void {
		const view: Perspective = value === "public" || value === "all" ? value : Number(value.slice(4));
		viewer?.setView(view);
	}
	const crumb = $derived(source === "mine" ? { href: "/me", label: text.now.mine } : live ? { href: "/", label: text.now.arena } : { href: "/replays", label: text.now.replays });
</script>

<svelte:head>
	<title>{title} · Gemgate</title>
	<meta name="description" content={about} />
	<meta property="og:title" content={title} />
	<meta property="og:description" content={about} />
	<meta property="og:type" content="website" />
	<meta property="og:url" content={`${page.url.origin}/games/${id}`} />
	{#if source === "public" && !live && game.files.replay}<link rel="preload" as="fetch" href={game.files.replay} crossorigin="anonymous" />{/if}
	{#if source === "mine"}<meta name="robots" content="noindex" />{/if}
</svelte:head>

<svelte:window onkeydown={key} />

{#snippet seat(i: number)}
	<Seat seat={i} player={observation?.players[i] ?? null} info={now.players.find((p) => p.seat === i) ?? now.players[i]} {named}
		toMove={observation?.to_move === i} bank={bankFor(i)} reason={reasonOf(i)} standin={!!observation?.players[i]?.eliminated && observation.to_move === i} />
{/snippet}

{#snippet notices()}
	{#if st && live && st.link !== "live"}
		<p class="status panel" role="status">{st.link === "polling" ? text.now.polling : text.now.reconnecting}</p>
	{/if}
	{#if st?.mode === "ended" && !session.failure}<p class="status panel" role="status">{text.now.ended}</p>{/if}
	{#if session.failure === "late" || session.failure === "replay" || session.failure === "catalog"}
		<Notice title={session.failure === "late" ? text.now.endedLate : session.failure === "replay" ? text.now.lostFiles : text.now.lostCatalog}>
			{#snippet action()}<button type="button" class="button" onclick={() => void session.retry(parseQuery(page.url.search))}>{text.now.retry}</button>{/snippet}
		</Notice>
	{/if}
{/snippet}

{#if embedded}
	<div class="embed match" data-live={live}>
		<div class="eboard"><Board {viewer} {st} catalog={session.catalog} {cinematic} oninspect={(t) => (inspected = t)} /></div>
		<ul class="scores">
			{#each Array.from({ length: seats }, (_, i) => i) as i (i)}
				<li class={[observation?.to_move === i && "move"]}><Pip seat={i} /><span class="clip">{who(i)}</span><b class="num">{observation ? observation.players[i]!.prestige : (now.players[i]?.prestige ?? "–")}</b>{#if live || st?.ticking}<span class="num muted">{st?.position ? clock(bankOf(st, i, session.now)) : ""}</span>{/if}</li>
			{/each}
		</ul>
		{#if st && viewer}<Transport {viewer} {st} dense />{/if}
		<p class="credit caption"><a href="/games/{id}{query ? `?${query}` : ''}" target="_blank" rel="noopener">{text.now.open}</a></p>
		{#if session.failure}<p class="status" role="alert">{session.failure === "gone" ? text.now.lostGame : text.now.lostFiles}</p>{/if}
		{#if inspected && session.catalog}<Detail target={inspected} catalog={session.catalog} onclose={() => (inspected = null)} />{/if}
	</div>
{:else}
	<div class="page">
		<div class="bar">
			<nav aria-label={text.now.crumbs} class="crumbs"><a class="link" href={crumb.href}>{crumb.label}</a><span aria-hidden="true">/</span></nav>
			<h1>{text.now.game(id)}</h1>
			<span class="badge">{text.now.ladder(game.ladder)}</span>
			{#if live}<span class="badge"><span class="dot" aria-hidden="true"></span>{text.now.live}</span>
			{:else if now.status === "aborted"}<span class="badge">{text.now.aborted}</span>
			{:else}<span class="badge">{text.now.finished}</span>{/if}
			{#if source === "mine"}<span class="badge">{text.now.practice}</span>{/if}
			{#if live && game.band}<span class="caption">{text.now.band(game.band.low, game.band.high)}</span>
			{:else if !live && now.finished_at}<span class="caption when"><When at={now.finished_at} />{#if now.termination}{" · "}{text.now.termination(now.termination)}{/if}</span>{/if}
			<span class="grow"></span>
			{#if !live}
				<label class="view"><span class="sr">{text.now.view}</span>
					<select value={viewValue} disabled={st?.mode !== "replay"} onchange={(e) => pick(e.currentTarget.value)}>{#each views as v (v.value)}<option value={v.value}>{v.label}</option>{/each}</select>
				</label>
			{/if}
			{#if !calm}<button type="button" class="button toggle" aria-pressed={cinematic} disabled={!st} onclick={() => choose(cinematic ? "off" : "on")}>{text.now.cinematicOn}</button>{/if}
			{#if source === "public"}<Share {link} embed={embedCode} {title} />{/if}
		</div>

		{#if session.failure === "gone"}
			<Notice title={text.now.lostGame} />
		{:else if session.failure === "private"}
			<Notice title={text.now.signIn}>
				{text.now.signInWhy}
				{#snippet action()}<a class="button primary" href={signIn(page.url.pathname)} rel="external">{text.now.signIn}</a>{/snippet}
			</Notice>
		{:else}
			{@render notices()}
			<div class="match" role="region" aria-label={text.now.boardLabel} aria-describedby="keys">
				<div class="stage">
					<div class={["seats", top.length === 1 && "one"]}>{#each top as i (i)}{@render seat(i)}{/each}</div>
					<div class="board"><Board {viewer} {st} catalog={session.catalog} {cinematic} oninspect={(t) => (inspected = t)} /></div>
					<p class="now" aria-live="polite">{caption}</p>
					<div class={["seats", bottom.length === 1 && "one"]}>{#each bottom as i (i)}{@render seat(i)}{/each}</div>
					{#if st && viewer}<Transport {viewer} {st} />{/if}
					<p id="keys" class="caption keys">{text.now.boardHelp}</p>
				</div>
				<aside class="rail">
					{#if !live && (source === "public" ? now.files.reports : hasReports)}
						<!-- The panel is there before the reports are, so that the moves below it stay where they are. -->
						<section class="panel chartpanel">
							{#if st?.replay && hasReports}
								<Chart replay={st.replay} series={reports} {st} label={who} onseek={(at) => viewer?.seek(at)} ontarget={(t) => viewer?.setTarget(t)} />
							{:else if st?.replay}
								<p class="caption">{text.now.noReports}</p>
							{/if}
						</section>
					{:else if !live}
						<p class="caption noreports">{text.now.noReports}</p>
					{/if}
					<section class="panel movespanel">
						{#if st}<Moves {st} catalog={session.catalog} players={now.players} {named} onseek={(at) => viewer?.seek(at)} />{:else}<h2>{text.now.moves}</h2><p class="muted">{text.now.loading}</p>{/if}
					</section>
				</aside>
			</div>
		{/if}
	</div>
	{#if inspected && session.catalog}<Detail target={inspected} catalog={session.catalog} onclose={() => (inspected = null)} />{/if}
{/if}

<style>
	.page { display: grid; gap: 12px }
	.bar { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 10px; min-height: 44px }
	.crumbs { display: flex; gap: 8px; color: var(--color-muted) }
	h1 { font: var(--font-label); font-size: 16px; letter-spacing: 0 }
	.grow { flex: 1 }
	.view select { min-height: 44px; max-width: 150px; background: var(--color-surface); border: 1px solid var(--color-outline); border-radius: var(--radius-md); padding: 0 10px }
	.status { padding: 10px 14px }
	.toggle[aria-pressed="true"] { background: var(--color-selected); border-color: var(--color-primary) }
	.match { display: grid; gap: 16px; grid-template-columns: minmax(0, 1fr); outline: none }
	.stage { display: grid; gap: 8px; min-width: 0; align-content: start }
	.seats { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px }
	.seats.one { grid-template-columns: minmax(0, 1fr) }
	.board { height: clamp(320px, 62vw, 620px) }
	.now { min-height: 22px; font: var(--font-data); color: var(--color-secondary); overflow-wrap: anywhere }
	.keys { display: none }
	.rail { display: grid; gap: 16px; align-content: start; min-width: 0 }
	.movespanel { height: 420px; padding: 12px; min-height: 0 }
	.chartpanel { min-height: 346px }
	.noreports { padding: 0 4px }
	@media (min-width: 768px) { .seats.one > :global(*) { width: calc(50% - 4px); justify-self: center } }
	@media (max-width: 767px) {
		.board { height: auto; aspect-ratio: 360 / 270; margin-inline: calc(var(--gutter) * -1); border-radius: 0 }
		.seats { gap: 6px }
		/* One line for the date and two for the move, whatever they say: nothing below them moves. */
		.when { flex: 1 0 100%; white-space: nowrap; overflow: hidden; text-overflow: ellipsis }
		.now { height: 2lh; overflow: hidden }
	}
	@media (min-width: 1024px) {
		.match { grid-template-columns: minmax(0, 63fr) minmax(0, 37fr); height: max(640px, calc(100dvh - var(--space-header) - 140px)) }
		.stage { grid-template-rows: auto minmax(0, 1fr) auto auto auto auto; height: 100%; min-height: 0 }
		.board { height: auto; min-height: 0 }
		.keys { display: block }
		.rail { grid-template-rows: auto minmax(0, 1fr); height: 100%; min-height: 0 }
		.movespanel { height: auto }
	}
	/* embedded in another page */
	.embed { display: grid; grid-template-rows: minmax(0, 1fr) auto auto auto; gap: 6px; height: 100dvh; padding: 6px; background: var(--color-background) }
	.eboard { min-height: 0 }
	.scores { display: flex; flex-wrap: wrap; gap: 4px 14px; font: var(--font-data); padding: 0 4px }
	.scores li { display: inline-flex; align-items: center; gap: 6px; min-width: 0 }
	.scores .move { color: var(--color-primary) }
	.credit { text-align: right; padding-right: 4px }
	.credit a { text-decoration: underline; text-underline-offset: 3px }
</style>
