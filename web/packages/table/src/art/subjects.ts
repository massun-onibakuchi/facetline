import { type Kind, type S, arcade, building, conifer, dome, fog, foreground, ground, lit, mist, ridge, road, rock, ship, smoke, trees, water } from "./brush.ts";
import { blob, bristle, css, jitter, lum, mix } from "./util.ts";

type Subject = (s: S) => Generator<void>;

function* mine(s: S): Generator<void> {
  const { g, m, r, vb } = s;
  ridge(s, s.hz - 24, 26, 0.85, m.far, { sharp: true, snow: m.sky[0][2] > 190 ? s.hz - 36 : undefined });
  mist(s, s.hz + 4, 0.35);
  ridge(s, s.hz + 12, 24, 0.45, m.mid, { freq: 0.9 });
  ground(s, s.hz + 46);
  yield;
  const mx = 190 + r() * 120, by = s.hz + 86;
  const mound = (): void => { g.beginPath(); g.moveTo(mx - 190, by + 10); g.bezierCurveTo(mx - 120, by - 20, mx - 80, s.hz - 30, mx, s.hz - 34); g.bezierCurveTo(mx + 80, s.hz - 30, mx + 120, by - 20, mx + 200, by + 10); g.closePath(); };
  mound();
  const gr = g.createLinearGradient(mx - 190, 0, mx + 200, 0);
  gr.addColorStop(0, css(lit(fog(s, m.stone, 0.1), 1.05))); gr.addColorStop(0.55, css(lit(m.stone, 0.45))); gr.addColorStop(1, css(lum(m.stone, 0.32)));
  g.fillStyle = gr; g.fill();
  g.save(); mound(); g.clip(); bristle(g, r, mx - 190, s.hz - 40, 400, 140, m.stone, 260, 26, -0.9, 0.3, 0.22); g.restore();
  trees(s, 10, mx - 150, mx + 40, by - 20, 15, 0.15, "conifer");
  yield;
  g.fillStyle = css(lum(m.wood, 0.85)); g.fillRect(mx - 38, by - 66, 7, 72); g.fillRect(mx + 31, by - 66, 7, 72); g.fillRect(mx - 44, by - 72, 88, 9);
  g.fillStyle = css(lum(m.stone, 0.1)); g.fillRect(mx - 31, by - 62, 62, 68);
  blob(g, mx, by - 24, 54, 40, m.glow, 0.75);
  g.fillStyle = css(m.glow, 0.9); g.fillRect(mx - 6, by - 44, 12, 5);
  for (const k of [-1, 1]) { g.strokeStyle = css(lum(m.wood, 0.5)); g.lineWidth = 3; g.beginPath(); g.moveTo(mx + k * 14, by + 4); g.lineTo(mx + k * 80 - 30, vb + 20); g.stroke(); }
  for (let i = 1; i < 8; i++) { const t = i / 8, y = by + 4 + t * (vb + 20 - by), x = mx - 30 * t; g.fillStyle = css(lum(m.wood, 0.55)); g.fillRect(x - 12 - t * 52, y, 24 + t * 104, 3); }
  const cx = mx - 28, cy = by + 48;
  g.fillStyle = css(lum(m.wood, 0.55)); g.beginPath(); g.moveTo(cx - 22, cy - 18); g.lineTo(cx + 22, cy - 18); g.lineTo(cx + 16, cy); g.lineTo(cx - 16, cy); g.fill();
  g.fillStyle = css(lum(m.stone, 0.35)); g.beginPath(); g.moveTo(cx - 20, cy - 18); g.quadraticCurveTo(cx, cy - 36, cx + 20, cy - 18); g.fill();
  for (let i = 0; i < 12; i++) { g.fillStyle = css(lit(m.accent, 1), 0.8); g.fillRect(cx - 16 + r() * 32, cy - 28 + r() * 8, 2, 2); }
  yield;
  for (let i = 0; i < 5; i++) rock(s, mx + 90 + r() * 120, by + 16 + r() * 50, 12 + r() * 22, m.stone);
  for (let i = 0; i < 3; i++) rock(s, 20 + r() * 120, by + 30 + r() * 60, 10 + r() * 24, m.stone);
  foreground(s, vb - 30, m.ground);
}

