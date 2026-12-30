import type { Rng } from "../rng.ts";
import type { Mood } from "./mood.ts";
import { type Ctx, type RGB, bristle, blob, css, fbm, jitter, lum, mix } from "./util.ts";

/** `vb` is the lowest line that stays visible once the card's cost bar covers the bottom. */
export interface S { g: Ctx; w: number; h: number; r: Rng; m: Mood; hz: number; sx: number; sy: number; vb: number }

export const clamp = (v: number, a: number, b: number): number => Math.min(b, Math.max(a, v));
export const fog = (s: S, c: RGB, d: number): RGB => mix(c, s.m.haze, clamp(d, 0, 1) * 0.8);
export const lit = (c: RGB, k: number): RGB => lum(c, 0.7 + k * 0.42);

export function sky(s: S): void {
  const { g, w, h, m, r } = s;
  const gr = g.createLinearGradient(0, 0, 0, s.hz + 30);
  gr.addColorStop(0, css(m.sky[0])); gr.addColorStop(0.55, css(m.sky[1])); gr.addColorStop(1, css(m.sky[2]));
  g.fillStyle = gr; g.fillRect(0, 0, w, h);
  blob(g, s.sx, s.sy, 230, 170, m.sun, m.night ? 0.28 : 0.5);
  if (m.night) {
    for (let i = 0; i < 90; i++) { g.fillStyle = css([255, 244, 220], 0.25 + r() * 0.7); const q = r() < 0.12 ? 1.8 : 1; g.fillRect(r() * w, r() * s.hz * 0.85, q, q); }
    g.fillStyle = css(m.sun); g.beginPath(); g.arc(s.sx, s.sy, 17, 0, 6.283); g.fill();
    g.fillStyle = css(m.sky[1], 0.55); g.beginPath(); g.arc(s.sx + 6, s.sy - 3, 15, 0, 6.283); g.fill();
    g.fillStyle = css(m.sun); g.beginPath(); g.arc(s.sx, s.sy, 17, 0, 6.283); g.arc(s.sx + 6, s.sy - 3, 15, 0, 6.283, true); g.fill();
  } else {
    blob(g, s.sx, s.sy, 46, 46, m.sun, 0.9);
    g.fillStyle = css(m.sun); g.beginPath(); g.arc(s.sx, s.sy, 12, 0, 6.283); g.fill();
  }
  const cl = 3 + ((r() * 3) | 0);
  for (let i = 0; i < cl; i++) {
    const cx = r() * w, cy = 20 + r() * (s.hz - 60), sc = 0.7 + r() * 0.9, dark = mix(m.sky[1], m.night ? [20, 18, 50] : [90, 100, 140], 0.35);
    for (let j = 0; j < 12; j++) {
      const bx = cx + (j - 6) * 14 * sc + (r() - 0.5) * 12, by = cy + (r() - 0.5) * 8 * sc, rx = (22 + r() * 26) * sc, ry = (8 + r() * 11) * sc;
      blob(g, bx + 3, by + 5, rx, ry, dark, m.night ? 0.3 : 0.32);
      blob(g, bx, by, rx, ry, mix(m.night ? m.sky[2] : [255, 250, 240], m.sky[2], 0.3), m.night ? 0.32 : 0.55);
      blob(g, bx - rx * 0.25, by - ry * 0.35, rx * 0.55, ry * 0.5, m.sun, m.night ? 0.12 : 0.4);
    }
  }
}

