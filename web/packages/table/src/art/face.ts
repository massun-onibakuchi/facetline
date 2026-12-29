import type { CatalogCard, CatalogNoble } from "@gemgate/client";
import { drawGem } from "../gems.ts";
import type { Palette } from "../palette.ts";
import { readableOn } from "../palette.ts";
import { type Ctx, css, grain, hex, mix, rgb, roundRect } from "./util.ts";

export const CARD_PX = { w: 512, h: 366 };
export const NOBLE_PX = 256;
/** Top of the cost bar; landscapes are composed to stay above it. */
const BAR = 270;
const SANS = '800 60px Inter, "Hiragino Sans", "Noto Sans JP", system-ui, sans-serif';
const SERIF = '700 70px Georgia, "Times New Roman", serif';

const GEM_NAMES = ["white", "blue", "green", "red", "black"];
export const bonusIndex = (c: CatalogCard): number => GEM_NAMES.indexOf(c.bonus);

function ivoryFrame(g: Ctx, p: Palette, w: number, h: number, inset: number, radius: number): void {
  g.save();
  g.beginPath(); g.rect(0, 0, w, h); roundRect(g, inset, inset, w - inset * 2, h - inset * 2, radius, true);
  g.fillStyle = p.ivory; g.fill("evenodd");
  g.restore();
  g.strokeStyle = "rgba(36,29,25,.45)"; g.lineWidth = 2; roundRect(g, inset, inset, w - inset * 2, h - inset * 2, radius); g.stroke();
}

function plate(g: Ctx, x: number, y: number, w: number, h: number, fill: string, stroke: string): void {
  g.save(); g.shadowColor = "rgba(0,0,0,.4)"; g.shadowBlur = 8; g.shadowOffsetY = 3;
  roundRect(g, x, y, w, h, 14); g.fillStyle = fill; g.fill(); g.restore();
  roundRect(g, x, y, w, h, 14); g.lineWidth = 3; g.strokeStyle = stroke; g.stroke();
}

/** Everything printed on a card over its picture: frame, points, bonus gem and costs. */
export function cardMarks(g: Ctx, p: Palette, c: CatalogCard): void {
  const { w, h } = CARD_PX;
  ivoryFrame(g, p, w, h, 11, 18);
  const sh = g.createLinearGradient(0, BAR - 16, 0, BAR);
  sh.addColorStop(0, "rgba(20,12,8,0)"); sh.addColorStop(1, "rgba(20,12,8,.35)");
  g.fillStyle = sh; g.fillRect(11, BAR - 16, w - 22, 16);
  const bar = g.createLinearGradient(0, BAR, 0, h);
  bar.addColorStop(0, p.ivory); bar.addColorStop(1, css(mix(rgb(p.ivory), rgb("#d8c8aa"), 0.6)));
  g.fillStyle = bar; g.fillRect(11, BAR, w - 22, h - BAR - 11);
  g.fillStyle = "rgba(160,120,60,.7)"; g.fillRect(11, BAR, w - 22, 2.5);
  ivoryFrame(g, p, w, h, 11, 18);

  if (c.prestige > 0) {
    plate(g, 22, 22, 76, 86, "rgba(245,232,212,.97)", "rgba(150,110,50,.95)");
    g.font = SERIF; g.textAlign = "center"; g.textBaseline = "alphabetic"; g.fillStyle = p.ink;
    g.fillText(String(c.prestige), 60, 90);
  }
  plate(g, w - 98, 22, 76, 76, "rgba(36,29,25,.9)", "rgba(245,232,212,.95)");
  drawGem(g, bonusIndex(c), w - 60, 60, 27, p);

  let x = 20;
  c.cost.forEach((n, i) => {
    if (n <= 0) return;
    const bg = p.gem[i]!;
    roundRect(g, x, BAR + 8, 90, 78, 20); g.fillStyle = bg; g.fill();
    g.lineWidth = 3.5; g.strokeStyle = p.ink; g.stroke();
    g.fillStyle = p.ivory; g.beginPath(); g.arc(x + 31, BAR + 47, 24, 0, 6.283); g.fill();
    drawGem(g, i, x + 31, BAR + 47, 18, p);
    g.font = SANS; g.textAlign = "center"; g.fillStyle = readableOn(bg, p);
    g.fillText(String(n), x + 66, BAR + 68);
    x += 96;
  });
}

/** The card before its picture exists: the world's sky and ground, so the marks are readable at once. */
export function cardPlaceholder(g: Ctx, p: Palette, c: CatalogCard): void {
  const { w, h } = CARD_PX;
  const gr = g.createLinearGradient(0, 0, 0, BAR);
  const b = p.gem[bonusIndex(c)]!;
  gr.addColorStop(0, css(mix(rgb(b), rgb("#ffffff"), 0.2))); gr.addColorStop(1, css(mix(rgb(b), rgb("#241d19"), 0.5)));
  g.fillStyle = gr; g.fillRect(0, 0, w, h);
  cardMarks(g, p, c);
}

const BACKS = ["#16304c", "#27224a", "#3a1f40"];

