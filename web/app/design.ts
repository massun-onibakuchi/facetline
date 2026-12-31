import { parse } from "yaml";

/** Shared by Vite and the design check. Only literal CSS tokens are supported. */
export function designTokens(source: string): Map<string, string> {
  const header = /^---\r?\n([\s\S]*?)\r?\n---(?:\r?\n|$)/.exec(source)?.[1];
  if (!header) throw new Error("Expected DESIGN.md YAML front matter");
  const design = parse(header);
  const tokens = new Map<string, string>();

  function add(key: string, value: string) {
    if (tokens.has(key)) throw new Error(`Duplicate CSS token ${key}`);
    if (!value || /[{}]/.test(value)) throw new Error(`Expected a literal value for ${key}`);
    tokens.set(key, value);
  }
  function flatten(prefix: string, group: Record<string, unknown>) {
    for (const [name, value] of Object.entries(group)) {
      const key = `${prefix}-${name}`;
      if (value && typeof value === "object") flatten(key, value as Record<string, unknown>);
      else if (typeof value === "string" || typeof value === "number") add(key, String(value));
      else throw new Error(`Invalid CSS token ${key}`);
    }
  }
  flatten("--color", design.colors);
  flatten("--space", design.spacing);
  flatten("--radius", design.rounded);
  for (const [name, font] of Object.entries(design.typography) as [string, Record<string, string | number>][]) {
    if (!font.fontWeight || !font.fontSize || !font.lineHeight) {
      throw new Error(`typography.${name} requires fontWeight, fontSize and lineHeight for CSS`);
    }
    add(`--font-${name}`, `${font.fontWeight} ${font.fontSize}/${font.lineHeight} var(--sans)`);
  }
  return tokens;
}

export function designCSS(source: string): string {
  const lines = Array.from(designTokens(source), ([key, value]) => `${key}: ${value};`);
  return `:root{${lines.join("")}}`;
}