/** One mountain or hill range, lit from the left; returns its skyline for placing things on it. */
export function ridge(s: S, y: number, amp: number, depth: number, base: RGB, o: { sharp?: boolean; snow?: number; freq?: number } = {}): (x: number) => number {
  const { g, w, h, r } = s;
  const f = fbm(r, 5, o.freq ?? 1.3, o.sharp);
  const top = (x: number): number => y + f((x / w) * 6.283) * amp;
  const c = fog(s, base, depth);
  const poly = (): void => { g.beginPath(); g.moveTo(0, h); for (let x = 0; x <= w; x += 3) g.lineTo(x, top(x)); g.lineTo(w, h); g.closePath(); };
  poly();
  const gr = g.createLinearGradient(0, y - amp, 0, y + amp + 90);
  gr.addColorStop(0, css(lum(c, 1.1))); gr.addColorStop(0.5, css(lum(c, 0.92))); gr.addColorStop(1, css(mix(c, s.m.haze, 0.55)));
  g.fillStyle = gr; g.fill();
  g.save(); poly(); g.clip();
  for (let i = 0; i < 70 + (1 - depth) * 90; i++) {
    const x = r() * w, t = top(x), sl = (top(x + 6) - top(x - 6)) / 12, a = Math.atan(-sl * 0.9 + 0.5) + (r() - 0.5) * 0.4, l = 14 + r() * 42;
    const facing = sl < 0 ? 1 : -1, y0 = t + r() * 26;
    g.strokeStyle = css(facing > 0 ? lum(c, 1.25) : lum(c, 0.7), 0.12 + r() * 0.2); g.lineWidth = 2 + r() * 5; g.lineCap = "round";
    g.beginPath(); g.moveTo(x, y0); g.lineTo(x + Math.cos(a) * l, y0 + Math.sin(a) * l); g.stroke();
  }
  if (o.snow !== undefined) {
    for (let x = 0; x < w; x += 2) {
      const t = top(x);
      if (t < o.snow) { const sl = top(x + 4) - top(x - 4), k = clamp((o.snow - t) / 16, 0, 1); g.fillStyle = css(mix([226, 232, 246], [250, 252, 255], sl < 0 ? 1 : 0), 0.9 * k); g.fillRect(x, t, 2.2, 6 + k * 14); }
    }
  }
  g.restore();
  return top;
}

export function mist(s: S, y: number, a: number): void {
  const g = s.g, gr = g.createLinearGradient(0, y - 26, 0, y + 26);
  gr.addColorStop(0, css(s.m.haze, 0)); gr.addColorStop(0.5, css(s.m.haze, a)); gr.addColorStop(1, css(s.m.haze, 0));
  g.fillStyle = gr; g.fillRect(0, y - 26, s.w, 52);
}

export function ground(s: S, y: number, top?: RGB, bottom?: RGB): void {
  const { g, w, h, m, r } = s;
  const gr = g.createLinearGradient(0, y, 0, h);
  gr.addColorStop(0, css(top ?? fog(s, m.ground, 0.45))); gr.addColorStop(1, css(bottom ?? lum(m.ground, 0.78)));
  g.fillStyle = gr; g.fillRect(0, y, w, h - y);
  g.save(); g.beginPath(); g.rect(0, y, w, h - y); g.clip();
  for (let i = 0; i < 46; i++) { const t = r(), c = r() < 0.5 ? lum(m.ground, 1.25) : lum(m.ground, 0.6); blob(g, r() * w, y + (h - y) * t * t, 40 + r() * 90, 5 + t * 22, c, 0.16 + 0.12 * r()); }
  bristle(g, r, 0, y, w, h - y, top ?? m.ground, 220, 22, -0.05, 0.22, 0.2);
  g.restore();
}

export function water(s: S, y0: number, y1: number, x0 = 0, x1 = s.w): void {
  const { g, m, r } = s;
  const gr = g.createLinearGradient(0, y0, 0, y1);
  gr.addColorStop(0, css(mix(m.water[0], m.sky[2], 0.5))); gr.addColorStop(1, css(m.water[1]));
  g.save(); g.beginPath(); g.rect(x0, y0, x1 - x0, y1 - y0); g.clip();
  g.fillStyle = gr; g.fillRect(x0, y0, x1 - x0, y1 - y0);
  for (let i = 0; i < 260; i++) {
    const t = r(), y = y0 + t * t * (y1 - y0), x = x0 + r() * (x1 - x0), l = 6 + t * 40 * r();
    g.fillStyle = css(r() < 0.5 ? m.sky[2] : m.water[1], 0.1 + 0.25 * r()); g.fillRect(x, y, l, 1 + t * 1.8);
  }
  for (let i = 0; i < 70; i++) {
    const t = r(), y = y0 + (y1 - y0) * (0.06 + t * 0.94), x = s.sx + (r() - 0.5) * (14 + t * 90);
    g.fillStyle = css(m.sun, 0.35 + 0.4 * r()); g.fillRect(x, y, 3 + t * 14 * r(), 1 + t * 1.6);
  }
  g.restore();
}