function* quarry(s: S): Generator<void> {
  const { g, m, r, w, vb } = s;
  ridge(s, s.hz - 16, 28, 0.8, m.far, { sharp: true }); mist(s, s.hz + 6, 0.3);
  ridge(s, s.hz + 14, 16, 0.45, m.mid, { freq: 1.7 });
  ground(s, s.hz + 56, mix(m.ground, m.stone, 0.4), lum(m.stone, 0.72));
  yield;
  const cx = 170 + r() * 130, n = 5, bh = 26;
  let drift = 0;
  for (let i = 0; i < n; i++) {
    drift += (r() - 0.5) * 36;
    const y = s.hz - 20 + i * bh, wd = 90 + i * 50 + (r() - 0.5) * 50, x = cx - wd / 2 + drift, c = fog(s, m.stone, 0.22 - i * 0.04);
    const gr = g.createLinearGradient(x, 0, x + wd, 0);
    gr.addColorStop(0, css(lit(c, 0.95))); gr.addColorStop(0.6, css(lit(c, 0.6))); gr.addColorStop(1, css(lum(c, 0.42)));
    g.fillStyle = gr; g.fillRect(x, y + 8, wd, bh - 8);
    g.fillStyle = css(lit(c, 1.15)); g.fillRect(x - 6, y, wd + 12, 9);
    g.save(); g.beginPath(); g.rect(x, y + 8, wd, bh - 8); bristle(g, r, x, y + 8, wd, bh, c, 70, 14, 1.5, 0.3, 0.24); g.restore();
    for (let k = 0; k < 6; k++) { g.fillStyle = css(lum(c, 0.4), 0.4); g.fillRect(x + r() * wd, y + 10 + r() * (bh - 12), 1, 8 + r() * 6); }
  }
  yield;
  const kx = cx + 30, ky = s.hz - 20;
  g.strokeStyle = css(lum(m.wood, 0.45)); g.lineWidth = 3.2;
  g.beginPath(); g.moveTo(kx - 16, ky); g.lineTo(kx, ky - 64); g.lineTo(kx + 16, ky); g.moveTo(kx, ky - 64); g.lineTo(kx - 54, ky - 36); g.moveTo(kx - 50, ky - 37); g.lineTo(kx - 50, ky - 14); g.stroke();
  for (let i = 0; i < 9; i++) {
    const bx = 24 + r() * (w - 150), by = s.hz + 70 + r() * (vb - s.hz - 82), bw = 26 + r() * 34, bhh = 18 + r() * 10;
    g.fillStyle = css(lum(m.stone, 0.4)); g.fillRect(bx + bw, by - bhh + 4, 11, bhh);
    g.fillStyle = css(lit(m.stone, 0.95)); g.fillRect(bx, by - bhh, bw, bhh); g.fillStyle = css(lit(m.stone, 1.25)); g.fillRect(bx, by - bhh, bw, 4);
    g.fillStyle = css(lum(m.stone, 0.4), 0.35); g.fillRect(bx + bw + 11, by + 2, 30, 4);
  }
  trees(s, 4, 0, 80, s.hz + 70, 15, 0.15, "conifer");
  foreground(s, vb - 30, m.stone);
}

function* field(s: S): Generator<void> {
  const { g, m, r, w, vb } = s;
  ridge(s, s.hz - 30, 30, 0.85, m.far, { snow: m.sky[0][2] > 190 ? s.hz - 40 : undefined }); mist(s, s.hz - 8, 0.4);
  ridge(s, s.hz - 8, 14, 0.55, m.mid, { freq: 1.8 });
  yield;
  const vx = 150 + r() * 220, top = s.hz + 2, bot = vb + 40;
  const X = (u: number, t: number): number => vx + u * (0.12 + 1.5 * t) * (w / 2);
  const Y = (t: number): number => top + (bot - top) * t ** 1.6;
  const crops = [mix(m.ground, [226, 190, 96], m.night ? 0.1 : 0.6), m.ground, mix(m.ground, [120, 86, 56], 0.55), mix(m.ground, [170, 190, 90], 0.5), mix(m.ground, m.accent, 0.25)];
  g.fillStyle = css(m.ground); g.fillRect(0, top, w, bot - top);
  for (let k = 0; k < 6; k++) {
    const t0 = k / 6 + 0.004, t1 = (k + 1) / 6 - 0.004;
    const cuts = [-2.4, ...Array.from({ length: 3 + ((r() * 2) | 0) }, () => -2 + r() * 4).sort((a, b) => a - b), 2.4];
    for (let i = 0; i < cuts.length - 1; i++) {
      const u0 = cuts[i]! + 0.02, u1 = cuts[i + 1]! - 0.02, c = fog(s, crops[(r() * crops.length) | 0]!, 0.65 - k * 0.12);
      g.fillStyle = css(lit(c, 0.55 + r() * 0.3)); g.beginPath(); g.moveTo(X(u0, t0), Y(t0)); g.lineTo(X(u1, t0), Y(t0)); g.lineTo(X(u1, t1), Y(t1)); g.lineTo(X(u0, t1), Y(t1)); g.fill();
      g.strokeStyle = css(lum(c, 0.7), 0.35); g.lineWidth = 0.8 + k * 0.5;
      const lines = 4 + k * 3;
      for (let q = 1; q < lines; q++) { const u = u0 + ((u1 - u0) * q) / lines; g.beginPath(); g.moveTo(X(u, t0), Y(t0)); g.lineTo(X(u, t1), Y(t1)); g.stroke(); }
      g.fillStyle = css(lum(m.leaf[0], 0.8), 0.9); g.fillRect(X(u0, t0), Y(t0) - 1, X(u1, t0) - X(u0, t0), 1 + k);
    }
  }
  const lg = g.createLinearGradient(0, top, 0, top + 80); lg.addColorStop(0, css(m.haze, 0.6)); lg.addColorStop(1, css(m.haze, 0));
  g.fillStyle = lg; g.fillRect(0, top, w, 80);
  yield;
  building(s, vx - 54, top + 8, 24, 13, "house", 0.45); building(s, vx - 24, top + 8, 34, 17, "hall", 0.45); building(s, vx + 24, top + 8, 18, 12, "house", 0.45);
  trees(s, 14, 0, w, top + 4, 7, 0.5); trees(s, 8, 0, w, top + 70, 12, 0.3);
  for (let i = 0; i < 5; i++) { const x = 30 + r() * (w - 60), y = vb - 36 + r() * 30, rr = 12 + r() * 9; g.fillStyle = css(lum(crops[0]!, 0.5)); g.beginPath(); g.ellipse(x + rr * 0.45, y, rr, rr * 0.68, 0, 0, 6.283); g.fill(); g.fillStyle = css(lit(crops[0]!, 1.05)); g.beginPath(); g.ellipse(x, y - 2, rr * 0.95, rr * 0.68, 0, 0, 6.283); g.fill(); }
  foreground(s, vb - 30, crops[0]!);
}

