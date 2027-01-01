import { createArt } from "./art/shop.ts";
import { DomBoard } from "./dom/board.ts";
import type { GlView } from "./gl/view.ts";
import { readPalette } from "./palette.ts";
import { Scope } from "./scope.ts";
import { type Target, inspected } from "./target.ts";
import type { Locale, Table, TableOptions, TableView } from "./types.ts";

/** Draws the table into `host`: a 3D board where WebGL works, the same description as visible elements where it does not. */
export function createTable(host: HTMLElement, options: TableOptions): Table {
  const scope = new Scope();
  const palette = readPalette(host);
  const art = createArt(options.catalog, palette);
  scope.defer(() => art.destroy());
  const motion = matchMedia("(prefers-reduced-motion: reduce)");
  const reduced = (): boolean => options.reducedMotion ?? motion.matches;
  let view: TableView | null = null;
  let gl: GlView | null = null;
  let renderer: "webgl" | "dom" = "dom";

  const open = (t: Target, el: HTMLElement | null): void => {
    const rect = gl?.active && renderer === "webgl" ? gl.rectOf(t) : el?.getBoundingClientRect();
    if (rect && view) options.onInspect?.(inspected(t, { x: rect.x, y: rect.y, width: rect.width, height: rect.height }, view.observation.bank));
  };
  const dom = new DomBoard(host, options.catalog, art, palette, options.locale, scope, {
    activate: (t, el) => open(t, el),
    focus: (t) => gl?.focus(t),
  });

  const use = (kind: "webgl" | "dom"): void => {
    if (kind === renderer) return;
    renderer = kind;
    dom.setVisual(kind === "dom");
    if (gl) gl.canvas.style.visibility = kind === "dom" ? "hidden" : "";
    options.onRenderer?.(kind);
  };

  dom.setVisual(true);
  options.onRenderer?.(renderer);

  // The interactive board needs no Three.js: it paints before the 3D one is even fetched.
  let attempted = false;
  let gone = false;
  scope.defer(() => { gone = true; });
  const upgrade = async (): Promise<void> => {
    if (attempted) return;
    attempted = true;
    const graphics = scope.add(new Scope());
    try {
      const { GlView } = await import("./gl/view.ts");
      if (gone) return;
      gl = new GlView(dom.root, options.catalog, art, palette, graphics, {
        lost: () => { use("dom"); art.start(); },
        restored: () => { if (view) gl!.show(view); },
        tap: (t) => (t ? open(t, null) : options.onInspect?.(null)),
        ready: () => { use("webgl"); art.start(); },
      }, reduced);
    } catch {
      graphics.dispose();
      if (!gone) art.start();
      return;
    }
    if (view) gl.show(view);
  };
  const frame = requestAnimationFrame(() => {
    const timer = window.setTimeout(() => void upgrade(), 0);
    scope.defer(() => clearTimeout(timer));
  });
  scope.defer(() => cancelAnimationFrame(frame));

  return {
    show(v) { view = v; dom.update(v); gl?.show(v); },
    play(step, v, speed) {
      view = v; dom.update(v);
      return gl ? gl.play(step, v, speed) : Promise.resolve();
    },
    setLocale(l: Locale) { dom.setLocale(l); },
    destroy() { scope.dispose(); },
  };
}
