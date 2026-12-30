import { DynamicDrawUsage, Group, InstancedMesh, type Object3D } from "three";
import type { Art } from "../art/shop.ts";
import type { Board } from "../board.ts";
import { CARD_D, CARD_T, CARD_W, CHIP_R, DECK_LAYER, NOBLE, NOBLE_T, deckPos, deckTopY, marketPos, noblePos, stackPos, tierOf } from "../layout.ts";
import type { Pose, Q } from "../math.ts";
import type { Palette } from "../palette.ts";
import { unit } from "../rng.ts";
import { CardMesh, NobleMesh, Slabs } from "./cards.ts";
import { Chips, type FlyingChip } from "./chips.ts";
import { compose } from "./instance.ts";
import { Marks } from "./marks.ts";
import { Shadows } from "./shadows.ts";
import type { Stage } from "./stage.ts";

interface CardView { key: string; id: number | null; tier: number; pose: Pose }
interface NobleView { key: string; id: number; pose: Pose }

/** One picture of the table: the shown board plus whatever is in the air. */
export interface Frame {
  board: Board;
  /** Nobles drawn by a flight instead of in their slot. */
  hidden: ReadonlySet<number>;
  chips: FlyingChip[];
  cards: CardView[];
  nobles: NobleView[];
  /** How far each colour's stack is pressed down, metres. */
  squish: number[];
}

const IDENTITY: Q = { x: 0, y: 0, z: 0, w: 1 };
const DECK_CAP = 40;

/** Every drawn thing, and the rules for where the shown board puts it. */
export class World {
  readonly slabs: Slabs;
  private chips: Chips;
  private shadows = new Shadows();
  readonly marks: Marks;
  private market: CardMesh[] = [];
  private shownId: (number | null)[] = Array(12).fill(null);
  private fresh = new Set<number>();
  private deckTops: CardMesh[] = [];
  private layers: InstancedMesh;
  private nobles: NobleMesh[] = [];
  private shownNoble: (number | undefined)[] = [];
  private flyingCards = new Map<string, CardMesh>();
  private flyingNobles = new Map<string, NobleMesh>();
  private group: Group;

  constructor(stage: Stage, art: Art, p: Palette) {
    this.group = stage.world;
    this.slabs = new Slabs(art, p, stage.maxAniso);
    this.chips = new Chips(p);
    this.marks = new Marks(p);
    for (let s = 0; s < 12; s++) { const m = new CardMesh(this.slabs); this.market.push(m); this.group.add(m.mesh); }
    for (let t = 0; t < 3; t++) { const m = new CardMesh(this.slabs); m.setFace(null, t + 1); this.deckTops.push(m); this.group.add(m.mesh); }
    for (let i = 0; i < 5; i++) { const m = new NobleMesh(this.slabs); this.nobles.push(m); this.group.add(m.mesh); }
    this.layers = new InstancedMesh(this.slabs.layer, this.slabs.edge, DECK_CAP * 3);
    this.layers.instanceMatrix.setUsage(DynamicDrawUsage); this.layers.frustumCulled = false; this.layers.castShadow = true; this.layers.receiveShadow = true;
    this.group.add(this.layers, this.chips.group, this.shadows.group, this.marks.group);
  }

