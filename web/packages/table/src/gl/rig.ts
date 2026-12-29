import type { PerspectiveCamera } from "three";
import { type CameraPose, position } from "../camera.ts";

const KEYS = ["tx", "ty", "tz", "yaw", "polar", "dist", "fov"] as const;
const STEP = 1 / 120;

/** The camera as a critically damped spring toward a goal pose: it never overshoots and never cuts. */
export class Rig {
  pose: CameraPose;
  goal: CameraPose;
  /** Spring stiffness, 1/s. */
  omega = 6;
  private vel: Record<(typeof KEYS)[number], number> = { tx: 0, ty: 0, tz: 0, yaw: 0, polar: 0, dist: 0, fov: 0 };
  private acc = 0;

  constructor(pose: CameraPose) { this.pose = { ...pose }; this.goal = { ...pose }; }

  jump(pose: CameraPose): void {
    this.pose = { ...pose }; this.goal = { ...pose };
    for (const k of KEYS) this.vel[k] = 0;
  }

  update(dt: number): void {
    this.acc += dt;
    while (this.acc >= STEP) {
      this.acc -= STEP;
      const e = Math.exp(-this.omega * STEP);
      for (const k of KEYS) {
        const d = this.pose[k] - this.goal[k], tmp = (this.vel[k] + this.omega * d) * STEP;
        this.pose[k] = this.goal[k] + (d + tmp) * e;
        this.vel[k] = (this.vel[k] - this.omega * tmp) * e;
      }
    }
  }

  get settled(): boolean {
    return KEYS.every((k) => Math.abs(this.pose[k] - this.goal[k]) < (k === "yaw" || k === "polar" || k === "fov" ? 1e-4 : 1e-5) && Math.abs(this.vel[k]) < 1e-3);
  }

  apply(camera: PerspectiveCamera, aspect: number): void {
    const p = position(this.pose);
    camera.aspect = aspect;
    camera.fov = (this.pose.fov * 180) / Math.PI;
    camera.position.set(p.x, p.y, p.z);
    camera.up.set(0, 1, 0);
    camera.lookAt(this.pose.tx, this.pose.ty, this.pose.tz);
    camera.updateProjectionMatrix();
    camera.updateMatrixWorld();
  }
}
