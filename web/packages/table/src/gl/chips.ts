import {
  BoxGeometry, BufferAttribute, BufferGeometry, CylinderGeometry, DynamicDrawUsage, Group, InstancedMesh, LatheGeometry, MeshLambertMaterial, MeshStandardMaterial, Vector2,
} from "three";
import { mergeGeometries } from "three/addons/utils/BufferGeometryUtils.js";
import { facets } from "../gems.ts";
import { CHIP_H, CHIP_R, chipRest } from "../layout.ts";
import type { Q, V3 } from "../math.ts";
import type { Palette } from "../palette.ts";
import { hex, lum, mix, rgb } from "../art/util.ts";
import { compose } from "./instance.ts";

const CAP = 48;
const R = CHIP_R, h = CHIP_H / 2;
/** The enamel field lies a little below the rim of the metal ring. */
const FIELD = h - 0.0005;
const RING_TOP = FIELD + 0.0012;

export interface FlyingChip { color: number; p: V3; q: Q }

const paint = (g: BufferGeometry, f: (x: number, y: number, z: number) => number): BufferGeometry => {
  const p = g.getAttribute("position") as BufferAttribute, c = new Float32Array(p.count * 3);
  for (let i = 0; i < p.count; i++) c.fill(f(p.getX(i), p.getY(i), p.getZ(i)), i * 3, i * 3 + 3);
  g.setAttribute("color", new BufferAttribute(c, 3));
  return g;
};

/** The chip's enamel body: side wall and both recessed fields, the fields painted deeper than the wall. */
function bodyGeometry(): BufferGeometry {
  const b = 0.0007;
  const pts: [number, number][] = [[0, -FIELD], [R - b, -FIELD], [R, -FIELD + b], [R, FIELD - b], [R - b, FIELD], [0, FIELD]];
  const g = new LatheGeometry(pts.map(([r, y]) => new Vector2(r, y)), 48);
  return paint(g, (x, y, z) => (Math.hypot(x, z) < R * 0.72 && Math.abs(y) > FIELD - 1e-5 ? 0.6 : 1));
}

/** A bevelled metal ring with engraved ticks, on both faces. */
function ringGeometry(): BufferGeometry {
  const prof: [number, number][] = [[R - 0.0001, FIELD - 0.0003], [R * 0.985, RING_TOP - 0.0004], [R * 0.95, RING_TOP], [R * 0.77, RING_TOP], [R * 0.735, FIELD + 0.0008], [R * 0.70, FIELD - 0.0001]];
  const lathe = paint(new LatheGeometry(prof.map(([r, y]) => new Vector2(r, y)), 48), () => 1);
  const parts: BufferGeometry[] = [lathe];
  for (let i = 0; i < 24; i++) {
    const t = paint(new BoxGeometry(0.0006, 0.0004, 0.0026), () => 0.3), a = (i * Math.PI * 2) / 24;
    t.rotateY(-a); t.translate(Math.cos(a) * R * 0.855, RING_TOP + 0.0001, Math.sin(a) * R * 0.855);
    parts.push(t);
  }
  const top = mergeGeometries(parts)!;
  parts.forEach((p) => p.dispose());
  const under = top.clone().rotateX(Math.PI);
  const both = mergeGeometries([top, under])!;
  top.dispose(); under.dispose();
  return both;
}

function insertGeometry(): BufferGeometry {
  const parts = Array.from({ length: 8 }, (_, i) => new CylinderGeometry(R + 0.00012, R + 0.00012, CHIP_H * 0.55, 3, 1, true, (i * Math.PI) / 4, 0.2));
  const g = mergeGeometries(parts)!;
  parts.forEach((p) => p.dispose());
  return g;
}

/** A raised faceted gem in the middle of both faces, flat shaded: about 45% of the chip's diameter. */
function gemGeometry(color: number): BufferGeometry {
  const r = R * 0.45, base = FIELD - 0.0001, rise = color === 5 ? 0.0016 : 0.0024;
  const pos: number[] = [];
  for (const side of [1, -1]) for (const t of facets(color)) {
    const v = [0, 3, 6].map((o) => [t[o]! * r, side * (base + t[o + 2]! * rise), t[o + 1]! * r]);
    const [a, b, c] = v as [number[], number[], number[]];
    const ny = (b[2]! - a[2]!) * (c[0]! - a[0]!) - (b[0]! - a[0]!) * (c[2]! - a[2]!);
    const flip = ny * side < 0;
    pos.push(...a, ...(flip ? c : b), ...(flip ? b : c));
  }
  const g = new BufferGeometry();
  g.setAttribute("position", new BufferAttribute(new Float32Array(pos), 3));
  g.computeVertexNormals();
  return g;
}

