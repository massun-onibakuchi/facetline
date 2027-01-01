import { boundariesGate } from "./boundaries.mjs";
import { designGate } from "./design.mjs";
import { skillLinksGate } from "./skill-links.mjs";
import { translationGate } from "./translation.mjs";

export function repoChecks() {
  const gates = [boundariesGate(), designGate(), skillLinksGate(), translationGate()];
  return {
    start(id) {
      for (const gate of gates) gate.start(id);
    },
    async stop(id) {
      const messages = await Promise.all(gates.map(gate => gate.stop(id)));
      return messages.filter(Boolean).join("\n\n");
    },
  };
}
