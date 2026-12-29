import { problemText } from "./problem.ts";

/** One thing a person asks for: whether it is under way, and why it failed. */
export function task<A extends unknown[]>(work: (...args: A) => Promise<unknown>) {
  let busy = $state(false);
  let failure = $state("");
  return {
    get busy() { return busy; },
    get failure() { return failure; },
    clear() { failure = ""; },
    /** Resolves to whether it worked. */
    async run(...args: A): Promise<boolean> {
      busy = true;
      failure = "";
      try {
        await work(...args);
        return true;
      } catch (error) {
        failure = problemText(error);
        return false;
      } finally {
        busy = false;
      }
    },
  };
}
