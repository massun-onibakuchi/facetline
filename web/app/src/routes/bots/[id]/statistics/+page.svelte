<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import { goto } from "$app/navigation";
	import { page } from "$app/state";
	import Bars, { type Bar } from "#lib/charts/Bars.svelte";
	import { decimal, integer, percent } from "#lib/format.ts";
	import OpponentPicker from "#lib/rating/OpponentPicker.svelte";
	import PeriodSwitch from "#lib/rating/PeriodSwitch.svelte";
	import Placements from "#lib/rating/Placements.svelte";
	import { withQuery } from "#lib/rating/url.ts";
	import { vocab } from "#lib/rating/vocab.ts";
	import { words } from "#lib/text.ts";
	import Emblem from "#lib/ui/Emblem.svelte";
	import Notice from "#lib/ui/Notice.svelte";

	let { data } = $props();
	const bot = $derived(data.profile.bot);
	const seatCount = $derived(Number(bot.ladder[0]));

	const text = words(
		{
			title: "Statistics", results: (ladder: string) => `${ladder} results`, opponents: "Opponents", classes: { house: "House bots", general: "General bots" },
			bySeat: "Results by seat", seat: "Seat", games: "Games", firstShare: "1st share", meanPlace: "Mean place", dropout: "Dropout", total: "All seats",
			seatNote: "Each seat's own games are its denominator. Differences between seats can reflect the opponent mix. Mean place of a seat counts a shared place as its official place.",
			place: "Placement distribution", noGames: "No completed games for these filters", noGamesWhy: "No valid ranked game matches this period, seat and opponent.", reset: "Reset filters",
			selected: "Opponent", remove: "Remove", searchLabel: "Search for one opponent",
			headline: (period: string, games: string) => `${period} · ${games}`, lifetime: "Career total", career: (n: string) => `${n} games over the whole career`,
			versus: "Against each opponent", opp: "Opponent", ahead: "Ahead", tied: "Tied", behind: "Behind", wins: "Wins", draws: "Draws", losses: "Losses", shared: "Games shared", oppNote: "Share of the games two bots played together in which this bot finished strictly ahead; ties are counted separately and stay in the denominator.",
			elim: "Dropouts", elimOf: (n: number, g: number) => `${n} of ${g} games`, timeout: "Timeout", disconnect: "Disconnect", other: "Other referee causes", noElim: "No eliminations",
			style: "Playing style", styleNote: "Bot turns only · excludes stand-ins", styleNone: "Not enough recorded turns for these filters", styleNoneWhy: "Play facts are recorded for games finished after the feature began, and may be missing for older games.",
			coverage: (games: string, turns: string) => `${games} · ${turns} turns`, actions: "Actions", ofTurns: "share of turns", takeDistinct: "Take three gems", takeDouble: "Take two of one color", buyMarket: "Buy from market", buyReserved: "Buy reserved",
			reserveUp: "Reserve face up", reserveBlind: "Reserve blind", pass: "Pass (forced)", purchases: "Purchases & prestige", tier: (n: number) => `Tier ${n}`, tierNote: "Share of purchased cards by printed tier, reserved purchases included.",
			cardPrestige: "Card prestige per game", noblePrestige: "Noble prestige per game", prestigeSample: (n: string) => `Target-score finishes without elimination · ${n} games`,
			conversion: "Reserve conversion", convUp: "Face-up reserves bought", convBlind: "Blind reserves bought", convSample: (n: string) => `Games finished without elimination · ${n} games`,
			tokens: "Tokens", taken: "Gems taken", returned: "Gems returned", goldIn: "Gold received", goldOut: "Gold spent", goldBack: "Gold returned", per100: "average per 100 turns",
			unit: {
				turns: (n: string) => `${n} ${n === "1" ? "turn" : "turns"}`, cards: (n: string) => `${n} ${n === "1" ? "card" : "cards"}`, tokens: (n: string) => `${n} tokens`,
				times: (n: string) => `${n} times`, seconds: (n: string) => `${n} s`, points: (n: string) => `${n} points`,
			},
			ladderStyle: "Compared with the ladder", ladderNote: (games: string, turns: string) => `Rating window of the ladder · ${games} · ${turns} turns`, percentile: (p: number) => `P${p}`,
			percentileNote: "Bars show the percentile (P) within the ladder: at P80, the value is higher than that of about 80% of its bots.",
			alike: "Plays most alike", styleMissing: "No style profile yet", styleMissingWhy: "A style profile needs at least 30 games in the ladder's rating window.",
			features: {
				turns_per_game: "Turns per game", seconds_per_turn: "Seconds per turn", double_takes_per_100_turns: "Double takes per 100 turns", reserves_per_100_turns: "Reserves per 100 turns",
				blind_reserve_share: "Blind share of reserves", reserves_bought_share: "Reserves later bought", tier1_share: "Tier 1 share of purchases", tier3_share: "Tier 3 share of purchases",
				gold_per_purchase: "Gold per purchase", gems_returned_per_100_turns: "Gems returned per 100 turns", noble_prestige_share: "Noble share of prestige",
			},
		},
		{
			title: "統計", results: (ladder: string) => `${ladder}の成績`, opponents: "対戦相手", classes: { house: "ハウスbot", general: "一般のbot" },
			bySeat: "席順別の成績", seat: "席", games: "対局数", firstShare: "1位の割合", meanPlace: "平均順位", dropout: "脱落率", total: "全席",
			seatNote: "各席の分母はその席の対局数です。席ごとの差は対戦相手の顔ぶれを反映することがあります。席別の平均順位では、同順位は公式の順位として数えます。",
			place: "順位の分布", noGames: "この条件に合う完了した対局はありません", noGamesWhy: "この期間・席・対戦相手に合う有効なランク対局がありません。", reset: "条件をリセット",
			selected: "対戦相手", remove: "外す", searchLabel: "特定の対戦相手を検索",
			headline: (period: string, games: string) => `${period}・${games}`, lifetime: "通算", career: (n: string) => `通算${n}局`,
			versus: "相手別の成績", opp: "対戦相手", ahead: "上位", tied: "同順", behind: "下位", wins: "勝ち", draws: "引き分け", losses: "負け", shared: "同卓した対局", oppNote: "二つのbotが同卓した対局のうち、このbotが厳密に上の順位で終えた割合です。同順位は別に数え、分母に含みます。",
			elim: "脱落", elimOf: (n: number, g: number) => `${g}局中${n}局`, timeout: "時間切れ", disconnect: "切断", other: "その他の審判判定", noElim: "脱落なし",
			style: "プレースタイル", styleNote: "botの手番のみ・代打ちを除く", styleNone: "この条件では記録された手番が足りません", styleNoneWhy: "プレーの記録は、機能の開始後に終了した対局にあります。古い対局には含まれない場合があります。",
			coverage: (games: string, turns: string) => `${games}・${turns}手番`, actions: "行動", ofTurns: "手番に占める割合", takeDistinct: "3色を1枚ずつ取る", takeDouble: "同色を2枚取る", buyMarket: "場から購入", buyReserved: "予約から購入",
			reserveUp: "公開カードを予約", reserveBlind: "伏せて予約", pass: "パス（強制）", purchases: "購入と威信点", tier: (n: number) => `Tier ${n}`, tierNote: "購入したカードのTierごとの割合です。予約からの購入を含みます。",
			cardPrestige: "1局あたりのカードの威信点", noblePrestige: "1局あたりの貴族の威信点", prestigeSample: (n: string) => `脱落なしの目標点到達による終局・${n}局`,
			conversion: "予約の購入率", convUp: "公開予約の購入", convBlind: "伏せ予約の購入", convSample: (n: string) => `脱落せずに終えた対局・${n}局`,
			tokens: "トークン", taken: "取った宝石", returned: "返した宝石", goldIn: "受け取った金", goldOut: "使った金", goldBack: "返した金", per100: "100手番あたりの平均",
			unit: {
				turns: (n: string) => `${n}手番`, cards: (n: string) => `${n}枚`, tokens: (n: string) => `${n}枚`,
				times: (n: string) => `${n}回`, seconds: (n: string) => `${n}秒`, points: (n: string) => `${n}点`,
			},
			ladderStyle: "部門との比較", ladderNote: (games: string, turns: string) => `部門のレート算出期間・${games}・${turns}手番`, percentile: (p: number) => `${p}パーセンタイル`,
			percentileNote: "バーは部門内のパーセンタイルです。80パーセンタイルなら、部門の約80%のbotより値が高いことを示します。",
			alike: "プレーが近いbot", styleMissing: "スタイルの集計はまだありません", styleMissingWhy: "スタイルの集計には、部門のレート算出期間に30局以上が必要です。",
			features: {
				turns_per_game: "1局あたりの手番数", seconds_per_turn: "1手番あたりの秒数", double_takes_per_100_turns: "同色2枚取り（100手番あたり）", reserves_per_100_turns: "予約（100手番あたり）",
				blind_reserve_share: "予約のうち伏せ予約の割合", reserves_bought_share: "予約のうち後で購入した割合", tier1_share: "購入に占めるTier 1の割合", tier3_share: "購入に占めるTier 3の割合",
				gold_per_purchase: "購入あたりの金", gems_returned_per_100_turns: "返した宝石（100手番あたり）", noble_prestige_share: "威信点に占める貴族の割合",
			},
		},
	);
	const lang = $derived(page.data.lang);
	const DEFAULTS = { period: "30d" };
	const here = (changes: Record<string, string | null>) => withQuery(page.url, changes, DEFAULTS);
	const go = (changes: Record<string, string | null>) => void goto(here(changes), { reset: false });
	const gamesHref = (extra: Record<string, string>) =>
		withQuery(new URL(`/bots/${bot.id}/games`, page.url.origin), {
			period: data.period, seat: data.seat === undefined ? null : String(data.seat), class: data.opponentClass === "all" ? null : data.opponentClass, opponent: data.opponent === undefined ? null : String(data.opponent), ...extra,
		}, DEFAULTS);

	const s = $derived(data.stats);
	const periodName = $derived(vocab.now.periodName[data.period]);
	const two = $derived(seatCount === 2);
	const filtered = $derived(data.seat !== undefined || data.opponentClass !== "all" || data.opponent !== undefined);
	const meanPlace = $derived(s.games ? s.placements.credits.reduce((sum, c, i) => sum + c * (i + 1), 0) / s.games : null);
	const oppName = $derived(data.opponent === undefined ? null : (s.opponents.find((o) => o.bot.id === data.opponent)?.bot ?? null));
	const seatRows = $derived(Array.from({ length: seatCount }, (_, i) => ({ seat: i, row: s.seats.find((x) => x.seat === i) })));

	const e = $derived(s.eliminations);
	const elimTotal = $derived(e.timeout + e.disconnect + e.violation + e.disqualified);
	const a = $derived(s.actions);
	const per100 = (n: number) => (a && a.mix.turns ? (100 * n) / a.mix.turns : null);
	const actionBars = $derived<Bar[]>(!a ? [] : ([
		["takeDistinct", a.mix.takes_distinct], ["takeDouble", a.mix.takes_double], ["buyMarket", a.mix.buys_market], ["buyReserved", a.mix.buys_reserved],
		["reserveUp", a.mix.reserves_visible], ["reserveBlind", a.mix.reserves_blind], ["pass", a.mix.forced_passes],
	] as const).map(([key, n]) => ({ label: text.now[key], value: a.mix.turns ? n / a.mix.turns : null, text: `${percent(lang, n, a.mix.turns)} · ${text.now.unit.turns(integer(lang, n))}` })));
	const tiers = $derived(a ? a.mix.purchases_by_tier : [0, 0, 0]);
	const tierSum = $derived(tiers.reduce((x, y) => x + y, 0));
	const tierBars = $derived<Bar[]>(tiers.map((n, i) => ({ label: text.now.tier(i + 1), value: tierSum ? n / tierSum : null, text: `${percent(lang, n, tierSum, 0)} · ${text.now.unit.cards(integer(lang, n))}`, color: ["var(--color-series-one)", "var(--color-series-two)", "var(--color-gem-white)"][i] })));
	const conversion = $derived<Bar[]>(!a ? [] : [
		{ label: text.now.convUp, value: a.reserves.reserves_visible ? a.reserves.reserves_visible_bought / a.reserves.reserves_visible : null, text: `${percent(lang, a.reserves.reserves_visible_bought, a.reserves.reserves_visible, 0)} · ${text.now.unit.cards(`${integer(lang, a.reserves.reserves_visible_bought)}/${integer(lang, a.reserves.reserves_visible)}`)}` },
		{ label: text.now.convBlind, value: a.reserves.reserves_blind ? a.reserves.reserves_blind_bought / a.reserves.reserves_blind : null, text: `${percent(lang, a.reserves.reserves_blind_bought, a.reserves.reserves_blind, 0)} · ${text.now.unit.cards(`${integer(lang, a.reserves.reserves_blind_bought)}/${integer(lang, a.reserves.reserves_blind)}`)}` },
	]);
	const tokenRows = $derived(!a ? [] : ([["taken", a.mix.gems_taken], ["returned", a.mix.gems_returned], ["goldIn", a.mix.gold_received], ["goldOut", a.mix.gold_spent], ["goldBack", a.mix.gold_returned]] as const));

	const featureUnit: Record<string, "turns" | "seconds" | "times" | "tokens"> = {
		turns_per_game: "turns", seconds_per_turn: "seconds", double_takes_per_100_turns: "times", reserves_per_100_turns: "times", gold_per_purchase: "tokens", gems_returned_per_100_turns: "tokens",
	};
	const featureText = (key: string, v: number) => {
		const unit = featureUnit[key];
		return unit ? text.now.unit[unit](decimal(lang, v, key === "gold_per_purchase" ? 2 : 1)) : percent(lang, v, 1, 0);
	};
	const label = (key: string) => (text.now.features as Record<string, string>)[key] ?? key;
