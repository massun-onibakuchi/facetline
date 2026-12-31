import type { ExtensionAPI } from "@oh-my-pi/pi-coding-agent";
import { designGate } from "../../.agents/hooks/design.mjs";

export default function repoHooks(omp: ExtensionAPI) {
  const gate = designGate();
  omp.on("input", (_event, ctx) => gate.start(ctx.sessionManager?.getSessionId?.()));
  omp.on("session_stop", async (event, ctx) => {
    if (event.stop_hook_active) return;
    const reason = await gate.stop(ctx.sessionManager?.getSessionId?.());
    if (reason) return { decision: "block", reason };
  });
}
