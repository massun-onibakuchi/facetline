import { readFileSync } from "node:fs";
import adapter from "@sveltejs/adapter-cloudflare";
import { sveltekit } from "@sveltejs/kit/vite";
import { type Plugin, defineConfig } from "vite";
import { parse } from "yaml";
import { contracts } from "./contracts.ts";

/** Where published files are read from, and where links to private ones lead. */
const DATA = (process.env.DATA_URL ?? "http://localhost:7070") as "https://data.example";
const DESIGN = new URL("../../DESIGN.md", import.meta.url).pathname;

/** The values in DESIGN.md as CSS variables: --color-primary, --space-lg, --radius-md, --font-body ... */
function tokens(): Plugin {
  const id = "virtual:tokens.css";
  return {
    name: "facetline-tokens",
    resolveId: (source) => (source === id ? `\0${id}` : undefined),
    load(source) {
      if (source !== `\0${id}`) return;
      this.addWatchFile(DESIGN);
      const design = parse(readFileSync(DESIGN, "utf8").split("---\n")[1]!) as Record<string, Record<string, unknown>>;
      const lines: string[] = [];
      const flat = (prefix: string, values: Record<string, unknown>): void => {
        for (const [name, value] of Object.entries(values)) {
          if (typeof value === "object" && value) flat(`${prefix}-${name}`, value as Record<string, unknown>);
          else lines.push(`--${prefix}-${name}: ${String(value)};`);
        }
      };
      flat("color", design.colors!); flat("space", design.spacing!); flat("radius", design.rounded!);
      for (const [name, font] of Object.entries(design.typography!) as [string, Record<string, string | number>][]) {
        lines.push(`--font-${name}: ${font.fontWeight} ${font.fontSize}/${font.lineHeight} var(--sans);`);
      }
      return `:root{${lines.join("")}}`;
    },
  };
}

export default defineConfig({
  plugins: [
    tokens(),
    contracts(),
    sveltekit({
      adapter: adapter(),
      csp: {
        directives: {
          "default-src": ["self"], "script-src": ["self"], "style-src": ["self", "unsafe-inline"], "img-src": ["self", "data:", "https://avatars.githubusercontent.com"],
          "connect-src": ["self", DATA, "https://*.r2.cloudflarestorage.com"], "object-src": ["none"], "base-uri": ["none"], "form-action": ["self"],
        },
      },
    }),
  ],
  server: { port: 5173, strictPort: true, proxy: { "/v1": { target: process.env.API_URL ?? "http://localhost:8080" } } },
});