  draw(f: Frame): void {
    const b = f.board;
    this.shadows.begin();
    for (let s = 0; s < 12; s++) {
      const id = b.market[s]!, m = this.market[s]!, pos = marketPos(s);
      m.mesh.visible = id !== null;
      if (id === null) { this.shownId[s] = null; continue; }
      this.slabs.touch(id);
      if (this.shownId[s] !== id) { m.setFace(id, tierOf(s)); this.shownId[s] = id; this.fresh.add(s); }
      m.mesh.position.set(pos.x, CARD_T / 2, pos.z); m.mesh.quaternion.identity(); if (m.mesh.morphTargetInfluences) m.mesh.morphTargetInfluences[0] = 0;
      this.shadows.rect(pos.x, pos.z, CARD_W, CARD_D, 0.55);
    }
    let layer = 0;
    for (let t = 1; t <= 3; t++) {
      const n = b.decks[t - 1]!, pos = deckPos(t), top = this.deckTops[t - 1]!;
      for (let i = 0; i < n - 1 && layer < DECK_CAP * 3; i++) {
        const j = unit(t, i, 3) - 0.5, k = unit(t, i, 4) - 0.5, yaw = (unit(t, i, 5) - 0.5) * 0.03;
        IDENTITY_Q.y = Math.sin(yaw / 2); IDENTITY_Q.w = Math.cos(yaw / 2);
        compose(this.layers, layer++, pos.x + j * 0.0014, (i + 0.5) * DECK_LAYER, pos.z + k * 0.0014, IDENTITY_Q);
      }
      top.mesh.visible = n > 0;
      if (n > 0) {
        top.mesh.position.set(pos.x, deckTopY(n), pos.z); top.mesh.quaternion.identity();
        if (top.mesh.morphTargetInfluences) top.mesh.morphTargetInfluences[0] = 0;
        this.shadows.rect(pos.x, pos.z, CARD_W, CARD_D, 0.6);
      }
    }
    this.layers.count = layer; this.layers.instanceMatrix.needsUpdate = true;
    const count = b.nobles.length;
    this.nobles.forEach((m, i) => {
      const id = b.nobles[i];
      m.mesh.visible = id !== undefined && !f.hidden.has(id);
      if (!m.mesh.visible) return;
      const pos = noblePos(i, count);
      if (this.shownNoble[i] !== id) { m.setNoble(id!); this.shownNoble[i] = id; }
      m.mesh.position.set(pos.x, NOBLE_T / 2, pos.z); m.mesh.quaternion.identity();
      this.shadows.rect(pos.x, pos.z, NOBLE, NOBLE, 0.55);
    });

    this.pool(this.flyingCards, f.cards, (v, m) => { m.setFace(v.id, v.tier); }, () => new CardMesh(this.slabs), (v, m) => {
      m.apply(v.pose);
      const h = Math.max(0, v.pose.p.y - CARD_T / 2);
      this.shadows.rect(v.pose.p.x, v.pose.p.z, CARD_W * (1 + h * 4), CARD_D * (1 + h * 4), Math.min(0.8, 0.55 / (1 + h * 25) + v.pose.puff * 0.25));
    });
    this.pool(this.flyingNobles, f.nobles, (v, m) => { m.setNoble(v.id); }, () => new NobleMesh(this.slabs), (v, m) => {
      m.apply(v.pose);
      const h = Math.max(0, v.pose.p.y - NOBLE_T / 2);
      this.shadows.rect(v.pose.p.x, v.pose.p.z, NOBLE * (1 + h * 5), NOBLE * (1 + h * 5), Math.min(0.8, 0.55 / (1 + h * 30) + v.pose.puff * 0.25));
    });

    for (let c = 0; c < 6; c++) {
      this.marks.count(c, b.bank[c]!);
      const s = stackPos(c);
      this.shadows.round(s.x, s.z, CHIP_R, b.bank[c]! > 0 ? 0.6 : 0);
    }
    for (const c of f.chips) this.shadows.round(c.p.x, c.p.z, CHIP_R * 0.8, 0.5 / (1 + Math.max(0, c.p.y) * 30));
    this.shadows.end();
    this.chips.frame(b.bank, f.squish, f.chips);
  }

  /** Cross-fades the market cards that just changed, `a` from 0 to 1. */
  fade(a: number): void {
    for (const s of this.fresh) this.market[s]!.fade(a);
    if (a >= 1) this.fresh.clear();
  }

  /** Keeps one mesh per flight key: created on first sight, dropped when the flight is gone. */
  private pool<V extends { key: string }, M extends { mesh: Object3D }>(
    live: Map<string, M>, views: V[], init: (v: V, m: M) => void, make: () => M, place: (v: V, m: M) => void,
  ): void {
    const seen = new Set<string>();
    for (const v of views) {
      seen.add(v.key);
      let m = live.get(v.key);
      if (!m) { m = make(); live.set(v.key, m); this.group.add(m.mesh); init(v, m); }
      place(v, m);
    }
    for (const [k, m] of live) if (!seen.has(k)) { this.group.remove(m.mesh); live.delete(k); }
  }

  dispose(): void {
    for (const m of [...this.market, ...this.deckTops, ...this.flyingCards.values()]) m.fade(1);
    this.slabs.dispose(); this.chips.dispose(); this.shadows.dispose(); this.marks.dispose(); this.layers.dispose();
  }
}

const IDENTITY_Q: Q = { ...IDENTITY };
