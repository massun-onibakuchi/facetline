import { type PerspectiveCamera, Vector3 } from "three";
import type { Catalog, Step } from "@facetline/client";
import type { Art } from "../art/shop.ts";
import { type Board, boardOf, sameBoard } from "../board.ts";
import { type CameraPose, contractPose, exitReach, position, project } from "../camera.ts";
import { changesOf } from "../changes.ts";
import { BANK_Z, CARD_D, CARD_T, CARD_W, CHIP_H, CHIP_R, NOBLE, marketPos, noblePos, seatExit, stackPos } from "../layout.ts";
import type { Palette } from "../palette.ts";
import { planStep } from "../plan.ts";
import type { Scope } from "../scope.ts";
import type { Target } from "../target.ts";
import type { Rect, TableView } from "../types.ts";
import { Run } from "./conductor.ts";
import type { Mark } from "./marks.ts";
import { type Stage, createStage } from "./stage.ts";
import { type Frame, World } from "./world.ts";

interface GlHooks {
  lost(): void;
  restored(): void;
  /** A pointer tap landed on `target` (null: on nothing). */
  tap(target: Target | null): void;
  /** Every shader is compiled and the first frame is on screen. */
  ready(): void;
}

/** The WebGL board: owns the renderer and everything drawn with it. Throws when WebGL is unavailable. */
export class GlView {
  readonly canvas: HTMLCanvasElement;
  private stage: Stage;
  private world: World;
  private catalog: Catalog;
  private parent: HTMLElement;
  private reduced: () => boolean;

  private board: Board;
  private target: TableView | null = null;
  private run: Run | null = null;
  private runStart: number | null = null;
  private speed = 1;
  private settle: (() => void) | null = null;
  private aspect = 1;
  private pose: CameraPose;
  private reach = 0.5;
  private pr = 1;
  private raf = 0;
  private last = 0;
  private slow = 0;
  private dead = false;
  private lostContext = false;
  private ready = false;
  private warming = false;
  private started = false;
  private shown = false;
  private hooks: GlHooks;
  private fadeUntil = 0;
  private idle: Frame;
  private hover: Mark | null = null;
  private down: { x: number; y: number; t: number } | null = null;

  constructor(parent: HTMLElement, catalog: Catalog, art: Art, p: Palette, scope: Scope, hooks: GlHooks, reduced: () => boolean) {
    this.parent = parent; this.catalog = catalog; this.reduced = reduced; this.hooks = hooks;
    this.canvas = document.createElement("canvas");
    this.canvas.style.cssText = "position:absolute;inset:0;width:100%;height:100%;display:block;touch-action:manipulation";
    const weak = navigator.hardwareConcurrency <= 4 || matchMedia("(pointer: coarse)").matches;
    this.pr = Math.min(devicePixelRatio || 1, weak ? 1.5 : 2);
    this.stage = createStage(this.canvas, p, weak);
    parent.prepend(this.canvas);
    scope.defer(() => this.canvas.remove());
    this.world = new World(this.stage, art, p);
    scope.defer(() => { this.world.dispose(); this.stage.dispose(); });
    this.board = { seats: 2, market: Array(12).fill(null), decks: [0, 0, 0], nobles: [], bank: [0, 0, 0, 0, 0, 0] };
    this.idle = { board: this.board, hidden: new Set(), chips: [], cards: [], nobles: [], squish: Array(6).fill(0) };
    this.pose = contractPose(1);

    scope.defer(() => { this.dead = true; cancelAnimationFrame(this.raf); this.cancel(); });
    // Textures are marked dirty individually. An idle board needs just one redraw.
    scope.defer(art.watch((_, queueEmpty) => { if (queueEmpty) this.invalidate(); }));
    const ro = new ResizeObserver(() => this.resize());
    ro.observe(parent);
    scope.defer(() => ro.disconnect());
    scope.on(this.canvas, "webglcontextlost", (e: Event) => { e.preventDefault(); this.lostContext = true; this.shown = false; cancelAnimationFrame(this.raf); this.raf = 0; hooks.lost(); });
    scope.on(this.canvas, "webglcontextrestored", () => { this.lostContext = false; hooks.restored(); this.invalidate(); });
    scope.on(this.canvas, "pointerdown", (e: PointerEvent) => { this.down = { x: e.clientX, y: e.clientY, t: performance.now() }; });
    scope.on(this.canvas, "pointerup", (e: PointerEvent) => {
      const d = this.down; this.down = null;
      if (d && Math.hypot(e.clientX - d.x, e.clientY - d.y) < 8 && performance.now() - d.t < 600) hooks.tap(this.pick(e.clientX, e.clientY));
    });
    scope.on(this.canvas, "pointermove", (e: PointerEvent) => { if (e.pointerType === "mouse") this.setHover(this.pick(e.clientX, e.clientY)); });
    scope.on(this.canvas, "pointerleave", () => this.setHover(null));
    this.resize();
  }