function* roadScene(s: S): Generator<void> {
  const { g, m, r, w, vb } = s;
  ridge(s, s.hz - 26, 30, 0.8, m.far, { sharp: r() < 0.4 }); mist(s, s.hz - 6, 0.4);
  ridge(s, s.hz - 4, 18, 0.5, m.mid, { freq: 1.5 });
  ground(s, s.hz + 6);
  yield;
  const vx = 200 + r() * 120;
  for (let i = 0; i < 6; i++) building(s, vx + (r() - 0.4) * 150, s.hz + 12, 16 + r() * 12, 10 + r() * 10, i % 3 ? "house" : "tower", 0.5);
  trees(s, 12, 0, w, s.hz + 24, 8, 0.4);
  road(s, s.hz + 10, vx, r() * 3);
  yield;
  trees(s, 8, 0, w, s.hz + 80, 15, 0.1);
  for (let i = 0; i < 6; i++) { const t = (i + 1) / 7, y = s.hz + 12 + t * t * 220, x = vx - 24 - t * 190; g.fillStyle = css(lum(m.wood, 0.7)); g.fillRect(x, y - 32 * t, 3 + t * 3, 32 * t); }
  foreground(s, vb - 30, m.ground);
}

function* bridge(s: S): Generator<void> {
  const { g, m, r, w, vb } = s;
  ridge(s, s.hz - 24, 26, 0.8, m.far); mist(s, s.hz - 6, 0.4);
  ridge(s, s.hz - 2, 16, 0.5, m.mid, { freq: 1.9 });
  for (let i = 0; i < 6; i++) building(s, 30 + r() * (w - 130), s.hz + 4, 22 + r() * 18, 14 + r() * 16, i % 2 ? "house" : "tower", 0.45);
  trees(s, 8, 0, w, s.hz + 10, 9, 0.4);
  water(s, s.hz + 10, s.h);
  yield;
  const by = s.hz + 66, n = 3, sp = 124, x0 = w / 2 - (n * sp) / 2 + (r() - 0.5) * 30;
  g.fillStyle = css(lit(m.stone, 0.85)); g.fillRect(x0 - 40, by - 36, n * sp + 80, 18);
  g.fillStyle = css(lit(m.stone, 1.15)); g.fillRect(x0 - 40, by - 42, n * sp + 80, 6);
  for (let i = 0; i < n; i++) {
    const ax = x0 + i * sp;
    g.fillStyle = css(lit(m.stone, 0.8)); g.fillRect(ax, by - 20, sp, 40);
    g.fillStyle = css(lum(m.water[1], 0.5)); g.beginPath(); g.moveTo(ax + 12, by + 20); g.lineTo(ax + 12, by); g.arc(ax + sp / 2, by, sp / 2 - 12, Math.PI, 0); g.lineTo(ax + sp - 12, by + 20); g.fill();
    g.strokeStyle = css(lit(m.stone, 1.2)); g.lineWidth = 3; g.beginPath(); g.arc(ax + sp / 2, by, sp / 2 - 10, Math.PI, 0); g.stroke();
    g.fillStyle = css(m.water[0], 0.4); g.fillRect(ax + 14, by + 20, sp - 28, 5);
  }
  g.fillStyle = css(lum(m.stone, 0.5)); g.fillRect(x0 + n * sp, by - 20, 40, 44); g.fillRect(x0 - 40, by - 20, 40, 44);
  for (let i = 0; i < 28; i++) { g.fillStyle = css(lit(m.stone, 0.7 + r() * 0.5)); g.fillRect(x0 - 38 + i * ((n * sp + 76) / 28), by - 56, 4, 14); }
  yield;
  trees(s, 4, 0, 110, vb - 26, 20, 0, "leaf"); trees(s, 3, w - 120, w, vb - 22, 22, 0, "leaf");
  foreground(s, vb - 26, m.leaf[1]);
}

function* workshop(s: S): Generator<void> {
  const { g, m, r, w, vb } = s;
  ridge(s, s.hz - 22, 30, 0.8, m.far); mist(s, s.hz - 4, 0.4);
  ridge(s, s.hz + 4, 18, 0.45, m.mid, { freq: 1.6 });
  ground(s, s.hz + 20);
  yield;
  const bx = 110 + r() * 80, by = s.hz + 100;
  building(s, bx, by, 150, 78, "hall", 0, m.stone);
  g.fillStyle = css(lit(m.stone, 0.7)); g.fillRect(bx + 104, s.hz - 66, 24, 118); g.fillStyle = css(lit(m.stone, 0.15)); g.fillRect(bx + 128, s.hz - 66, 8, 118);
  g.fillStyle = css(lum(m.stone, 0.3)); g.fillRect(bx + 101, s.hz - 72, 38, 8);
  smoke(s, bx + 116, s.hz - 72, 11);
  g.fillStyle = css(m.glow, 0.95); g.fillRect(bx + 22, by - 36, 24, 34); blob(g, bx + 34, by - 20, 42, 42, m.glow, 0.45);
  yield;
  const wx = bx + 196, wy = by - 8;
  water(s, by - 12, s.h, wx - 76, w);
  g.strokeStyle = css(lum(m.wood, 0.55)); g.lineWidth = 3.5;
  g.beginPath(); g.arc(wx, wy, 38, 0, 6.283); g.stroke();
  for (let i = 0; i < 8; i++) { const a = (i / 8) * 6.283 + 0.3; g.beginPath(); g.moveTo(wx, wy); g.lineTo(wx + Math.cos(a) * 38, wy + Math.sin(a) * 38); g.stroke(); g.fillStyle = css(lit(m.wood, 0.6)); g.fillRect(wx + Math.cos(a) * 38 - 4, wy + Math.sin(a) * 38 - 3, 8, 7); }
  for (let i = 0; i < 4; i++) { const x = 20 + i * 32, y = vb - 30 + (i % 2) * 10; g.fillStyle = css(lit(m.wood, 0.6)); g.fillRect(x, y - 26, 28, 30); g.fillStyle = css(lum(m.wood, 0.3)); g.fillRect(x, y - 16, 28, 3); g.fillRect(x, y - 4, 28, 3); }
  trees(s, 5, w - 130, w, by + 20, 15, 0.1); foreground(s, vb - 26, m.ground);
}

