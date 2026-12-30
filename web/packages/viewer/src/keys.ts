export type Command = "back" | "forward" | "toggle" | "first" | "last";

/** What a key does to a viewer that has the focus. Modified keys belong to the browser. */
export function commandOf(event: { key: string; altKey?: boolean; ctrlKey?: boolean; metaKey?: boolean; shiftKey?: boolean }): Command | null {
  if (event.altKey || event.ctrlKey || event.metaKey) return null;
  switch (event.key) {
    case "ArrowLeft": return "back";
    case "ArrowRight": return "forward";
    case " ": return "toggle";
    case "Home": return "first";
    case "End": return "last";
    default: return null;
  }
}
