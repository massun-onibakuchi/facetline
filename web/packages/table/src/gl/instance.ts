import type { InstancedMesh } from "three";
import type { Q } from "../math.ts";

/** Writes translation and rotation of instance `k` straight into the matrix buffer, without allocating. */
export function compose(mesh: InstancedMesh, k: number, x: number, y: number, z: number, q: Q): void {
  const a = mesh.instanceMatrix.array as Float32Array, o = k * 16;
  const xx = q.x * q.x, yy = q.y * q.y, zz = q.z * q.z, xy = q.x * q.y, xz = q.x * q.z, yz = q.y * q.z, wx = q.w * q.x, wy = q.w * q.y, wz = q.w * q.z;
  a[o] = 1 - 2 * (yy + zz); a[o + 1] = 2 * (xy + wz); a[o + 2] = 2 * (xz - wy); a[o + 3] = 0;
  a[o + 4] = 2 * (xy - wz); a[o + 5] = 1 - 2 * (xx + zz); a[o + 6] = 2 * (yz + wx); a[o + 7] = 0;
  a[o + 8] = 2 * (xz + wy); a[o + 9] = 2 * (yz - wx); a[o + 10] = 1 - 2 * (xx + yy); a[o + 11] = 0;
  a[o + 12] = x; a[o + 13] = y; a[o + 14] = z; a[o + 15] = 1;
}
