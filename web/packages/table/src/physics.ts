import { type Pose, type Q, type V3, clamp, qAxis, qMul, smooth } from "./math.ts";
import { CHIP_H, CHIP_R } from "./layout.ts";
import { rng } from "./rng.ts";

export const G = 9.81;
const TAU = Math.PI * 2;

/** A closed form motion: the same inputs give the same pose at the same time, whenever it is sampled. */
export interface Flight {
  duration: number;
  /** When it first touches its destination; Infinity if it never does. */
  impact: number;
  at(t: number, out: Pose): void;
}

interface Arc { from: V3; vx: number; vy: number; vz: number; T: number }

/** The ballistic arc from `from` to `to` whose highest point is `apexY`. Lands exactly on `to` after T. */
export function arc(from: V3, to: V3, apexY: number): Arc {
  const up = Math.sqrt((2 * (apexY - from.y)) / G);
  const T = up + Math.sqrt((2 * (apexY - to.y)) / G);
  return { from, vx: (to.x - from.x) / T, vy: G * up, vz: (to.z - from.z) / T, T };
}

export function arcAt(a: Arc, t: number, out: V3): V3 {
  out.x = a.from.x + a.vx * t;
  out.y = a.from.y + a.vy * t - 0.5 * G * t * t;
  out.z = a.from.z + a.vz * t;
  return out;
}

const qa = { x: 0, y: 0, z: 0, w: 1 };
const put = (out: Q, ax: number, ay: number, az: number, angle: number, base: Q): void => { qAxis(qa, ax, ay, az, angle); qMul(out, qa, base); };

/** Tilt of a disc that touches the felt only with its rim lifts its centre by this much over a flat one. */
const rimLift = (alpha: number): number => CHIP_R * Math.sin(alpha) + (CHIP_H / 2) * (Math.cos(alpha) - 1);

const CHIP_E = 0.42; // clay on clay
const CHIP_F = 0.55; // share of horizontal speed kept through a bounce
const WOBBLE = 0.3;

/**
 * A chip thrown from outside the rim onto a stack: ballistic with a conserved tumble that ends in a tilt,
 * two bounces, then an Euler disc wobble that dies out as the chip comes to rest at `rest`.
 */
export function chipArrive(from: V3, rest: V3, yaw: number, seed: number): Flight {
  const r = rng(seed);
  const phi0 = r() * TAU, alpha0 = 0.3 + r() * 0.12, turns = r() < 0.5 ? 1 : 2, spin = (r() - 0.5) * 12, omega = TAU * (4.5 + r() * 2.5);
  const yl = rest.y + rimLift(alpha0); // the tumble ends tilted, rim first
  const apex = Math.max(from.y, yl) + 0.06;
  const up = Math.sqrt((2 * (apex - from.y)) / G), down = Math.sqrt((2 * (apex - yl)) / G);
  const T1 = up + down, vyL = G * down;
  const tb1 = (2 * CHIP_E * vyL) / G, tb2 = (2 * CHIP_E * CHIP_E * vyL) / G;
  // The first touch is placed so that the horizontal drift of both bounces ends exactly on `rest`.
  const k = CHIP_F * tb1 + CHIP_F * CHIP_F * tb2;
  const vx = (rest.x - from.x) / (T1 + k), vz = (rest.z - from.z) / (T1 + k);
  const lx = from.x + vx * T1, lz = from.z + vz * T1;
  const ax = Math.cos(phi0), az = Math.sin(phi0);
  const base: Q = { x: 0, y: 0, z: 0, w: 1 };
  const flight: Flight = {
    duration: T1 + WOBBLE, impact: T1,
    at(t, out) {
      t = clamp(t, 0, T1 + WOBBLE);
      out.bend = 0; out.puff = 0;
      if (t < T1) {
        arcAt({ from, vx: (lx - from.x) / T1, vy: G * up, vz: (lz - from.z) / T1, T: T1 }, t, out.p);
        qAxis(base, 0, 1, 0, yaw + spin * (T1 - t));
        put(out.q, ax, 0, az, ((TAU * turns + alpha0) * t) / T1, base);
        return;
      }
      const s = t - T1, u = Math.max(0, 1 - s / WOBBLE);
      const alpha = alpha0 * Math.sqrt(u);
      const phi = phi0 + omega * WOBBLE * (6 / 5) * (1 - Math.pow(u, 5 / 6));
      qAxis(base, 0, 1, 0, yaw);
      put(out.q, Math.cos(phi), 0, Math.sin(phi), alpha, base);
      let y = rest.y, x = rest.x, z = rest.z;
      if (s < tb1) { const v = CHIP_E * vyL; y += v * s - 0.5 * G * s * s; x = lx + CHIP_F * vx * s; z = lz + CHIP_F * vz * s; }
      else if (s < tb1 + tb2) { const q = s - tb1, v = CHIP_E * CHIP_E * vyL; y += v * q - 0.5 * G * q * q; x = lx + CHIP_F * vx * (tb1 + CHIP_F * q); z = lz + CHIP_F * vz * (tb1 + CHIP_F * q); }
      out.p.x = x; out.p.y = y + rimLift(alpha); out.p.z = z;
    },
  };
  return flight;
}

