import type { Notification } from "@facetline/client";
import { time } from "#lib/format.ts";
import { type Locale, words } from "#lib/text.ts";
import { terms } from "./sanctions.ts";

export type Described = { title: string; detail?: string; href?: string };

const text = words(
  {
    kinds: {
      bot_validated: "A bot was validated",
      bot_revalidate: "A bot has to be validated again",
      bot_cooldown: "A bot is held back from ranked play",
      bot_listed: "A bot joined the standings",
      bot_unlisted: "A bot left the standings",
      rank_changed: "A bot's rank changed",
      sanction: "A sanction on your account",
      appeal_decided: "An appeal was decided",
      games_voided: "Games were voided",
      rules_change: "A rules change was announced",
      maintenance: "Maintenance was announced",
    },
    validated: (bot: string) => `${bot} is validated`,
    validatedNote: "It can play ranked games now.",
    revalidate: (bot: string) => `${bot} has to play a practice game again`,
    cooldown: (bot: string) => `${bot} is held back from ranked play`,
    until: (when: string) => `Until ${when}.`,
    listed: (bot: string) => `${bot} joined the standings`,
    unlisted: (bot: string) => `${bot} left the standings`,
    rank: (rank: number) => `Rank ${rank}`,
    changed: (bot: string, before: string, after: string) => `${bot}: rank ${before} → ${after}`,
    unranked: "unranked",
    sanction: (level: string) => `${level} on your account`,
    appeal: (outcome: string) => `Your appeal was decided: ${outcome}`,
    voided: (games: number, kind: string) => `${games} ${games === 1 ? "game was" : "games were"} voided (${kind})`,
    voidedNote: "Ratings and standings are computed again without them.",
    games: (ids: string) => `Games: ${ids}.`,
  },
  {
    kinds: {
      bot_validated: "bot が検証されました",
      bot_revalidate: "bot の再検証が必要です",
      bot_cooldown: "bot がランク戦から外れています",
      bot_listed: "bot が Ranking に載りました",
      bot_unlisted: "bot が Ranking から外れました",
      rank_changed: "bot の順位が変わりました",
      sanction: "アカウントへの処分",
      appeal_decided: "異議申し立てに結論が出ました",
      games_voided: "対局が無効になりました",
      rules_change: "ルールの変更が告知されました",
      maintenance: "メンテナンスが告知されました",
    },
    validated: (bot: string) => `${bot} が検証されました`,
    validatedNote: "ランク戦に出られます。",
    revalidate: (bot: string) => `${bot} は練習対局でもう一度検証が必要です`,
    cooldown: (bot: string) => `${bot} はランク戦から外れています`,
    until: (when: string) => `${when} まで。`,
    listed: (bot: string) => `${bot} が Ranking に載りました`,
    unlisted: (bot: string) => `${bot} が Ranking から外れました`,
    rank: (rank: number) => `${rank} 位`,
    changed: (bot: string, before: string, after: string) => `${bot}：順位 ${before} → ${after}`,
    unranked: "順位なし",
    sanction: (level: string) => `アカウントへの処分：${level}`,
    appeal: (outcome: string) => `異議申し立てに結論が出ました：${outcome}`,
    voided: (games: number, kind: string) => `${games} 局が無効になりました（${kind}）`,
    voidedNote: "レートと Ranking は、その対局を除いて計算し直されます。",
    games: (ids: string) => `対象の対局：${ids}。`,
  },
);

/** The text a table of words holds for a key. */
function name(table: object, key: string): string | undefined {
  const value = new Map(Object.entries(table)).get(key);
  return typeof value === "string" ? value : undefined;
}

/** What a notification says, from the values its payload carries. */
export function describe(note: Notification, lang: Locale): Described {
  const t = text.in(lang);
  const words = terms.in(lang);
  const v = new Map<string, unknown>(Object.entries(note.payload));
  const str = (key: string): string => (typeof v.get(key) === "string" ? String(v.get(key)) : "");
  const num = (key: string): number | null => (typeof v.get(key) === "number" ? Number(v.get(key)) : null);
  const ids = Array.isArray(v.get("game_ids")) ? (v.get("game_ids") as number[]) : [];
  const games = ids.length ? t.games(ids.slice(0, 10).map((id) => `#${id}`).join(", ") + (ids.length > 10 ? " …" : "")) : "";
  const until = (key: string): string => (str(key) ? t.until(time(lang, str(key), "minute")) : "");
  const bot = str("bot");
  const botId = num("bot_id");
  const own = botId === null ? undefined : `/me/bots/${botId}`;
  const profile = botId === null ? undefined : `/bots/${botId}`;
  const rank = (key: string): string => (num(key) === null ? t.unranked : String(num(key)));
  const titles = v.get("title");
  switch (note.kind) {
    case "bot_validated": return { title: t.validated(bot), detail: t.validatedNote, href: own };
    case "bot_revalidate": return { title: t.revalidate(bot), href: own };
    case "bot_cooldown": return { title: t.cooldown(bot), detail: until("until"), href: own };
    case "bot_listed": return { title: t.listed(bot), detail: num("rank") === null ? undefined : t.rank(num("rank") ?? 0), href: profile };
    case "bot_unlisted": return { title: t.unlisted(bot), href: profile };
    case "rank_changed": return { title: t.changed(bot, rank("before"), rank("after")), href: profile };
    case "sanction": {
      const detail = [name(words.category, str("category")), until("ends_at"), str("note"), games].filter(Boolean).join(" ");
      return { title: t.sanction(name(words.level, str("level")) ?? str("level")), detail, href: "/me/account#sanctions" };
    }
    case "appeal_decided":
      return { title: t.appeal(name(words.outcome, str("outcome")) ?? str("outcome")), detail: [until("ends_at"), str("note")].filter(Boolean).join(" "), href: "/me/account#sanctions" };
    case "games_voided":
      return { title: t.voided(num("games") ?? 0, name(words.void, str("kind")) ?? str("kind")), detail: `${t.voidedNote} ${games}`, href: ids.length ? `/games/${ids[0]}` : undefined };
    case "rules_change":
    case "maintenance":
      return { title: (titles && typeof titles === "object" ? name(titles, lang) : undefined) ?? name(t.kinds, note.kind) ?? note.kind, detail: until("effective_at"), href: "/news" };
  }
}

/** What each kind of notification is called. */
export const labels = (lang: Locale) => text.in(lang).kinds;
