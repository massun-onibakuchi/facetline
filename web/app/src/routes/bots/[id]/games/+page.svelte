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
	import Notice from "#lib/ui/Notice.svelte";

	let { data } = $props();
	const bot = $derived(data.profile.bot);
	const seatCount = $derived(Number(bot.ladder[0]));

	const text = words(
		{
			title: "Game history", sortLabel: "Sort", period: "Period", seat: "Seat", allSeats: "All seats", place: "Place", allPlaces: "All places", end: "End reason", allEnds: "End reason",
			filters: "More filters", elimination: "Elimination", anyElim: "Any", eliminated: "Eliminated", notEliminated: "Not eliminated", opponentClass: "Opponents", audit: "Show void games (audit)",
			from: "From", to: "To", search: "Search opponent or owner", reset: "Reset", remove: (what: string) => `Remove filter: ${what}`, active: "Active filters",
			noneTitle: "No games match these filters", noneWhy: "Change or remove a filter to see more games.", busyTitle: "That search is too wide for now", busyWhy: "Narrow the period with the date fields and try again.",
			list: "Completed games", other: "Other pages", shown: "games", apply: "Apply",
			ranges: { "7d": "7 days", "30d": "30 days", "90d": "90 days", "1y": "1 year", all: "All time", custom: "Custom dates" },
			ends: { target_score: "Reached the target", turn_cap: "Turn cap", arena_end: "Arena end" },
			classes: { all: "All opponents", house: "House bots", general: "General bots" },
			orders: { "finished_at:desc": "Newest first", "finished_at:asc": "Oldest first", "placement:asc": "Best place first", "placement:desc": "Worst place first", "prestige:desc": "Most points first", "prestige:asc": "Fewest points first", "purchased_cards:desc": "Most cards first", "purchased_cards:asc": "Fewest cards first", "quick_delta:desc": "Biggest gain first", "quick_delta:asc": "Biggest loss first" },
			chip: { seat: (s: string) => `Seat ${s}`, place: (p: string) => `Place ${p}`, credit: (p: string) => `Credited to ${p}`, owner: (n: string) => `Owner ${n}`, void: "Void games" },
			creditNote: "Games that add to this place of the placement chart; a shared place counts for each place it spans.",
		},
		{
			title: "対戦履歴", sortLabel: "並べ替え", period: "期間", seat: "席", allSeats: "すべての席", place: "順位", allPlaces: "すべての順位", end: "終局理由", allEnds: "終局理由",
			filters: "絞り込みを追加", elimination: "脱落", anyElim: "指定なし", eliminated: "脱落あり", notEliminated: "脱落なし", opponentClass: "対戦相手", audit: "無効の対局を表示（監査用）",
			from: "開始日", to: "終了日", search: "対戦相手・オーナーを検索", reset: "リセット", remove: (what: string) => `絞り込みを外す：${what}`, active: "適用中の絞り込み",
			noneTitle: "条件に合う対局はありません", noneWhy: "絞り込みを変更するか外すと、ほかの対局が表示されます。", busyTitle: "検索範囲が広すぎます", busyWhy: "日付で期間を絞って、もう一度お試しください。",
			list: "完了した対局", other: "ほかのページ", shown: "局", apply: "適用",
			ranges: { "7d": "7日間", "30d": "30日間", "90d": "90日間", "1y": "1年間", all: "全期間", custom: "日付を指定" },
			ends: { target_score: "目標点に到達", turn_cap: "手数上限", arena_end: "運営側で対局を終了" },
			classes: { all: "すべての相手", house: "ハウスbot", general: "一般のbot" },
			orders: { "finished_at:desc": "新しい順", "finished_at:asc": "古い順", "placement:asc": "順位が良い順", "placement:desc": "順位が悪い順", "prestige:desc": "威信点が多い順", "prestige:asc": "威信点が少ない順", "purchased_cards:desc": "購入が多い順", "purchased_cards:asc": "購入が少ない順", "quick_delta:desc": "増加が大きい順", "quick_delta:asc": "減少が大きい順" },
			chip: { seat: (s: string) => `席${s}`, place: (p: string) => `${p}`, credit: (p: string) => `${p}に数える対局`, owner: (n: string) => `オーナー ${n}`, void: "無効の対局" },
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
		const all: { key: string; label: string; href: string }[] = [];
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
		return all;
	});
	const filtered = $derived(chips.length > 0 || f.range !== "30d");
	const resetHref = $derived(withQuery(page.url, { opponent: null, opponent_owner: null, seat: null, placement: null, credited_place: null, class: null, eliminated: null, termination: null, void: null, from: null, to: null, period: null, after: null }));

	let from = $state(untrack(() => data.filters.from)), to = $state(untrack(() => data.filters.to));
	$effect(() => { from = f.from; to = f.to; });
	const opened = $derived(f.eliminated !== undefined || f.opponentClass !== undefined || f.voided || f.range === "custom");
	const busy = $derived(navigating.to !== null);
	const rows = $derived(data.listing?.games ?? []);
