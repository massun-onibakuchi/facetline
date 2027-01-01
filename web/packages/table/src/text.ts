import type { Catalog, Observation } from "@facetline/client";
import type { Locale } from "./types.ts";

interface Words {
  gem: string[]; cut: string[];
  board: string; nobles: string; market: string; decks: string; bank: string; players: string;
  tier: (t: number) => string; slot: (n: number) => string;
  card: (tier: number, points: number, bonus: string, cost: string) => string;
  noble: (points: number, req: string) => string;
  empty: string; deck: (tier: number, n: number) => string;
  stack: (gem: string, n: number) => string;
  seat: (seat: number, o: Observation["players"][number], toMove: boolean) => string;
  summary: (o: Observation) => string; points: (n: number) => string; none: string;
  list: (parts: string[]) => string; count: (n: number, gem: string) => string;
}

const EN: Words = {
  gem: ["white", "blue", "green", "red", "black", "gold"],
  cut: ["round", "cushion", "octagon", "triangle", "hexagon", "star"],
  board: "Game board", nobles: "Nobles", market: "Market", decks: "Decks", bank: "Bank", players: "Players",
  tier: (t) => `Tier ${t}`, slot: (n) => `slot ${n}`,
  card: (t, p, b, c) => `Tier ${t} card, ${p} ${p === 1 ? "point" : "points"}, ${b} bonus. Cost: ${c}.`,
  noble: (p, r) => `Noble, ${p} points. Needs ${r}.`,
  empty: "empty", deck: (t, n) => `Tier ${t} deck, ${n} ${n === 1 ? "card" : "cards"}`,
  stack: (g, n) => `${g} gems: ${n}`,
  seat: (s, p, m) => `Seat ${s + 1}${m ? ", to move" : ""}${p.eliminated ? ", eliminated" : ""}: ${p.prestige} points, ${p.reserved.length} reserved, ${p.cards.length} cards, ${p.nobles.length} nobles`,
  summary: (o) => (o.to_move === null ? "Game over." : `Turn ${o.turn}, seat ${o.to_move + 1} to move.`) + (o.final_round ? " Final round." : ""),
  points: (n) => `${n}`, none: "nothing", list: (a) => a.join(", "), count: (n, g) => `${n} ${g}`,
};

const JA: Words = {
  gem: ["白", "青", "緑", "赤", "黒", "金"],
  cut: ["円形", "角丸", "八角形", "三角形", "六角形", "星形"],
  board: "盤面", nobles: "貴族", market: "市場", decks: "山札", bank: "銀行", players: "席",
  tier: (t) => `Tier ${t}`, slot: (n) => `枠${n}`,
  card: (t, p, b, c) => `Tier ${t}のカード、${p}点、${b}のボーナス。コスト: ${c}。`,
  noble: (p, r) => `貴族、${p}点。必要: ${r}。`,
  empty: "空き", deck: (t, n) => `Tier ${t}の山札、${n}枚`,
  stack: (g, n) => `${g}の宝石: ${n}`,
  seat: (s, p, m) => `席${s + 1}${m ? "、手番" : ""}${p.eliminated ? "、脱落" : ""}: ${p.prestige}点、予約${p.reserved.length}、カード${p.cards.length}枚、貴族${p.nobles.length}`,
  summary: (o) => (o.to_move === null ? "終局。" : `${o.turn}手番目、席${o.to_move + 1}の手番。`) + (o.final_round ? "最終ラウンド。" : ""),
  points: (n) => `${n}`, none: "なし", list: (a) => a.join("、"), count: (n, g) => `${g}${n}`,
};

export const words = (l: Locale): Words => (l === "ja" ? JA : EN);

const gemList = (w: Words, gems: number[]): string => {
  const parts = gems.flatMap((n, i) => (n > 0 ? [w.count(n, w.gem[i]!)] : []));
  return parts.length ? w.list(parts) : w.none;
};

export const cardLabel = (l: Locale, c: Catalog["cards"][number]): string => {
  const w = words(l);
  return w.card(c.tier, c.prestige, `${w.gem[["white", "blue", "green", "red", "black"].indexOf(c.bonus)]} (${w.cut[["white", "blue", "green", "red", "black"].indexOf(c.bonus)]})`, gemList(w, c.cost));
};

export const nobleLabel = (l: Locale, n: Catalog["nobles"][number]): string => words(l).noble(n.prestige, gemList(words(l), n.requires));
