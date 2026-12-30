import { readFileSync } from "node:fs";
import type { Plugin } from "vite";
import { parse } from "yaml";

const directory = new URL("../../api/", import.meta.url);
/** The contract files, published beside the app so that their relative references still hold. */
const files = ["openapi.yaml", "bot-protocol.schema.yaml", "bot-wire.layout.yaml"];
const source = (name: string): string => readFileSync(new URL(name, directory), "utf8");
const id = "virtual:contracts";

/**
 * The examples of the bot protocol and the layout of its binary form, read from the contracts the
 * server is tested against, and the contract files themselves under /contracts/.
 */
export function contracts(): Plugin {
  return {
    name: "facetline-contracts",
    resolveId: (name) => (name === id ? `\0${id}` : undefined),
    load(name) {
      if (name !== `\0${id}`) return;
      for (const file of files) this.addWatchFile(new URL(file, directory).pathname);
      const schema: { $defs: Record<string, { examples?: unknown[] }> } = parse(source("bot-protocol.schema.yaml"));
      const examples = Object.fromEntries(Object.entries(schema.$defs).filter(([, def]) => def.examples).map(([key, def]) => [key, def.examples]));
      return `export default ${JSON.stringify({ examples, wire: parse(source("bot-wire.layout.yaml")) })}`;
    },
    configureServer(server) {
      server.middlewares.use((request, response, next) => {
        const name = /^\/contracts\/([\w.-]+)$/.exec((request.url ?? "").split("?")[0]!)?.[1];
        if (!name || !files.includes(name)) return next();
        response.setHeader("content-type", "application/yaml; charset=utf-8");
        response.end(source(name));
      });
    },
    generateBundle() {
      if (this.environment.name !== "client") return;
      for (const name of files) this.emitFile({ type: "asset", fileName: `contracts/${name}`, source: source(name) });
    },
  };
}