export function conifer(s: S, x: number, y: number, hh: number, c: RGB): void {
  const g = s.g, w = hh * 0.42;
  g.fillStyle = css(lum(s.m.wood, 0.8)); g.fillRect(x - hh * 0.03, y - hh * 0.12, hh * 0.06, hh * 0.12);
  for (let i = 0; i < 4; i++) {
    const t = i / 4, yb = y - hh * (0.08 + t * 0.62), yt = y - hh * (0.38 + t * 0.62) - hh * 0.06, ww = w * (1 - t * 0.62);
    g.fillStyle = css(lit(c, 0.2)); g.beginPath(); g.moveTo(x, yt); g.lineTo(x + ww, yb); g.lineTo(x, yb + hh * 0.04); g.fill();
    g.fillStyle = css(lit(c, 0.85)); g.beginPath(); g.moveTo(x, yt); g.lineTo(x - ww, yb); g.lineTo(x, yb + hh * 0.04); g.fill();
  }
}

function broadleaf(s: S, x: number, y: number, rr: number, c: RGB): void {
  const { g, r } = s;
  g.fillStyle = css(lum(s.m.wood, 0.85)); g.fillRect(x - rr * 0.07, y - rr * 0.9, rr * 0.14, rr * 0.95);
  const pts = Array.from({ length: 7 }, () => [x + (r() - 0.5) * rr * 1.3, y - rr * 1.3 + (r() - 0.5) * rr * 0.9, rr * (0.45 + r() * 0.3)] as const);
  for (const [px, py, pr] of pts) { g.fillStyle = css(lit(c, 0.05)); g.beginPath(); g.arc(px + pr * 0.18, py + pr * 0.2, pr, 0, 6.283); g.fill(); }
  for (const [px, py, pr] of pts) { g.fillStyle = css(jitter(lit(c, 0.55), r, 0.2)); g.beginPath(); g.arc(px, py, pr * 0.9, 0, 6.283); g.fill(); }
  for (const [px, py, pr] of pts) { g.fillStyle = css(jitter(lit(c, 1), r, 0.2), 0.8); g.beginPath(); g.arc(px - pr * 0.3, py - pr * 0.35, pr * 0.5, 0, 6.283); g.fill(); }
}

export function trees(s: S, n: number, x0: number, x1: number, y: number, size: number, depth: number, kind: "conifer" | "leaf" | "mixed" = "mixed"): void {
  const xs = Array.from({ length: n }, () => x0 + s.r() * (x1 - x0)).sort((a, b) => a - b);
  for (const x of xs) {
    const k = size * (0.7 + s.r() * 0.6), c = fog(s, s.m.leaf[(s.r() * 2) | 0]!, depth), yy = y + (s.r() - 0.5) * 6;
    if (kind === "conifer" || (kind === "mixed" && (s.m.night || s.r() < 0.45))) conifer(s, x, yy, k * 2.2, c); else broadleaf(s, x, yy, k, c);
  }
}

export function shadow(s: S, x: number, y: number, w: number, len: number): void {
  const g = s.g; g.fillStyle = css(lum(s.m.ground, 0.35), 0.4);
  g.beginPath(); g.moveTo(x, y); g.lineTo(x + w, y); g.lineTo(x + w + len, y + 5); g.lineTo(x + len * 0.7, y + 5); g.fill();
}

