import { page } from "$app/state";
import { integer } from "#lib/format.ts";
import { words } from "#lib/text.ts";

const n = (value: number): string => integer(page.data.lang, value);

/** The words several parts of the rating screens share. */
export const vocab = words(
	{
		period: { "7d": "7D", "30d": "30D", "90d": "90D", "1y": "1Y" },
		periodName: { "7d": "Last 7 days", "30d": "Last 30 days", "90d": "Last 90 days", "1y": "Last year", all: "All time" },
		periodLabel: "Period",
		place: (p: number) => ["1st", "2nd", "3rd", "4th"][p - 1] ?? `${p}th`,
		shared: "shared place",
		seat: (s: number) => `Seat ${s + 1}`,
		seatShort: (s: number) => `S${s + 1}`,
		games: (count: number) => `${n(count)} ${count === 1 ? "game" : "games"}`,
		game: "Game",
		replay: "Replay",
		replayOf: (id: number) => `Replay of game ${id}`,
		house: "House bot",
		staff: "Staff",
		
		
		ladder: (seats: number) => `${seats}P`,
		official: "Official",
		provisional: "Provisional",
		unlisted: "Unlisted",
		suspended: "Suspended",
		rating: "Current rating",
		quickRating: "Quick rating",
		range: "Rating range",
		rankRange: "Rank range",
		rangeHelp: "The dot shows the current rating. The bar shows the 95% interval. A wider bar means more uncertainty.",
		rangeSpeech: (rating: string, low: string, high: string, width: string) => `${rating}, 95% interval ${low} to ${high}, width ${width} points`,
		dropout: "Dropout",
		eliminated: "Eliminated; the seat's score includes the stand-in's play",
		tied: "tied",
		void: "Void",
		voidNote: "Void game, no rating change",
		
	},
	{
		period: { "7d": "7日", "30d": "30日", "90d": "90日", "1y": "1年" },
		periodName: { "7d": "過去7日", "30d": "過去30日", "90d": "過去90日", "1y": "過去1年", all: "全期間" },
		periodLabel: "期間",
		place: (p: number) => `${p}位`,
		shared: "同順位",
		seat: (s: number) => `席${s + 1}`,
		seatShort: (s: number) => `S${s + 1}`,
		games: (count: number) => `${n(count)}局`,
		game: "対局",
		replay: "再生",
		replayOf: (id: number) => `対局${id}を再生`,
		house: "ハウスbot",
		staff: "運営",
		
		
		ladder: (seats: number) => `${seats}P`,
		official: "公式",
		provisional: "暫定",
		unlisted: "掲載なし",
		suspended: "停止中",
		rating: "現在のレート",
		quickRating: "速報レート",
		range: "レートの推定範囲",
		rankRange: "順位の推定範囲",
		rangeHelp: "白い点は現在のレート、赤い棒は95%推定区間です。棒が長いほど、推定の不確かさが大きくなります。",
		rangeSpeech: (rating: string, low: string, high: string, width: string) => `${rating}、95%推定区間は${low}から${high}、幅${width}ポイント`,
		dropout: "脱落率",
		eliminated: "脱落。席の得点には代打ちの分を含む",
		tied: "同順",
		void: "無効",
		voidNote: "無効の対局。レートの増減なし",
		
	},
);
