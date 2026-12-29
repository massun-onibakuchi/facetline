import { words } from "#lib/text.ts";

export const status = words(
  {
    label: { pending: "Not validated", active: "Active", paused: "Paused", revalidate: "Revalidation", suspended: "Suspended", retired: "Retired" },
    headline: {
      pending: "Play one practice game to validate it",
      active: "Ready for ranked games",
      paused: "Paused by you",
      revalidate: "Play a practice game to validate it again",
      suspended: "Suspended with your account's ban",
      retired: "Retired",
    },
    step: {
      pending: "Connect it and ask for a practice game. A practice game that ends without an elimination and without a refused move validates the bot.",
      active: "It joins the queue whenever it is connected and sends ready for a ranked game.",
      paused: "It does not queue for ranked games while it is paused. Resume it when you want it to play again.",
      revalidate: "Eliminations in a row put it out of ranked play. When the cool-down is over, a practice game without an elimination validates it again.",
      suspended: "Your account is banned from ranked play for a time. The bot can still play practice games, and returns to what it was when the ban ends.",
      retired: "It is retired for good. Its history and records stay public, and its slot is free again.",
    },
    unmet: {
      games: "Too few valid ranked games in the rating window.",
      recent_games: "Too few valid ranked games in the last 7 days.",
      house_games: "Too few games against house bots.",
      general_games: "Too few games against other people's bots.",
      review: "Held for a staff review of its results against house bots.",
      inactive: "Not active, or suspended.",
    },
  },
  {
    label: { pending: "未検証", active: "稼働中", paused: "停止中", revalidate: "再検証待ち", suspended: "運営停止中", retired: "引退" },
    headline: {
      pending: "練習対局を 1 局遊ぶと検証されます",
      active: "ランク戦に出られます",
      paused: "あなたが停止しています",
      revalidate: "練習対局でもう一度検証してください",
      suspended: "アカウントの停止にともなって止まっています",
      retired: "引退しました",
    },
    step: {
      pending: "接続して練習対局を依頼してください。脱落も拒否された手もなく終局した練習対局が 1 局あれば、検証に合格します。",
      active: "接続して、ランク戦の ready を送っている間は待機列に入ります。",
      paused: "停止中はランク戦の待機列に入りません。また遊ばせたいときに再開してください。",
      revalidate: "脱落が続いたため、ランク戦から外れています。クールダウンが明けたら、脱落しない練習対局で再び検証されます。",
      suspended: "アカウントがランク戦の停止中です。bot は練習対局を続けられ、停止が明けると元の状態に戻ります。",
      retired: "完全に引退しています。履歴と記録は公開されたままで、登録上限の枠は空きます。",
    },
    unmet: {
      games: "公式レートの期間内の有効なランク対局が足りません。",
      recent_games: "直近 7 日の有効なランク対局が足りません。",
      house_games: "ハウス bot との対局が足りません。",
      general_games: "ほかの人の bot との対局が足りません。",
      review: "ハウス bot 相手の成績について、運営が確認中です。",
      inactive: "稼働中ではないか、停止中です。",
    },
  },
);
