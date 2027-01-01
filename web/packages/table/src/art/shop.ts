import type { Catalog } from "@facetline/client";
import type { Palette } from "../palette.ts";
import { CARD_PX, NOBLE_PX, bonusIndex, cardMarks, cardPlaceholder, nobleMarks, paintBack } from "./face.ts";
import { landscape } from "./landscape.ts";
import { portrait } from "./portrait.ts";
import { canvas } from "./util.ts";

/** Only fully marked pictures are published to the DOM and GPU. */
export interface Surface { canvas: HTMLCanvasElement; version: number }

type Watcher = (surface: Surface, queueEmpty: boolean) => void;

export interface Art {
  card(id: number): Surface;
  noble(id: number): Surface;
  back(tier: number): Surface;
  /** Start painting illustrations once the readable board is on screen. */
  start(): void;
  watch(fn: Watcher): () => void;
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
  const watchers = new Set<Watcher>();
  const rank = new Map<number, number>();
  const seen = new Map<string, number>();
  for (const c of catalog.cards) { const k = `${c.tier}:${bonusIndex(c)}`; rank.set(c.id, seen.get(k) ?? 0); seen.set(k, (seen.get(k) ?? 0) + 1); }

  // Jobs run serially. Keep unfinished layers off the live texture so costs and
  // requirements remain visible, even if a frame is drawn between two yields.
  const scratch = canvas(1, 1);
  const picture = (w: number, h: number): CanvasRenderingContext2D => {
    if (scratch.width !== w) scratch.width = w;
    scratch.height = h;
    return scratch.getContext("2d")!;
  };
  const channel = new MessageChannel();
  let pending = false, started = false;
  const schedule = (): void => {
    if (started && queue.length && !pending) { pending = true; channel.port2.postMessage(0); }
  };
  channel.port1.onmessage = (): void => {
    pending = false;
    const t0 = performance.now();
    while (queue.length && performance.now() - t0 < SLICE_MS) {
      const job = queue[0]!;
      const r = job.gen.next();
      if (!r.done) continue;
      job.surface.version++;
      queue.shift();
      for (const w of watchers) w(job.surface, queue.length === 0);
    }
    schedule();
  };

  const get = (key: string, w: number, h: number, job: (g: CanvasRenderingContext2D) => Generator<void>): Surface => {
    let s = surfaces.get(key);
    if (!s) {
      s = { canvas: canvas(w, h), version: 0 };
      surfaces.set(key, s);
      const gen = job(s.canvas.getContext("2d")!);
      // The first step is the cheap, readable one: it is ready before the surface is ever drawn.
      const first = gen.next();
      s.version++;
      if (!first.done) { queue.push({ gen, surface: s }); schedule(); }
    }
    return s;
  };

  return {
    card: (id) => get(`c${id}`, CARD_PX.w, CARD_PX.h, function* (g) {
      const c = catalog.cards[id]!;
      cardPlaceholder(g, p, c);
      yield;
      yield* landscape(picture(CARD_PX.w, CARD_PX.h), CARD_PX.w, CARD_PX.h, id, c.tier, bonusIndex(c), rank.get(id)!);
      g.drawImage(scratch, 0, 0);
      cardMarks(g, p, c);
    }),
    noble: (id) => get(`n${id}`, NOBLE_PX, NOBLE_PX, function* (g) {
      g.fillStyle = p.ink;
      g.fillRect(0, 0, NOBLE_PX, NOBLE_PX);
      nobleMarks(g, p, catalog.nobles[id]!);
      yield;
      yield* portrait(picture(NOBLE_PX, NOBLE_PX), id);
      g.drawImage(scratch, 0, 0);
      nobleMarks(g, p, catalog.nobles[id]!);
    }),
    back: (tier) => get(`b${tier}`, CARD_PX.w, CARD_PX.h, function* (g) { paintBack(g, p, tier); }),
    start() { started = true; schedule(); },
    watch: (fn) => { watchers.add(fn); return () => watchers.delete(fn); },
    destroy: () => { started = false; queue.length = 0; watchers.clear(); channel.port1.close(); channel.port2.close(); surfaces.clear(); },
  };
}
