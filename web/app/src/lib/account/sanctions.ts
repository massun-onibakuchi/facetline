import { words } from "#lib/text.ts";

/** The words for sanctions and cases, shared by what people see about themselves and what staff decide. */
export const terms = words(
  {
    level: { warning: "Warning", ranked_ban: "Ranked ban", permanent_ban: "Permanent ban" },
    category: {
      thrown_games: "Thrown games",
      multi_account: "Several accounts",
      collusion: "Collusion",
      content: "Unacceptable text",
      attack: "Attack on the service or other bots",
      other: "Other",
    },
    outcome: { upheld: "Upheld", reduced: "Shortened", revoked: "Revoked", dismissed: "Dismissed", escalated: "Escalated", cleared: "Cleared" },
    void: { fault: "Fault of the arena", violation: "Violation" },
    elimination: { timeout: "Time ran out", disconnect: "Disconnected", violation: "Too many refused moves", disqualified: "Disqualified" },
  },
  {
    level: { warning: "警告", ranked_ban: "ランク戦停止", permanent_ban: "永久停止" },
    category: {
      thrown_games: "意図的な敗北",
      multi_account: "複数アカウント",
      collusion: "結託",
      content: "不適切な文面",
      attack: "サービスやほかの bot への攻撃",
      other: "その他",
    },
    outcome: { upheld: "維持", reduced: "短縮", revoked: "取り消し", dismissed: "却下", escalated: "ケース化", cleared: "掲載を回復" },
    void: { fault: "アリーナ側の障害", violation: "違反" },
    elimination: { timeout: "時間切れ", disconnect: "切断", violation: "不正な提出が多すぎた", disqualified: "失格" },
  },
);