function* harbour(s: S): Generator<void> {
  const { g, m, r, w, vb } = s;
  ridge(s, s.hz - 28, 26, 0.8, m.far); mist(s, s.hz - 8, 0.4);
  water(s, s.hz - 2, s.h);
  yield;
  for (let i = 0; i < 7; i++) building(s, i * 70 + r() * 20 - 16, s.hz + 22, 32 + r() * 20, 22 + r() * 24, i % 3 === 1 ? "tower" : "house", 0.3, mix(m.stone, m.accent, r() < 0.3 ? 0.25 : 0));
  g.fillStyle = css(lit(m.stone, 0.7)); g.fillRect(0, s.hz + 22, w, 14); g.fillStyle = css(lit(m.stone, 1.1)); g.fillRect(0, s.hz + 22, w, 3);
  yield;
  ship(s, 110 + r() * 40, s.hz + 82, 1.5, 1); ship(s, 330 + r() * 60, s.hz + 58, 1.05, -1); ship(s, 450, s.hz + 30, 0.55, 1);
  g.fillStyle = css(lit(m.stone, 0.7)); g.fillRect(0, vb - 22, w, 60); g.fillStyle = css(lit(m.stone, 1.2)); g.fillRect(0, vb - 22, w, 5);
  for (let i = 0; i < 5; i++) { g.fillStyle = css(lum(m.wood, 0.4)); g.fillRect(30 + i * 110, vb - 38, 7, 18); }
  for (let i = 0; i < 4; i++) { g.strokeStyle = css([255, 255, 255], 0.8); g.lineWidth = 1.6; const x = 80 + r() * 350, y = 20 + r() * 50; g.beginPath(); g.moveTo(x - 6, y); g.quadraticCurveTo(x - 2, y - 5, x, y); g.quadraticCurveTo(x + 2, y - 5, x + 6, y); g.stroke(); }
}

function* city(s: S): Generator<void> {
  const { g, m, r, w, vb } = s;
  ridge(s, s.hz - 22, 22, 0.8, m.far); mist(s, s.hz - 4, 0.4);
  for (let row = 0; row < 3; row++) {
    const depth = 0.55 - row * 0.25, y = s.hz + 12 + row * 28;
    for (let x = -10; x < w + 20; x += 26 + r() * 14) {
      const bw = 22 + r() * 26, bh = 22 + r() * 46 - row * 4, kind: Kind = r() < 0.22 ? "tower" : r() < 0.5 ? "house" : "hall";
      building(s, x, y, bw, bh, kind, depth, mix(m.stone, m.accent, r() < 0.15 ? 0.2 : 0));
      if (row === 1 && r() < 0.2) dome(s, x + bw / 2, y - bh, 14 + r() * 8, m.stone, m.glow);
    }
    yield;
  }
  const qy = s.hz + 100;
  g.fillStyle = css(lum(m.stone, 0.55)); g.fillRect(0, qy, w, s.h);
  g.fillStyle = css(lit(m.stone, 0.95)); g.fillRect(0, qy, w, 9);
  arcade(s, 20, qy + 4, w - 40, 22, 14, m.stone);
  water(s, qy + 36, s.h);
  foreground(s, vb - 26, m.ground);
}

function* cathedral(s: S): Generator<void> {
  const { g, m, r, w, vb } = s;
  ridge(s, s.hz - 18, 22, 0.8, m.far); mist(s, s.hz - 2, 0.4);
  for (let i = 0; i < 12; i++) building(s, i * 46 + r() * 12 - 10, s.hz + 30, 30 + r() * 18, 18 + r() * 24, r() < 0.3 ? "tower" : "house", 0.45);
  yield;
  const cx = 210 + r() * 80, by = s.hz + 96;
  building(s, cx - 90, by, 180, 50, "hall", 0, m.stone);
  arcade(s, cx - 84, by, 168, 30, 7, m.stone);
  dome(s, cx, by - 50, 50, lum(m.stone, 1.05), mix(m.roof, m.glow, 0.5));
  building(s, cx + 104, by, 22, 100, "tower", 0.1, m.stone);
  yield;
  g.fillStyle = css(lit(m.stone, 0.95)); for (let i = 0; i < 6; i++) g.fillRect(cx - 110 - i * 7, by + i * 7, 220 + i * 14, 7);
  ground(s, by + 44, lum(m.stone, 0.78), lum(m.stone, 0.5));
  trees(s, 3, 0, 70, by + 40, 14, 0, "leaf"); trees(s, 3, w - 80, w, by + 40, 16, 0, "leaf");
  foreground(s, vb - 26, m.ground);
}

