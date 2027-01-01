import { BRAND } from "#lib/brand.ts";
import type { Catalog, EliminationReason, Termination } from "@facetline/client";
import type { Summary, ViewerState } from "@facetline/viewer";
import { type Locale, words } from "#lib/text.ts";

export const COLORS = ["white", "blue", "green", "red", "black", "gold"] as const;
export const GEMS = {
  en: COLORS,
  ja: ["白", "青", "緑", "赤", "黒", "金"],
} as const;

const EN_ORDINAL = ["1st", "2nd", "3rd", "4th"];

export const text = words(
  {
    arena: "Arena", replays: "Replays", crumbs: "Where you are", game: (id: number) => `Game #${id}`, ladder: (l: string) => l.toUpperCase(),
    live: "Live", finished: "Finished", aborted: "Aborted", publishing: "Publishing the replay",
    band: (low: number, high: number) => `Table average ${low}–${high}`,
    reconnecting: "Reconnecting. What you see may be out of date.", polling: "Updating once a second",
    ended: "The game is over. The replay is being published; the last position stays here until it is.",
    endedLate: "The replay is not published yet. Try again in a moment.", retry: "Try again",
    lostGame: "This game was aborted and has no replay.", lostFiles: "The replay could not be loaded.", lostCatalog: "The cards could not be loaded.",
    privateLive: "Names are shown when the game ends.",
    termination: (t: Termination) => ({ target_score: "A seat reached the target score", turn_cap: "Turn limit reached", arena_end: "Ended by the arena" })[t],
    finishedAt: "Finished", practice: "Practice game", mine: "My bots",
    seat: (n: number) => `Seat ${n}`, points: (n: number) => `${n} pts`, pointsLong: (n: number) => (n === 1 ? "1 point" : `${n} points`), clock: "Time left",
    tokens: "Tokens", bonuses: "Bonuses", reserved: (n: number | string) => `Reserved ${n}`, nobles: (n: number | string) => `Nobles ${n}`, out: "Eliminated", unknown: "No position yet",
    toMove: "To move", standin: "Stand-in", house: "House bot",
    eliminated: (r: EliminationReason) => `Eliminated: ${({ timeout: "out of time", disconnect: "disconnected", violation: "illegal moves", disqualified: "disqualified" })[r]}`,
    place: (n: number) => EN_ORDINAL[n - 1] ?? `${n}th`, ratingChange: "Quick rating change",
    boardLabel: "Game board", boardHelp: "← → step, Space plays, Home and End jump",
    inspect: "Details", close: "Close", cost: "Cost", requires: "Needs", tier: (n: number) => `Tier ${n}`, bonus: "Bonus", inBank: (n: number) => `${n} in the bank`, deck: "Deck",
    cardTitle: (id: number) => `Card ${id}`, nobleTitle: (id: number) => `Noble ${id}`, stackTitle: "Gems",
    transport: "Playback", first: "First position", previous: "Previous step", play: "Play", pause: "Pause", next: "Next step", last: "Last position",
    back: "Back", forward: "Forward", follow: "Live", following: "Following the newest step", position: "Position in the game",
    speed: "Speed", counter: (d: number, of: number) => `Decision ${d} of ${of}`, automatic: "Automatic move", atEnd: "End of the game", atStart: "Start",
    turn: (n: number) => `Turn ${n}`, now: "Shown position",
    view: "View", viewPublic: "Public view", viewSeat: (n: number) => `Seat ${n}'s view`, viewAll: "Everything revealed",
    share: "Share", shareLink: "Link", shareEmbed: "Embed code", copy: "Copy", copied: "Copied", shareHere: "Open at the shown position", shareSend: "Send…", shareClose: "Close sharing",
    open: `Open on ${BRAND}`, embedTitle: (id: number) => `${BRAND} game ${id}`,
    chance: "Win probability", chanceHelp: "Each bot's own estimate of the chance that a seat wins; a tie counts half. Estimates are independent and need not add up to 100%.",
    expected: "Expected place", expectedHelp: "The average of the places a bot expects for a seat, weighted by their probabilities. 1 is best. Estimates of different bots are independent.",
    selfReported: "Self-reported",
    noReport: "No report", noReports: "No bot attached a report to this game.", reportFrom: (seat: number) => `Reported by seat ${seat}`,
    focus: "Forecasts", focusOwn: "Each bot on its own seat", focusTarget: (n: number) => `Every bot on seat ${n}`, focusReporter: (who: string) => `${who} on every seat`, targetSeat: (n: number) => `Seat ${n}`,
    chartAlt: (what: string, n: number) => `${what} by decision, ${n} ${n === 1 ? "line" : "lines"}`, byDecision: "Decision",
    reading: (who: string, share: string) => `${who}: ${share}`, from: (d: number) => `at decision ${d}`, table: "Values as a table", cursorAt: (d: number) => `Decision ${d}`,
    moves: "Moves", movesList: "Moves of the game", num: "#", by: "Seat", action: "Action", time: "Time", auto: "auto", loading: "Loading…", noMoves: "No moves yet.",
    reportOf: "Report", candidates: "Candidates", visits: "visits", nodes: "Search size", note: "Note", value: "Value", noCandidates: "No candidates were reported.",
    selected: "Selected",
    take: "Took", takeNone: "Took nothing", returned: "Returned", reserve: "Reserved", buy: "Bought", pass: "Passed", noble: "Noble", elim: "Eliminated",
    signIn: "Sign in", signInWhy: "Practice games are shown to the person who owns the bots.", notYours: "This practice game is not yours, or has expired.",
    stillPlaying: "This practice game is still being played. It opens here when it ends.",
  },
  {
    arena: "対局一覧", replays: "リプレイ", crumbs: "現在の場所", game: (id: number) => `対局 #${id}`, ladder: (l: string) => l.toUpperCase(),
    live: "ライブ", finished: "終局", aborted: "中止", publishing: "リプレイを公開中",
    band: (low: number, high: number) => `卓の平均レート ${low}–${high}`,
    reconnecting: "再接続しています。表示が古い可能性があります。", polling: "1 秒ごとに更新中",
    ended: "対局が終わりました。リプレイを公開中です。公開されるまで最後の局面を表示します。",
    endedLate: "リプレイはまだ公開されていません。しばらくしてからもう一度お試しください。", retry: "もう一度試す",
    lostGame: "この対局は中止され、リプレイはありません。", lostFiles: "リプレイを読み込めませんでした。", lostCatalog: "カードのデータを読み込めませんでした。",
    privateLive: "名前は対局の終了後に表示されます。",
    termination: (t: Termination) => ({ target_score: "目標得点に到達", turn_cap: "手番の上限に到達", arena_end: "運営側で対局を終了" })[t],
    finishedAt: "終局", practice: "練習対局", mine: "マイbot",
    seat: (n: number) => `席${n}`, points: (n: number) => `${n}点`, pointsLong: (n: number) => `${n}点`, clock: "持ち時間",
    tokens: "宝石", bonuses: "ボーナス", reserved: (n: number | string) => `予約 ${n}`, nobles: (n: number | string) => `貴族 ${n}`, out: "脱落", unknown: "局面はまだありません",
    toMove: "手番", standin: "代打ち", house: "ハウスbot",
    eliminated: (r: EliminationReason) => `脱落: ${({ timeout: "時間切れ", disconnect: "切断", violation: "不正な手", disqualified: "失格" })[r]}`,
    place: (n: number) => `${n}位`, ratingChange: "速報レートの増減",
    boardLabel: "対局の盤面", boardHelp: "← → で1手、スペースで再生、Home と End で最初と最後へ",
    inspect: "詳細", close: "閉じる", cost: "コスト", requires: "必要", tier: (n: number) => `Tier ${n}`, bonus: "ボーナス", inBank: (n: number) => `銀行に${n}個`, deck: "山札",
    cardTitle: (id: number) => `カード ${id}`, nobleTitle: (id: number) => `貴族 ${id}`, stackTitle: "宝石",
    transport: "再生", first: "最初の局面", previous: "1手戻る", play: "再生", pause: "一時停止", next: "1手進む", last: "最後の局面",
    back: "戻る", forward: "進む", follow: "ライブ", following: "最新の手を追っています", position: "対局内の位置",
    speed: "速度", counter: (d: number, of: number) => `判断 ${d} / ${of}`, automatic: "自動で進んだ手", atEnd: "終局", atStart: "開始",
    turn: (n: number) => `${n}手番目`, now: "表示中の局面",
    view: "視点", viewPublic: "観戦者視点", viewSeat: (n: number) => `席${n}の視点`, viewAll: "伏せた予約カードも表示",
    share: "共有", shareLink: "リンク", shareEmbed: "埋め込みコード", copy: "コピー", copied: "コピーしました", shareHere: "表示中の局面を開く", shareSend: "送る…", shareClose: "共有を閉じる",
    open: `${BRAND} で開く`, embedTitle: (id: number) => `${BRAND} 対局 ${id}`,
    chance: "勝率", chanceHelp: "各 bot が自分で見積もった、その席が勝つ確率です。同順位は半分の勝ちと数えます。見積もりは独立しており、合計が 100% になるとは限りません。",
    expected: "予想順位", expectedHelp: "bot が見積もった各順位の確率で重み付けした、その席の順位の平均です。1 に近いほど上位です。bot ごとの見積もりは独立しています。",
    selfReported: "Botの自己申告",
    noReport: "未提出", noReports: "この対局にレポートを添えた bot はありません。", reportFrom: (seat: number) => `席${seat}の報告`,
    focus: "表示する予想", focusOwn: "各 bot 自身の席", focusTarget: (n: number) => `全 bot による席${n}の予想`, focusReporter: (who: string) => `${who} による全席の予想`, targetSeat: (n: number) => `席${n}`,
    chartAlt: (what: string, n: number) => `判断ごとの${what}、${n} 本の線`, byDecision: "判断",
    reading: (who: string, share: string) => `${who}: ${share}`, from: (d: number) => `判断 ${d} の値`, table: "値を表で見る", cursorAt: (d: number) => `判断 ${d}`,
    moves: "手の一覧", movesList: "対局の手の一覧", num: "#", by: "席", action: "手", time: "時間", auto: "自動", loading: "読み込み中…", noMoves: "まだ手がありません。",
    reportOf: "レポート", candidates: "候補手", visits: "訪問", nodes: "探索量", note: "メモ", value: "評価", noCandidates: "候補手は報告されていません。",
    selected: "選択中",
    take: "取得", takeNone: "取得なし", returned: "返却", reserve: "予約", buy: "購入", pass: "パス", noble: "貴族", elim: "脱落",
    signIn: "サインイン", signInWhy: "練習対局は bot の持ち主にだけ表示されます。", notYours: "この練習対局はあなたのものではないか、期限が切れています。",
    stillPlaying: "この練習対局は進行中です。終わるとここで開きます。",
  },
);

