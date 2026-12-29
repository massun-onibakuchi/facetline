import { CanvasTexture, DoubleSide, Group, Mesh, MeshBasicMaterial, PlaneGeometry, SRGBColorSpace, Shape, ShapeGeometry, type BufferGeometry } from "three";
import { paintPlate } from "../art/face.ts";
import { canvas } from "../art/util.ts";
import { CARD_D, CARD_W, CHIP_R, NOBLE, BANK_Z, stackPos } from "../layout.ts";
import type { Palette } from "../palette.ts";

/** Count plates lean back this much at least, and no more than this away from where the camera rests. */
const LEAN = (25 * Math.PI) / 180, AVERT = (27 * Math.PI) / 180;
const PLATE = { w: 0.038, h: 0.0266 };

function ring(w: number, d: number, round: boolean, thick: number): BufferGeometry {
  const hw = w / 2, hd = d / 2, r = round ? hw : 0.004;
  const outline = (s: Shape, a: number, b: number, rr: number): void => {
    s.moveTo(-a + rr, -b); s.lineTo(a - rr, -b); s.quadraticCurveTo(a, -b, a, -b + rr); s.lineTo(a, b - rr); s.quadraticCurveTo(a, b, a - rr, b);
    s.lineTo(-a + rr, b); s.quadraticCurveTo(-a, b, -a, b - rr); s.lineTo(-a, -b + rr); s.quadraticCurveTo(-a, -b, -a + rr, -b);
  };
  const shape = new Shape(); outline(shape, hw, hd, r);
  const hole = new Shape(); outline(hole, hw - thick, hd - thick, Math.max(0.001, r - thick));
  shape.holes.push(hole);
  return new ShapeGeometry(shape, round ? 24 : 4).rotateX(-Math.PI / 2);
}

export type Mark = { kind: "card"; x: number; z: number } | { kind: "noble"; x: number; z: number } | { kind: "stack"; color: number };

/**
 * What is printed on the table around the pieces: the upright count plate of each bank stack, the thin frames that
 * mark what the last step changed, and the ring that follows keyboard focus.
 */
export class Marks {
  readonly group = new Group();
  private geos = { card: ring(CARD_W + 0.008, CARD_D + 0.008, false, 0.0012), noble: ring(NOBLE + 0.008, NOBLE + 0.008, false, 0.0012), stack: ring(CHIP_R * 2 + 0.008, CHIP_R * 2 + 0.008, true, 0.0012) };
  private plates: { mesh: Mesh; tex: CanvasTexture; canvas: HTMLCanvasElement; shown: number }[] = [];
  private frames: Mesh[] = [];
  private changed: MeshBasicMaterial;
  private focused: MeshBasicMaterial;
  private focusMesh: Mesh | null = null;
  private plateGeo = new PlaneGeometry(PLATE.w, PLATE.h);
  private p: Palette;

  constructor(p: Palette) {
    this.p = p;
    this.changed = new MeshBasicMaterial({ color: p.primary, transparent: true, opacity: 0.75, depthWrite: false, side: DoubleSide });
    this.focused = new MeshBasicMaterial({ color: p.text, transparent: true, opacity: 0.95, depthWrite: false, side: DoubleSide });
    // Parked under the felt, where nothing sees it: it makes the renderer link the frame shader with the first frame
    // instead of stalling the page the first time a step marks something.
    const parked = new Mesh(this.geos.card, this.changed);
    parked.position.y = -0.03;
    this.group.add(parked);
    for (let c = 0; c < 6; c++) {
      const cv = canvas(160, 112), tex = new CanvasTexture(cv);
      tex.colorSpace = SRGBColorSpace; tex.anisotropy = 4;
      const mesh = new Mesh(this.plateGeo, new MeshBasicMaterial({ map: tex, transparent: true, toneMapped: false }));
      mesh.renderOrder = 2;
      this.group.add(mesh);
      this.plates.push({ mesh, tex, canvas: cv, shown: -1 });
    }
    this.lean(0);
  }

  /** Turns the plates toward a camera that rests `polar` radians off the table's normal. */
  lean(polar: number): void {
    const back = Math.max(LEAN, Math.PI / 2 - polar - AVERT);
    this.plates.forEach(({ mesh }, c) => {
      mesh.position.set(stackPos(c).x, (PLATE.h / 2) * Math.cos(back) - 0.0006, BANK_Z + CHIP_R + 0.017);
      mesh.rotation.x = -back;
    });
  }

  /** Repaints a plate when its count changed. */
  count(color: number, n: number): void {
    const pl = this.plates[color]!;
    if (pl.shown === n) return;
    pl.shown = n;
    paintPlate(pl.canvas.getContext("2d")!, this.p, color, n);
    pl.tex.needsUpdate = true;
  }

  private place(m: Mark, mat: MeshBasicMaterial): Mesh {
    const x = m.kind === "stack" ? stackPos(m.color).x : m.x, z = m.kind === "stack" ? BANK_Z : m.z;
    const mesh = new Mesh(this.geos[m.kind], mat);
    mesh.position.set(x, 0.0011, z); mesh.renderOrder = 3;
    return mesh;
  }

  /** The frames around what the last step changed. */
  setChanged(marks: Mark[]): void {
    for (const f of this.frames) this.group.remove(f);
    this.frames = marks.map((m) => this.place(m, this.changed));
    for (const f of this.frames) this.group.add(f);
  }

  setFocus(m: Mark | null): void {
    if (this.focusMesh) this.group.remove(this.focusMesh);
    this.focusMesh = m ? this.place(m, this.focused) : null;
    if (this.focusMesh) { this.focusMesh.position.y = 0.0014; this.group.add(this.focusMesh); }
  }

  dispose(): void {
    for (const g of Object.values(this.geos)) g.dispose();
    this.plateGeo.dispose(); this.changed.dispose(); this.focused.dispose();
    for (const pl of this.plates) { pl.tex.dispose(); (pl.mesh.material as MeshBasicMaterial).dispose(); }
  }
}