function* palace(s: S): Generator<void> {
  const { g, m, w, vb } = s;
  ridge(s, s.hz - 22, 22, 0.85, m.far); mist(s, s.hz - 2, 0.4);
  trees(s, 16, 0, w, s.hz + 22, 12, 0.5);
  const by = s.hz + 80, fx = 40, fw = w - 80;
  for (let fl = 0; fl < 2; fl++) { building(s, fx, by - fl * 36, fw, 36, "hall", 0, mix(m.stone, m.accent, 0.08)); arcade(s, fx + 6, by - fl * 36, fw - 12, 28, 13, m.stone); }
  yield;
  g.fillStyle = css(lit(m.stone, 1.1)); g.fillRect(fx - 4, by - 76, fw + 8, 6);
  const px = w / 2 - 50;
  g.fillStyle = css(lit(m.stone, 0.95)); g.beginPath(); g.moveTo(px - 6, by - 72); g.lineTo(px + 50, by - 112); g.lineTo(px + 106, by - 72); g.fill();
  g.fillStyle = css(lum(m.stone, 0.4)); g.beginPath(); g.moveTo(px + 12, by - 74); g.lineTo(px + 50, by - 102); g.lineTo(px + 88, by - 74); g.fill();
  dome(s, w / 2, by - 112, 26, m.stone, m.glow);
  for (let i = 0; i < 12; i++) { g.fillStyle = css(lit(m.glow, 0.7)); g.fillRect(fx + 6 + i * ((fw - 12) / 11), by - 82, 3, 7); }
  g.fillStyle = css(lit(m.stone, 0.8)); g.fillRect(0, by, w, 14);
  ground(s, by + 14, mix(m.ground, m.stone, 0.4), lum(m.ground, 0.7));
  yield;
  const vx = w / 2;
  for (const side of [-1, 1]) for (let i = 0; i < 4; i++) {
    const t = (i + 1) / 5, y = by + 22 + t * t * 110, wd = 50 + t * 140, x = vx + side * (30 + t * 150);
    g.fillStyle = css(lit(m.leaf[0], 0.35)); g.fillRect(x - wd / 2, y - 8 - t * 18, wd, 8 + t * 18);
    g.fillStyle = css(lit(m.leaf[1], 0.9)); g.fillRect(x - wd / 2, y - 8 - t * 18, wd, 3 + t * 3);
  }
  const fy = by + 98;
  g.fillStyle = css(lit(m.stone, 0.9)); g.beginPath(); g.ellipse(vx, fy, 46, 12, 0, 0, 6.283); g.fill();
  g.fillStyle = css(m.water[0]); g.beginPath(); g.ellipse(vx, fy - 2, 40, 9, 0, 0, 6.283); g.fill();
  g.strokeStyle = css(m.sun, 0.8); g.lineWidth = 2; for (let i = -2; i <= 2; i++) { g.beginPath(); g.moveTo(vx, fy - 14); g.quadraticCurveTo(vx + i * 16, fy - 40 + Math.abs(i) * 6, vx + i * 22, fy - 2); g.stroke(); }
  foreground(s, vb - 22, m.ground);
}

function* vineyard(s: S): Generator<void> {
  const { g, m, r, w, vb } = s;
  ridge(s, s.hz - 28, 28, 0.85, m.far); mist(s, s.hz - 6, 0.4);
  const top = ridge(s, s.hz + 8, 38, 0.3, mix(m.ground, m.mid, 0.4), { freq: 0.75 });
  yield;
  for (let i = 0; i < 16; i++) {
    const off = 6 + i * 11, light = i % 2 ? 0.9 : 0.55, c = mix(m.leaf[1], m.ground, i / 20);
    g.beginPath(); g.moveTo(0, top(0) + off + 8);
    for (let x = 0; x <= w; x += 8) g.lineTo(x, top(x) + off + Math.sin(x * 0.03 + i) * 2);
    for (let x = w; x >= 0; x -= 8) g.lineTo(x, top(x) + off + 8 + Math.sin(x * 0.03 + i) * 2);
    g.fillStyle = css(lit(c, light), 0.95); g.fill();
    g.strokeStyle = css(lum(m.leaf[0], 0.7), 0.8); g.lineWidth = 2 + i * 0.12; g.beginPath();
    for (let x = 0; x <= w; x += 8) (x ? g.lineTo(x, top(x) + off + 3 + Math.sin(x * 0.03 + i) * 2) : g.moveTo(x, top(x) + off + 3));
    g.stroke();
  }
  yield;
  const hx = 120 + r() * 240;
  building(s, hx, top(hx) + 4, 36, 22, "house", 0.1); building(s, hx + 40, top(hx + 40) + 6, 20, 30, "tower", 0.1);
  for (let i = 0; i < 6; i++) { const x = hx - 40 + i * 18 + r() * 10; conifer(s, x, top(x) + 10, 26 + r() * 10, lum(m.leaf[0], 0.9)); }
  g.fillStyle = css(lit(m.stone, 0.8)); g.beginPath(); g.moveTo(vb - 10, vb); g.lineTo(0, vb - 40); g.lineTo(0, vb); g.fill();
  foreground(s, vb - 30, m.leaf[1]);
}

