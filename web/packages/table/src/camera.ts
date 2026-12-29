import { FELT, RIM, tableBounds } from "./layout.ts";
import type { V3 } from "./math.ts";

/** A camera as the table thinks of it: where it looks, from which side and how far. Field of view is fixed. */
export interface CameraPose {
  tx: number; ty: number; tz: number;
  /** Radians about the vertical; 0 looks straight along the table's depth from the near edge. */
  yaw: number;
  /** Radians off the table normal. */
  polar: number;
  dist: number;
  /** Vertical field of view, radians. Close shots use a longer lens. */
  fov: number;
}

export const VFOV = (35 * Math.PI) / 180;
const CONTRACT_POLAR = (38 * Math.PI) / 180;
const tanOf = (fov: number): number => Math.tan(fov / 2);
const PHONE_POLAR = (20 * Math.PI) / 180;
/** Phones: a longer lens flattens the table's perspective so that the middle rows keep their width. */
const PHONE_FOV = (27 * Math.PI) / 180;

interface Axes { right: V3; up: V3; fwd: V3 }

function axes(yaw: number, polar: number): Axes {
  const sp = Math.sin(polar), cp = Math.cos(polar), sy = Math.sin(yaw), cy = Math.cos(yaw);
  const fwd = { x: -sp * sy, y: -cp, z: -sp * cy };
  const right = { x: cy, y: 0, z: -sy };
  const up = { x: right.y * fwd.z - right.z * fwd.y, y: right.z * fwd.x - right.x * fwd.z, z: right.x * fwd.y - right.y * fwd.x };
  return { right, up, fwd };
}

const dot = (a: V3, b: V3): number => a.x * b.x + a.y * b.y + a.z * b.z;

export function position(p: CameraPose): V3 {
  const { fwd } = axes(p.yaw, p.polar);
  return { x: p.tx - fwd.x * p.dist, y: p.ty - fwd.y * p.dist, z: p.tz - fwd.z * p.dist };
}

/** Normalised device coordinates of `pt` and its depth along the view axis. */
export function project(p: CameraPose, aspect: number, pt: V3): { x: number; y: number; depth: number } {
  const a = axes(p.yaw, p.polar);
  const TAN = tanOf(p.fov), c = position(p);
  const rel = { x: pt.x - c.x, y: pt.y - c.y, z: pt.z - c.z };
  const depth = dot(rel, a.fwd);
  return { x: dot(rel, a.right) / (depth * TAN * aspect), y: dot(rel, a.up) / (depth * TAN), depth };
}

export function inFrame(p: CameraPose, aspect: number, pts: V3[], margin: number): boolean {
  return pts.every((pt) => {
    const n = project(p, aspect, pt);
    return n.depth > 0 && Math.abs(n.x) <= 1 - margin + 1e-9 && Math.abs(n.y) <= 1 - margin + 1e-9;
  });
}

/** The nearest pose with the given orientation that keeps every point inside the frame, centred on their extent. */
export function fit(pts: V3[], yaw: number, polar: number, aspect: number, margin: number, fov = VFOV): CameraPose {
  const a = axes(yaw, polar), TAN = tanOf(fov);
  const k = 1 - margin;
  const R = pts.map((p) => dot(p, a.right)), U = pts.map((p) => dot(p, a.up)), F = pts.map((p) => dot(p, a.fwd));
  const span = (cf: number): { r: number; u: number } | null => {
    let rl = -Infinity, rh = Infinity, ul = -Infinity, uh = Infinity;
    for (let i = 0; i < pts.length; i++) {
      const z = F[i]! - cf;
      rl = Math.max(rl, R[i]! - k * TAN * aspect * z); rh = Math.min(rh, R[i]! + k * TAN * aspect * z);
      ul = Math.max(ul, U[i]! - k * TAN * z); uh = Math.min(uh, U[i]! + k * TAN * z);
    }
    return rl <= rh && ul <= uh ? { r: (rl + rh) / 2, u: (ul + uh) / 2 } : null;
  };
  const fmin = Math.min(...F);
  let near = fmin - 1e-6, far = fmin - 50;
  for (let i = 0; i < 48; i++) {
    const mid = (near + far) / 2;
    if (span(mid)) far = mid; else near = mid;
  }
  const s = span(far)!;
  const mean = F.reduce((x, y) => x + y, 0) / F.length;
  const dist = mean - far;
  const f = far + dist;
  return {
    tx: a.right.x * s.r + a.up.x * s.u + a.fwd.x * f, ty: a.right.y * s.r + a.up.y * s.u + a.fwd.y * f, tz: a.right.z * s.r + a.up.z * s.u + a.fwd.z * f,
    yaw, polar, dist, fov,
  };
}

/** A pose that looks along (yaw, polar) from `dist` with `pt` appearing at screen position `ndc`. */
export function place(pt: V3, ndc: { x: number; y: number }, yaw: number, polar: number, dist: number, aspect: number, fov = VFOV): CameraPose {
  const a = axes(yaw, polar), TAN = tanOf(fov);
  const sx = ndc.x * TAN * aspect * dist, sy = ndc.y * TAN * dist;
  return {
    tx: pt.x - a.right.x * sx - a.up.x * sy, ty: pt.y - a.right.y * sx - a.up.y * sy, tz: pt.z - a.right.z * sx - a.up.z * sy,
    yaw, polar, dist, fov,
  };
}

/** The view every shot returns to: the whole table, 38 degrees off its normal, a small margin all round. */
export const CONTRACT_MARGIN = 0.025;
/** Phones (taller than wide) look down more steeply and let the rim run off the sides, so that cards get the width. */
export const contractBounds = (aspect: number): V3[] => tableBounds(aspect < 1.1);
export const contractMargin = (aspect: number): number => (aspect < 1.1 ? 0.004 : CONTRACT_MARGIN);
export const contractPose = (aspect: number): CameraPose =>
  aspect < 1.1 ? fit(contractBounds(aspect), 0, PHONE_POLAR, aspect, contractMargin(aspect), PHONE_FOV) : fit(contractBounds(aspect), 0, CONTRACT_POLAR, aspect, CONTRACT_MARGIN);

/** How far beyond the rim things sent to a seat must travel to be out of the frame, whatever its shape. */
export function exitReach(pose: CameraPose, aspect: number, exit: (reach: number) => V3): number {
  let reach = 0.45;
  for (; reach < 3; reach += 0.1) {
    const n = project(pose, aspect, exit(reach));
    if (Math.abs(n.y) > 1.15 || Math.abs(n.x) > 1.15) break;
  }
  return reach;
}

/**
 * Looks higher when the front of the table fills too much of the frame: the lowest edge of the apron is brought up
 * to the bottom of the frame, leaving at most `share` of its height below the rim.
 */
export function trimVoid(p: CameraPose, aspect: number, share = 0.07): CameraPose {
  const a = axes(p.yaw, p.polar), TAN = tanOf(p.fov);
  const rim = project(p, aspect, { x: 0, y: 0, z: FELT.z1 + RIM.w });
  const floor = -1 + 2 * share;
  if (rim.y <= floor) return p;
  const k = (rim.y - floor) * p.dist * TAN;
  return { ...p, tx: p.tx + a.up.x * k, ty: p.ty + a.up.y * k, tz: p.tz + a.up.z * k };
}

/** Moves the pose back along its sight line until all points are inside the frame. */
export function keepInFrame(p: CameraPose, aspect: number, pts: V3[], margin: number): CameraPose {
  let out = p;
  for (let i = 0; i < 24 && !inFrame(out, aspect, pts, margin); i++) out = { ...out, dist: out.dist * 1.06 };
  return out;
}
