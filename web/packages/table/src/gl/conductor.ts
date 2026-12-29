import type { Board } from "../board.ts";
import { CARD_T, HELD, NOBLE_T, chipRest, deckPos, deckTopY, marketPos, noblePos, seatExit, seatSide } from "../layout.ts";
import { type Pose, type Q, newPose, qAxis } from "../math.ts";
import { type Flight, chipArrive, glide, leave, present, refill, show, squish } from "../physics.ts";
import { HOLD, begin, land, type Move, type Plan, type Spot } from "../plan.ts";
import { hash, rng } from "../rng.ts";
import type { Frame } from "./world.ts";

const TAU = Math.PI * 2;

interface Item {
  key: string;
  kind: "chip" | "card" | "noble";
  move: Move | null;
  start: number;
  flight: Flight | null;
  pose: Pose;
  color: number;
  id: number | null;
  tier: number;
  arrives: boolean;
  /** Nobles that stay but move over: they glide instead of jumping. */
  reflow: number | null;
  landed: boolean;
}

/** How far a piece held up to the camera is turned. */
const FACE = 0.72;

const yawQ = (a: number): Q => qAxis({ x: 0, y: 0, z: 0, w: 1 }, 0, 1, 0, a);
const flipped = (): Q => qAxis({ x: 0, y: 0, z: 0, w: 1 }, 1, 0, 0, Math.PI);

/**
 * Carries a board through a plan in simulated seconds: moves begin and land as their time comes, flights are sampled
 * at the time asked, and the board it holds is always what a still picture of that moment would show.
 */
export class Run {
  readonly board: Board;
  private hidden = new Set<number>();
  private items: Item[] = [];
  private queue: Move[];
  private frame: Frame;
  private reach: number;

  constructor(before: Board, plan: Plan, reach: number) {
    this.board = { seats: before.seats, market: [...before.market], decks: [...before.decks], nobles: [...before.nobles], bank: [...before.bank] };
    this.queue = [...plan.moves].sort((a, b) => a.start - b.start);
    this.reach = reach;
    this.frame = { board: this.board, hidden: this.hidden, chips: [], cards: [], nobles: [], squish: Array(6).fill(0) };
  }

  get done(): boolean { return this.queue.length === 0 && this.items.every((i) => i.landed); }

  private point(s: Spot): { x: number; y: number; z: number } {
    if (s.at === "market") { const p = marketPos(s.slot); return { x: p.x, y: CARD_T / 2, z: p.z }; }
    if (s.at === "deck") { const p = deckPos(s.tier); return { x: p.x, y: deckTopY(this.board.decks[s.tier - 1]!), z: p.z }; }
    return seatExit(s.seat, this.board.seats, this.reach);
  }

