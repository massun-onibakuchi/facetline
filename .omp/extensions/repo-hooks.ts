import type { ExtensionAPI } from "@oh-my-pi/pi-coding-agent";
import { designGate } from "../../.agents/hooks/design.mjs";
import { skillLinksGate } from "../../.agents/hooks/skill-links.mjs";
import { translationGate } from "../../.agents/hooks/translation.mjs";

export default function repoHooks(omp: ExtensionAPI) {
  const gates = [designGate(), skillLinksGate(), translationGate()];
  omp.on("input", (_event, ctx) => {
    for (const gate of gates) gate.start(ctx.sessionManager?.getSessionId?.());
  });
  omp.on("session_stop", async (event, ctx) => {
    if (event.stop_hook_active) return;
    const reason = (await Promise.all(gates.map(gate => gate.stop(ctx.sessionManager?.getSessionId?.())))).filter(Boolean).join("\n\n");
    if (reason) return { decision: "block", reason };
  });
}
