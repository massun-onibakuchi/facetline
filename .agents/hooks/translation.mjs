import { execFileSync } from "node:child_process";
import { lstatSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { checkGate } from "./check-gate.mjs";

const root = fileURLToPath(new URL("../../", import.meta.url));
const terms = ["宝石の煌き", "AIリーグ", "順位表", "ラダー"];
const landing = "web/app/src/routes/+page.svelte";

// Compare candidate occurrences rather than whole files, including changes committed during a turn.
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
    const matches = {};
    const lines = readFileSync(file, "utf8").split("\n");
    for (let i = 0; i < lines.length; i++) {
      for (const term of terms) {
        let from = 0;
        while (true) {
          const at = lines[i].indexOf(term, from);
          if (at < 0) break;
          (matches[term] ??= []).push(i + 1);
          from = at + term.length;
        }
      }
      if (path === landing && /\bintro:\s*(["'])[^"'\n]*[。.]\1/.test(lines[i])) {
        (matches["tagline punctuation"] ??= []).push(i + 1);
      }
    }
    if (Object.keys(matches).length) files[path] = matches;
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
      const findings = [];
      for (const [path, matches] of Object.entries(newFiles)) {
        for (const [term, lines] of Object.entries(matches)) {
          const previous = oldFiles[path]?.[term]?.length ?? 0;
          if (lines.length > previous) findings.push({ path, term, lines });
        }
      }
      if (!findings.length) return;
      return "Possible Japanese translation issues detected: " + JSON.stringify(findings) + ". " +
        "Read TRANSLATION.md and review the flagged occurrences in context, including their source-language " +
        "counterparts. Patterns are candidates, not automatic errors. Fix issues introduced by this turn, " +
        "preserve unrelated edits, and verify any fixes. Report unresolved issues before finishing.";
    },
  });
}
