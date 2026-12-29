export interface V3 { x: number; y: number; z: number }
export interface Q { x: number; y: number; z: number; w: number }

/** Where one drawn object is and how it lies; mutated in place by the motion samplers. */
export interface Pose {
  p: V3;
  q: Q;
  /** 0..1 flex of a card slab, bent across its depth. */
  bend: number;
  /** Extra contact-shadow strength right after a slap, 0..1. */
  puff: number;
}

export const newPose = (): Pose => ({ p: { x: 0, y: 0, z: 0 }, q: { x: 0, y: 0, z: 0, w: 1 }, bend: 0, puff: 0 });

export function qAxis(out: Q, ax: number, ay: number, az: number, angle: number): Q {
  const s = Math.sin(angle / 2);
  out.x = ax * s; out.y = ay * s; out.z = az * s; out.w = Math.cos(angle / 2);
  return out;
}

/** out = a * b (apply b first). `out` may alias either input. */
export function qMul(out: Q, a: Q, b: Q): Q {
  const x = a.w * b.x + a.x * b.w + a.y * b.z - a.z * b.y;
  const y = a.w * b.y - a.x * b.z + a.y * b.w + a.z * b.x;
  const z = a.w * b.z + a.x * b.y - a.y * b.x + a.z * b.w;
  const w = a.w * b.w - a.x * b.x - a.y * b.y - a.z * b.z;
  out.x = x; out.y = y; out.z = z; out.w = w;
  return out;
}

export const smooth = (t: number): number => (t <= 0 ? 0 : t >= 1 ? 1 : t * t * (3 - 2 * t));
export const clamp = (v: number, lo: number, hi: number): number => (v < lo ? lo : v > hi ? hi : v);
