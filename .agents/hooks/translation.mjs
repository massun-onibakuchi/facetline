import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { lstatSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { checkGate } from "./check-gate.mjs";

const root = fileURLToPath(new URL("../../", import.meta.url));
const japanese = /[\u3040-\u30ff\u3400-\u9fff]/u;

// Compare worktree contents, including untracked files and changes committed during the turn.
function snapshot(cwd) {
  const paths = execFileSync("git", ["ls-files", "-z", "--cached", "--others", "--exclude-standard"],
    { cwd, maxBuffer: 16 * 1024 * 1024 }).toString().split("\0").filter(Boolean);
  const files = {};
  for (const path of [...new Set(paths)].sort()) {
    if (path === "TRANSLATION.md" || !/\.(?:svelte|[cm]?[jt]sx?|md|json|ya?ml|html)$/i.test(path)) continue;
    const file = join(cwd, path);
    let stat;
    try { stat = lstatSync(file); } catch (error) {
      if (error.code === "ENOENT") continue;
      throw error;
    }
    if (!stat.isFile() || stat.size > 4 * 1024 * 1024) continue;
    const content = readFileSync(file, "utf8");
    if (japanese.test(content) || /\.(?:ja|en)\.[^.]+$/i.test(path)) {
      files[path] = createHash("sha256").update(content).digest("hex");
    }
  }
  return JSON.stringify(files);
}

export function translationGate(cwd = root) {
  return checkGate(cwd, {
    name: "translation",
    snapshot,
    review(before, after) {
      const oldFiles = before === null ? {} : JSON.parse(before);
      const newFiles = JSON.parse(after);
      const changed = [...new Set([...Object.keys(oldFiles), ...Object.keys(newFiles)])]
        .filter(path => oldFiles[path] !== newFiles[path]);
      return "Japanese translation review required. Read TRANSLATION.md and review the changes in these files " +
        "and their source-language counterparts: " + JSON.stringify(changed) + ". " +
        "Check meaning, naturalness, terminology, punctuation and accessible text in context; fix issues introduced " +
        "by this turn, preserve unrelated edits, and verify any fixes. Report unresolved issues before finishing.";
    },
  });
}
