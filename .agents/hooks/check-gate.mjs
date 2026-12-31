import { execFile } from "node:child_process";
import { createHash } from "node:crypto";
import { existsSync, mkdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { promisify } from "node:util";

const run = promisify(execFile);

export function checkGate(cwd, { name, snapshot, command, guidance, review }) {
  const fired = new Set();
  const directory = join(cwd, ".dev", name + "-hooks");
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
        const current = snapshot(cwd);
        if (current === baseline) return;
        if (review) {
          const message = review(baseline, current);
          if (!message || !claim(id, marker)) return;
          return message;
        }
        await run(command[0], command.slice(1), { cwd, timeout: 15000 });
      } catch (error) {
        if (!claim(id, marker)) return;
        const diagnostics = (error.stderr || error.message).trim().slice(0, 3000);
        return guidance + " " +
          "Preserve unrelated edits. Report unresolved failures before finishing.\n" + diagnostics;
      }
    },
  };
}
