import { type Rng, rng } from "../rng.ts";
import { type Ctx, bristle, blob, css, grain, jitter, lum, mix, rgb } from "./util.ts";

interface Sitter {
  skin: string; hair: string; bg: string; dress: string; trim: string;
  /** 0 none, 1 ruff, 2 lace, 3 fur, 4 jabot, 5 plate */
  collar: number;
  /** 0 bare, 1 long, 2 curls, 3 updo, 4 wig, 5 braids, 6 bald */
  hairdo: number;
  /** 0 none, 1 crown, 2 beret, 3 coif, 4 tiara, 5 laurel, 6 plume hat */
  head: number;
  /** 0 none, 1 beard, 2 moustache, 3 pearls */
  extra: number;
  age: number;
  woman: boolean;
}

const SITTERS: Sitter[] = [
  { skin: "#d9a984", hair: "#bdbdb8", bg: "#4a1d22", dress: "#1c1a20", trim: "#d8b560", collar: 1, hairdo: 1, head: 0, extra: 1, age: 0.9, woman: false },
  { skin: "#f0c7a4", hair: "#8a3f20", bg: "#1d4a4c", dress: "#1e6a4a", trim: "#e8d8a0", collar: 2, hairdo: 3, head: 0, extra: 3, age: 0.2, woman: true },
  { skin: "#e2b48c", hair: "#3a2418", bg: "#4a3626", dress: "#244a96", trim: "#e6c460", collar: 2, hairdo: 2, head: 0, extra: 2, age: 0.35, woman: false },
  { skin: "#f4d2b4", hair: "#d8aa5a", bg: "#4c5a2c", dress: "#a8262e", trim: "#f0e2b0", collar: 0, hairdo: 5, head: 3, extra: 0, age: 0.1, woman: true },
  { skin: "#c99572", hair: "#4a3a30", bg: "#1b2a58", dress: "#8e1c28", trim: "#eeeeea", collar: 3, hairdo: 6, head: 1, extra: 2, age: 0.6, woman: false },
  { skin: "#ecc2a0", hair: "#efeee8", bg: "#4a5058", dress: "#2c6a72", trim: "#f2f0e4", collar: 4, hairdo: 4, head: 0, extra: 0, age: 0.5, woman: false },
  { skin: "#c68e6a", hair: "#201814", bg: "#4a1a38", dress: "#5a2a86", trim: "#f0cf6a", collar: 0, hairdo: 1, head: 4, extra: 3, age: 0.2, woman: true },
  { skin: "#dfae86", hair: "#2a1d16", bg: "#2a3440", dress: "#1a1a1e", trim: "#c4c8d0", collar: 2, hairdo: 1, head: 2, extra: 1, age: 0.4, woman: false },
  { skin: "#e8c4a6", hair: "#d6d6d2", bg: "#3c2a1c", dress: "#262228", trim: "#f2f0e8", collar: 2, hairdo: 0, head: 3, extra: 0, age: 1, woman: true },
  { skin: "#d6a07a", hair: "#7a4a24", bg: "#3a2848", dress: "#9aa4b4", trim: "#c8333c", collar: 5, hairdo: 2, head: 5, extra: 2, age: 0.3, woman: false },
];

const ellipse = (g: Ctx, x: number, y: number, rx: number, ry: number, rot = 0): void => { g.beginPath(); g.ellipse(x, y, rx, ry, rot, 0, 6.283); };