function* cliffMine(s: S): Generator<void> {
  const { g, m, r, w, h, vb } = s;
  ridge(s, s.hz - 30, 30, 0.85, m.far, { sharp: true }); mist(s, s.hz, 0.4);
  const top = ridge(s, s.hz - 18 + r() * 14, 34, 0.1, mix(m.stone, m.far, 0.35), { sharp: true, freq: 0.9 });
  yield;
  g.save(); g.beginPath(); g.moveTo(0, h); for (let x = 0; x <= w; x += 4) g.lineTo(x, top(x)); g.lineTo(w, h); g.clip();
  for (let i = 0; i < 160; i++) { const x = r() * w, y = top(x) + r() * 220; g.strokeStyle = css(r() < 0.5 ? lit(m.stone, 1.1) : lum(m.stone, 0.4), 0.2 + 0.2 * r()); g.lineWidth = 1 + r() * 3; g.beginPath(); g.moveTo(x, y); g.lineTo(x + 20 + r() * 50, y + (r() - 0.3) * 8); g.stroke(); }
  g.restore();
  const adits = [0.3, 0.55, 0.78].map((f, i) => ({ x: w * f + (r() - 0.5) * 30, y: s.hz + 40 + i * 28 }));
  for (const a of adits) { g.fillStyle = css(lum(m.wood, 0.85)); g.fillRect(a.x - 20, a.y - 28, 5, 30); g.fillRect(a.x + 15, a.y - 28, 5, 30); g.fillRect(a.x - 24, a.y - 32, 48, 6); g.fillStyle = css(lum(m.stone, 0.1)); g.fillRect(a.x - 15, a.y - 26, 30, 28); blob(g, a.x, a.y - 10, 28, 22, m.glow, 0.55); }
  g.strokeStyle = css(lum(m.wood, 0.6)); g.lineWidth = 3;
  for (let i = 0; i < adits.length - 1; i++) { const a = adits[i]!, b = adits[i + 1]!; g.beginPath(); g.moveTo(a.x + 22, a.y); g.lineTo(a.x + 60, a.y + 14); g.lineTo(b.x + 22, b.y - 10); g.stroke(); g.beginPath(); g.moveTo(a.x + 22, a.y + 8); g.lineTo(a.x + 60, a.y + 22); g.stroke(); }
  yield;
  water(s, vb - 70, s.h);
  for (let i = 0; i < 7; i++) rock(s, r() * w, vb - 60 + r() * 50, 10 + r() * 20, m.stone);
  trees(s, 5, 0, 120, vb - 56, 16, 0, "conifer");
  foreground(s, vb - 26, m.leaf[1]);
}

function* meadow(s: S): Generator<void> {
  const { g, m, r, w, vb } = s;
  ridge(s, s.hz - 26, 26, 0.85, m.far); mist(s, s.hz - 6, 0.4);
  ridge(s, s.hz - 2, 16, 0.5, m.mid, { freq: 1.4 });
  ground(s, s.hz + 6, mix(m.ground, m.leaf[2], 0.4), lum(m.ground, 0.8));
  yield;
  const wx = 90 + r() * 280, wy = s.hz + 52;
  g.fillStyle = css(lit(m.stone, 0.9)); g.beginPath(); g.moveTo(wx - 16, wy); g.lineTo(wx - 9, wy - 62); g.lineTo(wx + 9, wy - 62); g.lineTo(wx + 16, wy); g.fill();
  g.fillStyle = css(lit(m.roof, 0.4)); g.beginPath(); g.moveTo(wx - 12, wy - 62); g.lineTo(wx, wy - 82); g.lineTo(wx + 12, wy - 62); g.fill();
  g.strokeStyle = css(lum(m.wood, 0.7)); g.lineWidth = 3;
  const a0 = r() * 3;
  for (let i = 0; i < 4; i++) { const a = a0 + (i * Math.PI) / 2; g.beginPath(); g.moveTo(wx, wy - 66); g.lineTo(wx + Math.cos(a) * 52, wy - 66 + Math.sin(a) * 52); g.stroke(); g.fillStyle = css([238, 230, 214], 0.85); g.save(); g.translate(wx, wy - 66); g.rotate(a); g.fillRect(8, -4, 40, 9); g.restore(); }
  building(s, wx + 70, s.hz + 56, 52, 26, "hall", 0.1, mix(m.wood, m.stone, 0.3)); building(s, wx + 130, s.hz + 56, 24, 20, "house", 0.1);
  for (let i = 0; i < 9; i++) { const x = 20 + r() * (w - 40), y = s.hz + 84 + r() * (vb - s.hz - 96), rr = 9 + r() * 7; g.fillStyle = css(lum(m.ground, 0.5)); g.beginPath(); g.ellipse(x + rr * 0.3, y + 2, rr, rr * 0.45, 0, 0, 6.283); g.fill(); g.fillStyle = css(mix([222, 186, 96], m.ground, 0.15)); g.beginPath(); g.moveTo(x - rr, y); g.quadraticCurveTo(x, y - rr * 1.6, x + rr, y); g.fill(); g.fillStyle = css([248, 224, 140], 0.7); g.beginPath(); g.moveTo(x - rr * 0.8, y - 2); g.quadraticCurveTo(x - rr * 0.2, y - rr * 1.5, x, y - rr * 1.2); g.lineTo(x - rr * 0.3, y - 2); g.fill(); }
  g.strokeStyle = css(lum(m.wood, 0.6)); g.lineWidth = 2;
  for (let x = 0; x < w; x += 22) { g.beginPath(); g.moveTo(x, s.hz + 92); g.lineTo(x, s.hz + 106); g.stroke(); }
  g.beginPath(); g.moveTo(0, s.hz + 96); g.lineTo(w, s.hz + 96); g.moveTo(0, s.hz + 102); g.lineTo(w, s.hz + 102); g.stroke();
  trees(s, 6, 0, w, s.hz + 70, 16, 0.1); foreground(s, vb - 30, m.ground);
}

