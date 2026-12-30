import { BufferGeometry, CanvasTexture, Mesh, MeshLambertMaterial, SRGBColorSpace, type Material, type Texture } from "three";
import type { Art, Surface } from "../art/shop.ts";
import { CARD_D, CARD_T, CARD_W, DECK_LAYER, NOBLE, NOBLE_T } from "../layout.ts";
import type { Pose } from "../math.ts";
import type { Palette } from "../palette.ts";
import { slabGeometry } from "./slab.ts";

/** Geometry, materials and textures shared by every card and noble tile of a table. */
export class Slabs {
  readonly card = slabGeometry(CARD_W, CARD_D, CARD_T, 8, 4, 0.0026, 0.014);
  // Nobles carry the card's flex morph too, so that they share its shader programs.
  readonly noble = slabGeometry(NOBLE, NOBLE, NOBLE_T, 3, 3, 0.003, 0.0005);
  readonly layer = slabGeometry(CARD_W, CARD_D, DECK_LAYER * 0.96, 1, 1, 0.0026);
  readonly edge: MeshLambertMaterial;
  readonly gold: MeshLambertMaterial;
  private faces = new Map<string, MeshLambertMaterial>();
  private textures = new Map<Surface, CanvasTexture>();
  private maxAniso: number;
  private unwatch: () => void;

  private art: Art;

  constructor(art: Art, p: Palette, maxAniso: number) {
    this.art = art; this.maxAniso = maxAniso;
    this.edge = new MeshLambertMaterial({ color: p.ivory });
    this.gold = new MeshLambertMaterial({ color: "#d3a84c" });
    this.unwatch = art.watch((s) => { const t = this.textures.get(s); if (t) t.needsUpdate = true; });
  }

  private texture(s: Surface): Texture {
    let t = this.textures.get(s);
    if (!t) {
      t = new CanvasTexture(s.canvas);
      t.colorSpace = SRGBColorSpace; t.anisotropy = this.maxAniso;
      this.textures.set(s, t);
    }
    return t;
  }

  private material(key: string, s: Surface): MeshLambertMaterial {
    let m = this.faces.get(key);
    if (!m) { m = new MeshLambertMaterial({ map: this.texture(s) }); this.faces.set(key, m); }
    return m;
  }

  private used = new Map<number, number>();
  private tick = 0;

  /** Marks card `id` as on show now. Faces nobody has shown for a while are released from the GPU. */
  touch(id: number): void { this.used.set(id, ++this.tick); }

  face = (id: number): Material => {
    this.touch(id);
    if (this.used.size > 40) this.trim();
    return this.material(`c${id}`, this.art.card(id));
  };

  private trim(): void {
    const stale = [...this.used].sort((a, b) => a[1] - b[1]).slice(0, this.used.size - 32);
    for (const [id] of stale) {
      const m = this.faces.get(`c${id}`), s = this.art.card(id);
      this.used.delete(id);
      if (!m) continue;
      this.faces.delete(`c${id}`);
      this.textures.get(s)?.dispose(); this.textures.delete(s);
      m.dispose();
    }
  }

  back = (tier: number): Material => this.material(`b${tier}`, this.art.back(tier));
  noblePortrait = (id: number): Material => this.material(`n${id}`, this.art.noble(id));

  dispose(): void {
    this.unwatch();
    for (const g of [this.card, this.noble, this.layer]) g.dispose();
    for (const m of [this.edge, this.gold, ...this.faces.values()]) m.dispose();
    for (const t of this.textures.values()) t.dispose();
  }
}

/** One card as a mesh: front, back and edge materials, with a flex morph. */
export class CardMesh {
  readonly mesh: Mesh<BufferGeometry, Material[]>;
  private slabs: Slabs;

  constructor(slabs: Slabs) {
    this.slabs = slabs;
    this.mesh = new Mesh(slabs.card, [slabs.edge, slabs.edge, slabs.edge]);
    this.mesh.receiveShadow = true; this.mesh.frustumCulled = false;
  }

  private faded: Material[] | null = null;
  private solid: Material[] | null = null;

  /** Draws the card at `a` of full opacity (clones of its materials while it is below 1). */
  fade(a: number): void {
    if (a >= 1) {
      if (!this.faded || !this.solid) return;
      this.mesh.material = this.solid;
      for (const m of this.faded) m.dispose();
      this.faded = this.solid = null;
      return;
    }
    if (!this.faded) {
      this.solid = this.mesh.material;
      this.faded = this.solid.map((m) => { const c = m.clone(); c.transparent = true; return c; });
    }
    for (const m of this.faded) m.opacity = a;
    this.mesh.material = this.faded;
  }

  /** Shows card `id` face up, or its back when the identity is unknown or `id` is null. */
  setFace(id: number | null, tier: number): void {
    this.fade(1);
    const m = this.mesh.material;
    m[0] = id === null ? this.slabs.back(tier) : this.slabs.face(id);
    m[1] = this.slabs.back(tier); m[2] = this.slabs.edge;
  }

  apply(p: Pose): void {
    const o = this.mesh;
    o.position.set(p.p.x, p.p.y, p.p.z); o.quaternion.set(p.q.x, p.q.y, p.q.z, p.q.w);
    if (o.morphTargetInfluences) o.morphTargetInfluences[0] = p.bend;
  }
}

export class NobleMesh {
  readonly mesh: Mesh<BufferGeometry, Material[]>;
  private slabs: Slabs;

  constructor(slabs: Slabs) {
    this.slabs = slabs;
    this.mesh = new Mesh(slabs.noble, [slabs.gold, slabs.gold, slabs.gold]);
    this.mesh.receiveShadow = true; this.mesh.frustumCulled = false;
  }

  setNoble(id: number): void { this.mesh.material[0] = this.slabs.noblePortrait(id); }

  apply(p: Pose): void {
    this.mesh.position.set(p.p.x, p.p.y, p.p.z); this.mesh.quaternion.set(p.q.x, p.q.y, p.q.z, p.q.w);
  }
}