function body(g: Ctx, t: Sitter, r: Rng): void {
  const d = rgb(t.dress), trim = rgb(t.trim);
  const shape = (): void => { g.beginPath(); g.moveTo(20, 256); g.bezierCurveTo(30, 206, 64, 190, 100, 176); g.lineTo(156, 176); g.bezierCurveTo(192, 190, 226, 206, 236, 256); g.closePath(); };
  shape();
  const gr = g.createLinearGradient(20, 0, 236, 0);
  gr.addColorStop(0, css(lum(d, 1.5))); gr.addColorStop(0.45, css(d)); gr.addColorStop(1, css(lum(d, 0.4)));
  g.fillStyle = gr; g.fill();
  g.save(); shape(); g.clip();
  for (let i = 0; i < 9; i++) {
    const x = 40 + i * 24 + r() * 8; g.strokeStyle = css(i % 2 ? lum(d, 1.7) : lum(d, 0.3), 0.22); g.lineWidth = 6 + r() * 6;
    g.beginPath(); g.moveTo(x, 190); g.quadraticCurveTo(x + (r() - 0.5) * 30, 225, x + (x < 128 ? -14 : 14), 260); g.stroke();
  }
  bristle(g, r, 20, 176, 216, 80, d, 120, 16, 1.2, 0.3, 0.2);
  g.strokeStyle = css(trim, 0.95); g.lineWidth = 5;
  g.beginPath(); g.moveTo(128, 180); g.lineTo(128, 256); g.moveTo(60, 200); g.quadraticCurveTo(100, 192, 112, 178); g.moveTo(196, 200); g.quadraticCurveTo(156, 192, 144, 178); g.stroke();
  for (let i = 0; i < 4; i++) { g.fillStyle = css(lum(trim, 1.1)); ellipse(g, 128, 196 + i * 16, 3.2, 3.2); g.fill(); }
  g.restore();
  if (t.collar === 5) { g.fillStyle = css([186, 194, 208]); g.beginPath(); g.moveTo(64, 200); g.quadraticCurveTo(128, 178, 192, 200); g.lineTo(206, 256); g.lineTo(50, 256); g.fill(); blob(g, 100, 214, 60, 30, [255, 255, 255], 0.5); }
}

function collar(g: Ctx, t: Sitter, r: Rng): void {
  const c = rgb(t.trim);
  if (t.collar === 1 || t.collar === 4) {
    for (let i = 0; i < 18; i++) {
      const a = Math.PI * (i / 17), x = 128 + Math.cos(a) * 52, y = 178 + Math.sin(a) * (t.collar === 1 ? 14 : 8);
      g.fillStyle = css(lum(c, 0.8 + 0.25 * Math.cos(a))); ellipse(g, x, y, t.collar === 1 ? 14 : 11, t.collar === 1 ? 10 : 8); g.fill();
      g.strokeStyle = css(lum(c, 0.55), 0.6); g.lineWidth = 1; g.stroke();
    }
    if (t.collar === 4) { g.fillStyle = css(lum(c, 0.95)); g.beginPath(); g.moveTo(104, 184); g.lineTo(152, 184); g.lineTo(140, 240); g.lineTo(128, 232); g.lineTo(116, 240); g.fill(); }
  } else if (t.collar === 2) {
    g.fillStyle = css(lum(c, 0.97)); g.beginPath(); g.moveTo(88, 176); g.quadraticCurveTo(128, 200, 168, 176); g.lineTo(190, 204); g.quadraticCurveTo(128, 222, 66, 204); g.fill();
    g.strokeStyle = css(lum(c, 0.6), 0.7); g.lineWidth = 1;
    for (let i = 0; i < 20; i++) { const x = 70 + i * 6.2; g.beginPath(); g.moveTo(x, 204 - Math.abs(i - 10) * 0.8); g.lineTo(x + 2, 210 - Math.abs(i - 10) * 0.8); g.stroke(); }
  } else if (t.collar === 3) {
    for (let i = 0; i < 90; i++) { const a = Math.PI * r(), rr = 34 + r() * 30; g.fillStyle = css(jitter(c, r, 0.2), 0.9); ellipse(g, 128 + Math.cos(a) * rr * 1.3, 188 + Math.sin(a) * rr * 0.4 + r() * 14, 5 + r() * 4, 4 + r() * 3); g.fill(); }
    g.fillStyle = css([40, 36, 36]); for (let i = 0; i < 12; i++) { g.fillRect(70 + r() * 116, 190 + r() * 40, 2, 5); }
  }
  if (t.extra === 3) {
    for (let i = 0; i < 15; i++) { const a = Math.PI * (0.12 + 0.76 * (i / 14)), x = 128 + Math.cos(a) * 36, y = 182 + Math.sin(a) * 26; const gr = g.createRadialGradient(x - 1, y - 1, 0, x, y, 5); gr.addColorStop(0, "#fff"); gr.addColorStop(1, "#cfc4b2"); g.fillStyle = gr; ellipse(g, x, y, 4.5, 4.5); g.fill(); }
  }
}