  get active(): boolean { return !this.lostContext && !this.dead; }

  // ---- what the table is told ----

  show(view: TableView): void {
    this.started = true;
    this.cancel();
    this.target = view;
    this.board = boardOf(view.observation);
    this.afterChange(view);
    this.invalidate();
  }

  play(step: Step, view: TableView, speed: number): Promise<void> {
    this.started = true;
    if (this.lostContext) { this.show(view); return Promise.resolve(); }
    const prev = this.target;
    if (this.run && prev) this.show(prev); else this.cancel();
    const plan = this.reduced() ? null : planStep(this.board, step, view.reveal ?? [], (id) => this.catalog.cards[id]!.tier);
    if (!plan) {
      const fade = this.reduced() && !sameBoard(boardOf(view.observation), this.board);
      this.show(view);
      if (fade) { this.fadeUntil = performance.now() + 120; this.invalidate(); }
      return Promise.resolve();
    }
    this.target = view;
    this.world.marks.setChanged([]);
    this.run = new Run(this.board, plan, this.reach);
    this.runStart = null; this.speed = Math.max(speed, 0.01);
    this.invalidate();
    return new Promise((resolve) => { this.settle = resolve; });
  }

  /** Marks the keyboard-focused item and returns its client rectangle. */
  focus(t: Target | null): void { this.setHover(t); }

  rectOf(t: Target): Rect { return this.clientRect(t); }

  // ---- internals ----

  private cancel(): void {
    this.run = null; this.runStart = null;
    const s = this.settle; this.settle = null;
    s?.();
  }

  private afterChange(view: TableView): void {
    this.stage.setNobles(this.board.seats + 1);
    this.stage.renderer.shadowMap.needsUpdate = true;
    const { slots, colors } = changesOf(view.lastStep);
    this.world.marks.setChanged([
      ...slots.map((s): Mark => ({ kind: "card", ...marketPos(s) })),
      ...colors.map((c): Mark => ({ kind: "stack", color: c })),
    ]);
  }

  private resize(): void {
    const w = this.parent.clientWidth, h = this.parent.clientHeight;
    if (!w || !h) return;
    this.stage.renderer.setDrawingBufferSize(w, h, this.pr);
    this.aspect = w / h;
    this.pose = contractPose(this.aspect);
    this.aim(this.stage.camera);
    this.world.marks.lean(this.pose.polar);
    // exits must lie past the frame, whatever its shape
    this.reach = exitReach(this.pose, this.aspect, (r) => seatExit(0, 2, r));
    this.invalidate();
  }

  /** Compiles every shader without stalling the page; the first frame is drawn when they are ready. */
  private warm(): void {
    this.warming = true;
    this.idle.board = this.board;
    this.world.draw(this.idle);
    void this.stage.renderer.compileAsync(this.stage.scene, this.stage.camera).then(() => {
      if (this.dead) return;
      this.ready = true;
      this.invalidate();
    });
  }

  invalidate(): void {
    if (!this.ready) { if (!this.warming && this.started && this.aspect) this.warm(); return; }
    if (this.raf || this.dead || this.lostContext) return;
    this.raf = requestAnimationFrame((now) => this.tick(now));
  }

  private tick(now: number): void {
    this.raf = 0;
    if (this.dead || this.lostContext) return;
    const dt = this.last ? Math.min(0.1, (now - this.last) / 1000) : 0;
    this.last = now;
    let frame = this.idle;
    frame.board = this.board;
    let again = false;

    if (this.run) {
      this.runStart ??= now;
      frame = this.run.at(((now - this.runStart) / 1000) * this.speed);
      if (this.run.done) {
        const view = this.target!;
        this.run = null; this.runStart = null;
        this.board = boardOf(view.observation);
        this.afterChange(view);
        frame = this.idle; frame.board = this.board;
        const s = this.settle; this.settle = null; s?.();
      } else again = true;
    }
    this.world.draw(frame);
    this.fade(now);
    if (again) this.stage.renderer.shadowMap.needsUpdate = true;
    this.stage.renderer.render(this.stage.scene, this.stage.camera);
    if (!this.shown) { this.shown = true; this.hooks.ready(); }
    this.govern(dt, again);
    if (again || now < this.fadeUntil) this.invalidate();
  }

  private aim(camera: PerspectiveCamera): void {
    const c = position(this.pose);
    camera.aspect = this.aspect;
    camera.fov = (this.pose.fov * 180) / Math.PI;
    camera.position.set(c.x, c.y, c.z);
    camera.lookAt(this.pose.tx, this.pose.ty, this.pose.tz);
    camera.updateProjectionMatrix();
    camera.updateMatrixWorld();
    this.stage.fog.near = this.pose.dist * 1.05;
    this.stage.fog.far = this.pose.dist * 14.3;
  }

