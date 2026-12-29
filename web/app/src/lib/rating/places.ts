/** The color of a finishing place, from the design's four tokens. */
export const placeColor = (place: number): string => `var(--color-place-${["first", "second", "third", "fourth"][place - 1] ?? "fourth"})`;
/** Text that reads on that color. */
export const placeInk = (place: number): string => (place >= 4 ? "var(--color-text)" : "var(--color-background)");
