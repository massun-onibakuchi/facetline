import { CanvasTexture, DynamicDrawUsage, Group, InstancedMesh, Matrix4, MeshBasicMaterial, PlaneGeometry, Quaternion, Vector3, Color } from "three";
import { blobCanvas } from "./canvases.ts";

const CAP = 48;

/** Soft contact shadows on the felt: one instanced mesh for rectangles, one for rounds. Strength rides in the instance colour. */
export class Shadows {
  readonly group = new Group();
  private geometry = new PlaneGeometry(1, 1).rotateX(-Math.PI / 2);
  private parts: { mesh: InstancedMesh; tex: CanvasTexture; mat: MeshBasicMaterial; n: number }[];
  private m = new Matrix4();
  private c = new Color();
  private v = new Vector3();
  private sc = new Vector3();
  private q = new Quaternion();

  constructor() {
    this.parts = [false, true].map((round) => {
      const tex = new CanvasTexture(blobCanvas(round));
      const mat = new MeshBasicMaterial({ map: tex, color: 0x000000, transparent: true, depthWrite: false });
      mat.onBeforeCompile = (s) => { s.fragmentShader = s.fragmentShader.replace("#include <color_fragment>", "diffuseColor.a *= vColor.r;"); };
      const mesh = new InstancedMesh(this.geometry, mat, CAP);
      mesh.instanceMatrix.setUsage(DynamicDrawUsage); mesh.frustumCulled = false; mesh.renderOrder = 1; mesh.count = 0;
      mesh.setColorAt(0, this.c.setScalar(1));
      this.group.add(mesh);
      return { mesh, tex, mat, n: 0 };
    });
  }

  begin(): void { for (const p of this.parts) p.n = 0; }

  private put(i: number, x: number, z: number, w: number, d: number, alpha: number): void {
    const p = this.parts[i]!;
    if (p.n >= CAP) return;
    this.m.compose(this.v.set(x, 0.0006, z), this.q, this.sc.set(w, 1, d));
    p.mesh.setMatrixAt(p.n, this.m); p.mesh.setColorAt(p.n, this.c.setScalar(alpha)); p.n++;
  }

  /** A shadow under a card or tile; `alpha` falls and `grow` rises as it is lifted. */
  rect(x: number, z: number, w: number, d: number, alpha: number): void { this.put(0, x, z, w * 1.5, d * 1.5, alpha); }
  round(x: number, z: number, r: number, alpha: number): void { this.put(1, x, z, r * 3.4, r * 3.4, alpha); }

  end(): void {
    for (const p of this.parts) {
      p.mesh.count = p.n; p.mesh.instanceMatrix.needsUpdate = true;
      if (p.mesh.instanceColor) p.mesh.instanceColor.needsUpdate = true;
    }
  }

  dispose(): void {
    this.geometry.dispose();
    for (const p of this.parts) { p.tex.dispose(); p.mat.dispose(); p.mesh.dispose(); }
  }
}
