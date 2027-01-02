/**
 * The cuts that frame the landing hero, in a box of 330 by 470 at its left edge; the right edge mirrors them.
 * A cut is a line of corners. Each corner is [x, y] on the outermost outline, then [x, y] on the innermost, and the
 * outlines between them are spaced evenly.
 */
export type Cut = readonly (readonly [number, number, number, number])[];

export const BOX = [330, 470] as const;
export const OUTLINES = 26;
/** How many outlines, from the outermost, carry the signal color. */
export const SIGNAL = 14;

/** All have as many corners as the first, so that one can turn into the next. */
export const CUTS: readonly Cut[] = [
  // Ribbon. Also the still picture.
  [[-90, 8, -90, 168], [270, 70, 316, 192], [108, 165, 306, 272], [-55, 260, 280, 413], [-72, 360, 95, 380], [-90, 465, -90, 345]],
  // Star.
  [[-90, 10, -90, 210], [120, 60, 300, 20], [322, 30, 190, 200], [150, 235, 326, 250], [318, 440, 180, 280], [-90, 462, -90, 270]],
  // Step.
  [[-90, 10, -90, 120], [190, 10, -20, 190], [322, 150, 70, 120], [290, 350, 210, 200], [110, 458, 250, 330], [-90, 458, -90, 420]],
  // Trillion.
  [[-90, -30, -90, 250], [60, 40, 150, 226], [318, 150, 236, 318], [226, 262, 262, 404], [60, 372, 120, 440], [-90, 500, -90, 462]],
  // Fan.
  [[-90, 300, -90, 20], [20, 120, 210, 16], [170, 30, 324, 110], [322, 180, 250, 300], [240, 400, 60, 440], [-90, 470, -90, 440]],
];

/** One outline of a cut as an SVG path; `t` runs from 0 at the outermost to 1 at the innermost. */
export const outline = (cut: Cut, t: number): string =>
  cut.map(([x, y, u, v], i) => `${i ? "L" : "M"}${(x + (u - x) * t).toFixed(1)} ${(y + (v - y) * t).toFixed(1)}`).join("");
