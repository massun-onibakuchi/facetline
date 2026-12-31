import { execFile } from "node:child_process";
import { createHash } from "node:crypto";
import { existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { promisify } from "node:util";
import { uiFiles } from "../../tools/design_files.mjs";

const run = promisify(execFile);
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
  const fired = new Set();
  const directory = join(cwd, ".dev", "design-hooks");
  let turn;

  // Atomically claim the first failure, even across reloads or concurrent stops.
  function claim(id, marker) {
    if (fired.has(id)) return false;
    fired.add(id);
    if (marker) {
      try {
        mkdirSync(directory, { recursive: true });
        writeFileSync(marker, "", { flag: "wx" });
      } catch (error) {
        if (error.code === "EEXIST") return false;
        // A read-only workspace still has the in-memory guard.
      }
    }
    return true;
  }

  return {
    start(id) {
      turn = undefined;
      if (fired.has(id)) return;
      const marker = id && join(directory, createHash("sha256").update(id).digest("hex"));
      if (marker && existsSync(marker)) return;
      try {
        turn = { id, marker, baseline: snapshot(cwd) };
      } catch {
        turn = { id, marker, baseline: null };
      }
    },
    async stop(id) {
      if (!turn || turn.id !== id) return;
      const { marker, baseline } = turn;
      turn = undefined;
      try {
        if (snapshot(cwd) === baseline) return;
        await run("node", ["tools/check_design.mjs"], { cwd, timeout: 15000 });
      } catch (error) {
        if (!claim(id, marker)) return;
        const diagnostics = (error.stderr || error.message).trim().slice(0, 3000);
        return "Design check failed. Fix issues from this turn and rerun pnpm run check:design. " +
          "Preserve unrelated edits. Report unresolved failures before finishing.\n" + diagnostics;
      }
    },
  };
}
