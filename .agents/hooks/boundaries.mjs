import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { lstatSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { uiModules } from "../../tools/design_files.mjs";
import { checkGate } from "./check-gate.mjs";

const root = fileURLToPath(new URL("../../", import.meta.url));

// Compare worktree contents, not the index: a turn can create, delete or commit sources.
function snapshot(cwd) {
  const paths = execFileSync("git", ["ls-files", "-z", "--cached", "--others", "--exclude-standard", "--",
    "*.go", ":(exclude)*_test.go", "go.mod", "go.sum", "go.work", "go.work.sum",
    "tools/check_boundaries.mjs", "tools/design_files.mjs"], { cwd, encoding: "utf8" }).split("\0").filter(Boolean);
  const hash = createHash("sha256");
  for (const path of [...new Set(paths)].sort()) {
    const file = join(cwd, path);
    if (lstatSync(file, { throwIfNoEntry: false })?.isFile()) hash.update(path).update("\0").update(readFileSync(file)).update("\0");
  }
  for (const file of [...uiModules(cwd)].sort()) hash.update(file).update("\0").update(readFileSync(file)).update("\0");
  return hash.digest("hex");
}

export function boundariesGate(cwd = root) {
  return checkGate(cwd, {
    name: "boundaries",
    snapshot,
    command: ["node", "tools/check_boundaries.mjs"],
    guidance: "Dependency check failed. Fix imports or cycles introduced this turn, then rerun node tools/check_boundaries.mjs.",
  });
}
