import type { Palette } from "./palette.ts";
import { readableOn } from "./palette.ts";

type Pt = [number, number];

/** One outline per colour, so a gem is told apart by cut as well as by colour (radius 1). */
const ring = (n: number, r = 1, a0 = -Math.PI / 2): Pt[] =>
  Array.from({ length: n }, (_, i) => [Math.cos(a0 + (i * 2 * Math.PI) / n) * r, Math.sin(a0 + (i * 2 * Math.PI) / n) * r]);

const cushion: Pt[] = Array.from({ length: 16 }, (_, i) => {
  const a = -Math.PI / 2 + (i * Math.PI) / 8, c = Math.cos(a), s = Math.sin(a);
  return [Math.sign(c) * Math.abs(c) ** 0.72 * 0.93, Math.sign(s) * Math.abs(s) ** 0.72 * 0.93];
});

const OUTLINES: Pt[][] = [
  ring(16, 0.96), // white: round brilliant
  cushion, // blue: cushion
  [[-0.5, -0.9], [0.5, -0.9], [0.9, -0.5], [0.9, 0.5], [0.5, 0.9], [-0.5, 0.9], [-0.9, 0.5], [-0.9, -0.5]], // green: step cut
  [[0, -1], [0.97, 0.7], [-0.97, 0.7]], // red: trillion
  ring(6, 1, 0), // black: hexagon
  Array.from({ length: 10 }, (_, i): Pt => { const a = -Math.PI / 2 + (i * Math.PI) / 5; const r = i % 2 ? 0.52 : 1; return [Math.cos(a) * r, Math.sin(a) * r]; }), // gold: coin with a star (the star as the icon)
];

export const outline = (color: number): Pt[] => OUTLINES[color]!;

const scaled = (o: Pt[], k: number): Pt[] => o.map(([x, y]) => [x * k, y * k]);

/**
 * Facet triangles of a gem seen from above: [x, y, h] per vertex, h from 0 (girdle) to 1 (table or peak).
 * Brilliant-style cuts get a crown; the green gem a stepped cut; gold a low coin with a star standing on it.
 */
export function facets(color: number): number[][] {
  const tri = (...p: number[][]): number[] => p.flat();
  const tris: number[][] = [];
  if (color === 5) {
    const coin = ring(24), star = scaled(OUTLINES[5]!, 0.66);
    for (let i = 0; i < 24; i++) {
      const a = coin[i]!, b = coin[(i + 1) % 24]!, ta = [a[0]! * 0.86, a[1]! * 0.86, 0.3], tb = [b[0]! * 0.86, b[1]! * 0.86, 0.3];
      tris.push(tri([a[0]!, a[1]!, 0], [b[0]!, b[1]!, 0], tb), tri([a[0]!, a[1]!, 0], tb, ta), tri(ta, tb, [0, 0, 0.3]));
    }
    for (let i = 0; i < 10; i++) { const a = star[i]!, b = star[(i + 1) % 10]!; tris.push(tri([a[0]!, a[1]!, 0.3], [b[0]!, b[1]!, 0.3], [0, 0, 1])); }
    return tris;
  }
  const o = outline(color), n = o.length;
  if (color === 2) {
    const k = [1, 0.8, 0.6, 0.4], hh = [0, 0.34, 0.68, 1];
    for (let r = 0; r < 3; r++) for (let i = 0; i < n; i++) {
      const j = (i + 1) % n, A = o[i]!, B = o[j]!;
      const a0 = [A[0]! * k[r]!, A[1]! * k[r]!, hh[r]!], b0 = [B[0]! * k[r]!, B[1]! * k[r]!, hh[r]!], a1 = [A[0]! * k[r + 1]!, A[1]! * k[r + 1]!, hh[r + 1]!], b1 = [B[0]! * k[r + 1]!, B[1]! * k[r + 1]!, hh[r + 1]!];
      tris.push(tri(a0, b0, b1), tri(a0, b1, a1));
    }
    for (let i = 0; i < n; i++) { const A = o[i]!, B = o[(i + 1) % n]!; tris.push(tri([A[0]! * 0.4, A[1]! * 0.4, 1], [B[0]! * 0.4, B[1]! * 0.4, 1], [0, 0, 1])); }
    return tris;
  }
  const mid = (i: number): Pt => { const a = o[i]!, b = o[(i + 1) % n]!; return [(a[0] + b[0]) * 0.42, (a[1] + b[1]) * 0.42]; };
  for (let i = 0; i < n; i++) {
    const a = o[i]!, b = o[(i + 1) % n]!, m = mid(i);
    const ta: Pt = [a[0] * 0.5, a[1] * 0.5], tb: Pt = [b[0] * 0.5, b[1] * 0.5];
    tris.push(
      [a[0], a[1], 0, m[0], m[1], 0.55, b[0], b[1], 0],
      [a[0], a[1], 0, ta[0], ta[1], 1, m[0], m[1], 0.55],
      [b[0], b[1], 0, m[0], m[1], 0.55, tb[0], tb[1], 1],
      [m[0], m[1], 0.55, ta[0], ta[1], 1, tb[0], tb[1], 1],
      [ta[0], ta[1], 1, 0, 0, 1, tb[0], tb[1], 1],
    );
  }
  return tris;
}

const shade = (hex: string, k: number): string => {
  const n = parseInt(hex.slice(1), 16);
  const c = (s: number): number => Math.max(0, Math.min(255, Math.round(((n >> s) & 255) * k + (k > 1 ? (k - 1) * 90 : 0))));
  return `rgb(${c(16)},${c(8)},${c(0)})`;
};

/** Draws a faceted gem of the colour's cut centred on (cx, cy). */
export function drawGem(g: CanvasRenderingContext2D, color: number, cx: number, cy: number, r: number, p: Palette, ring = true): void {
  const base = p.gem[color]!;
  const o = outline(color);
  const path = (k: number): void => { g.beginPath(); o.forEach(([x, y], i) => (i ? g.lineTo(cx + x! * r * k, cy + y! * r * k) : g.moveTo(cx + x! * r * k, cy + y! * r * k))); g.closePath(); };
  path(1);
  g.fillStyle = base; g.fill();
  if (ring) { g.lineWidth = Math.max(1, r * 0.16); g.strokeStyle = readableOn(base, p) === p.ink ? "rgba(36,29,25,.8)" : "rgba(245,232,212,.85)"; g.lineJoin = "round"; g.stroke(); }
  path(0.56); g.fillStyle = shade(base, 1.28); g.fill();
  g.beginPath(); o.forEach(([x, y]) => { g.moveTo(cx + x! * r * 0.56, cy + y! * r * 0.56); g.lineTo(cx + x! * r, cy + y! * r); });
  g.lineWidth = Math.max(0.6, r * 0.06); g.strokeStyle = shade(base, 0.7); g.stroke();
}

/** The same outline as an SVG path, for the DOM board. */
export function svgPath(color: number): string {
  return outline(color).map(([x, y], i) => `${i ? "L" : "M"}${(x! * 10 + 12).toFixed(1)} ${(y! * 10 + 12).toFixed(1)}`).join("") + "Z";
}