  private spawn(m: Move): void {
    const seats = this.board.seats;
    const item: Item = { key: "", kind: "chip", move: m, start: m.start, flight: null, pose: newPose(), color: 0, id: null, tier: 1, arrives: false, reflow: null, landed: false };
    if (m.kind === "chip") {
      const rest = chipRest(m.color, m.index), exit = seatExit(m.seat, seats, this.reach), r = rng(hash(m.color, m.index, m.seat, m.leave ? 1 : 0));
      item.key = `c${m.color}.${m.index}.${m.leave ? "l" : "a"}`; item.color = m.color; item.arrives = !m.leave;
      if (m.leave) {
        const phi = r() * TAU, rate = TAU * (4 + r() * 4);
        item.flight = leave({ from: rest, to: exit, q0: yawQ(rest.yaw), lift: 0.034, liftTime: 0.08, tilt: 0.15, w: { x: Math.cos(phi) * rate, y: 0, z: Math.sin(phi) * rate }, rise: 0.09, bend: 0 });
      } else item.flight = chipArrive(exit, rest, rest.yaw, hash(m.color, m.index, m.seat, 1));
    } else if (m.kind === "card") {
      item.kind = "card"; item.id = m.card; item.tier = m.tier; item.key = `k${m.card ?? "x"}.${m.start}.${m.how}`;
      const r = rng(hash(m.card ?? 0, m.tier, m.start * 1000)), q0 = m.faceUp ? yawQ(0) : flipped();
      if (m.how === "refill") {
        item.flight = refill(this.point(m.from), this.point(m.to)); item.arrives = true;
        item.id = m.card; item.tier = m.tier;
      } else if (m.how === "show") {
        const from = this.point(m.from), exit = this.point(m.to);
        item.flight = show(from, { x: from.x * 0.9 + exit.x * 0.1, y: HELD, z: from.z + 0.012 }, exit, FACE, HOLD, (r() - 0.5) * 3);
      } else if (m.how === "take") {
        const to = this.point(m.to);
        item.flight = leave({ from: this.point(m.from), to, q0, lift: 0.016, liftTime: 0.1, tilt: 0.5, w: { x: 2 + r() * 2, y: (r() - 0.5) * 3, z: (r() - 0.5) * 1.4 }, rise: 0.05, bend: 1 });
      } else {
        const enter = this.point(m.from), side = seatSide(m.to.at === "seat" ? m.to.seat : 0, seats);
        item.flight = present(enter, { x: side.x * 0.4, y: 0.08, z: side.far ? -0.1 : 0.12 }, { ...enter, x: enter.x + 0.12 }, q0);
      }
    } else {
      item.kind = "noble"; item.id = m.noble; item.key = `n${m.noble}`;
      const i = this.board.nobles.indexOf(m.noble), p = noblePos(i, this.board.nobles.length), r = rng(hash(m.noble, 3));
      const from = { x: p.x, y: NOBLE_T / 2, z: p.z };
      item.flight = m.shown ? show(from, { x: p.x * 0.9, y: HELD, z: p.z + 0.03 }, seatExit(m.seat, seats, this.reach), FACE, HOLD * 1.6, (r() - 0.5) * 2)
        : leave({ from, to: seatExit(m.seat, seats, this.reach), q0: yawQ(0), lift: 0.007, liftTime: 0.1, tilt: 0.14, w: { x: 0.8, y: (r() - 0.5) * 2.4, z: 0 }, rise: 0.04, bend: 0 });
    }
    this.items.push(item);
  }

  /** Remaining nobles slide to their new places when one leaves. */
  private reflow(m: Move, before: number[]): void {
    this.board.nobles.forEach((id, i) => {
      const from = before.indexOf(id);
      if (from === i) return;
      const a = noblePos(from, before.length), b = noblePos(i, this.board.nobles.length);
      this.hidden.add(id);
      this.items.push({ key: `n${id}`, kind: "noble", move: null, start: m.start + 0.06, flight: glide({ x: a.x, y: NOBLE_T / 2, z: a.z }, { x: b.x, y: NOBLE_T / 2, z: b.z }, 0.008), pose: newPose(), color: 0, id, tier: 0, arrives: false, reflow: id, landed: false });
    });
  }

  /** The frame at simulated time `t` (seconds since the plan began). */
  at(t: number): Frame {
    for (;;) {
      const m = this.queue[0];
      if (!m || m.start > t) break;
      this.queue.shift();
      const before = [...this.board.nobles];
      this.spawn(m);
      begin(this.board, m);
      if (m.kind === "noble") this.reflow(m, before);
    }
    const f = this.frame;
    f.chips.length = 0; f.cards.length = 0; f.nobles.length = 0; f.squish.fill(0);
    for (const it of this.items) {
      if (it.landed) continue;
      const local = t - it.start, fl = it.flight!;
      if (local >= fl.duration) {
        it.landed = true;
        if (it.move) land(this.board, it.move);
        if (it.reflow !== null) this.hidden.delete(it.reflow);
        continue;
      }
      fl.at(Math.max(0, local), it.pose);
      if (it.kind === "chip") {
        f.chips.push({ color: it.color, p: it.pose.p, q: it.pose.q });
        if (it.arrives && local >= fl.impact) f.squish[it.color] = Math.max(f.squish[it.color]!, squish(local - fl.impact));
      } else if (it.kind === "card") f.cards.push({ key: it.key, id: it.id, tier: it.tier, pose: it.pose });
      else f.nobles.push({ key: it.key, id: it.id!, pose: it.pose });
    }
    return f;
  }
}
