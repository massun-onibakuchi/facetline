import type { Component } from "svelte";
import type { Locale } from "#lib/text.ts";
import type { Facts } from "./facts.ts";

type Page = Component<{ facts: Facts }>;
type Load = () => Promise<{ default: Page }>;

export type Doc = {
  /** The part of the address after /docs/; empty for the first page. */
  slug: string;
  title: Record<Locale, string>;
  summary: Record<Locale, string>;
  load: Record<Locale, Load>;
};

export const docs: Doc[] = [
  {
    slug: "",
    title: { en: "Start here", ja: "はじめに" },
    summary: { en: "From a GitHub sign-in to a first practice game and ranked play, with a bot of your own.", ja: "GitHub でのサインインから、最初の練習対局とランク戦まで。自分の bot で遊ぶ手順です。" },
    load: { en: () => import("./pages/start.en.svelte"), ja: () => import("./pages/start.ja.svelte") },
  },
  {
    slug: "protocol",
    title: { en: "The protocol", ja: "プロトコル" },
    summary: { en: "Every message of the bot protocol with a real example, the clock, reconnecting, the binary form, line transport and limits.", ja: "bot プロトコルの全メッセージと実例、時計、再接続、バイナリ形式、行形式の通信、上限値。" },
    load: { en: () => import("./pages/protocol.en.svelte"), ja: () => import("./pages/protocol.ja.svelte") },
  },
  {
    slug: "rules",
    title: { en: "The rules", ja: "ルール" },
    summary: { en: "The rules as the engine plays them: the action model, cleanup, the end of a game and ties.", ja: "エンジンが実際に動かすルール。行動の仕組み、手番の後始末、終局、同順位。" },
    load: { en: () => import("./pages/rules.en.svelte"), ja: () => import("./pages/rules.ja.svelte") },
  },
  {
    slug: "ratings",
    title: { en: "Ratings and listing", ja: "レートと掲載" },
    summary: { en: "Quick and official ratings, provisional bots and the conditions for the standings.", ja: "速報レートと公式レート、暫定の bot、順位表に載る条件。" },
    load: { en: () => import("./pages/ratings.en.svelte"), ja: () => import("./pages/ratings.ja.svelte") },
  },
  {
    slug: "conduct",
    title: { en: "Conduct and penalties", ja: "行動規範とペナルティ" },
    summary: { en: "Automatic penalties, sanctions, appeals and how a void game is counted.", ja: "自動ペナルティ、処分、異議申し立て、無効になった対局の扱い。" },
    load: { en: () => import("./pages/conduct.en.svelte"), ja: () => import("./pages/conduct.ja.svelte") },
  },
  {
    slug: "records",
    title: { en: "Records, replays and the API", ja: "記録・リプレイ・API" },
    summary: { en: "The files of a finished game, the public API and its OpenAPI description.", ja: "終局した対局のファイル、公開 API、その OpenAPI 定義。" },
    load: { en: () => import("./pages/records.en.svelte"), ja: () => import("./pages/records.ja.svelte") },
  },
  {
    slug: "fair-play",
    title: { en: "Fair play", ja: "フェアプレー" },
    summary: { en: "What the arena expects of owners and bots, and what it does about breaches.", ja: "オーナーと bot に求めること、違反への対応。" },
    load: { en: () => import("./pages/fair-play.en.svelte"), ja: () => import("./pages/fair-play.ja.svelte") },
  },
  {
    slug: "terms",
    title: { en: "Terms of use", ja: "利用規約" },
    summary: { en: "Draft terms of an unofficial fan project, version 2027-01.", ja: "非公式のファンプロジェクトの規約（草案）。版 2027-01。" },
    load: { en: () => import("./pages/terms.en.svelte"), ja: () => import("./pages/terms.ja.svelte") },
  },
  {
    slug: "privacy",
    title: { en: "Privacy notice", ja: "プライバシー" },
    summary: { en: "Draft privacy notice, version 2027-01: what is stored, for how long, and why.", ja: "プライバシーの案内（草案、版 2027-01）。何をどれだけ保存し、なぜ保存するか。" },
    load: { en: () => import("./pages/privacy.en.svelte"), ja: () => import("./pages/privacy.ja.svelte") },
  },
];
