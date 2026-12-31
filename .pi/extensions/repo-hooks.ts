import type { ExtensionAPI } from "@earendil-works/pi-coding-agent";
import { designGate } from "../../.agents/hooks/design.mjs";
import { skillLinksGate } from "../../.agents/hooks/skill-links.mjs";
import { translationGate } from "../../.agents/hooks/translation.mjs";

export default function repoHooks(pi: ExtensionAPI) {
  const gates = [designGate(), skillLinksGate(), translationGate()];
  pi.on("input", (event, ctx) => {
    if (event.source !== "extension") {
      for (const gate of gates) gate.start(ctx.sessionManager.getSessionId());
    }
  });
  pi.on("agent_before_settle", async (event, ctx) => {
    if (event.outcome !== "completed") return;
    const content = (await Promise.all(gates.map(gate => gate.stop(ctx.sessionManager.getSessionId())))).filter(Boolean).join("\n\n");
    if (content) return {
      entries: [...event.entries, { type: "custom_message", customType: "repo-check", content, display: false }],
      continue: true,
    };
  });
}
