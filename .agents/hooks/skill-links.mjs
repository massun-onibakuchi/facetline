import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { lstatSync, readFileSync, readlinkSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { checkGate } from "./check-gate.mjs";

const root = fileURLToPath(new URL("../../", import.meta.url));

// Include unchanged callers and non-Markdown skill assets (whose existence matters).
// Hash the worktree rather than git diff so commits and shell edits also count.
function snapshot(cwd) {
  const paths = execFileSync("git", ["ls-files", "-z", "--cached", "--others", "--exclude-standard", "--",
    ":(icase,glob)**/*.md", ".agents/skills/", "tools/check_skill_links.py"], { cwd, maxBuffer: 16 * 1024 * 1024 })
    .toString().split("\0").filter(path => path && (
      /\.md$/i.test(path) || path.startsWith(".agents/skills/") || path === "tools/check_skill_links.py"));
  const hash = createHash("sha256");
  for (const path of [...new Set(paths)].sort()) {
    const file = join(cwd, path);
    hash.update(path).update("\0");
    let stat;
    try {
      stat = lstatSync(file);
    } catch (error) {
      if (error.code !== "ENOENT") throw error;
      hash.update("missing\0");
      continue;
    }
    if (stat.isSymbolicLink()) hash.update("link\0").update(readlinkSync(file));
    else if (stat.isFile() && (/\.md$/i.test(path) || path === "tools/check_skill_links.py")) {
      hash.update("file\0").update(readFileSync(file));
    } else hash.update(stat.isFile() ? "file" : "other");
    hash.update("\0");
  }
  return hash.digest("hex");
}

export function skillLinksGate(cwd = root) {
  return checkGate(cwd, {
    name: "skill-links",
    snapshot,
    command: ["uv", "run", "--script", "tools/check_skill_links.py"],
    guidance: "Skill link check failed. Fix non-portable or broken skill links and rerun mise run check:skills.",
  });
}
