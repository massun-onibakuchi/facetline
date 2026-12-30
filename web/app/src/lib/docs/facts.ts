import type { Ladder, Status } from "@facetline/client";
import { integer, percent } from "#lib/format.ts";
import type { Locale } from "#lib/text.ts";

type Setting = { key: string; value: unknown };

const DASH = "–";

/** The numbers the arena runs on, as the API publishes them: a page of the docs states them through this and never carries a copy. */
export function facts(lang: Locale, settings: Setting[], ladders: Ladder[], status?: Status | null) {
  const value = (path: string): unknown => {
    const [key, ...rest] = path.split(".");
    let found: unknown = settings.find((s) => s.key === key)?.value;
    for (const step of rest) found = found && typeof found === "object" ? new Map(Object.entries(found)).get(step) : undefined;
    return found;
  };
  const number = (path: string): number | null => {
    const found = value(path);
    return typeof found === "number" ? found : null;
  };
  const unit = (n: number, one: { en: string; ja: string }): string => `${integer(lang, n)}${lang === "ja" ? one.ja : ` ${one.en}`}`;
  const ladder = (id: string) => ladders.find((l) => l.id === id);
  return {
    loaded: settings.length > 0,
    /** A whole number, or a dash when the API did not say. */
    num: (path: string): string => (number(path) === null ? DASH : integer(lang, number(path) ?? 0)),
    /** A share of 1 as a percentage. */
    share: (path: string): string => (number(path) === null ? DASH : percent(lang, number(path) ?? 0, 1, 0)),
    /** Milliseconds as seconds. */
    sec: (path: string): string => (number(path) === null ? DASH : unit((number(path) ?? 0) / 1000, { en: "s", ja: "秒" })),
    days: (path: string): string => (number(path) === null ? DASH : unit(number(path) ?? 0, { en: "days", ja: "日" })),
    /** Seconds as they are. */
    secs: (path: string): string => (number(path) === null ? DASH : unit(number(path) ?? 0, { en: "s", ja: "秒" })),
    plain: (path: string): string => (number(path) === null ? DASH : String(number(path))),
    bands: (): { after: string; difference: string }[] => {
      const found = value("match_bands");
      return Array.isArray(found)
        ? found.map((band: unknown) => {
            const b = band && typeof band === "object" ? new Map(Object.entries(band)) : new Map();
            return { after: unit(Number(b.get("after_s")), { en: "s", ja: "秒" }), difference: `±${integer(lang, Number(b.get("difference")))}` };
          })
        : [];
    },
    ladders: ladders.map((l) => ({
      id: l.id,
      seats: l.seats,
      turnCap: integer(lang, l.ruleset.turn_cap),
      initial: unit(l.time_control.initial_ms / 1000, { en: "s", ja: "秒" }),
      increment: unit(l.time_control.increment_ms / 1000, { en: "s", ja: "秒" }),
      anchor: l.anchor?.name ?? DASH,
    })),
    ladder,
    /** The time control all ladders share, e.g. "120 s + 3 s". */
    control: ((): string => {
      const l = ladders[0];
      return l ? `${unit(l.time_control.initial_ms / 1000, { en: "s", ja: "秒" })} + ${unit(l.time_control.increment_ms / 1000, { en: "s", ja: "秒" })}` : DASH;
    })(),
    arena: status?.arena ?? null,
  };
}

export type Facts = ReturnType<typeof facts>;
