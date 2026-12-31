import type { ExtensionAPI } from "@earendil-works/pi-coding-agent";
import { designGate } from "../../.agents/hooks/design.mjs";

export default function repoHooks(pi: ExtensionAPI) {
  const gate = designGate();
  pi.on("input", (event, ctx) => {
    if (event.source !== "extension") gate.start(ctx.sessionManager.getSessionId());
  });
  pi.on("agent_before_settle", async (event, ctx) => {
    if (event.outcome !== "completed") return;
    const content = await gate.stop(ctx.sessionManager.getSessionId());
    if (content) return {
      entries: [...event.entries, { type: "custom_message", customType: "design-check", content, display: false }],
      continue: true,
    };
  });
}
