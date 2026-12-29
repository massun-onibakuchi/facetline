import { createArt } from "./art/shop.ts";
import { DomBoard } from "./dom/board.ts";
import { GlView } from "./gl/view.ts";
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
  let renderer: "webgl" | "dom" = "webgl";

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

  try {
    dom.setVisual(true);
    gl = new GlView(dom.root, options.catalog, art, palette, scope, {
      lost: () => use("dom"),
      restored: () => { use("webgl"); if (view) gl!.show(view); },
      tap: (t) => (t ? open(t, null) : options.onInspect?.(null)),
      ready: () => { if (renderer === "webgl") dom.setVisual(false); },
    }, reduced);
  } catch {
    gl = null; renderer = "dom";
    dom.setVisual(true);
  }
  options.onRenderer?.(renderer);

  return {
    show(v) { view = v; dom.update(v); gl?.show(v); },
    play(step, v, speed) { view = v; dom.update(v); return gl ? gl.play(step, v, speed) : Promise.resolve(); },
    setLocale(l: Locale) { dom.setLocale(l); },
    setCinematic(on) { gl?.setCinematic(on); },
    destroy() { scope.dispose(); },
  };
}