/** Enamel wall, deep tone of the field, metal of the ring and the stone itself, per colour. */
function tones(c: number, gem: string): { wall: string; metal: string; stone: string } {
  const g = rgb(gem);
  if (c === 0) return { wall: "#7a869c", metal: "#d9dde6", stone: "#f6f9ff" };
  if (c === 5) return { wall: hex(lum(g, 0.7)), metal: "#e3ab3a", stone: "#ffd46a" };
  return { wall: hex(lum(g, c === 4 ? 1.1 : 0.78)), metal: hex(lum(mix(g, [176, 180, 190], 0.5), 0.78)), stone: hex(mix(g, [255, 255, 255], c === 4 ? 0.16 : 0.2)) };
}

/**
 * Every chip of the table as instances: per colour an enamel body, a metal ring and a gem; one shared set of ivory
 * edge inserts. Rewritten wholesale on each frame that something moves; at most about a hundred chips.
 */
export class Chips {
  readonly group = new Group();
  private parts: InstancedMesh[][] = [];
  private inserts: InstancedMesh;
  private geos: BufferGeometry[] = [];
  private mats: (MeshLambertMaterial | MeshStandardMaterial)[] = [];

  constructor(p: Palette) {
    const body = bodyGeometry(), ring = ringGeometry(), insert = insertGeometry();
    this.geos.push(body, ring, insert);
    const ivory = new MeshLambertMaterial({ color: p.ivory });
    this.mats.push(ivory);
    this.inserts = new InstancedMesh(insert, ivory, CAP * 6);
    this.inserts.instanceMatrix.setUsage(DynamicDrawUsage);
    for (let c = 0; c < 6; c++) {
      const t = tones(c, p.gem[c]!), gg = gemGeometry(c);
      this.geos.push(gg);
      const enamel = new MeshStandardMaterial({ color: t.wall, roughness: 0.34, metalness: 0.05, vertexColors: true });
      const metal = new MeshStandardMaterial({ color: t.metal, roughness: 0.26, metalness: 1, vertexColors: true });
      const stone = new MeshStandardMaterial({ color: t.stone, roughness: 0.05, metalness: 0.2 });
      this.mats.push(enamel, metal, stone);
      const meshes = [new InstancedMesh(body, enamel, CAP), new InstancedMesh(ring, metal, CAP), new InstancedMesh(gg, stone, CAP)];
      for (const m of meshes) { m.instanceMatrix.setUsage(DynamicDrawUsage); m.frustumCulled = false; m.count = 0; m.receiveShadow = true; }
      meshes[0]!.castShadow = true;
      this.parts.push(meshes);
      this.group.add(...meshes);
    }
    this.inserts.frustumCulled = false; this.inserts.receiveShadow = true;
    this.group.add(this.inserts);
  }

  /** `squish[c]` is how far the top of colour c's stack is pressed down at this moment. */
  frame(bank: readonly number[], squish: readonly number[], flying: readonly FlyingChip[]): void {
    const n = [0, 0, 0, 0, 0, 0];
    let ins = 0;
    const put = (c: number, x: number, y: number, z: number, q: Q): void => {
      const k = n[c]!;
      if (k >= CAP) return;
      for (const m of this.parts[c]!) compose(m, k, x, y, z, q);
      if (ins < CAP * 6) compose(this.inserts, ins++, x, y, z, q);
      n[c] = k + 1;
    };
    const q: Q = { x: 0, y: 0, z: 0, w: 1 };
    for (let c = 0; c < 6; c++) {
      const count = bank[c]!;
      for (let i = 0; i < count; i++) {
        const r = chipRest(c, i);
        q.y = Math.sin(r.yaw / 2); q.w = Math.cos(r.yaw / 2);
        put(c, r.x, r.y - squish[c]! * ((i + 1) / count), r.z, q);
      }
    }
    for (const f of flying) put(f.color, f.p.x, f.p.y, f.p.z, f.q);
    for (let c = 0; c < 6; c++) for (const m of this.parts[c]!) { m.count = n[c]!; m.instanceMatrix.needsUpdate = true; }
    this.inserts.count = ins; this.inserts.instanceMatrix.needsUpdate = true;
  }

  dispose(): void {
    for (const g of this.geos) g.dispose();
    for (const m of this.mats) m.dispose();
    for (const m of [...this.parts.flat(), this.inserts]) m.dispose();
  }
}
