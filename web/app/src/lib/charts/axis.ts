import type { Locale } from "#lib/text.ts";

const tag = { en: "en-GB", ja: "ja-JP" } as const;
const made = new Map<string, Intl.DateTimeFormat>();
function formatter(lang: Locale, zone: string, key: string, options: Intl.DateTimeFormatOptions): Intl.DateTimeFormat {
	const id = `${lang}${zone}${key}`;
	if (!made.has(id)) made.set(id, new Intl.DateTimeFormat(tag[lang], { ...options, timeZone: zone }));
	return made.get(id)!;
}

const HOUR = 3_600_000;
export const DAY = 24 * HOUR;

/** How far the zone's clock is ahead of UTC at an instant. */
function offset(t: number, zone: string): number {
	const parts: Record<string, number> = {};
	for (const p of formatter("en", zone, "parts", { hourCycle: "h23", year: "numeric", month: "numeric", day: "numeric", hour: "numeric", minute: "numeric", second: "numeric" }).formatToParts(t)) {
		if (p.type !== "literal") parts[p.type] = Number(p.value);
	}
	return Date.UTC(parts.year!, parts.month! - 1, parts.day!, parts.hour!, parts.minute!, parts.second!) - Math.floor(t / 1000) * 1000;
}

/** The instant a calendar day begins in a zone. */
export function dayStart(year: number, month: number, day: number, zone: string): number {
	const guess = Date.UTC(year, month, day);
	return guess - offset(guess - offset(guess, zone), zone);
}

/** The calendar date of an instant in a zone, as `year-month-day`. */
export function dayKey(t: number, zone: string): string {
	return new Date(t + offset(t, zone)).toISOString().slice(0, 10);
}

export type Tick = { t: number; label: string };

/** Round dates or hours of a zone inside a span, about as many as `most`. */
export function timeTicks(from: number, to: number, zone: string, lang: Locale, most: number): Tick[] {
	const span = to - from;
	if (!(span > 0)) return [];
	const ticks: Tick[] = [];
	if (span <= 2 * DAY) {
		const step = [1, 2, 3, 6, 12].map((h) => h * HOUR).find((s) => span / s <= most) ?? 12 * HOUR;
		const label = formatter(lang, zone, "hour", { hour: "2-digit", minute: "2-digit", hourCycle: "h23" });
		const shift = offset(from, zone);
		for (let t = Math.ceil((from + shift) / step) * step - shift; t <= to; t += step) ticks.push({ t, label: label.format(t) });
		return ticks;
	}
	const start = new Date(from + offset(from, zone));
	const [year, month, day] = [start.getUTCFullYear(), start.getUTCMonth(), start.getUTCDate()];
	if (span / DAY > 100) {
		const months = [1, 2, 3, 6].find((m) => span / DAY / 30 / m <= most) ?? 6;
		const label = formatter(lang, zone, "month", { month: "short", year: "numeric" });
		for (let m = month + 1; ; m += months) {
			const t = dayStart(year, m, 1, zone);
			if (t > to) break;
			ticks.push({ t, label: label.format(t) });
		}
		return ticks;
	}
	const days = [1, 2, 3, 7, 14].find((d) => span / DAY / d <= most) ?? 14;
	const label = formatter(lang, zone, "day", { month: "short", day: "numeric" });
	for (let d = day + 1; ; d += days) {
		const t = dayStart(year, month, d, zone);
		if (t > to) break;
		ticks.push({ t, label: label.format(t) });
	}
	return ticks;
}

/** Values that divide a span into round steps, covering it. */
export function niceScale(low: number, high: number, most = 5): { min: number; max: number; ticks: number[] } {
	if (!(high > low)) { const pad = Math.max(5, Math.abs(low) * 0.01); low -= pad; high += pad; }
	const raw = (high - low) / most;
	const magnitude = 10 ** Math.floor(Math.log10(raw));
	const step = [1, 2, 5, 10].map((m) => m * magnitude).find((s) => s >= raw)!;
	const min = Math.floor(low / step) * step, max = Math.ceil(high / step) * step;
	const ticks: number[] = [];
	for (let v = min; v <= max + step / 1e6; v += step) ticks.push(Math.round(v * 1e6) / 1e6);
	return { min, max, ticks };
}

/** A moment as a reader reads it in a zone. */
export const moment = (lang: Locale, t: number, zone: string): string =>
	formatter(lang, zone, "moment", { month: "short", day: "numeric", hour: "2-digit", minute: "2-digit", hourCycle: "h23" }).format(t);
export const dayName = (lang: Locale, t: number, zone: string): string =>
	formatter(lang, zone, "dayname", { year: "numeric", month: "short", day: "numeric", weekday: "short" }).format(t);
export const dayShort = (lang: Locale, t: number, zone: string): string =>
	formatter(lang, zone, "day", { month: "short", day: "numeric" }).format(t);