export type Kind = "house" | "tower" | "hall";
/** A building seen from the left front: lit left wall, shaded right wall, roof. */
export function building(s: S, x: number, y: number, w: number, hh: number, kind: Kind, depth = 0, wall: RGB = s.m.stone): void {
  const { g, m, r } = s;
  const c = fog(s, wall, depth), side = w * 0.32, roofH = kind === "tower" ? hh * 0.5 : kind === "hall" ? hh * 0.22 : hh * 0.45;
  shadow(s, x + w, y, side, hh * 0.9);
  g.fillStyle = css(lit(c, 0.85)); g.fillRect(x, y - hh, w, hh);
  g.fillStyle = css(lit(c, 0.1)); g.beginPath(); g.moveTo(x + w, y - hh); g.lineTo(x + w + side, y - hh + side * 0.25); g.lineTo(x + w + side, y + side * 0.25); g.lineTo(x + w, y); g.fill();
  const rc = fog(s, m.roof, depth);
  if (kind === "tower") {
    g.fillStyle = css(lit(rc, 0.8)); g.beginPath(); g.moveTo(x + w / 2, y - hh - roofH); g.lineTo(x - 2, y - hh); g.lineTo(x + w / 2, y - hh + 3); g.fill();
    g.fillStyle = css(lit(rc, 0.1)); g.beginPath(); g.moveTo(x + w / 2, y - hh - roofH); g.lineTo(x + w + 2, y - hh); g.lineTo(x + w / 2, y - hh + 3); g.fill();
  } else {
    g.fillStyle = css(lit(rc, 0.85)); g.beginPath(); g.moveTo(x - 3, y - hh); g.lineTo(x + w / 2 + side * 0.4, y - hh - roofH); g.lineTo(x + w / 2 + side * 0.4, y - hh); g.fill();
    g.fillStyle = css(lit(rc, 0.1)); g.beginPath(); g.moveTo(x + w / 2 + side * 0.4, y - hh - roofH); g.lineTo(x + w + side + 3, y - hh + side * 0.25); g.lineTo(x + w + side * 0.2, y - hh); g.lineTo(x + w / 2 + side * 0.4, y - hh); g.fill();
  }
  const cols = Math.max(1, Math.round(w / 15)), rows = Math.max(1, Math.round(hh / 20));
  for (let i = 0; i < cols; i++) for (let j = 0; j < rows; j++) {
    const wx = x + (i + 0.5) * (w / cols) - 2.5, wy = y - hh + 5 + j * ((hh - 8) / rows), on = m.night ? r() < 0.55 : r() < 0.12;
    g.fillStyle = on ? css(m.glow, 0.95) : css(lum(c, 0.38), 0.85); g.fillRect(wx, wy, 5, 7);
  }
  if (depth < 0.4) { g.fillStyle = css(lum(c, 0.35)); g.fillRect(x + w * 0.4, y - 10, 7, 10); }
}

export function smoke(s: S, x: number, y: number, n = 9): void {
  for (let i = 0; i < n; i++) {
    const t = i / n; blob(s.g, x + t * 38 + (s.r() - 0.5) * 6, y - t * 56, 7 + t * 18, 6 + t * 13, mix([232, 228, 224], s.m.haze, 0.4), 0.55 * (1 - t * 0.7));
  }
}

export function ship(s: S, x: number, y: number, sz: number, dir = 1): void {
  const { g, m } = s;
  g.save(); g.translate(x, y); g.scale(dir * sz, sz);
  g.fillStyle = css(lum(m.wood, 0.55)); g.beginPath(); g.moveTo(-34, -8); g.lineTo(36, -10); g.lineTo(26, 5); g.lineTo(-24, 5); g.fill();
  g.fillStyle = css(lum(m.roof, 0.9)); g.fillRect(-26, 2, 52, 2);
  g.strokeStyle = css(lum(m.wood, 0.4)); g.lineWidth = 1.5;
  for (const mx of [-12, 8, 24]) { g.beginPath(); g.moveTo(mx, -8); g.lineTo(mx, -70 + (mx > 20 ? 20 : 0)); g.stroke(); }
  const sail = (a: number, b: number, top: number, bot: number): void => {
    g.fillStyle = css([238, 230, 214]); g.beginPath(); g.moveTo(a, top); g.quadraticCurveTo(b + 7, (top + bot) / 2, a, bot); g.lineTo(a - 12, bot); g.lineTo(a - 12, top); g.fill();
    g.fillStyle = css([196, 184, 170], 0.7); g.beginPath(); g.moveTo(a, top); g.quadraticCurveTo(b + 7, (top + bot) / 2, a, bot); g.lineTo(a - 4, bot); g.lineTo(a - 4, top); g.fill();
  };
  sail(-2, 0, -66, -22); sail(18, 20, -62, -20); sail(32, 34, -46, -18);
  g.restore();
  g.fillStyle = css(m.water[1], 0.35); g.fillRect(x - 30 * sz, y + 5 * sz, 60 * sz, 3 * sz);
}