/** Which turn the shown position belongs to: the one just played, or the one still being settled. */
export function turnOf(st: ViewerState): string {
  const o = st.position?.observation;
  return text.now.turn(o ? o.turn + (o.pending === "cleanup" ? 1 : 0) : 0);
}

type Lang = Locale;
const names = (lang: Lang) => GEMS[lang];

/** A list of gem counts as words: "1 white, 2 blue". */
export function gemList(lang: Lang, gems: readonly number[]): string {
  const parts = gems.flatMap((n, i) => (n > 0 ? (lang === "ja" ? [`${names(lang)[i]}${n}`] : [`${n} ${names(lang)[i]}`]) : []));
  return parts.join(lang === "ja" ? "、" : ", ");
}

export function cardWords(lang: Lang, catalog: Catalog | null, id: number | null, tier: number): string {
  const card = id === null ? undefined : catalog?.cards.find((c) => c.id === id);
  if (!card) return lang === "ja" ? `Tier ${tier}のカード` : `a tier ${tier} card`;
  const bonus = names(lang)[COLORS.indexOf(card.bonus)]!;
  return lang === "ja" ? `Tier ${card.tier}の${bonus}カード（${card.prestige}点）` : `a tier ${card.tier} ${bonus} card (${card.prestige} ${card.prestige === 1 ? "point" : "points"})`;
}