function face(g: Ctx, t: Sitter, r: Rng): void {
  const skin = rgb(t.skin), hair = rgb(t.hair), cx = 128, cy = 116, rx = t.woman ? 36 : 40, ry = t.woman ? 48 : 51;
  g.fillStyle = css(lum(skin, 0.7)); g.fillRect(cx - 17, 150, 34, 38);
  g.fillStyle = css(lum(skin, 0.5), 0.5); ellipse(g, cx, 164, 24, 13); g.fill();
  if (t.hairdo === 1 || t.hairdo === 2 || t.hairdo === 5) {
    g.fillStyle = css(lum(hair, 0.7)); g.beginPath(); g.moveTo(cx - rx - 12, 110); g.bezierCurveTo(cx - rx - 22, 190, cx - rx - 14, 210, cx - rx + 8, 226); g.lineTo(cx + rx - 8, 226); g.bezierCurveTo(cx + rx + 14, 210, cx + rx + 22, 190, cx + rx + 12, 110); g.closePath(); g.fill();
  }
  const gr = g.createRadialGradient(cx - 18, cy - 20, 6, cx, cy, ry + 6);
  gr.addColorStop(0, css(lum(skin, 1.12))); gr.addColorStop(0.6, css(skin)); gr.addColorStop(1, css(lum(skin, 0.58)));
  g.fillStyle = gr; ellipse(g, cx, cy, rx, ry); g.fill();
  for (const sx of [-1, 1]) { g.fillStyle = css(lum(skin, sx < 0 ? 0.95 : 0.65)); ellipse(g, cx + sx * (rx - 1), cy + 4, 6, 11); g.fill(); }
  blob(g, cx + 22, cy + 22, 30, 36, [60, 20, 20], 0.18);
  blob(g, cx - 20, cy + 16, 15, 10, [226, 110, 100], 0.3 - t.age * 0.1); blob(g, cx + 20, cy + 16, 14, 10, [200, 90, 90], 0.16);
  const eye = (x: number): void => {
    g.fillStyle = css(lum(skin, 0.5), 0.6); ellipse(g, x, cy - 7, 11, 5.5); g.fill();
    g.fillStyle = css([246, 240, 230]); g.beginPath(); g.moveTo(x - 9, cy - 5); g.quadraticCurveTo(x, cy - 12, x + 9, cy - 5); g.quadraticCurveTo(x, cy - 1, x - 9, cy - 5); g.fill();
    g.fillStyle = css(t.woman ? [60, 90, 70] : [56, 40, 30]); ellipse(g, x + 0.5, cy - 5.6, 3.6, 3.6); g.fill();
    g.fillStyle = css([12, 10, 10]); ellipse(g, x + 0.5, cy - 5.6, 1.8, 1.8); g.fill();
    g.fillStyle = css([255, 255, 255], 0.9); ellipse(g, x - 0.6, cy - 6.8, 0.9, 0.9); g.fill();
    g.strokeStyle = css(lum(hair, 0.55)); g.lineWidth = 1.6; g.beginPath(); g.moveTo(x - 10, cy - 4.5); g.quadraticCurveTo(x, cy - 13, x + 10, cy - 4.5); g.stroke();
  };
  eye(cx - 15); eye(cx + 15);
  g.strokeStyle = css(lum(hair, t.age > 0.8 ? 1.1 : 0.7), 0.95); g.lineWidth = t.woman ? 2 : 3.2; g.lineCap = "round";
  for (const sx of [-1, 1]) { g.beginPath(); g.moveTo(cx + sx * 6, cy - 19); g.quadraticCurveTo(cx + sx * 16, cy - 26, cx + sx * 25, cy - 19 + (sx > 0 ? 2 : 0)); g.stroke(); }
  g.strokeStyle = css(lum(skin, 0.55), 0.8); g.lineWidth = 1.6; g.beginPath(); g.moveTo(cx + 2, cy - 4); g.quadraticCurveTo(cx + 8, cy + 14, cx + 2, cy + 18); g.moveTo(cx - 8, cy + 19); g.quadraticCurveTo(cx - 2, cy + 22, cx + 7, cy + 19); g.stroke();
  g.fillStyle = css(lum(skin, 1.2), 0.5); ellipse(g, cx - 2, cy + 6, 3, 8); g.fill();
  g.fillStyle = css(t.woman ? [186, 70, 80] : [170, 90, 80]); g.beginPath(); g.moveTo(cx - 10, cy + 31); g.quadraticCurveTo(cx - 4, cy + 28, cx, cy + 30); g.quadraticCurveTo(cx + 4, cy + 28, cx + 10, cy + 31); g.quadraticCurveTo(cx, cy + 38, cx - 10, cy + 31); g.fill();
  g.strokeStyle = css(lum(skin, 0.4), 0.7); g.lineWidth = 1; g.beginPath(); g.moveTo(cx - 10, cy + 31); g.quadraticCurveTo(cx, cy + 32, cx + 10, cy + 31); g.stroke();
  if (t.age > 0.5) { g.strokeStyle = css(lum(skin, 0.55), 0.35); for (const sx of [-1, 1]) { g.beginPath(); g.moveTo(cx + sx * 24, cy - 12); g.lineTo(cx + sx * 30, cy - 9); g.moveTo(cx + sx * 12, cy + 22); g.quadraticCurveTo(cx + sx * 20, cy + 30, cx + sx * 16, cy + 38); g.stroke(); } }
  if (t.extra === 1) {
    g.fillStyle = css(jitter(lum(hair, 0.95), r, 0.1)); g.beginPath(); g.moveTo(cx - rx + 2, cy + 8); g.bezierCurveTo(cx - rx, cy + 60, cx + 4, cy + 78, cx + rx - 2, cy + 8); g.quadraticCurveTo(cx + 18, cy + 28, cx, cy + 24); g.quadraticCurveTo(cx - 18, cy + 28, cx - rx + 2, cy + 8); g.fill();
    for (let i = 0; i < 60; i++) { g.strokeStyle = css(jitter(i % 3 ? lum(hair, 1.2) : lum(hair, 0.6), r, 0.2), 0.5); g.lineWidth = 1; const x = cx - 30 + r() * 60, y = cy + 26 + r() * 40; g.beginPath(); g.moveTo(x, y); g.lineTo(x + (r() - 0.5) * 4, y + 6 + r() * 6); g.stroke(); }
    g.fillStyle = css(lum(skin, 0.9)); g.beginPath(); g.moveTo(cx - 8, cy + 30); g.quadraticCurveTo(cx, cy + 36, cx + 8, cy + 30); g.quadraticCurveTo(cx, cy + 32, cx - 8, cy + 30); g.fill();
  } else if (t.extra === 2) {
    g.fillStyle = css(lum(hair, 0.9)); for (const sx of [-1, 1]) { g.beginPath(); g.moveTo(cx, cy + 22); g.quadraticCurveTo(cx + sx * 12, cy + 18, cx + sx * 24, cy + 28); g.quadraticCurveTo(cx + sx * 12, cy + 28, cx, cy + 27); g.fill(); }
  }
  if (t.hairdo !== 6 && t.hairdo !== 0) {
    g.fillStyle = css(lum(hair, 0.9));
    if (t.hairdo === 4) { for (let i = 0; i < 26; i++) { const a = Math.PI + (i / 25) * Math.PI; ellipse(g, cx + Math.cos(a) * (rx + 10), cy - 4 + Math.sin(a) * (ry + 6) * 0.95, 11 + r() * 4, 11); g.fillStyle = css(jitter(lum(hair, 0.85 + (i % 2) * 0.2), r, 0.05)); g.fill(); } for (let i = 0; i < 7; i++) { ellipse(g, cx - rx - 14 + (i % 2) * 2, cy + 8 + i * 9, 9, 8); g.fillStyle = css(lum(hair, 0.8 + (i % 2) * 0.2)); g.fill(); ellipse(g, cx + rx + 14 - (i % 2) * 2, cy + 8 + i * 9, 9, 8); g.fill(); } }
    else {
      g.beginPath(); g.moveTo(cx - rx - 5, cy + 4); g.bezierCurveTo(cx - rx - 12, cy - ry - 10, cx + rx + 12, cy - ry - 14, cx + rx + 5, cy + 4);
      g.quadraticCurveTo(cx + rx - 2, cy - 24, cx + 8, cy - ry + 12); g.quadraticCurveTo(cx - 10, cy - ry + 6, cx - rx + 4, cy - 14); g.closePath(); g.fill();
      if (t.hairdo === 2) for (let i = 0; i < 16; i++) { const a = Math.PI * (0.95 + 1.1 * (i / 15)); g.fillStyle = css(jitter(lum(hair, 0.9 + (i % 3) * 0.2), r, 0.1)); ellipse(g, cx + Math.cos(a) * (rx + 6), cy - 6 + Math.sin(a) * (ry + 2), 9, 9); g.fill(); }
      if (t.hairdo === 3) { g.fillStyle = css(lum(hair, 1.1)); ellipse(g, cx, cy - ry - 8, 24, 16); g.fill(); ellipse(g, cx, cy - ry - 8, 14, 8); g.fillStyle = css(lum(hair, 0.7)); g.fill(); }
      if (t.hairdo === 5) { g.strokeStyle = css(lum(hair, 1.15)); g.lineWidth = 7; for (const sx of [-1, 1]) { g.beginPath(); g.moveTo(cx + sx * (rx - 4), cy - 10); g.bezierCurveTo(cx + sx * (rx + 12), cy + 20, cx + sx * (rx + 8), cy + 70, cx + sx * (rx - 10), cy + 96); g.stroke(); } }
    }
  }
  if (t.hairdo === 6) { blob(g, cx - 12, cy - ry + 8, 20, 12, [255, 245, 230], 0.4); g.fillStyle = css(lum(hair, 0.9)); for (const sx of [-1, 1]) { g.beginPath(); g.moveTo(cx + sx * (rx - 2), cy - 14); g.quadraticCurveTo(cx + sx * (rx + 6), cy + 6, cx + sx * (rx - 2), cy + 18); g.lineTo(cx + sx * (rx - 8), cy + 4); g.fill(); } }
}

