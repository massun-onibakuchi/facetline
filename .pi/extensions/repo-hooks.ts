import type { ExtensionAPI } from "@earendil-works/pi-coding-agent";
import { repoChecks } from "../../.agents/hooks/repo.mjs";

export default function repoHooks(pi: ExtensionAPI) {
  const checks = repoChecks();
  pi.on("input", (event, ctx) => {
    if (event.source !== "extension") checks.start(ctx.sessionManager.getSessionId());
  });
  pi.on("agent_before_settle", async (event, ctx) => {
    if (event.outcome !== "completed") return;
    const content = await checks.stop(ctx.sessionManager.getSessionId());
    if (content) return {
      entries: [...event.entries, { type: "custom_message", customType: "repo-check", content, display: false }],
      continue: true,
    };
  });
}
