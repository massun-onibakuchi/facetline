import { BRAND } from "#lib/brand.ts";
import { Problem } from "@facetline/client";
import { words } from "#lib/text.ts";

const text = words(
  {
    codes: {
      signed_out: "You are signed out. Sign in again.",
      forbidden: "This is not for you.",
      banned: "This account is banned for good.",
      cross_site: `The request did not come from ${BRAND}'s own pages. Reload the page.`,
      edge_sign_in: "Staff tools need the sign-in of the edge first.",
      rate_limited: "Too many requests. Wait a moment.",
      terms_required: "Accept the current terms first.",
      terms_changed: "These are not the current terms. Reload the page.",
      bot_limit_reached: "You have as many bots on this ladder as are allowed. Retire one first.",
      creation_limit_reached: "You registered as many bots on this ladder as are allowed within 30 days.",
      name_taken: "Another bot has this name.",
      name_reserved: "This name could be taken for the arena's own.",
      bad_name: "A name has 3 to 24 letters, digits, spaces or . _ - and starts and ends with a letter or digit.",
      bad_description: "A description is one line of up to 140 characters.",
      bad_url: "The address has to start with https://.",
      renamed_lately: "A bot changes its name at most once in 30 days.",
      not_active: "Only an active bot can be paused.",
      retired: "A retired bot stays as it is.",
      token_limit_reached: "An account has at most 10 tokens. Revoke one first.",
      webhook_limit_reached: "An account has at most 3 webhooks. Remove one first.",
      bad_kinds: "Choose what to send.",
      appealed: "There is an appeal already.",
      too_late: "An appeal is possible within 14 days of the notice.",
      revoked: "The sanction has been revoked.",
      own_matter: "Nobody decides a matter of their own.",
      no_open_case: "Decisions refer to an open case. Choose one that is open.",
      not_reduced: "Only a ban for a time can be shortened, and to an earlier end.",
      nothing_to_void: "No valid finished game is meant.",
      nothing_to_reverse: "None of these games is void.",
      too_soon: "A change takes effect later than that at the earliest.",
      not_found: "There is nothing here.",
    } as Record<string, string>,
    wait: (seconds: number) => `Too many requests. Try again in ${seconds} s.`,
    offline: "The arena could not be reached. Try again.",
    other: "That did not work.",
  },
  {
    codes: {
      signed_out: "サインアウトされています。もう一度サインインしてください。",
      forbidden: "この操作は許可されていません。",
      banned: "このアカウントは永久停止されています。",
      cross_site: `${BRAND} のページ以外からの要求です。ページを読み込み直してください。`,
      edge_sign_in: "運営ツールを使うには、先にエッジのサインインが必要です。",
      rate_limited: "要求が多すぎます。少し待ってください。",
      terms_required: "先に現在の規約に同意してください。",
      terms_changed: "現在の規約ではありません。ページを読み込み直してください。",
      bot_limit_reached: "このラダーに登録できる bot の上限です。どれかを引退させてください。",
      creation_limit_reached: "このラダーで 30 日以内に登録できる数の上限です。",
      name_taken: "この名前はほかの bot が使っています。",
      name_reserved: "運営の bot と取り違えるおそれがある名前です。",
      bad_name: "名前は 3〜24 文字で、文字、数字、空白、. _ - が使え、先頭と末尾は文字か数字です。",
      bad_description: "説明は 140 文字までの 1 行です。",
      bad_url: "アドレスは https:// で始めてください。",
      renamed_lately: "名前の変更は 30 日に 1 回までです。",
      not_active: "停止できるのは稼働中の bot だけです。",
      retired: "引退した bot は変更できません。",
      token_limit_reached: "トークンは 1 アカウントにつき 10 個までです。どれかを失効させてください。",
      webhook_limit_reached: "Webhook は 1 アカウントにつき 3 つまでです。どれかを削除してください。",
      bad_kinds: "送る通知の種類を選んでください。",
      appealed: "すでに異議申し立てがあります。",
      too_late: "異議申し立ては通知から 14 日以内です。",
      revoked: "この処分はすでに取り消されています。",
      own_matter: "自分に関わる案件は判断できません。",
      no_open_case: "判断は未決のケースに紐づけます。未決のケースを選んでください。",
      not_reduced: "短縮できるのは期間のあるランク戦停止だけで、終了日時はより早くする必要があります。",
      nothing_to_void: "無効にできる、有効な終局済みの対局がありません。",
      nothing_to_reverse: "無効になっている対局がありません。",
      too_soon: "変更はそれより後の日時にしか適用できません。",
      not_found: "対象が見つかりません。",
    },
    wait: (seconds: number) => `要求が多すぎます。${seconds} 秒後にやり直してください。`,
    offline: "アリーナに接続できませんでした。もう一度お試しください。",
    other: "うまくいきませんでした。",
  },
);

/** What went wrong, in the reader's language. The server's own sentence is English and serves only for what has no translation. */
export function problemText(error: unknown): string {
  if (!(error instanceof Problem)) return text.now.offline;
  if (error.code === "rate_limited" && error.retryAfter) return text.now.wait(error.retryAfter);
  return text.now.codes[error.code] ?? (error.message || text.now.other);
}
