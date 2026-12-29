import { words } from "#lib/text.ts";

/** Why a bot is not listed, by the conditions the standings service reports as unmet. */
export const unmet = words(
	{
		games: "Too few games",
		recent_games: "Too few recent games",
		house_games: "Too few games against house bots",
		general_games: "Too few games against general bots",
		review: "Held for review",
		inactive: "Paused, retired or suspended",
	},
	{
		games: "対局数が足りません",
		recent_games: "直近の対局数が足りません",
		house_games: "ハウスbotとの対局数が足りません",
		general_games: "一般のbotとの対局数が足りません",
		review: "運営が確認中です",
		inactive: "休止中、引退済み、または停止中です",
	},
);
