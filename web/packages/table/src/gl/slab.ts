import { BufferAttribute, BufferGeometry } from "three";

/**
 * A flat slab (card, tile) with chamfered corners. Groups: 0 the top face, 1 the bottom face, 2 the edge.
 * With `bend`, a morph target flexes it across its depth: the far edge rises by `bend` metres.
 * Faces are uv-mapped 0..1 so that a flip about the x axis reads upright on both.
 */
export function slabGeometry(w: number, d: number, t: number, nx: number, nz: number, c: number, bend = 0): BufferGeometry {
  const axis = (len: number, n: number): number[] => [-len / 2, ...Array.from({ length: n + 1 }, (_, i) => -len / 2 + c + ((len - 2 * c) * i) / n), len / 2];
  const xs = axis(w, nx), zs = axis(d, nz);
  const X = xs.length, Z = zs.length, N = X * Z;
  const perimeter: [number, number][] = [];
  for (let i = 0; i < X; i++) perimeter.push([i, 0]);
  for (let j = 1; j < Z; j++) perimeter.push([X - 1, j]);
  for (let i = X - 2; i >= 0; i--) perimeter.push([i, Z - 1]);
  for (let j = Z - 2; j >= 1; j--) perimeter.push([0, j]);
  const P = perimeter.length;

  const pos = new Float32Array((2 * N + 2 * P) * 3), nor = new Float32Array(pos.length), uv = new Float32Array((2 * N + 2 * P) * 2);
  const at = (i: number, j: number): [number, number] => {
    let x = xs[i]!, z = zs[j]!;
    const cx = i === 0 || i === X - 1, cz = j === 0 || j === Z - 1;
    if (cx && cz) { x -= Math.sign(x) * c * 0.71; z -= Math.sign(z) * c * 0.71; }
    return [x, z];
  };
  const put = (k: number, x: number, y: number, z: number, nx_: number, ny: number, nz_: number, u: number, v: number): void => {
    pos.set([x, y, z], k * 3); nor.set([nx_, ny, nz_], k * 3); uv.set([u, v], k * 2);
  };
  for (let j = 0; j < Z; j++) for (let i = 0; i < X; i++) {
    const [x, z] = at(i, j), u = (xs[i]! + w / 2) / w;
    put(j * X + i, x, t / 2, z, 0, 1, 0, u, (d / 2 - zs[j]!) / d);
    put(N + j * X + i, x, -t / 2, z, 0, -1, 0, u, (zs[j]! + d / 2) / d);
  }
  perimeter.forEach(([i, j], k) => {
    const [x, z] = at(i, j), nxv = i === 0 ? -1 : i === X - 1 ? 1 : 0, nzv = j === 0 ? -1 : j === Z - 1 ? 1 : 0, l = Math.hypot(nxv, nzv);
    put(2 * N + k, x, t / 2, z, nxv / l, 0, nzv / l, 0, 0);
    put(2 * N + P + k, x, -t / 2, z, nxv / l, 0, nzv / l, 0, 0);
  });

  const top: number[] = [], bottom: number[] = [], side: number[] = [];
  for (let j = 0; j < Z - 1; j++) for (let i = 0; i < X - 1; i++) {
    const a = j * X + i, b = a + 1, cc = a + X + 1, dd = a + X;
    top.push(a, dd, cc, a, cc, b);
    bottom.push(N + a, N + cc, N + dd, N + a, N + b, N + cc);
  }
  for (let k = 0; k < P; k++) {
    const k1 = (k + 1) % P, ta = 2 * N + k, tb = 2 * N + k1, ba = 2 * N + P + k, bb = 2 * N + P + k1;
    side.push(ta, tb, bb, ta, bb, ba);
  }
  const g = new BufferGeometry();
  g.setAttribute("position", new BufferAttribute(pos, 3));
  g.setAttribute("normal", new BufferAttribute(nor, 3));
  g.setAttribute("uv", new BufferAttribute(uv, 2));
  g.setIndex([...top, ...bottom, ...side]);
  g.addGroup(0, top.length, 0); g.addGroup(top.length, bottom.length, 1); g.addGroup(top.length + bottom.length, side.length, 2);

  if (bend) {
    const bent = g.clone();
    const p = bent.getAttribute("position") as BufferAttribute;
    for (let k = 0; k < p.count; k++) { const s = (d / 2 - p.getZ(k)) / d; p.setY(k, p.getY(k) + bend * s * s); }
    bent.computeVertexNormals();
    g.morphAttributes.position = [bent.getAttribute("position") as BufferAttribute];
    g.morphAttributes.normal = [bent.getAttribute("normal") as BufferAttribute];
    bent.dispose();
  }
  return g;
}
