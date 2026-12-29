import type { Catalog, Observation, Step } from "@gemgate/client";

export type Locale = "en" | "ja";

export interface TableView {
  observation: Observation;
  /** Blind reserves the viewer may see, in reservation order per seat. */
  reveal?: { seat: number; card: number }[];
  /** The step that produced `observation`; marks what just changed. */
  lastStep?: Step;
}

export interface Rect { x: number; y: number; width: number; height: number }

/** What a tap, click or key press landed on, with its client rectangle. */
export type Inspected =
  | { kind: "card"; id: number; rect: Rect }
  | { kind: "noble"; id: number; rect: Rect }
  | { kind: "stack"; color: number; count: number; rect: Rect };

export interface TableOptions {
  catalog: Catalog;
  locale: Locale;
  /** Defaults to the live `prefers-reduced-motion` setting. */
  reducedMotion?: boolean;
  onInspect?: (target: Inspected | null) => void;
  onRenderer?: (kind: "webgl" | "dom") => void;
}

export interface Table {
  /** Applies the view at once and cancels any motion. */
  show(view: TableView): void;
  /** Moves from the shown position to the step's with motion. Resolves when settled; a later show or play finishes it instantly. */
  play(step: Step, view: TableView, speed: number): Promise<void>;
  setLocale(locale: Locale): void;
  setCinematic(on: boolean): void;
  destroy(): void;
}

