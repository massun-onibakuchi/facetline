import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { checkGate } from "./check-gate.mjs";
import { uiFiles } from "../../tools/design_files.mjs";

const root = fileURLToPath(new URL("../../", import.meta.url));

// Compare actual contents so shell edits, new files and commits during the turn count.
function snapshot(cwd) {
  const hash = createHash("sha256");
  const files = ["DESIGN.md", "web/app/design.ts", "web/app/vite.config.ts",
    "tools/check_design.mjs", "tools/design_files.mjs"].map(path => join(cwd, path));
  for (const path of [...files, ...uiFiles(cwd)].sort()) {
    hash.update(path).update("\0").update(readFileSync(path)).update("\0");
  }
  return hash.digest("hex");
}

export function designGate(cwd = root) {
  return checkGate(cwd, {
    name: "design",
    snapshot,
    command: ["node", "tools/check_design.mjs"],
    guidance: "Design check failed. Fix issues from this turn and rerun pnpm run check:design.",
  });
}