function headwear(g: Ctx, t: Sitter, r: Rng): void {
  const cx = 128, gold = rgb("#e2b84a"), top = 62;
  if (t.head === 1) {
    g.fillStyle = css(lum(gold, 0.9)); g.beginPath(); g.moveTo(cx - 42, top + 12); g.lineTo(cx - 40, top - 16); g.lineTo(cx - 20, top - 2); g.lineTo(cx, top - 22); g.lineTo(cx + 20, top - 2); g.lineTo(cx + 40, top - 16); g.lineTo(cx + 42, top + 12); g.closePath(); g.fill();
    g.fillStyle = css(lum(gold, 0.55)); g.fillRect(cx - 42, top + 6, 84, 6);
    for (const [x, c] of [[-26, "#c8333c"], [0, "#2c60c8"], [26, "#2a9a60"]] as const) { g.fillStyle = c; ellipse(g, cx + x, top + 4, 4, 4); g.fill(); }
  } else if (t.head === 2) {
    g.fillStyle = css([34, 30, 40]); g.beginPath(); g.moveTo(cx - 52, top + 16); g.bezierCurveTo(cx - 54, top - 28, cx + 40, top - 34, cx + 56, top + 4); g.quadraticCurveTo(cx + 20, top + 6, cx - 52, top + 16); g.fill();
    blob(g, cx - 20, top - 8, 20, 10, [200, 200, 230], 0.25);
    g.strokeStyle = css([230, 226, 214]); g.lineWidth = 2.5; for (let i = 0; i < 5; i++) { g.beginPath(); g.moveTo(cx + 40, top - 4); g.quadraticCurveTo(cx + 66 + i * 3, top - 34 + i * 4, cx + 70 + i * 2, top + 18 + i * 3); g.stroke(); }
  } else if (t.head === 3) {
    g.fillStyle = css([240, 236, 224]); g.beginPath(); g.moveTo(cx - 46, 124); g.bezierCurveTo(cx - 52, top - 20, cx + 52, top - 20, cx + 46, 124); g.lineTo(cx + 38, 118); g.quadraticCurveTo(cx, top + 14, cx - 38, 118); g.fill();
    g.fillStyle = css([200, 192, 180], 0.7); g.beginPath(); g.moveTo(cx + 10, top - 6); g.bezierCurveTo(cx + 50, top - 12, cx + 50, 110, cx + 46, 124); g.lineTo(cx + 38, 118); g.quadraticCurveTo(cx + 30, top + 20, cx + 10, top - 6); g.fill();
  } else if (t.head === 4) {
    g.strokeStyle = css(gold); g.lineWidth = 3.5; g.beginPath(); g.moveTo(cx - 36, top + 20); g.quadraticCurveTo(cx, top + 6, cx + 36, top + 20); g.stroke();
    for (const x of [-24, -12, 0, 12, 24]) { g.fillStyle = css(gold); g.beginPath(); g.moveTo(cx + x - 4, top + 14 - Math.abs(x) * 0.12); g.lineTo(cx + x, top - 6 - (24 - Math.abs(x)) * 0.5); g.lineTo(cx + x + 4, top + 14 - Math.abs(x) * 0.12); g.fill(); }
    g.fillStyle = "#e84a6a"; ellipse(g, cx, top + 8, 4.5, 4.5); g.fill();
  } else if (t.head === 5) {
    for (const sx of [-1, 1]) for (let i = 0; i < 9; i++) { g.fillStyle = css(jitter(rgb("#5c8a38"), r, 0.25)); ellipse(g, cx + sx * (18 + i * 3.6), top + 26 - i * 1.5 + Math.abs(i - 4) * 0, 9, 4, sx * (-0.6 + i * 0.05)); g.fill(); }
  } else if (t.head === 6) {
    g.fillStyle = css([40, 30, 30]); ellipse(g, cx, top + 10, 62, 9); g.fill(); g.beginPath(); g.moveTo(cx - 36, top + 8); g.lineTo(cx - 28, top - 34); g.lineTo(cx + 28, top - 34); g.lineTo(cx + 36, top + 8); g.fill();
  }
}