  private fade(now: number): void {
    this.world.fade(this.fadeUntil > now ? 1 - (this.fadeUntil - now) / 120 : 1);
  }

  /** Lowers the pixel ratio when frames keep taking too long, before the picture gets any less legible. */
  private govern(dt: number, animating: boolean): void {
    if (!animating || !dt) { this.slow = 0; return; }
    this.slow = dt > 0.026 ? this.slow + 1 : Math.max(0, this.slow - 1);
    if (this.slow > 24 && this.pr > 1) {
      this.slow = 0; this.pr = Math.max(1, this.pr - 0.25);
      this.stage.renderer.setDrawingBufferSize(this.parent.clientWidth, this.parent.clientHeight, this.pr);
      this.stage.setShadowSize(1024);
    }
  }

  // ---- picking ----

  private ray(cx: number, cy: number): { o: Vector3; d: Vector3 } {
    const r = this.canvas.getBoundingClientRect(), cam = this.stage.camera;
    const p = new Vector3(((cx - r.left) / r.width) * 2 - 1, -(((cy - r.top) / r.height) * 2 - 1), 0.5).unproject(cam);
    return { o: cam.position.clone(), d: p.sub(cam.position).normalize() };
  }

  private pick(cx: number, cy: number): Target | null {
    const { o, d } = this.ray(cx, cy);
    const at = (y: number): { x: number; z: number } | null => { const t = (y - o.y) / d.y; return t > 0 ? { x: o.x + d.x * t, z: o.z + d.z * t } : null; };
    const b = this.board;
    for (let c = 0; c < 6; c++) {
      const top = Math.max(1, b.bank[c]!) * CHIP_H, p = at(top / 2), s = stackPos(c), pl = at(0.012);
      if (p && Math.hypot(p.x - s.x, p.z - s.z) < CHIP_R + 0.004) return { kind: "stack", color: c };
      if (pl && Math.abs(pl.x - s.x) < 0.02 && Math.abs(pl.z - (BANK_Z + CHIP_R + 0.017)) < 0.012) return { kind: "stack", color: c };
    }
    const p = at(CARD_T);
    if (!p) return null;
    for (let s = 0; s < 12; s++) {
      const id = b.market[s], m = marketPos(s);
      if (id != null && Math.abs(p.x - m.x) < CARD_W / 2 && Math.abs(p.z - m.z) < CARD_D / 2) return { kind: "card", slot: s, id };
    }
    for (let i = 0; i < b.nobles.length; i++) {
      const m = noblePos(i, b.nobles.length);
      if (Math.abs(p.x - m.x) < NOBLE / 2 && Math.abs(p.z - m.z) < NOBLE / 2) return { kind: "noble", index: i, id: b.nobles[i]! };
    }
    return null;
  }

  private markOf(t: Target): Mark {
    if (t.kind === "stack") return { kind: "stack", color: t.color };
    if (t.kind === "card") return { kind: "card", ...marketPos(t.slot) };
    return { kind: "noble", ...noblePos(t.index, this.board.nobles.length) };
  }

  private setHover(t: Target | null): void {
    const m = t ? this.markOf(t) : null;
    if (JSON.stringify(m) === JSON.stringify(this.hover)) return;
    this.hover = m;
    this.world.marks.setFocus(m);
    this.canvas.style.cursor = m ? "pointer" : "";
    this.invalidate();
  }

  private clientRect(t: Target): Rect {
    const r = this.canvas.getBoundingClientRect(), pts: { x: number; y: number; z: number }[] = [];
    const m = this.markOf(t), w = t.kind === "stack" ? CHIP_R * 2 : t.kind === "card" ? CARD_W : NOBLE, dd = t.kind === "card" ? CARD_D : w;
    const x = m.kind === "stack" ? stackPos(m.color).x : m.x, z = m.kind === "stack" ? BANK_Z : m.z;
    const h = t.kind === "stack" ? Math.max(1, this.board.bank[t.color]!) * CHIP_H : 0.002;
    for (const sx of [-1, 1]) for (const sz of [-1, 1]) for (const y of [0, h]) pts.push({ x: x + (sx * w) / 2, y, z: z + (sz * dd) / 2 });
    let x0 = 1e9, y0 = 1e9, x1 = -1e9, y1 = -1e9;
    for (const p of pts) {
      const n = project(this.pose, this.aspect, p), sxp = r.left + ((n.x + 1) / 2) * r.width, syp = r.top + ((1 - n.y) / 2) * r.height;
      x0 = Math.min(x0, sxp); x1 = Math.max(x1, sxp); y0 = Math.min(y0, syp); y1 = Math.max(y1, syp);
    }
    return { x: x0, y: y0, width: x1 - x0, height: y1 - y0 };
  }
}