function* canal(s: S): Generator<void> {
  const { g, m, r, w, vb } = s;
  const vx = w / 2 + (r() - 0.5) * 80, hy = s.hz + 8;
  ridge(s, s.hz - 24, 22, 0.85, m.far); mist(s, s.hz - 4, 0.4);
  const t = (k: number, side: number): { x: number; sc: number } => ({ x: vx + side * (24 + k * k * 22 + k * 22), sc: 0.55 + k * 0.33 });
  ground(s, hy, lum(m.stone, 0.85), lum(m.stone, 0.55));
  water(s, hy, s.h, vx - 30, vx + 30);
  g.save(); g.beginPath(); g.moveTo(vx - 8, hy); g.lineTo(vx + 8, hy); g.lineTo(w * 0.78, s.h); g.lineTo(w * 0.22, s.h); g.clip();
  water(s, hy, s.h); g.restore();
  yield;
  for (let k = 0; k < 6; k++) for (const side of [-1, 1]) {
    const { x, sc } = t(5 - k, side), bw = 46 * sc, bh = (38 + ((r() * 24) | 0)) * sc, y = hy + 14 + (5 - k) * 22 * sc;
    building(s, side < 0 ? x - bw : x, y + 2, bw, bh, r() < 0.3 ? "tower" : "house", 0.5 - (5 - k) * 0.08, mix(m.stone, m.accent, r() < 0.25 ? 0.3 : 0));
  }
  yield;
  ship(s, vx - 10, s.hz + 76, 0.85, 1); ship(s, vx + 40, s.hz + 130, 1.25, -1);
  g.fillStyle = css(lit(m.stone, 0.9)); g.fillRect(0, vb - 14, 90, 40); g.fillRect(w - 90, vb - 14, 90, 40);
  foreground(s, vb - 26, m.leaf[1]);
}

function* aqueduct(s: S): Generator<void> {
  const { g, m, r, w, vb } = s;
  ridge(s, s.hz - 34, 34, 0.85, m.far, { sharp: true }); mist(s, s.hz - 8, 0.4);
  ridge(s, s.hz - 6, 18, 0.5, m.mid, { freq: 1.5 });
  ground(s, s.hz + 18);
  yield;
  const y0 = s.hz + 96, n = 11, aw = 46, x0 = (w - n * aw) / 2 + (r() - 0.5) * 40;
  g.fillStyle = css(lit(m.stone, 0.85)); g.fillRect(x0 - 20, y0 - 112, n * aw + 40, 116);
  g.fillStyle = css(lit(m.stone, 1.15)); g.fillRect(x0 - 24, y0 - 118, n * aw + 48, 8);
  arcade(s, x0, y0 + 2, n * aw, 62, n, m.stone);
  arcade(s, x0 + aw / 2, y0 - 62, (n - 1) * aw, 42, (n - 1) * 2, m.stone);
  g.fillStyle = css(lum(m.stone, 0.3), 0.4); g.fillRect(x0, y0 + 2, n * aw + 30, 5);
  yield;
  water(s, y0 + 6, s.h, 0, w);
  trees(s, 7, 0, w, y0 + 6, 18, 0.05, "mixed"); foreground(s, vb - 26, m.ground);
}

function* fortress(s: S): Generator<void> {
  const { g, m, r, w, vb } = s;
  ridge(s, s.hz - 34, 30, 0.85, m.far, { sharp: true }); mist(s, s.hz - 8, 0.4);
  const cx = 190 + r() * 130;
  const top = ridge(s, s.hz + 24, 56, 0.25, mix(m.stone, m.far, 0.4), { sharp: true, freq: 0.7 });
  yield;
  const by = Math.min(top(cx), top(cx + 80)) + 46;
  g.fillStyle = css(lit(m.stone, 0.8)); g.fillRect(cx - 120, by - 56, 250, 58); g.fillStyle = css(lum(m.stone, 0.45)); g.fillRect(cx + 96, by - 56, 34, 58);
  for (let x = cx - 120; x < cx + 130; x += 16) { g.fillStyle = css(lit(m.stone, 1)); g.fillRect(x, by - 66, 9, 11); }
  g.fillStyle = css(lum(m.stone, 0.12)); g.beginPath(); g.moveTo(cx - 16, by + 2); g.lineTo(cx - 16, by - 26); g.arc(cx, by - 26, 16, Math.PI, 0); g.lineTo(cx + 16, by + 2); g.fill();
  for (const [dx, hh] of [[-140, 80], [-50, 104], [100, 76], [136, 96]] as const) building(s, cx + dx, by + 2, 30, hh, "tower", 0, m.stone);
  g.strokeStyle = css(lum(m.wood, 0.5)); g.lineWidth = 1.5; for (const dx of [-50, 136]) { g.beginPath(); g.moveTo(cx + dx + 15, by - 176); g.lineTo(cx + dx + 15, by - 140); g.stroke(); g.fillStyle = css(m.accent); g.fillRect(cx + dx + 15, by - 176, 18, 11); }
  trees(s, 10, 0, w, by + 40, 14, 0.2, "conifer");
  g.strokeStyle = css(lit(m.stone, 1), 0.8); g.lineWidth = 3; g.beginPath(); g.moveTo(cx, by + 4); g.quadraticCurveTo(cx - 40, by + 60, 40 + r() * 100, vb); g.stroke();
  yield;
  ground(s, by + 90, mix(m.ground, m.stone, 0.3), lum(m.ground, 0.7));
  foreground(s, vb - 26, m.leaf[1]);
}