/** One of ten period portrait busts, lit from the left, painted in layers. */
export function* portrait(g: Ctx, id: number): Generator<void> {
  const t = SITTERS[id % SITTERS.length]!, r = rng(id * 7919 + 13), bg = rgb(t.bg);
  const gr = g.createRadialGradient(80, 70, 10, 128, 128, 190);
  gr.addColorStop(0, css(lum(bg, 1.7))); gr.addColorStop(0.55, css(bg)); gr.addColorStop(1, css(lum(bg, 0.28)));
  g.fillStyle = gr; g.fillRect(0, 0, 256, 256);
  for (let i = 0; i < 8; i++) { const x = i * 34 + r() * 10; g.fillStyle = css(i % 2 ? lum(bg, 1.4) : lum(bg, 0.4), 0.14); g.fillRect(x, 0, 14 + r() * 20, 256); }
  bristle(g, r, 0, 0, 256, 256, bg, 240, 30, 0.9, 0.3, 0.2);
  g.beginPath(); g.rect(0, 0, 256, 256); g.save(); g.clip(); g.restore();
  body(g, t, r);
  yield;
  collar(g, t, r); face(g, t, r); headwear(g, t, r);
  const vg = g.createRadialGradient(100, 90, 60, 128, 128, 190); vg.addColorStop(0, css(mix(rgb("#fff0d8"), bg, 0.5), 0.08)); vg.addColorStop(1, css([10, 6, 8], 0.45));
  g.fillStyle = vg; g.fillRect(0, 0, 256, 256);
  grain(g, 0, 0, 256, 256, 0.5);
  yield;
}
