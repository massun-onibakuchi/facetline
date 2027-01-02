<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { untrack } from "svelte";
	import { goto } from "$app/navigation";
	import { navigating, page } from "$app/state";
	import { integer } from "#lib/format.ts";
	import GamesTable, { type SortKey } from "#lib/rating/GamesTable.svelte";
	import OpponentPicker from "#lib/rating/OpponentPicker.svelte";
	import Pager from "#lib/rating/Pager.svelte";
	import { joinTrail, withQuery } from "#lib/rating/url.ts";
	import { vocab } from "#lib/rating/vocab.ts";
	import { words } from "#lib/text.ts";
	import Chips, { type Chip } from "#lib/ui/Chips.svelte";
	import Filters from "#lib/ui/Filters.svelte";
	import Notice from "#lib/ui/Notice.svelte";

	let { data } = $props();
	const bot = $derived(data.profile.bot);
	const seatCount = $derived(Number(bot.ladder[0]));

	const text = words(
		{
			title: "Game history", sortLabel: "Sort", period: "Period", seat: "Seat", allSeats: "All seats", place: "Place", allPlaces: "All places", end: "End reason", allEnds: "End reason",
			elimination: "Elimination", eliminated: "Eliminated", notEliminated: "Not eliminated", opponentClass: "Opponents", audit: "Show void games (audit)",
			from: "From", to: "To", search: "Search opponent or owner", reset: "Reset",
			noneTitle: "No games match these filters", noneWhy: "Change or remove a filter to see more games.", busyTitle: "That search is too wide for now", busyWhy: "Narrow the period with the date fields and try again.",
			list: "Completed games", other: "Other pages", shown: "games", apply: "Apply",
			ranges: { "7d": "7 days", "30d": "30 days", "90d": "90 days", "1y": "1 year", all: "All time", custom: "Custom dates" },
			ends: { target_score: "Reached the target", turn_cap: "Turn cap", arena_end: "Arena end" },
			classes: { all: "All opponents", house: "House bots", general: "General bots" },
			orders: { "finished_at:desc": "Newest first", "finished_at:asc": "Oldest first", "placement:asc": "Best place first", "placement:desc": "Worst place first", "prestige:desc": "Most points first", "prestige:asc": "Fewest points first", "purchased_cards:desc": "Most cards first", "purchased_cards:asc": "Fewest cards first", "quick_delta:desc": "Biggest gain first", "quick_delta:asc": "Biggest loss first" },
			chip: { seat: (s: string) => `Seat ${s}`, place: (p: string) => `Place ${p}`, credit: (p: string) => `Credited to ${p}`, owner: (n: string) => `Owner ${n}`, void: "Void games", from: (d: string) => `From ${d}`, to: (d: string) => `To ${d}` },
			creditNote: "Games that add to this place of the placement chart; a shared place counts for each place it spans.",
		},
		{
			title: "対戦履歴", sortLabel: "並べ替え", period: "期間", seat: "席", allSeats: "すべての席", place: "順位", allPlaces: "すべての順位", end: "終局理由", allEnds: "終局理由",
			elimination: "脱落", eliminated: "脱落あり", notEliminated: "脱落なし", opponentClass: "対戦相手", audit: "無効の対局を表示（監査用）",
			from: "開始日", to: "終了日", search: "対戦相手・オーナーを検索", reset: "リセット",
			noneTitle: "条件に合う対局はありません", noneWhy: "絞り込みを変更するか外すと、ほかの対局が表示されます。", busyTitle: "検索範囲が広すぎます", busyWhy: "日付で期間を絞って、もう一度お試しください。",
			list: "完了した対局", other: "ほかのページ", shown: "局", apply: "適用",
			ranges: { "7d": "7日間", "30d": "30日間", "90d": "90日間", "1y": "1年間", all: "全期間", custom: "日付を指定" },
			ends: { target_score: "目標点に到達", turn_cap: "手数上限", arena_end: "運営側で対局を終了" },
			classes: { all: "すべての相手", house: "ハウスbot", general: "一般のbot" },
			orders: { "finished_at:desc": "新しい順", "finished_at:asc": "古い順", "placement:asc": "順位が良い順", "placement:desc": "順位が悪い順", "prestige:desc": "威信点が多い順", "prestige:asc": "威信点が少ない順", "purchased_cards:desc": "購入が多い順", "purchased_cards:asc": "購入が少ない順", "quick_delta:desc": "増加が大きい順", "quick_delta:asc": "減少が大きい順" },
			chip: { seat: (s: string) => `席${s}`, place: (p: string) => `${p}`, credit: (p: string) => `${p}に数える対局`, owner: (n: string) => `オーナー ${n}`, void: "無効の対局", from: (d: string) => `${d} から`, to: (d: string) => `${d} まで` },
			creditNote: "順位の分布のこの順位に数える対局です。同順位は、またがる各順位に数えます。",
		},
	);
	const lang = $derived(page.data.lang);
	const f = $derived(data.filters);
	const DEFAULTS = { period: "30d" };
	const here = (changes: Record<string, string | readonly string[] | null>) => withQuery(page.url, { after: null, ...changes }, DEFAULTS);
	const go = (changes: Record<string, string | readonly string[] | null>) => void goto(here(changes), { reset: false });

	const sortHref = (key: SortKey) => {
		const natural = key === "placement" ? "asc" : "desc";
		return here({ sort: key === "finished_at" ? null : key, order: f.sort === key ? (f.order === "asc" ? "desc" : "asc") : natural === "desc" ? null : natural });
	};
	const sortValue = $derived(`${f.sort}:${f.order}`);
	function pick(value: string) {
		const [sort, order] = value.split(":");
		go({ sort: sort === "finished_at" ? null : sort!, order: order === "desc" ? null : order! });
	}

	const total = $derived(data.listing?.total ?? 0);
	const chips = $derived.by(() => {
		const all: Chip[] = [];
		for (const c of data.chips) {
			const name = c.kind === "bot" ? c.label : text.now.chip.owner(c.label);
			const param = c.kind === "bot" ? "opponent" : "opponent_owner";
			const rest = (c.kind === "bot" ? f.opponent : f.owner).filter((x) => x !== c.id).map(String);
			all.push({ key: `${param}${c.id}`, label: name, href: here({ [param]: rest }) });
		}
		if (f.seat !== undefined) all.push({ key: "seat", label: text.now.chip.seat(String(f.seat + 1)), href: here({ seat: null }) });
		if (f.placement !== undefined) all.push({ key: "placement", label: text.now.chip.place(vocab.now.place(f.placement)), href: here({ placement: null }) });
		if (f.credited !== undefined) all.push({ key: "credited", label: text.now.chip.credit(vocab.now.place(f.credited)), href: here({ credited_place: null }) });
		if (f.opponentClass) all.push({ key: "class", label: text.now.classes[f.opponentClass], href: here({ class: null }) });
		if (f.eliminated !== undefined) all.push({ key: "elim", label: f.eliminated ? text.now.eliminated : text.now.notEliminated, href: here({ eliminated: null }) });
		if (f.termination) all.push({ key: "end", label: text.now.ends[f.termination], href: here({ termination: null }) });
		if (f.voided) all.push({ key: "void", label: text.now.chip.void, href: here({ void: null }) });
		if (f.range === "custom") {
			if (f.from) all.push({ key: "from", label: text.now.chip.from(f.from), href: here({ from: null, period: f.to ? "custom" : null }) });
			if (f.to) all.push({ key: "to", label: text.now.chip.to(f.to), href: here({ to: null, period: f.from ? "custom" : null }) });
		}
		return all;
	});
	const resetHref = $derived(withQuery(page.url, { opponent: null, opponent_owner: null, seat: null, placement: null, credited_place: null, class: null, eliminated: null, termination: null, void: null, from: null, to: null, period: null, after: null }));

	let from = $state(untrack(() => data.filters.from)), to = $state(untrack(() => data.filters.to));
	$effect(() => { from = f.from; to = f.to; });
	/** Custom dates are typed among the filters, so choosing them opens those. */
	let open = $state(untrack(() => data.filters.range === "custom" && !data.filters.from && !data.filters.to));
	function span(period: string) {
		if (period === "custom") open = true;
		go({ period, from: null, to: null });
	}
	const busy = $derived(navigating.to !== null);
	const rows = $derived(data.listing?.games ?? []);