interface LeaveSpec {
  from: V3; to: V3; q0: Q;
  /** How far one edge or the whole object is lifted first, and for how long. */
  lift: number; liftTime: number;
  /** Tilt about the x axis while lifted, and the angular velocity of the throw. */
  tilt: number; w: V3;
  /** Height of the arc above the higher end. */
  rise: number;
  /** Slab flex at the end of the lift; it springs back once released. */
  bend: number;
}

/** Lifted off the table, then thrown ballistically past the rim. It never lands. */
export function leave(s: LeaveSpec): Flight {
  const p1 = { x: s.from.x, y: s.from.y + s.lift, z: s.from.z };
  const a = arc(p1, s.to, Math.max(p1.y, s.to.y) + s.rise);
  const wl = Math.hypot(s.w.x, s.w.y, s.w.z) || 1;
  const tilted: Q = { x: 0, y: 0, z: 0, w: 1 };
  return {
    duration: s.liftTime + a.T, impact: Infinity,
    at(t, out) {
      t = clamp(t, 0, s.liftTime + a.T);
      out.puff = 0;
      if (t < s.liftTime) {
        const k = smooth(t / s.liftTime);
        out.p.x = s.from.x; out.p.y = s.from.y + s.lift * k; out.p.z = s.from.z;
        put(out.q, 1, 0, 0, s.tilt * k, s.q0);
        out.bend = s.bend * k;
        return;
      }
      const tau = t - s.liftTime;
      arcAt(a, tau, out.p);
      put(tilted, 1, 0, 0, s.tilt, s.q0);
      put(out.q, s.w.x / wl, s.w.y / wl, s.w.z / wl, wl * tau, tilted);
      out.bend = s.bend * Math.exp(-tau / 0.09);
    },
  };
}

const FELT_MU = 0.35;
const SLAP_KEEP = 0.3;

/**
 * A card flicked off a deck face down, flipped about its long edge at a conserved angular velocity,
 * landing face up with a slap and sliding to rest with felt friction.
 */
export function refill(from: V3, to: V3): Flight {
  const dx = to.x - from.x, dz = to.z - from.z, D0 = Math.hypot(dx, dz), ux = dx / D0, uz = dz / D0;
  const ts = 0.07, out0 = 0.03;
  const p1 = { x: from.x + ux * out0, y: from.y + 0.004, z: from.z + uz * out0 };
  const D = D0 - out0;
  const apex = Math.max(p1.y, to.y) + 0.055;
  const up = Math.sqrt((2 * (apex - p1.y)) / G), down = Math.sqrt((2 * (apex - to.y)) / G), T1 = up + down;
  const a = FELT_MU * G, kap = (SLAP_KEEP * SLAP_KEEP) / (2 * a * T1 * T1);
  const slide = (2 * kap * D + 1 - Math.sqrt(4 * kap * D + 1)) / (2 * kap);
  const vh = (D - slide) / T1;
  const lx = to.x - ux * slide, lz = to.z - uz * slide;
  const vs = SLAP_KEEP * vh, ts2 = vs / a, tail = 0.22;
  const e = 0.1, vyL = G * down, tb = (2 * e * vyL) / G;
  const base: Q = { x: 0, y: 0, z: 0, w: 1 };
  const flip = qAxis({ x: 0, y: 0, z: 0, w: 1 }, 1, 0, 0, Math.PI);
  const arcF: Arc = { from: p1, vx: (lx - p1.x) / T1, vy: G * up, vz: (lz - p1.z) / T1, T: T1 };
  return {
    duration: ts + T1 + tail, impact: ts + T1,
    at(t, out) {
      t = clamp(t, 0, ts + T1 + tail);
      out.bend = 0; out.puff = 0;
      if (t < ts) {
        const s = (t / ts) ** 2 * out0;
        out.p.x = from.x + ux * s; out.p.y = from.y + 0.004 * smooth(t / ts); out.p.z = from.z + uz * s;
        out.q.x = flip.x; out.q.y = flip.y; out.q.z = flip.z; out.q.w = flip.w;
        return;
      }
      const tau = t - ts;
      if (tau < T1) {
        arcAt(arcF, tau, out.p);
        qAxis(out.q, 1, 0, 0, Math.PI * (1 - tau / T1));
        out.bend = 0.25 * Math.sin((Math.PI * tau) / T1);
        return;
      }
      const s = tau - T1;
      const travelled = s < ts2 ? vs * s - 0.5 * a * s * s : slide;
      out.p.x = lx + ux * travelled; out.p.z = lz + uz * travelled;
      out.p.y = to.y + (s < tb ? e * vyL * s - 0.5 * G * s * s : 0);
      qAxis(base, 1, 0, 0, 0.07 * Math.exp(-s / 0.06) * Math.cos(TAU * 12 * s));
      out.q.x = base.x; out.q.y = base.y; out.q.z = base.z; out.q.w = base.w;
      out.puff = Math.exp(-s / 0.09);
    },
  };
}