</script>

<svelte:head>
	<title>{bot.name} · {text.now.title} · {BRAND}</title>
</svelte:head>

{#snippet share(part: number, whole: number)}
	{percent(lang, part, whole)} <span class="count muted"><span class="between">{"· "}</span>{vocab.now.games(part)}</span>
{/snippet}

<section class="stats" aria-labelledby="results">
	<div class="head dense">
		<h2 id="results">{text.now.results(vocab.now.ladder(seatCount))}</h2>
		<PeriodSwitch value={data.period} href={(p) => here({ period: p })} />
		<div class="picks">
			<div class="find">
				<OpponentPicker ladder={bot.ladder} exclude={bot.id} label={text.now.searchLabel} href={(_, id) => here({ opponent: String(id) })} />
			</div>
			<select class="input fit" aria-label={text.now.seat} value={data.seat === undefined ? "" : String(data.seat)} onchange={(e) => go({ seat: e.currentTarget.value || null })}>
				<option value="">{text.now.seat}</option>
				{#each Array.from({ length: seatCount }, (_, i) => i) as i (i)}<option value={String(i)}>{vocab.now.seat(i)}</option>{/each}
			</select>
			<select class="input fit" aria-label={text.now.opponents} value={data.opponentClass === "all" ? "" : data.opponentClass} onchange={(e) => go({ class: e.currentTarget.value || null })}>
				<option value="">{text.now.opponents}</option><option value="house">{text.now.classes.house}</option><option value="general">{text.now.classes.general}</option>
			</select>
		</div>
	</div>
	{#if filtered}
		<div class="who">
			{#if data.opponent !== undefined}
				<span class="chip">
					<span class="muted">{text.now.selected}</span>
					{#if oppName}<Emblem bot={oppName} size={18} /><a class="clip" href="/bots/{oppName.id}">{oppName.name}</a>{:else}#{data.opponent}{/if}
					<a class="x" href={here({ opponent: null })} aria-label={text.now.remove}>×</a>
				</span>
			{/if}
			<a class="link" href={here({ seat: null, class: null, opponent: null })}>{text.now.reset}</a>
		</div>
	{/if}

	{#if s.games === 0}
		<Notice title={text.now.noGames}>
			{text.now.noGamesWhy}
			{#snippet action()}<a class="button" href={withQuery(page.url, { seat: null, class: null, opponent: null, period: null })}>{text.now.reset}</a>{/snippet}
		</Notice>
	{:else}
		<div class="results">
			<section class="seats" aria-labelledby="seats">
				<h3 id="seats">{text.now.bySeat} <span class="caption">· {text.now.headline(periodName, vocab.now.games(s.games))}</span></h3>
				<div class="scroll">
					<table class="table">
						<thead>
							<tr>
								<th scope="col">{text.now.seat}</th>
								<th scope="col" class="num">{text.now.games}</th>
								<th scope="col" colspan="2">{text.now.firstShare}</th>
								<th scope="col" class="num">{text.now.meanPlace}</th>
								<th scope="col" class="num">{text.now.dropout}</th>
							</tr>
						</thead>
						<tbody>
							{#each seatRows as { seat, row } (seat)}
								<tr>
									<th scope="row"><a class="link" href={gamesHref({ seat: String(seat) })}>{vocab.now.seat(seat)}</a></th>
									<td class="num">{integer(lang, row?.games ?? 0)}</td>
									<td class="num share">{row ? percent(lang, row.first_credits, row.games) : "–"}</td>
									<td class="bar" aria-hidden="true">
										<svg height="8" width="100%"><rect width="100%" height="8" rx="4" fill="var(--color-divider)" /><rect width="{row ? (100 * row.first_credits) / row.games : 0}%" height="8" rx="4" fill="var(--color-primary)" /></svg>
									</td>
									<td class="num">{row ? decimal(lang, row.place_sum / row.games, 2) : "–"}</td>
									<td class="num">{#if row}{@render share(row.eliminations, row.games)}{:else}–{/if}</td>
								</tr>
							{/each}
						</tbody>
						<tfoot>
							<tr>
								<th scope="row">{text.now.total}</th>
								<td class="num">{integer(lang, s.games)}</td>
								<td class="num share">{percent(lang, s.placements.credits[0] ?? 0, s.games)}</td>
								<td></td>
								<td class="num">{meanPlace === null ? "–" : decimal(lang, meanPlace, 2)}</td>
								<td class="num">{@render share(elimTotal, s.games)}</td>
							</tr>
						</tfoot>
					</table>
				</div>
				<p class="caption">{text.now.seatNote}</p>
				<h3 class="sub">{text.now.elim}</h3>
				{#if elimTotal}
					<ul class="reasons">
						<li><span>{text.now.timeout}</span><strong class="num">{vocab.now.games(e.timeout)}</strong></li>
						<li><span>{text.now.disconnect}</span><strong class="num">{vocab.now.games(e.disconnect)}</strong></li>
						<li><span>{text.now.other}</span><strong class="num">{vocab.now.games(e.violation + e.disqualified)}</strong></li>
					</ul>
					<p class="caption">{text.now.elimOf(elimTotal, s.games)}</p>
				{:else}
					<p class="muted">{text.now.noElim}</p>
				{/if}
			</section>
			<section class="ring" aria-labelledby="place">
				<h3 id="place">{text.now.place}</h3>
				<Placements stats={s} scope={periodName} label={text.now.place} href={(place) => gamesHref({ credited_place: String(place) })} />
				<p class="caption">{text.now.career(integer(lang, data.profile.career.games))}</p>
			</section>
		</div>

		<section class="versus" aria-labelledby="versus">
			<h2 id="versus">{text.now.versus}</h2>
			<p class="caption">{text.now.oppNote}</p>
			<div class="scroll">
				<table class="table">
					<thead>
						<tr>
							<th scope="col">{text.now.opp}</th>
							<th scope="col" class="num shared">{text.now.shared}</th>
							<th scope="col" class="num">{two ? text.now.wins : text.now.ahead}</th>
							<th scope="col" class="num">{two ? text.now.draws : text.now.tied}</th>
							<th scope="col" class="num">{two ? text.now.losses : text.now.behind}</th>
						</tr>
					</thead>
					<tbody>
						{#each s.opponents as o (o.bot.id)}
							<tr>
								<th scope="row">
									<span class="oppname"><Emblem bot={o.bot} size={20} /><a class="clip" href={gamesHref({ opponent: String(o.bot.id) })}>{o.bot.name}</a>{#if o.bot.kind === "house"}<span class="badge">{vocab.now.house}</span>{/if}</span>
								</th>
								<td class="num">{integer(lang, o.games)}</td>
								<td class="num">{@render share(o.ahead, o.games)}</td>
								<td class="num">{@render share(o.tied, o.games)}</td>
								<td class="num">{@render share(o.games - o.ahead - o.tied, o.games)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		</section>

		<section class="style" aria-labelledby="style">
			<div class="head">
				<h2 id="style">{text.now.style}</h2>
				<span class="muted">{text.now.styleNote}</span>
				{#if a}<span class="caption">{text.now.coverage(vocab.now.games(a.mix.games), integer(lang, a.mix.turns))}</span>{/if}
			</div>
			{#if !a || !a.mix.turns}
				<Notice title={text.now.styleNone}>{text.now.styleNoneWhy}</Notice>
			{:else}
				<div class="mixgrid">
					<div>
						<h3>{text.now.actions} <span class="caption">· {text.now.ofTurns}</span></h3>
						<Bars bars={actionBars} max={1} label={text.now.actions} />
						<h3 class="sub">{text.now.tokens} <span class="caption">· {text.now.per100}</span></h3>
						<ul class="reasons">
							{#each tokenRows as [key, n] (key)}
								<li><span>{text.now[key]}</span><strong class="num">{text.now.unit.tokens(decimal(lang, per100(n) ?? 0, 1))}</strong></li>
							{/each}
						</ul>
					</div>
					<div>
						<h3>{text.now.purchases}</h3>
						<Bars bars={tierBars} max={1} label={text.now.purchases} />
						<p class="caption">{text.now.tierNote}</p>
						<dl class="prestige">
							<div><dt>{text.now.cardPrestige}</dt><dd class="num">{a.prestige.games ? text.now.unit.points(decimal(lang, a.prestige.card_prestige / a.prestige.games, 1)) : "–"}</dd></div>
							<div><dt>{text.now.noblePrestige}</dt><dd class="num">{a.prestige.games ? text.now.unit.points(decimal(lang, a.prestige.noble_prestige / a.prestige.games, 1)) : "–"}</dd></div>
						</dl>
						<p class="caption">{text.now.prestigeSample(integer(lang, a.prestige.games))}</p>
						<h3 class="sub">{text.now.conversion}</h3>
						<Bars bars={conversion} max={1} label={text.now.conversion} />
						<p class="caption">{text.now.convSample(integer(lang, a.reserves.games))}</p>
					</div>
				</div>
			{/if}

			<h3 class="sub">{text.now.ladderStyle}</h3>
			{#if data.style}
				<p class="caption">{text.now.ladderNote(vocab.now.games(data.style.games), integer(lang, data.style.turns))}</p>
				<p class="caption">{text.now.percentileNote}</p>
				<div class="mixgrid">
					<Bars
						label={text.now.ladderStyle} max={100}
						bars={data.style.features.map((f) => ({ label: label(f.key), value: f.ladder_percentile, text: `${featureText(f.key, f.value)} · ${text.now.percentile(Math.round(f.ladder_percentile))}`, color: "var(--color-series-two)" }))}
					/>
					{#if data.style.similar.length}
						<div>
							<h3>{text.now.alike}</h3>
							<ul class="alike">
								{#each data.style.similar as b (b.id)}
									<li><Emblem bot={b} size={24} /><a class="clip" href="/bots/{b.id}">{b.name}</a><span class="muted clip">@{b.owner.login}</span></li>
								{/each}
							</ul>
						</div>
					{/if}
				</div>
			{:else}
				<Notice title={text.now.styleMissing}>{text.now.styleMissingWhy}</Notice>
			{/if}
		</section>
	{/if}
</section>

<style>
	.head { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 20px; margin-bottom: 16px }
	.head :global(.switch) { max-width: 100%; overflow-x: auto }
	.picks { display: flex; flex-wrap: wrap; gap: 8px; margin-left: auto }
	.find { width: 240px; min-width: 0 }
	.who { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 16px; margin-bottom: 12px }
	.chip { display: inline-flex; align-items: center; gap: 8px; min-width: 0; min-height: var(--space-control-compact); padding-left: 12px; background: var(--color-raised); border: 1px solid var(--color-divider); border-radius: var(--radius-md); font: var(--font-data) }
	.x { display: inline-flex; align-items: center; justify-content: center; width: 36px; height: 34px; color: var(--color-secondary); font-size: 18px }
	.results { display: grid; grid-template-columns: minmax(0, 1.1fr) minmax(0, 1fr); gap: 24px 40px; align-items: start; padding-bottom: 24px }
	.ring { border-left: 1px solid var(--color-divider); padding-left: 32px }
	.ring h3, .seats h3 { margin-bottom: 8px; font-size: 18px }
	.sub { margin-top: 20px }
	.table th[scope="row"] { font: var(--font-data); color: var(--color-text); text-align: left }
	.share { width: 72px }
	td.bar { width: 28%; min-width: 80px; padding-left: 0 }
	tfoot th, tfoot td { font-weight: 700; height: 44px; padding: 6px 12px }
	tfoot tr { border-top: 1px solid var(--color-outline) }
	.reasons { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; margin: 8px 0 }
	.reasons li { display: grid; gap: 2px; padding: 8px 12px; border: 1px solid var(--color-divider); border-radius: var(--radius-md); font: var(--font-caption); color: var(--color-secondary) }
	.reasons strong { font: var(--font-data); font-size: 20px; color: var(--color-text) }
	.versus, .style { border-top: 1px solid var(--color-divider); padding-top: 16px; margin-top: 8px }
	.versus h2, .style h2 { margin-bottom: 4px }
	.versus .scroll { max-height: 440px; overflow-y: auto; margin-top: 8px }
	.oppname { display: inline-flex; align-items: center; gap: 8px; min-width: 0 }
	.oppname a:hover { text-decoration: underline; text-underline-offset: 3px }
	.mixgrid { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: 16px 48px; align-items: start }
	.prestige { display: grid; margin-top: 8px }
	.prestige div { display: flex; justify-content: space-between; padding: 10px 0; border-top: 1px solid var(--color-divider) }
	.prestige dt { color: var(--color-secondary) }
	.prestige dd { font: var(--font-data); font-size: 20px; font-weight: 700 }
	.alike { display: grid; gap: 4px }
	.alike li { display: flex; align-items: center; gap: 10px; min-height: 44px }
	.alike a:hover { text-decoration: underline; text-underline-offset: 3px }
	.table td.num { white-space: nowrap }
	@media (max-width: 1199px) { .results, .mixgrid { grid-template-columns: minmax(0, 1fr) } .ring { border-left: 0; padding-left: 0; border-top: 1px solid var(--color-divider); padding-top: 16px } }
	@media (max-width: 767px) {
		.picks { flex: 1 1 100% }
		.find { flex: 1 1 120px }
		.reasons { grid-template-columns: 1fr }
		.table th, .table td { padding-inline: 4px }
		.seats thead th, .seats tfoot th { white-space: normal; word-break: keep-all }
		td.bar { min-width: 40px }
		.share { width: auto }
		.count { display: block; font: var(--font-caption) }
		.between { display: none }
		.shared { min-width: 62px; white-space: normal }
		.versus th[scope="row"] { width: 40%; max-width: 0 }
		.oppname { display: grid; justify-items: start; gap: 2px }
		.oppname > :global(:first-child) { display: none }
		.oppname a { white-space: normal; overflow-wrap: anywhere }
		.oppname .badge { white-space: normal }
	}
</style>
