import { readFileSync } from "node:fs";
import { relative } from "node:path";
import { lint } from "@google/design.md/linter";
import { designTokens } from "../web/app/design.ts";
import { uiFiles } from "./design_files.mjs";

export function checkDesign(source, files) {
  const errors = [];
  const { findings, designSystem } = lint(source);
  for (const { severity, rule, message } of findings) {
    if (severity !== "info") errors.push(`DESIGN.md [${rule}] ${message}`);
  }
  // The linter resolves references in the YAML only.
  for (const [reference, path] of source.matchAll(/\{((?:colors|typography|spacing|rounded|motion|components)\.[\w.-]+)\}/g)) {
    if (!designSystem.symbolTable.has(path)) errors.push(`DESIGN.md unknown ${reference}`);
  }
  if (errors.length) return errors;

  const tokens = designTokens(source);
  for (const [path, text] of files) {
    // A complete static name, including references with CSS fallbacks.
    const references = /\bvar\(\s*(--(?:color|space|radius|font)-[\w-]+)\s*(?=[,)])/g;
    for (const match of text.matchAll(references)) {
      if (tokens.has(match[1])) continue;
      const line = text.slice(0, match.index).split("\n").length;
      errors.push(`${path}:${line} unknown ${match[1]} in DESIGN.md`);
    }
  }
  return errors;
}

function* sources() {
  for (const path of uiFiles(process.cwd())) {
    yield [relative(process.cwd(), path), readFileSync(path, "utf8")];
  }
}

if (import.meta.main) {
  try {
    const errors = checkDesign(readFileSync("DESIGN.md", "utf8"), sources());
    if (errors.length) {
      console.error(errors.join("\n"));
      process.exitCode = 1;
    } else console.log("DESIGN.md and static UI token references passed");
  } catch (error) {
    console.error("Design check failed:", error.message);
    process.exitCode = 1;
  }
}
