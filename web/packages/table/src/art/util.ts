import type { Rng } from "../rng.ts";

export type RGB = [number, number, number];
export type Ctx = CanvasRenderingContext2D;

export const rgb = (hex: string): RGB => { const n = parseInt(hex.slice(1), 16); return [n >> 16, (n >> 8) & 255, n & 255]; };
export const hex = (c: RGB): string => `#${c.map((v) => Math.max(0, Math.min(255, Math.round(v))).toString(16).padStart(2, "0")).join("")}`;
export const css = (c: RGB, a = 1): string => `rgba(${c[0] | 0},${c[1] | 0},${c[2] | 0},${a})`;
export const mix = (a: RGB, b: RGB, t: number): RGB => [a[0] + (b[0] - a[0]) * t, a[1] + (b[1] - a[1]) * t, a[2] + (b[2] - a[2]) * t];
export const lum = (c: RGB, k: number): RGB => [c[0] * k, c[1] * k, c[2] * k];
export const jitter = (c: RGB, r: Rng, amt: number): RGB => { const k = 1 + (r() - 0.5) * amt; return [c[0] * k, c[1] * k, c[2] * k]; };

export const canvas = (w: number, h: number): HTMLCanvasElement => { const c = document.createElement("canvas"); c.width = w; c.height = h; return c; };

/** Adds a rounded rectangle to the current path, or starts a new one. */
export function roundRect(g: Ctx, x: number, y: number, w: number, h: number, r: number, append = false): void {
  if (!append) g.beginPath();
  g.moveTo(x + r, y); g.arcTo(x + w, y, x + w, y + h, r); g.arcTo(x + w, y + h, x, y + h, r); g.arcTo(x, y + h, x, y, r); g.arcTo(x, y, x + w, y, r); g.closePath();
}

/** Smooth 1D noise in -1..1 from random-phase sines; `sharp` folds it into ridges. */
export function fbm(r: Rng, octaves = 5, base = 1.6, sharp = false): (x: number) => number {
  const o = Array.from({ length: octaves }, (_, i) => ({ f: base * 2 ** i * (0.8 + r() * 0.4), p: r() * 6.283, a: 0.55 ** i }));
  const norm = o.reduce((s, q) => s + q.a, 0);
  return (x) => {
    let s = 0;
    for (const q of o) { const v = Math.sin(x * q.f + q.p); s += q.a * (sharp ? 1 - 2 * Math.abs(v) : v); }
    return s / norm;
  };
}

/** Short soft strokes inside the current path: what turns a flat fill into paint. */
export function bristle(g: Ctx, r: Rng, x: number, y: number, w: number, h: number, base: RGB, n: number, len: number, angle: number, spread = 0.22, alpha = 0.22): void {
  g.save(); g.clip();
  g.lineCap = "round";
  for (let i = 0; i < n; i++) {
    const px = x + r() * w, py = y + r() * h, a = angle + (r() - 0.5) * 0.5, l = len * (0.5 + r());
    g.strokeStyle = css(jitter(base, r, spread * 2), alpha * (0.5 + r()));
    g.lineWidth = 1.2 + r() * len * 0.18;
    g.beginPath(); g.moveTo(px, py); g.lineTo(px + Math.cos(a) * l, py + Math.sin(a) * l); g.stroke();
  }
  g.restore();
}

export function blob(g: Ctx, x: number, y: number, rx: number, ry: number, c: RGB, a: number): void {
  g.save(); g.translate(x, y); g.scale(rx, ry);
  const rg = g.createRadialGradient(0, 0, 0, 0, 0, 1);
  rg.addColorStop(0, css(c, a)); rg.addColorStop(0.55, css(c, a * 0.55)); rg.addColorStop(1, css(c, 0));
  g.fillStyle = rg; g.beginPath(); g.arc(0, 0, 1, 0, 6.283); g.fill(); g.restore();
}

let noise: HTMLCanvasElement | null = null;
/** A 128 px tile of grey noise, painted once, for canvas grain over everything. */
function noiseTile(): HTMLCanvasElement {
  if (noise) return noise;
  noise = canvas(128, 128);
  const g = noise.getContext("2d")!, d = g.createImageData(128, 128);
  let s = 1234567;
  for (let i = 0; i < d.data.length; i += 4) { s = (Math.imul(s, 1664525) + 1013904223) >>> 0; const v = 96 + (s >>> 24) * 0.25; d.data[i] = d.data[i + 1] = d.data[i + 2] = v + 40; d.data[i + 3] = 255; }
  g.putImageData(d, 0, 0);
  return noise;
}

export function grain(g: Ctx, x: number, y: number, w: number, h: number, alpha: number): void {
  g.save(); g.beginPath(); g.rect(x, y, w, h); g.clip();
  g.globalCompositeOperation = "soft-light"; g.globalAlpha = alpha;
  g.fillStyle = g.createPattern(noiseTile(), "repeat")!;
  g.fillRect(x, y, w, h);
  g.restore();
}