export function paintBack(g: Ctx, p: Palette, tier: number): void {
  const { w, h } = CARD_PX, base = rgb(BACKS[tier - 1]!);
  const gr = g.createRadialGradient(w * 0.35, h * 0.3, 20, w / 2, h / 2, w * 0.7);
  gr.addColorStop(0, css(mix(base, [255, 255, 255], 0.14))); gr.addColorStop(1, css(mix(base, [0, 0, 0], 0.45)));
  g.fillStyle = gr; g.fillRect(0, 0, w, h);
  const gold = "#d9b45a", dark = "#8c6a2a";
  g.strokeStyle = gold; g.lineWidth = 6; roundRect(g, 18, 18, w - 36, h - 36, 20); g.stroke();
  g.strokeStyle = dark; g.lineWidth = 2; roundRect(g, 32, 32, w - 64, h - 64, 14); g.stroke();
  g.save(); g.translate(w / 2, h / 2);
  for (let i = 0; i < 16; i++) { g.rotate(Math.PI / 8); g.fillStyle = i % 2 ? "rgba(217,180,90,.22)" : "rgba(217,180,90,.1)"; g.beginPath(); g.moveTo(0, 0); g.lineTo(-18, -128); g.lineTo(18, -128); g.fill(); }
  g.restore();
  g.strokeStyle = gold; g.lineWidth = 3;
  for (const r of [112, 86]) { g.beginPath(); g.arc(w / 2, h / 2, r, 0, 6.283); g.stroke(); }
  drawGem(g, 1, w / 2, h / 2, 62, { ...p, gem: Array(6).fill(gold) });
  drawGem(g, 1, w / 2, h / 2, 40, { ...p, gem: Array(6).fill(hex(base)) });
  for (const [sx, sy] of [[1, 1], [-1, 1], [1, -1], [-1, -1]] as const) drawGem(g, 0, w / 2 + sx * 190, h / 2 + sy * 112, 16, { ...p, gem: Array(6).fill(gold) });
  for (let i = 0; i < tier; i++) drawGem(g, 0, w / 2 + (i - (tier - 1) / 2) * 34, h - 52, 11, { ...p, gem: Array(6).fill(gold) });
  grain(g, 0, 0, w, h, 0.4);
}

/** The gilded frame, prestige badge and requirement strip over a finished portrait. */
export function nobleMarks(g: Ctx, p: Palette, n: CatalogNoble): void {
  const s = NOBLE_PX;
  g.save();
  g.beginPath(); g.rect(0, 0, s, s); roundRect(g, 17, 17, s - 34, s - 34, 7, true);
  const gold = g.createLinearGradient(0, 0, s, s);
  gold.addColorStop(0, "#f6dc8a"); gold.addColorStop(0.3, "#c9983c"); gold.addColorStop(0.6, "#f0cd6a"); gold.addColorStop(1, "#8a5f22");
  g.fillStyle = gold; g.fill("evenodd");
  g.restore();
  g.strokeStyle = "rgba(60,36,10,.9)"; g.lineWidth = 2.5; roundRect(g, 17, 17, s - 34, s - 34, 7); g.stroke();
  g.strokeStyle = "rgba(255,238,170,.85)"; g.lineWidth = 1.5; roundRect(g, 4.5, 4.5, s - 9, s - 9, 10); g.stroke();
  for (const [x, y] of [[9, 9], [s - 9, 9], [9, s - 9], [s - 9, s - 9]]) { g.fillStyle = "#7a5018"; g.beginPath(); g.arc(x!, y!, 4, 0, 6.283); g.fill(); g.fillStyle = "#ffe6a0"; g.beginPath(); g.arc(x! - 1, y! - 1, 2, 0, 6.283); g.fill(); }
  const need = n.requires.map((c, i) => [i, c] as const).filter(([, c]) => c > 0);
  g.fillStyle = "rgba(24,18,14,.82)"; g.fillRect(17, s - 64, s - 34, 47);
  need.forEach(([i, c], k) => {
    const x = s / 2 + (k - (need.length - 1) / 2) * 62 - 27;
    roundRect(g, x, s - 60, 54, 40, 7); g.fillStyle = p.gem[i]!; g.fill(); g.lineWidth = 2; g.strokeStyle = p.ivory; g.stroke();
    drawGem(g, i, x + 15, s - 40, 10, p);
    g.font = '800 28px Inter, system-ui, sans-serif'; g.textAlign = "center"; g.fillStyle = readableOn(p.gem[i]!, p); g.fillText(String(c), x + 38, s - 29);
  });
  g.save(); g.shadowColor = "rgba(0,0,0,.5)"; g.shadowBlur = 6; g.shadowOffsetY = 2;
  g.beginPath(); g.arc(44, 44, 27, 0, 6.283); g.fillStyle = "#f0d078"; g.fill(); g.restore();
  g.lineWidth = 3; g.strokeStyle = "#7a5018"; g.beginPath(); g.arc(44, 44, 27, 0, 6.283); g.stroke();
  g.font = '700 38px Georgia, serif'; g.textAlign = "center"; g.fillStyle = p.ink; g.fillText(String(n.prestige), 44, 57);
}

/** A count on an opaque plate over a gem colour: the label that stands in front of a bank stack. */
export function paintPlate(g: Ctx, p: Palette, color: number, count: number): void {
  const w = 160, h = 112;
  g.clearRect(0, 0, w, h);
  roundRect(g, 4, 4, w - 8, h - 8, 20); g.fillStyle = p.ivory; g.fill(); g.lineWidth = 6; g.strokeStyle = p.gem[color]!; g.stroke();
  roundRect(g, 4, 4, w - 8, h - 8, 20); g.lineWidth = 2; g.strokeStyle = p.ink; g.stroke();
  drawGem(g, color, 38, h / 2, 22, p);
  g.font = '800 78px Inter, system-ui, sans-serif'; g.textAlign = "center"; g.textBaseline = "alphabetic"; g.fillStyle = p.ink;
  g.fillText(String(count), 104, h / 2 + 28);
}
