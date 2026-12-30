import type { Catalog } from "@facetline/client";
import type { Palette } from "../palette.ts";
import { CARD_PX, NOBLE_PX, bonusIndex, cardMarks, cardPlaceholder, nobleMarks, paintBack } from "./face.ts";
import { landscape } from "./landscape.ts";
import { portrait } from "./portrait.ts";
import { canvas } from "./util.ts";

/** A picture that is painted in steps; `version` grows with every step so users know to re-upload it. */
export interface Surface { canvas: HTMLCanvasElement; version: number; done: boolean }

export interface Art {
  card(id: number): Surface;
  noble(id: number): Surface;
  back(tier: number): Surface;
  /** Called after a surface changed. Returns the unsubscribe function. */
  watch(fn: (s: Surface) => void): () => void;
  destroy(): void;
}

const SLICE_MS = 12;

/**
 * Paints card, noble and card-back pictures on demand. The cheap, readable part (marks over a placeholder)
 * comes first; the landscape or portrait follows in short slices so the page never stalls.
 */
export function createArt(catalog: Catalog, p: Palette): Art {
  const surfaces = new Map<string, Surface>();
  const queue: { gen: Generator<void>; surface: Surface }[] = [];
  const watchers = new Set<(s: Surface) => void>();
  const rank = new Map<number, number>();
  const seen = new Map<string, number>();
  for (const c of catalog.cards) { const k = `${c.tier}:${bonusIndex(c)}`; rank.set(c.id, seen.get(k) ?? 0); seen.set(k, (seen.get(k) ?? 0) + 1); }

  const channel = new MessageChannel();
  let pending = false, dead = false;
  const schedule = (): void => { if (!pending && !dead) { pending = true; channel.port2.postMessage(0); } };
  channel.port1.onmessage = (): void => {
    pending = false;
    const t0 = performance.now();
    while (queue.length && performance.now() - t0 < SLICE_MS) {
      const job = queue[0]!;
      const r = job.gen.next();
      job.surface.version++;
      if (r.done) { job.surface.done = true; queue.shift(); }
      for (const w of watchers) w(job.surface);
    }
    if (queue.length) schedule();
  };

  const get = (key: string, w: number, h: number, job: (g: CanvasRenderingContext2D) => Generator<void>): Surface => {
    let s = surfaces.get(key);
    if (!s) {
      s = { canvas: canvas(w, h), version: 0, done: false };
      surfaces.set(key, s);
      const gen = job(s.canvas.getContext("2d")!);
      // The first step is the cheap, readable one: it is ready before the surface is ever drawn.
      const first = gen.next();
      s.version++;
      if (first.done) s.done = true; else { queue.push({ gen, surface: s }); schedule(); }
    }
    return s;
  };

  return {
    card: (id) => get(`c${id}`, CARD_PX.w, CARD_PX.h, function* (g) {
      const c = catalog.cards[id]!;
      cardPlaceholder(g, p, c);
      yield;
      yield* landscape(g, CARD_PX.w, CARD_PX.h, id, c.tier, bonusIndex(c), rank.get(id)!);
      cardMarks(g, p, c);
    }),
    noble: (id) => get(`n${id}`, NOBLE_PX, NOBLE_PX, function* (g) {
      yield* portrait(g, id);
      nobleMarks(g, p, catalog.nobles[id]!);
    }),
    back: (tier) => get(`b${tier}`, CARD_PX.w, CARD_PX.h, function* (g) { paintBack(g, p, tier); }),
    watch: (fn) => { watchers.add(fn); return () => watchers.delete(fn); },
    destroy: () => { dead = true; queue.length = 0; watchers.clear(); channel.port1.close(); channel.port2.close(); surfaces.clear(); },
  };
}
