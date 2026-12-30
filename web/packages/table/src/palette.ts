export interface Palette {
  /** white, blue, green, red, black, gold */
  gem: string[];
  felt: string;
  wood: string;
  ivory: string;
  ink: string;
  primary: string;
  text: string;
  background: string;
}

const DEFAULTS: Record<string, string> = {
  "--color-gem-white": "#EBE8E1", "--color-gem-blue": "#236AD4", "--color-gem-green": "#128155",
  "--color-gem-red": "#C62732", "--color-gem-black": "#34343D", "--color-gem-gold": "#FFBC38",
  "--color-table-felt": "#242226", "--color-table-wood": "#75442B", "--color-table-ivory": "#F5E8D4",
  "--color-table-ink": "#241D19", "--color-primary": "#FF484D", "--color-text": "#FAFAFB", "--color-background": "#0B0C0E",
};

/** Any CSS colour as #rrggbb; the canvas does the parsing. */
function hex(css: string, fallback: string): string {
  if (/^#[0-9a-f]{6}$/i.test(css)) return css;
  const g = document.createElement("canvas").getContext("2d")!;
  g.fillStyle = fallback;
  g.fillStyle = css;
  return g.fillStyle;
}

export function readPalette(el: Element): Palette {
  const cs = getComputedStyle(el);
  const v = (name: string): string => hex(cs.getPropertyValue(name).trim(), DEFAULTS[name]!);
  return {
    gem: ["white", "blue", "green", "red", "black", "gold"].map((c) => v(`--color-gem-${c}`)),
    felt: v("--color-table-felt"), wood: v("--color-table-wood"), ivory: v("--color-table-ivory"), ink: v("--color-table-ink"),
    primary: v("--color-primary"), text: v("--color-text"), background: v("--color-background"),
  };
}

/** Ink or ivory, whichever reads better on `hex`. */
export function readableOn(hex: string, p: Palette): string {
  const n = parseInt(hex.slice(1), 16);
  const lin = (c: number): number => { c /= 255; return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4; };
  const l = 0.2126 * lin(n >> 16) + 0.7152 * lin((n >> 8) & 255) + 0.0722 * lin(n & 255);
  return l > 0.18 ? p.ink : p.ivory;
}
