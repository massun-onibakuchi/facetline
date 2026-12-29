import { page } from "$app/state";

export type Locale = "en" | "ja";

type Entry = string | ((...values: never[]) => string);
type Same<T> = { [K in keyof T]: T[K] extends (...values: infer A) => string ? (...values: A) => string : T[K] extends string ? string : Same<T[K]> };

/**
 * The words of a page in both languages. The Japanese ones must have the same shape as the English
 * ones, so that a missing translation does not compile. Read `words.now` in the markup.
 */
export function words<T extends Record<string, Entry | Record<string, Entry>>>(en: T, ja: Same<T>): { readonly now: T; in(lang: Locale): T } {
  const all = { en, ja: ja as unknown as T };
  return { get now() { return all[page.data.lang]; }, in: (lang) => all[lang] };
}

/** The reader's language: their choice, or else what their browser asks for. */
export function negotiate(chosen: string | undefined, accept: string | null): Locale {
  if (chosen === "en" || chosen === "ja") return chosen;
  const first = (accept ?? "").split(",").map((part) => part.trim().slice(0, 2).toLowerCase()).find((lang) => lang === "en" || lang === "ja");
  return first === "ja" ? "ja" : "en";
}