export function road(s: S, y0: number, x0: number, sway: number): void {
  const { g, h, m, r } = s;
  const pts = Array.from({ length: 24 }, (_, i) => { const t = i / 23, e = t * t; return { y: y0 + e * (h - y0 + 20), x: x0 + Math.sin(t * 3.4 + sway) * (150 * e) + (1 - e) * 0, wd: 3 + e * 150 }; });
  g.fillStyle = css(lum(m.stone, 0.62)); g.beginPath();
  pts.forEach((p, i) => (i ? g.lineTo(p.x - p.wd * 0.55, p.y) : g.moveTo(p.x - p.wd * 0.55, p.y))); for (let i = pts.length - 1; i >= 0; i--) g.lineTo(pts[i]!.x + pts[i]!.wd * 0.55, pts[i]!.y); g.fill();
  g.fillStyle = css(fog(s, m.stone, 0.12)); g.beginPath();
  pts.forEach((p, i) => (i ? g.lineTo(p.x - p.wd * 0.4, p.y) : g.moveTo(p.x - p.wd * 0.4, p.y))); for (let i = pts.length - 1; i >= 0; i--) g.lineTo(pts[i]!.x + pts[i]!.wd * 0.4, pts[i]!.y); g.fill();
  for (let i = 3; i < pts.length; i++) { const p = pts[i]!; g.fillStyle = css(lum(m.stone, 0.6), 0.28); g.fillRect(p.x - p.wd * 0.05, p.y, p.wd * 0.1, (p.y - pts[i - 1]!.y) * 0.7); }
  for (let i = 0; i < 160; i++) { const p = pts[(r() * 24) | 0]!; g.fillStyle = css(lum(m.stone, 0.8 + r() * 0.4), 0.4); g.fillRect(p.x + (r() - 0.5) * p.wd * 0.9, p.y, 2 + r() * 4, 1); }
}

export function arcade(s: S, x: number, y: number, w: number, hh: number, n: number, c: RGB): void {
  const g = s.g, aw = w / n;
  for (let i = 0; i < n; i++) {
    const ax = x + i * aw + aw * 0.18, ww = aw * 0.64, r0 = ww / 2;
    g.fillStyle = css(lum(c, 0.22)); g.beginPath(); g.moveTo(ax, y); g.lineTo(ax, y - hh + r0); g.arc(ax + r0, y - hh + r0, r0, Math.PI, 0); g.lineTo(ax + ww, y); g.fill();
    g.fillStyle = css(lit(c, 1.1), 0.9); g.fillRect(ax - 2, y - hh + r0, 2, hh - r0);
  }
}