/** What a step did, as one sentence about the seat that acted. */
export function summary(lang: Lang, s: Summary, catalog: Catalog | null): string {
  const en = lang === "en", ja = lang === "ja";
  switch (s.kind) {
    case "take": {
      const got = s.gems.map((n) => Math.max(n, 0)), gave = s.gems.map((n) => Math.max(-n, 0));
      const out = got.some(Boolean) ? (en ? `Took ${gemList(lang, got)}` : `${gemList(lang, got)}を取得`) : en ? "Took nothing" : "取得なし";
      return gave.some(Boolean) ? `${out}${en ? `, returned ${gemList(lang, gave)}` : `、${gemList(lang, gave)}を返却`}` : out;
    }
    case "reserve": {
      const what = s.source === "deck" ? (s.card === null ? (en ? `an unseen tier ${s.tier} card` : `Tier ${s.tier}の山札の1枚`) : cardWords(lang, catalog, s.card, s.tier)) : cardWords(lang, catalog, s.card, s.tier);
      return en ? `Reserved ${what}${s.gold ? ", took gold" : ""}` : `${what}を予約${s.gold ? "、金を取得" : ""}`;
    }
    case "buy": {
      const what = cardWords(lang, catalog, s.card, s.tier);
      const pay = s.paid.some(Boolean) ? gemList(lang, s.paid) : "";
      return en ? `Bought ${what}${s.source === "reserve" ? " from reserve" : ""}${pay ? ` for ${pay}` : ""}` : `${s.source === "reserve" ? "予約から" : ""}${what}を購入${pay ? `（${pay}）` : ""}`;
    }
    case "pass": return en ? "Passed" : "パス";
    case "discard": return en ? `Returned ${gemList(lang, s.gems.map((n) => -n))}` : `${gemList(lang, s.gems.map((n) => -n))}を返却`;
    case "noble": return en ? `Noble ${s.noble} visited` : `貴族${s.noble}が訪問`;
    case "eliminated": return ja ? `脱落（${text.in(lang).eliminated(s.reason).slice(4)}）` : text.in(lang).eliminated(s.reason);
  }
}

export const sentence = (lang: Lang, parts: Summary[], catalog: Catalog | null): string => parts.map((p) => summary(lang, p, catalog)).join(lang === "ja" ? "。" : ". ");