</script>

<svelte:head>
	<title>{bot.name} · {text.now.title} · {BRAND}</title>
</svelte:head>

<section class="history" aria-labelledby="history" aria-busy={busy}>
	<div class="head">
		<h2 id="history">{text.now.title}</h2>
		<label class="select sort">
			<span class="sr">{text.now.sortLabel}</span>
			<select value={sortValue in text.now.orders ? sortValue : "finished_at:desc"} onchange={(e) => pick(e.currentTarget.value)}>
				{#each Object.entries(text.now.orders) as [value, name] (value)}<option {value}>{name}</option>{/each}
			</select>
		</label>
	</div>

	<div class="filters">
		<div class="find"><OpponentPicker ladder={bot.ladder} exclude={bot.id} owners label={text.now.search} href={(kind, id) => here(kind === "bot" ? { opponent: [...f.opponent.map(String), String(id)] } : { opponent_owner: [...f.owner.map(String), String(id)] })} /></div>
		<label class="select">
			<span class="sr">{text.now.period}</span>
			<select value={f.range} onchange={(e) => go({ period: e.currentTarget.value, from: null, to: null })}>
				{#each Object.entries(text.now.ranges) as [value, name] (value)}<option {value}>{name}</option>{/each}
			</select>
		</label>
		<label class="select">
			<span class="sr">{text.now.seat}</span>
			<select value={f.seat === undefined ? "" : String(f.seat)} onchange={(e) => go({ seat: e.currentTarget.value || null })}>
				<option value="">{text.now.allSeats}</option>
				{#each Array.from({ length: seatCount }, (_, i) => i) as i (i)}<option value={String(i)}>{vocab.now.seat(i)}</option>{/each}
			</select>
		</label>
		<label class="select">
			<span class="sr">{text.now.place}</span>
			<select value={f.placement === undefined ? "" : String(f.placement)} onchange={(e) => go({ placement: e.currentTarget.value || null, credited_place: null })}>
				<option value="">{text.now.allPlaces}</option>
				{#each Array.from({ length: seatCount }, (_, i) => i + 1) as p (p)}<option value={String(p)}>{vocab.now.place(p)}</option>{/each}
			</select>
		</label>
		<label class="select">
			<span class="sr">{text.now.end}</span>
			<select value={f.termination ?? ""} onchange={(e) => go({ termination: e.currentTarget.value || null })}>
				<option value="">{text.now.allEnds}</option>
				{#each Object.entries(text.now.ends) as [value, name] (value)}<option {value}>{name}</option>{/each}
			</select>
		</label>
	</div>

	<details class="more" open={opened}>
		<summary class="button">{text.now.filters}</summary>
		<div class="extra">
			<label class="select">
				<span class="lab">{text.now.elimination}</span>
				<select value={f.eliminated === undefined ? "" : f.eliminated ? "1" : "0"} onchange={(e) => go({ eliminated: e.currentTarget.value || null })}>
					<option value="">{text.now.anyElim}</option><option value="1">{text.now.eliminated}</option><option value="0">{text.now.notEliminated}</option>
				</select>
			</label>
			<label class="select">
				<span class="lab">{text.now.opponentClass}</span>
				<select value={f.opponentClass ?? ""} onchange={(e) => go({ class: e.currentTarget.value || null })}>
					<option value="">{text.now.classes.all}</option><option value="house">{text.now.classes.house}</option><option value="general">{text.now.classes.general}</option>
				</select>
			</label>
			<label class="check"><input type="checkbox" checked={f.voided} onchange={(e) => go({ void: e.currentTarget.checked ? "only" : null })} /><span>{text.now.audit}</span></label>
			{#if f.range === "custom"}
				<form class="dates" onsubmit={(e) => { e.preventDefault(); go({ from: from || null, to: to || null }); }}>
					<label class="select"><span class="lab">{text.now.from}</span><input class="input" type="date" bind:value={from} /></label>
					<label class="select"><span class="lab">{text.now.to}</span><input class="input" type="date" bind:value={to} /></label>
					<button class="button" type="submit">{text.now.apply}</button>
				</form>
			{/if}
		</div>
	</details>

	<div class="summary">
		<p class="count" role="status"><strong class="num">{integer(lang, total)}</strong> <span class="secondary">{text.now.shown}</span></p>
		{#if chips.length}
			<ul class="chips" aria-label={text.now.active} data-sveltekit-reset="false">
				{#each chips as chip (chip.key)}
					<li class="chip">
						<span>{chip.label}</span>
						<a class="x" href={chip.href} aria-label={text.now.remove(chip.label)}>×</a>
					</li>
				{/each}
			</ul>
		{/if}
		{#if filtered}<a class="link reset" href={resetHref}>{text.now.reset}</a>{/if}
	</div>
	{#if f.credited !== undefined}<p class="caption">{text.now.creditNote}</p>{/if}

	{#if !data.listing}
		<Notice title={text.now.busyTitle}>{text.now.busyWhy}</Notice>
	{:else if rows.length}
		<GamesTable games={rows} columns={["game", "ended", "opponents", "seat", "place", "prestige", "cards", "delta", "replay"]} caption={text.now.list} sort={f.sort} order={f.order} {sortHref} />
		<Pager {total} size={data.size} trail={data.trail} next={data.listing.next} label={text.now.other} href={(t) => here({ after: t.length ? joinTrail([String(data.began), ...t]) : null })} />
	{:else}
		<Notice title={text.now.noneTitle}>
			{text.now.noneWhy}
			{#snippet action()}<a class="button" href={resetHref}>{text.now.reset}</a>{/snippet}
		</Notice>
	{/if}
</section>

<style>
	.history { display: grid; gap: 12px }
	.history[aria-busy="true"] { opacity: .7 }
	.head { display: flex; align-items: center; justify-content: space-between; gap: 12px }
	.filters { display: grid; grid-template-columns: minmax(220px, 1.6fr) repeat(4, minmax(0, 1fr)); gap: 8px }
	.find { min-width: 0 }
	.select { display: grid; gap: 4px; min-width: 0 }
	select, .input { min-height: var(--space-control); width: 100%; padding: 0 12px; background: var(--color-surface); border: 1px solid var(--color-outline); border-radius: var(--radius-md) }
	select { appearance: auto; padding-right: 8px }
	.sort select { min-width: 190px }
	.lab { font: var(--font-caption); color: var(--color-muted) }
	.more summary { cursor: pointer; list-style: none; width: max-content }
	.more summary::-webkit-details-marker { display: none }
	.extra { display: flex; flex-wrap: wrap; align-items: end; gap: 12px 16px; padding: 12px 0 }
	.extra .select { min-width: 200px }
	.dates { display: flex; flex-wrap: wrap; gap: 12px; align-items: end }
	.check { display: inline-flex; align-items: center; gap: 10px; min-height: var(--space-control); font: var(--font-label); font-weight: 500; color: var(--color-secondary) }
	.check input { width: 20px; height: 20px; accent-color: var(--color-action) }
	.summary { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 16px }
	.count strong { font: var(--font-label); font-size: 18px }
	.chips { display: flex; flex-wrap: wrap; gap: 8px }
	.chip { display: inline-flex; align-items: center; gap: 4px; min-height: 36px; padding: 0 4px 0 12px; border: 1px solid var(--color-outline); border-radius: var(--radius-full); font: var(--font-label); font-weight: 500 }
	.x { display: inline-flex; align-items: center; justify-content: center; width: 36px; height: 36px; color: var(--color-muted); font-size: 18px }
	.x:hover { color: var(--color-text) }
	.reset { padding: 10px 0 }
	@media (max-width: 1199px) { .filters { grid-template-columns: repeat(2, minmax(0, 1fr)) } .find { grid-column: 1 / -1 } }
	@media (max-width: 767px) { .head { flex-wrap: wrap } .sort { width: 100% } }
</style>