export function dome(s: S, x: number, y: number, rad: number, c: RGB, gold: RGB): void {
  const g = s.g;
  g.fillStyle = css(lit(c, 0.8)); g.fillRect(x - rad * 0.8, y - rad * 0.6, rad * 1.6, rad * 0.6);
  for (let i = 0; i < 6; i++) { g.fillStyle = css(lum(c, 0.3), 0.8); g.fillRect(x - rad * 0.7 + i * rad * 0.28, y - rad * 0.5, rad * 0.09, rad * 0.32); }
  const dy = y - rad * 0.6;
  const gr = g.createLinearGradient(x - rad, 0, x + rad, 0);
  gr.addColorStop(0, css(lit(gold, 1.05))); gr.addColorStop(0.55, css(lit(gold, 0.45))); gr.addColorStop(1, css(lit(gold, -0.2)));
  g.fillStyle = gr; g.beginPath(); g.moveTo(x - rad, dy); g.bezierCurveTo(x - rad, dy - rad * 1.25, x + rad, dy - rad * 1.25, x + rad, dy); g.fill();
  g.strokeStyle = css(lum(gold, 0.55), 0.5); g.lineWidth = 1;
  for (let i = -2; i <= 2; i++) { g.beginPath(); g.moveTo(x + i * rad * 0.1, dy - rad * 0.95); g.quadraticCurveTo(x + i * rad * 0.55, dy - rad * 0.5, x + i * rad * 0.92, dy); g.stroke(); }
  g.fillStyle = css(lit(c, 0.8)); g.fillRect(x - rad * 0.12, dy - rad * 1.28, rad * 0.24, rad * 0.22);
  g.fillStyle = css(lit(gold, 0.9)); g.fillRect(x - 1, dy - rad * 1.7, 2, rad * 0.45); g.fillRect(x - 4, dy - rad * 1.56, 8, 2);
}

/** Leaves and grass in the near corners, so the picture is seen through a frame. */
export function foreground(s: S, y: number, c: RGB): void {
  const { g, w, r, m } = s;
  for (const side of [0, 1]) for (let i = 0; i < 9; i++) {
    const x = side ? w - r() * 110 : r() * 110, yy = y + r() * 26, rr = 14 + r() * 20;
    g.fillStyle = css(lum(m.leaf[0], 0.55)); g.beginPath(); g.arc(x + 3, yy + 4, rr, 0, 6.283); g.fill();
    g.fillStyle = css(jitter(lit(mix(c, m.leaf[1], 0.5), 0.4), r, 0.3)); g.beginPath(); g.arc(x, yy, rr * 0.9, 0, 6.283); g.fill();
    g.fillStyle = css(jitter(lit(m.leaf[2], 0.9), r, 0.3), 0.75); g.beginPath(); g.arc(x - rr * 0.3, yy - rr * 0.35, rr * 0.45, 0, 6.283); g.fill();
  }
  for (let i = 0; i < 40; i++) {
    const side = r() < 0.5, x = side ? r() * 120 : w - r() * 120, hh = 12 + r() * 26;
    g.strokeStyle = css(jitter(lit(c, 0.3 + r() * 0.8), r, 0.3), 0.9); g.lineWidth = 1.4;
    g.beginPath(); g.moveTo(x, y + 26); g.quadraticCurveTo(x - 3, y + 26 - hh * 0.6, x + 6 - r() * 12, y + 26 - hh); g.stroke();
  }
  for (let i = 0; i < 14; i++) { g.fillStyle = css(jitter(m.accent, r, 0.3), 0.95); g.beginPath(); g.arc(r() < 0.5 ? r() * 130 : w - r() * 130, y + 10 + r() * 26, 1.6 + r() * 1.4, 0, 6.283); g.fill(); }
}

export function rock(s: S, x: number, y: number, rr: number, c: RGB): void {
  const { g, r } = s, pts = Array.from({ length: 7 }, (_, i) => { const a = Math.PI + (i / 6) * Math.PI; return [x + Math.cos(a) * rr * (0.9 + r() * 0.3), y + Math.sin(a) * rr * (0.55 + r() * 0.25)] as const; });
  g.fillStyle = css(lum(c, 0.5)); g.beginPath(); pts.forEach(([px, py], i) => (i ? g.lineTo(px + rr * 0.1, py + 1) : g.moveTo(px, py))); g.lineTo(x + rr, y + 2); g.lineTo(x - rr, y + 2); g.fill();
  g.fillStyle = css(lit(c, 0.9)); g.beginPath(); pts.forEach(([px, py], i) => (i ? g.lineTo(px - rr * 0.1, py + rr * 0.04) : g.moveTo(px - rr * 0.1, py))); g.lineTo(x, y - rr * 0.15); g.lineTo(x - rr * 0.8, y + 1); g.fill();
}

