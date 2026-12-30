import { rng } from "../rng.ts";
import { MOODS } from "./mood.ts";
import { type S, sky } from "./brush.ts";
import { SUBJECTS } from "./subjects.ts";
import { type Ctx, css, grain } from "./util.ts";

/** Paints the whole picture of one card; yields between layers so the caller can keep the page responsive. */
export function* landscape(g: Ctx, w: number, h: number, seed: number, tier: number, bonus: number, variant: number): Generator<void> {
  const r = rng(seed * 2654435761);
  const m = MOODS[bonus]!;
  const hz = 126 + r() * 30;
  const s: S = { g, w, h, r, m, hz, sx: w * (0.12 + r() * 0.2), sy: hz * (0.3 + r() * 0.35), vb: 240 };
  sky(s);
  yield;
  const list = SUBJECTS[tier - 1]!;
  yield* list[(variant + bonus) % list.length]!(s);
  g.save(); g.globalCompositeOperation = "overlay"; g.globalAlpha = 0.32; g.drawImage(g.canvas, 0, 0); g.restore();
  const vg = g.createRadialGradient(w * 0.3, h * 0.2, h * 0.2, w / 2, h / 2, w * 0.75);
  vg.addColorStop(0, css(m.sun, m.night ? 0 : 0.1)); vg.addColorStop(1, css([20, 14, 20], 0.34));
  g.fillStyle = vg; g.fillRect(0, 0, w, h);
  grain(g, 0, 0, w, h, 0.5);
}
