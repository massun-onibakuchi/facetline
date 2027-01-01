import type { ExtensionAPI } from "@oh-my-pi/pi-coding-agent";
import { repoChecks } from "../../.agents/hooks/repo.mjs";

export default function repoHooks(omp: ExtensionAPI) {
  const checks = repoChecks();
  omp.on("input", (_event, ctx) => {
    checks.start(ctx.sessionManager?.getSessionId?.());
  });
  omp.on("session_stop", async (event, ctx) => {
    if (event.stop_hook_active) return;
    const reason = await checks.stop(ctx.sessionManager?.getSessionId?.());
    if (reason) return { decision: "block", reason };
  });
}