</script>

<svelte:head>
	<title>{bot.name} · {text.now.title} · {BRAND}</title>
</svelte:head>

<section class="history" aria-labelledby="history" aria-busy={busy}>
	<Filters bind:open>
		{#snippet bar()}
			<div class="head">
				<h2 id="history">{text.now.title}</h2>
				<p class="count" role="status"><strong class="num">{integer(lang, total)}</strong> <span class="secondary">{text.now.shown}</span></p>
				<select class="input fit sort" aria-label={text.now.sortLabel} title={text.now.sortLabel} value={sortValue in text.now.orders ? sortValue : "finished_at:desc"} onchange={(e) => pick(e.currentTarget.value)}>
					{#each Object.entries(text.now.orders) as [value, name] (value)}<option {value}>{name}</option>{/each}
				</select>
			</div>
			<div class="find"><OpponentPicker ladder={bot.ladder} exclude={bot.id} owners label={text.now.search} href={(kind, id) => here(kind === "bot" ? { opponent: [...f.opponent.map(String), String(id)] } : { opponent_owner: [...f.owner.map(String), String(id)] })} /></div>
			<select class="input fit" aria-label={text.now.period} value={f.range} onchange={(e) => span(e.currentTarget.value)}>
				{#each Object.entries(text.now.ranges) as [value, name] (value)}<option {value}>{name}</option>{/each}
			</select>
		{/snippet}
		<select class="input" aria-label={text.now.seat} value={f.seat === undefined ? "" : String(f.seat)} onchange={(e) => go({ seat: e.currentTarget.value || null })}>
			<option value="">{text.now.allSeats}</option>
			{#each Array.from({ length: seatCount }, (_, i) => i) as i (i)}<option value={String(i)}>{vocab.now.seat(i)}</option>{/each}
		</select>
		<select class="input" aria-label={text.now.place} value={f.placement === undefined ? "" : String(f.placement)} onchange={(e) => go({ placement: e.currentTarget.value || null, credited_place: null })}>
			<option value="">{text.now.allPlaces}</option>
			{#each Array.from({ length: seatCount }, (_, i) => i + 1) as p (p)}<option value={String(p)}>{vocab.now.place(p)}</option>{/each}
		</select>
		<select class="input" aria-label={text.now.end} value={f.termination ?? ""} onchange={(e) => go({ termination: e.currentTarget.value || null })}>
			<option value="">{text.now.allEnds}</option>
			{#each Object.entries(text.now.ends) as [value, name] (value)}<option {value}>{name}</option>{/each}
		</select>
		<select class="input" aria-label={text.now.elimination} value={f.eliminated === undefined ? "" : f.eliminated ? "1" : "0"} onchange={(e) => go({ eliminated: e.currentTarget.value || null })}>
			<option value="">{text.now.elimination}</option><option value="1">{text.now.eliminated}</option><option value="0">{text.now.notEliminated}</option>
		</select>
		<select class="input" aria-label={text.now.opponentClass} value={f.opponentClass ?? ""} onchange={(e) => go({ class: e.currentTarget.value || null })}>
			<option value="">{text.now.classes.all}</option><option value="house">{text.now.classes.house}</option><option value="general">{text.now.classes.general}</option>
		</select>
		<label class="check"><input type="checkbox" checked={f.voided} onchange={(e) => go({ void: e.currentTarget.checked ? "only" : null })} /><span>{text.now.audit}</span></label>
		{#if f.range === "custom"}
			<form class="dates whole" onsubmit={(e) => { e.preventDefault(); go({ from: from || null, to: to || null }); }}>
				<label class="field"><span>{text.now.from}</span><input class="input" type="date" bind:value={from} /></label>
				<label class="field"><span>{text.now.to}</span><input class="input" type="date" bind:value={to} /></label>
				<button class="button" type="submit">{text.now.apply}</button>
			</form>
		{/if}
	</Filters>
	<Chips {chips} reset={resetHref} />
	{#if f.credited !== undefined}<p class="caption">{text.now.creditNote}</p>{/if}

	{#if !data.listing}
		<Notice title={text.now.busyTitle}>{text.now.busyWhy}</Notice>
	{:else if rows.length}
		<GamesTable games={rows} columns={["game", "ended", "opponents", "seat", "place", "prestige", "cards", "delta", "replay"]} caption={text.now.list} sort={f.sort} order={f.order} {sortHref} />
		<Pager {total} shown={rows.length} size={data.size} trail={data.trail} next={data.listing.next} label={text.now.other} href={(t) => here({ after: t.length ? joinTrail([data.span, ...t]) : null })} />
	{:else}
		<Notice title={text.now.noneTitle}>
			{text.now.noneWhy}
			{#snippet action()}<a class="button" href={resetHref}>{text.now.reset}</a>{/snippet}
		</Notice>
	{/if}
</section>

<style>
	.history { display: grid; grid-template-columns: minmax(0, 1fr); gap: 8px }
	.history[aria-busy="true"] { opacity: .7 }
	.head { flex: 1 1 auto; display: flex; align-items: center; gap: 12px; min-width: 0 }
	.head h2, .count { white-space: nowrap }
	.count strong { font: var(--font-label) }
	.sort { min-width: 0; padding-left: 26px; padding-right: 4px; border-color: transparent; background: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='16' height='16' fill='none' stroke='%23C0C3CC' stroke-width='1.8' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpath d='M5 13V3M2 6l3-3 3 3M11 3v10M8 10l3 3 3-3'/%3E%3C/svg%3E") no-repeat 6px center; color: var(--color-secondary) }
	.sort:hover { background-color: var(--color-hover) }
	.find { flex: 0 1 260px; min-width: 0 }
	.dates { display: flex; flex-wrap: wrap; gap: 8px; align-items: end }
	.dates .field { flex: 1 1 100px; grid-template-columns: minmax(0, 1fr); min-width: 0; max-width: 180px }
	@media (max-width: 1199px) { .head { flex-basis: 100% } .sort { margin-left: auto } .find { flex: 1 1 120px } }
	@media (max-width: 767px) { .head { gap: 8px } .head h2 { font-size: 20px } }
</style>
