import type { Locale } from "./text.ts";

const tag = { en: "en-GB", ja: "ja-JP" } as const;
const made = new Map<string, Intl.NumberFormat | Intl.DateTimeFormat | Intl.RelativeTimeFormat>();
function once<T extends Intl.NumberFormat | Intl.DateTimeFormat | Intl.RelativeTimeFormat>(key: string, make: () => T): T {
  if (!made.has(key)) made.set(key, make());
  return made.get(key) as T;
}

export const integer = (lang: Locale, n: number): string => once(`n${lang}`, () => new Intl.NumberFormat(tag[lang], { maximumFractionDigits: 0 })).format(n);
export const decimal = (lang: Locale, n: number, digits = 1): string =>
  once(`d${lang}${digits}`, () => new Intl.NumberFormat(tag[lang], { minimumFractionDigits: digits, maximumFractionDigits: digits })).format(n);
/** A share of 1 as a percentage; a dash without a denominator. */
export const percent = (lang: Locale, part: number, whole: number, digits = 1): string => (whole > 0 ? `${decimal(lang, (100 * part) / whole, digits)}%` : "–");
/** A rating change with its sign, which is a real minus. */
export const signed = (n: number): string => { const r = Math.round(n); return r > 0 ? `+${r}` : r < 0 ? `−${-r}` : "±0"; };

/** Minutes and seconds of a clock. */
export function clock(ms: number): string {
  const s = Math.max(0, Math.floor(ms / 1000));
  return `${String(Math.floor(s / 60)).padStart(2, "0")}:${String(s % 60).padStart(2, "0")}`;
}
export const seconds = (lang: Locale, ms: number): string => (lang === "ja" ? `${decimal(lang, ms / 1000)}秒` : `${decimal(lang, ms / 1000)}s`);

export type TimeStyle = "date" | "time" | "minute";
const styles: Record<TimeStyle, Intl.DateTimeFormatOptions> = {
  date: { year: "numeric", month: "short", day: "numeric" },
  time: { hour: "2-digit", minute: "2-digit" },
  minute: { year: "numeric", month: "short", day: "numeric", hour: "2-digit", minute: "2-digit" },
};
/** A time in the given zone, or in the reader's. */
export const time = (lang: Locale, at: string | Date, style: TimeStyle, zone?: string): string =>
  once(`t${lang}${style}${zone}`, () => new Intl.DateTimeFormat(tag[lang], { ...styles[style], timeZone: zone })).format(new Date(at));

const units: [Intl.RelativeTimeFormatUnit, number][] = [["day", 86400], ["hour", 3600], ["minute", 60], ["second", 1]];
/** How long ago, in the largest unit that fits. */
export function ago(lang: Locale, at: string | Date, now = Date.now()): string {
  const past = Math.max(0, Math.round((now - new Date(at).getTime()) / 1000));
  const [unit, size] = units.find(([, n]) => past >= n) ?? units[3]!;
  return once(`r${lang}`, () => new Intl.RelativeTimeFormat(tag[lang], { numeric: "always", style: "short" })).format(-Math.floor(past / size), unit);
}