function* gothic(s: S): Generator<void> {
  const { g, m, r, w, vb } = s;
  ridge(s, s.hz - 20, 20, 0.85, m.far); mist(s, s.hz - 2, 0.4);
  for (let i = 0; i < 10; i++) building(s, i * 55 - 12, s.hz + 70, 34 + r() * 18, 20 + r() * 22, "house", 0.5);
  const cx = w / 2 + (r() - 0.5) * 50, by = s.hz + 88;
  yield;
  const c = mix(m.stone, [255, 240, 220], 0.15);
  g.fillStyle = css(lit(c, 0.9)); g.fillRect(cx - 62, by - 128, 124, 128);
  for (const sx of [-1, 1]) {
    const tx = cx + sx * 52;
    g.fillStyle = css(lit(c, sx < 0 ? 0.95 : 0.55)); g.fillRect(tx - 22, by - 158, 44, 158);
    g.fillStyle = css(lit(m.roof, sx < 0 ? 0.9 : 0.25)); g.beginPath(); g.moveTo(tx - 24, by - 158); g.lineTo(tx, by - 232); g.lineTo(tx + 24, by - 158); g.fill();
    g.fillStyle = css(lum(c, 0.18)); for (const y of [-140, -112]) { g.beginPath(); g.moveTo(tx - 6, by + y + 22); g.lineTo(tx - 6, by + y + 8); g.quadraticCurveTo(tx, by + y - 8, tx + 6, by + y + 8); g.lineTo(tx + 6, by + y + 22); g.fill(); }
  }
  g.fillStyle = css(lit(m.stone, 0.9)); g.beginPath(); g.moveTo(cx - 30, by - 128); g.lineTo(cx, by - 176); g.lineTo(cx + 30, by - 128); g.fill();
  const rg = g.createRadialGradient(cx - 3, by - 88, 2, cx, by - 86, 22); rg.addColorStop(0, css(m.glow)); rg.addColorStop(1, css(mix(m.accent, [60, 30, 90], 0.6)));
  g.fillStyle = rg; g.beginPath(); g.arc(cx, by - 86, 21, 0, 6.283); g.fill(); g.strokeStyle = css(lum(c, 0.3)); g.lineWidth = 2;
  for (let i = 0; i < 8; i++) { const a = (i * Math.PI) / 4; g.beginPath(); g.moveTo(cx, by - 86); g.lineTo(cx + Math.cos(a) * 21, by - 86 + Math.sin(a) * 21); g.stroke(); }
  for (const dx of [-36, 0, 36]) { g.fillStyle = css(lum(c, 0.12)); g.beginPath(); g.moveTo(cx + dx - 11, by); g.lineTo(cx + dx - 11, by - 34); g.quadraticCurveTo(cx + dx, by - 56, cx + dx + 11, by - 34); g.lineTo(cx + dx + 11, by); g.fill(); }
  yield;
  ground(s, by, lum(m.stone, 0.78), lum(m.stone, 0.5));
  for (let i = 0; i < 12; i++) { g.fillStyle = css(jitter([160, 90, 90], r, 0.8)); g.fillRect(40 + r() * (w - 80), by + 16 + r() * 60, 2.5, 7); }
  foreground(s, vb - 22, m.ground);
}

function* piazza(s: S): Generator<void> {
  const { g, m, r, w, h, vb } = s;
  const vx = w / 2 + (r() - 0.5) * 60, hy = s.hz + 14;
  ridge(s, s.hz - 18, 20, 0.85, m.far); mist(s, s.hz - 2, 0.4);
  building(s, vx - 70, hy + 4, 140, 70, "hall", 0.35, m.stone); arcade(s, vx - 64, hy + 4, 128, 26, 6, m.stone); dome(s, vx, hy - 66, 30, m.stone, m.glow);
  yield;
  ground(s, hy, lum(m.stone, 0.8), lum(m.stone, 0.55));
  g.strokeStyle = css(lum(m.stone, 0.45), 0.45); g.lineWidth = 1;
  for (let i = -14; i <= 14; i++) { g.beginPath(); g.moveTo(vx + i * 6, hy); g.lineTo(vx + i * 62, h); g.stroke(); }
  for (let i = 1; i < 10; i++) { const y = hy + (h - hy) * (i / 10) ** 1.7; g.beginPath(); g.moveTo(0, y); g.lineTo(w, y); g.stroke(); }
  const tx = 40 + r() * 40;
  g.fillStyle = css(lit(m.stone, 0.9)); g.fillRect(tx, hy - 110, 34, 116); g.fillStyle = css(lit(m.stone, 0.15)); g.fillRect(tx + 34, hy - 110, 12, 116);
  g.fillStyle = css(lum(m.stone, 0.15)); for (const y of [-92, -66]) { g.beginPath(); g.moveTo(tx + 9, hy + y + 20); g.lineTo(tx + 9, hy + y + 8); g.arc(tx + 17, hy + y + 8, 8, Math.PI, 0); g.lineTo(tx + 25, hy + y + 20); g.fill(); }
  g.fillStyle = css(lit(m.roof, 0.8)); g.beginPath(); g.moveTo(tx - 4, hy - 110); g.lineTo(tx + 17, hy - 165); g.lineTo(tx + 38, hy - 110); g.fill();
  yield;
  building(s, w - 150, hy + 70, 150, 70, "hall", 0, m.stone); arcade(s, w - 144, hy + 70, 138, 30, 6, m.stone);
  for (let i = 0; i < 18; i++) { const x = 60 + r() * (w - 120), y = hy + 30 + r() * (vb - hy - 36), k = 0.6 + (y - hy) / 140; g.fillStyle = css(jitter(r() < 0.5 ? m.accent : lum(m.roof, 1.3), r, 0.4)); g.fillRect(x, y - 8 * k, 2.6 * k, 7 * k); g.fillStyle = css(lum(m.stone, 0.2), 0.6); g.fillRect(x - 1, y - 1, 4 * k + 1, 1.5); }
  foreground(s, vb - 20, m.ground);
}


export const SUBJECTS: Subject[][] = [
  [mine, quarry, field, vineyard, cliffMine, meadow],
  [roadScene, bridge, workshop, harbour, canal, aqueduct],
  [city, cathedral, palace, fortress, gothic, piazza],
];