/** In over the rim to a point above the table, hovering at the top of the arc, and back out. */
export function present(enter: V3, hover: V3, exit: V3, q0: Q): Flight {
  const a = arc(enter, hover, hover.y), b = arc(hover, exit, hover.y);
  return {
    duration: a.T + b.T, impact: Infinity,
    at(t, out) {
      t = clamp(t, 0, a.T + b.T);
      out.bend = 0; out.puff = 0;
      if (t < a.T) arcAt(a, t, out.p); else arcAt(b, t - a.T, out.p);
      put(out.q, 1, 0, 0, -0.35 * Math.sin((Math.PI * t) / (a.T + b.T)), q0);
    },
  };
}

const LIFT = 0.34, WINDUP = 0.09;

/** How long `show` takes before it lets go. */
export const showing = (hold: number): number => LIFT + hold + WINDUP;

/**
 * Picked up by hand, turned toward the camera by `face`, held for a moment so that it catches the light, then
 * tossed past the rim. The hand speeds it up before it lets go, a little beyond `hand`.
 */
export function show(from: V3, hand: V3, exit: V3, face: number, hold: number, spin: number): Flight {
  const k0 = WINDUP / 2;
  let a = arc(hand, exit, hand.y + 0.014);
  for (let i = 0; i < 6; i++) { // where it is let go depends on how fast it is then
    const release = { x: hand.x + a.vx * k0, y: hand.y + a.vy * k0, z: hand.z + a.vz * k0 };
    a = arc(release, exit, release.y + 0.014);
  }
  const release = a.from;
  const held = { x: release.x - a.vx * k0, y: release.y - a.vy * k0, z: release.z - a.vz * k0 };
  const flat: Q = { x: 0, y: 0, z: 0, w: 1 }, free = showing(hold);
  return {
    duration: free + a.T, impact: Infinity,
    at(t, out) {
      t = clamp(t, 0, free + a.T);
      out.puff = 0;
      const k = smooth(Math.min(1, t / LIFT)), rest = Math.max(0, t - LIFT), away = Math.max(0, t - free);
      out.p.x = from.x + (held.x - from.x) * k; out.p.y = from.y + (held.y - from.y) * k; out.p.z = from.z + (held.z - from.z) * k;
      const push = Math.max(0, Math.min(t, free) - (free - WINDUP));
      const s = (push * push) / (2 * WINDUP);
      out.p.x += a.vx * s; out.p.y += a.vy * s; out.p.z += a.vz * s;
      if (away > 0) arcAt(a, away, out.p);
      // The far edge leaves the table first; in the hand the piece sways a little.
      const sway = 0.05 * Math.sin(rest * 7) * Math.exp(-away * 6);
      qAxis(flat, 0, 1, 0, sway + spin * away);
      put(out.q, 1, 0, 0, face * k - 0.9 * away, flat);
      out.bend = 0.55 * Math.sin(Math.PI * Math.min(1, t / LIFT)) * Math.exp(-rest * 8) + 0.35 * Math.sin((Math.PI * push) / WINDUP);
    },
  };
}

/** A tile on an air cushion: accelerates, brakes to rest at `to`, then settles onto the felt with a small bounce. */
export function glide(from: V3, to: V3, hover: number): Flight {
  const dx = to.x - from.x, dz = to.z - from.z, d = Math.hypot(dx, dz);
  const a = 4, rise = 0.04, T = d > 0 ? 2 * Math.sqrt(d / a) : 0;
  const tf = Math.sqrt((2 * hover) / G), e = 0.25, tb = (2 * e * G * tf) / G;
  const total = rise + T + tf + tb;
  return {
    duration: total, impact: rise + T + tf,
    at(t, out) {
      t = clamp(t, 0, total);
      out.bend = 0; out.puff = 0; out.q.x = 0; out.q.y = 0; out.q.z = 0; out.q.w = 1;
      let s = 0, y = from.y;
      if (t < rise) y += hover * smooth(t / rise);
      else if (t < rise + T) {
        const m = t - rise;
        s = m < T / 2 ? 0.5 * a * m * m : d - 0.5 * a * (T - m) * (T - m);
        y += hover;
      } else {
        s = d;
        const m = t - rise - T;
        if (m < tf) y += hover - 0.5 * G * m * m;
        else { const q = m - tf; y = to.y + e * G * tf * q - 0.5 * G * q * q; out.puff = Math.exp(-q / 0.05); }
      }
      out.p.x = from.x + (d ? (dx / d) * s : 0); out.p.z = from.z + (d ? (dz / d) * s : 0); out.p.y = y;
    },
  };
}

/** The tiny damped compression of a stack as a chip lands on it, `dt` seconds after the touch. */
export const squish = (dt: number): number => (dt < 0 ? 0 : 0.0007 * Math.exp(-dt / 0.05) * Math.cos(TAU * 16 * dt));
