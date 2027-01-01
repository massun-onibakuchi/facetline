import { execFileSync } from "node:child_process";
import { lstatSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { checkGate } from "./check-gate.mjs";

const root = fileURLToPath(new URL("../../", import.meta.url));
const rulesFile = "TRANSLATION.json";
const landing = "web/app/src/routes/+page.svelte";

// Compare candidate occurrences rather than whole files, including changes committed during a turn.
function snapshot(cwd) {
  const rules = JSON.parse(readFileSync(join(cwd, rulesFile), "utf8"));
  const terms = rules.terms.map(({ match }) => {
    if (typeof match !== "string" || !match) throw new Error("Translation rule match must be a nonempty string");
    return match;
  });
  const paths = execFileSync("git", ["ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", ...rules.scope.source_roots],
    { cwd, maxBuffer: 16 * 1024 * 1024 }).toString().split("\0").filter(Boolean);
  const files = {};
  for (const path of [...new Set(paths)].sort()) {
    if (rules.scope.excluded_roots.some(prefix => path.startsWith(prefix))) continue;
    if (!/\.(?:svelte|[cm]?[jt]sx?|md|json|ya?ml|html)$/i.test(path) ||
        /(?:^|\/)(?:__tests__|__fixtures__|tests?)\//i.test(path) || /\.(?:test|spec)\.[cm]?[jt]sx?$/i.test(path)) continue;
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
  return JSON.stringify({ files, terms: rules.terms });
}

export function translationGate(cwd = root) {
  return checkGate(cwd, {
    name: "translation",
    snapshot,
    guidance: "Translation review could not read its rules or inspect the worktree. Check TRANSLATION.json and retry.",
    review,
  });
}

function review(before, after) {
  const oldFiles = before === null ? {} : JSON.parse(before).files;
  const { files: newFiles, terms } = JSON.parse(after);
  const findings = [];
  for (const [path, matches] of Object.entries(newFiles)) {
    for (const [term, lines] of Object.entries(matches)) {
      const previous = oldFiles[path]?.[term]?.length ?? 0;
      if (lines.length > previous) {
        const rule = terms.find(({ match }) => match === term);
        findings.push({ path, term, lines, ...(rule ? { suggestions: rule.suggestions, note: rule.note } : {}) });
      }
    }
  }
  if (!findings.length) return;
  return "Possible Japanese translation issues detected: " + JSON.stringify(findings) + ". " +
    "Read TRANSLATION.json and review the flagged occurrences in context, including their source-language " +
    "counterparts. Only user-facing text is in scope; ignore comments, internal strings and other non-user-facing " +
    "text. Patterns are candidates, not automatic errors. Preserve unrelated edits and verify any fixes.";
}

if (import.meta.main) {
  const report = review(null, snapshot(process.cwd()));
  if (report) {
    console.error(report);
    process.exitCode = 1;
  }
}
