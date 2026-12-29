import contracts from "virtual:contracts";

/** The examples of one definition of the protocol schema. */
export function examples(name: string): unknown[] {
  return contracts.examples[name] ?? [];
}

/** An example as the one-line message that travels, and as the pretty form people read. */
export const line = (message: unknown): string => JSON.stringify(message);

/** Pretty JSON in which arrays of numbers and short objects stay on one line. */
export function pretty(value: unknown, indent = 0): string {
  const pad = "  ".repeat(indent);
  const inner = "  ".repeat(indent + 1);
  if (Array.isArray(value)) {
    const flat = JSON.stringify(value);
    if (flat.length <= 80 || value.every((v) => typeof v !== "object" || v === null)) return flat;
    return `[\n${value.map((v) => inner + pretty(v, indent + 1)).join(",\n")}\n${pad}]`;
  }
  if (value && typeof value === "object") {
    const flat = JSON.stringify(value);
    if (flat.length <= 80) return flat;
    return `{\n${Object.entries(value).map(([k, v]) => `${inner}${JSON.stringify(k)}: ${pretty(v, indent + 1)}`).join(",\n")}\n${pad}}`;
  }
  return JSON.stringify(value);
}

export const wire = contracts.wire;
