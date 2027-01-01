import { CARD_D, CARD_W, CHIP_R, FELT, NOBLE, deckPos, marketPos, noblePos, stackPos } from "../layout.ts";
import type { Palette } from "../palette.ts";
import { rng } from "../rng.ts";
import { type Ctx, blob, canvas, css, grain, jitter, lum, rgb, roundRect } from "../art/util.ts";

const FELT_PX = 1024;
const PPM = FELT_PX / (FELT.hw * 2);
const FELT_H = Math.round((FELT.z1 - FELT.z0) * PPM);

/** Dark matte felt with fibres, and the empty places where things belong pressed into it. */
export function feltCanvas(p: Palette, nobles: number): HTMLCanvasElement {
  const c = canvas(FELT_PX, FELT_H), g = c.getContext("2d")!, r = rng(5);
  const base = rgb(p.felt);
  g.fillStyle = p.felt; g.fillRect(0, 0, FELT_PX, FELT_H);
  for (let i = 0; i < 70; i++) blob(g, r() * FELT_PX, r() * FELT_H, 80 + r() * 160, 60 + r() * 110, r() < 0.5 ? lum(base, 1.5) : lum(base, 0.5), 0.12 + r() * 0.12);
  // Repeat only the fine fibres; the larger patches and slot positions stay unique.
  const size = 128, tile = canvas(size, size), fibres = tile.getContext("2d")!;
  fibres.lineCap = "round"; fibres.lineWidth = 0.8;
  const count = Math.round(16000 * size * size / (FELT_PX * FELT_H));
  for (let i = 0; i < count; i++) {
    const x = r() * size, y = r() * size, a = r() * 6.283, l = 3 + r() * 7;
    fibres.strokeStyle = css(jitter(lum(base, 1.1 + r() * 0.6), r, 0.2), 0.05 + r() * 0.08);
    fibres.beginPath(); fibres.moveTo(x, y); fibres.lineTo(x + Math.cos(a) * l, y + Math.sin(a) * l); fibres.stroke();
  }
  g.fillStyle = g.createPattern(tile, "repeat")!;
  g.fillRect(0, 0, FELT_PX, FELT_H);
  grain(g, 0, 0, FELT_PX, FELT_H, 0.9);
  const X = (x: number): number => (x + FELT.hw) * PPM, Z = (z: number): number => (z - FELT.z0) * PPM;
  const mark = (draw: () => void): void => { draw(); g.fillStyle = "rgba(0,0,0,.22)"; g.fill(); g.lineWidth = 2.5; g.strokeStyle = "rgba(245,232,212,.13)"; g.stroke(); };
  const slot = (x: number, z: number, w: number, d: number): void => mark(() => roundRect(g, X(x - w / 2), Z(z - d / 2), w * PPM, d * PPM, 10));
  for (let s = 0; s < 12; s++) { const m = marketPos(s); slot(m.x, m.z, CARD_W + 0.007, CARD_D + 0.007); }
  for (let t = 1; t <= 3; t++) { const m = deckPos(t); slot(m.x, m.z, CARD_W + 0.007, CARD_D + 0.007); }
  for (let i = 0; i < nobles; i++) { const m = noblePos(i, nobles); slot(m.x, m.z, NOBLE + 0.007, NOBLE + 0.007); }
  for (let i = 0; i < 6; i++) { const s = stackPos(i); mark(() => { g.beginPath(); g.arc(X(s.x), Z(s.z), (CHIP_R + 0.003) * PPM, 0, 6.283); }); }
  g.strokeStyle = "rgba(217,180,90,.3)"; g.lineWidth = 2.5; roundRect(g, 12, 12, FELT_PX - 24, FELT_H - 24, 8); g.stroke();
  return c;
}

export function woodCanvas(p: Palette): HTMLCanvasElement {
  const w = 1024, h = 256, c = canvas(w, h), g = c.getContext("2d")!, r = rng(11), base = rgb(p.wood);
  const gr = g.createLinearGradient(0, 0, 0, h);
  gr.addColorStop(0, css(lum(base, 1.08))); gr.addColorStop(0.5, css(lum(base, 0.9))); gr.addColorStop(1, css(lum(base, 1.02)));
  g.fillStyle = gr; g.fillRect(0, 0, w, h);
  for (let i = 0; i < 420; i++) {
    const y = r() * h, amp = 1 + r() * 4, f = 0.002 + r() * 0.01, ph = r() * 6.283, light = r() < 0.35;
    g.strokeStyle = light ? css(lum(base, 1.5), 0.05 + r() * 0.08) : css([30, 14, 8], 0.06 + r() * 0.16); g.lineWidth = 0.6 + r() * 2;
    g.beginPath();
    for (let x = 0; x <= w; x += 16) { const yy = y + Math.sin(x * f + ph) * amp + Math.sin(x * f * 5.3 + ph) * amp * 0.25; x ? g.lineTo(x, yy) : g.moveTo(x, yy); }
    g.stroke();
  }
  for (let k = 0; k < 3; k++) { const x = r() * w, y = 30 + r() * (h - 60); for (let i = 5; i > 0; i--) { g.strokeStyle = css([40, 18, 10], 0.1 + 0.03 * i); g.lineWidth = 1.5; g.beginPath(); g.ellipse(x, y, i * 11, i * 4, 0, 0, 6.283); g.stroke(); } }
  grain(g, 0, 0, w, h, 0.7);
  return c;
}

/** The floor under the table: a warm pool of light that falls away to the backdrop colour at the edge. */
export function floorCanvas(backdrop: string): HTMLCanvasElement {
  const c = canvas(512, 512), g = c.getContext("2d")!, r = g.createRadialGradient(256, 256, 20, 256, 256, 256);
  r.addColorStop(0, "#35261d"); r.addColorStop(0.35, "#21170f"); r.addColorStop(0.7, "#150f0c"); r.addColorStop(1, backdrop);
  g.fillStyle = r; g.fillRect(0, 0, 512, 512);
  return c;
}

/** Fills the path `draw` leaves, blurred. shadowBlur is the one blur every browser has. */
function softly(g: Ctx, blur: number, color: string, alpha: number, draw: () => void): void {
  g.save();
  g.translate(-4096, 0);
  g.shadowOffsetX = 4096; g.shadowBlur = blur; g.shadowColor = color; g.globalAlpha = alpha; g.fillStyle = color;
  g.beginPath(); draw(); g.fill();
  g.restore();
}

/** A soft dark spot for contact shadows: round, or a rounded rectangle. */
export function blobCanvas(round: boolean): HTMLCanvasElement {
  const c = canvas(128, 128), g: Ctx = c.getContext("2d")!;
  softly(g, 18, "#000", 1, () => (round ? g.arc(64, 64, 36, 0, 6.283) : roundRect(g, 26, 26, 76, 76, 12, true)));
  return c;
}
