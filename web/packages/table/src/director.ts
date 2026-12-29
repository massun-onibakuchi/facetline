import type { GameEvent, Step } from "@gemgate/client";
import type { Board } from "./board.ts";
import { type CameraPose, fit, inFrame, keepInFrame, place, trimVoid } from "./camera.ts";
import { BANK_Z, CARD_D, CARD_W, CHIP_R, FELT, HELD, NOBLE, deckPos, marketPos, noblePos, seatExit, seatSide, stackPos } from "./layout.ts";
import type { V3 } from "./math.ts";
import { type Plan, planEnd } from "./plan.ts";

const DEG = Math.PI / 180;
/** Close shots use a long lens so that perspective does not skew the table. */
const LONG = 26 * DEG;
const MEDIUM = 28 * DEG;

export interface Shot {
  /** Seconds after the camera starts to move, at speed 1. */
  at: number;
  pose: CameraPose;
  /** Spring stiffness toward the pose, 1/s. */
  omega: number;
  /** Jump there instead of travelling. Only the opening of a game does. */
  cut?: boolean;
}

/** How a step is filmed. */
export interface Scene {
  shots: Shot[];
  /** Seconds the camera is ahead of the action. */
  lead: number;
  /** How fast the action runs: below 1 is slow motion. */
  pace: number;
  /** Seconds the last frame is held for the next step before the camera goes home. */
  hold: number;
}

export interface DirectorContext {
  aspect: number;
  speed: number;
  contract: CameraPose;
  /** The board the step starts from. */
  before: Board;
  prestigeOf(card: number): number;
  /** The previous step's coverage is still running: the camera stays on its side of the action. */
  continuous: boolean;
}

/** Which side of the line of action the camera stands on. Kept while coverage is continuous. */
export interface DirectorState { side: 1 | -1 }

const box = (x: number, z: number, w: number, d: number, h = 0.02): V3[] =>
  [-1, 1].flatMap((sx) => [-1, 1].flatMap((sz) => [0, h].map((y) => ({ x: x + (sx * w) / 2, y, z: z + (sz * d) / 2 }))));

const slot = (at: { x: number; z: number }): V3[] => box(at.x, at.z, CARD_W, CARD_D);
const stacks = (colors: number[]): V3[] => colors.flatMap((c) => box(stackPos(c).x, stackPos(c).z + 0.006, CHIP_R * 2.4, CHIP_R * 3.2, 0.034));

const clamp = (v: number, a: number, b: number): number => Math.min(b, Math.max(a, v));

/** The table's edge nearest a seat: where things taken or paid pass over the rim. */
function edgeOf(seat: number, seats: number): V3 {
  const s = seatSide(seat, seats);
  return { x: clamp(s.x, -0.2, 0.2), y: 0.04, z: s.far ? FELT.z0 : FELT.z1 };
}

/** The tightest pose of the given lens and angle that keeps every point inside the frame. */
const over = (pts: V3[], yaw: number, polar: number, aspect: number, margin: number, fov: number): CameraPose =>
  clean(keepInFrame(fit(pts, yaw, polar, aspect, margin, fov), aspect, pts, margin), aspect, pts, margin);

/** Aims higher when the dark front of the table would fill the frame, as long as the subject stays inside it. */
function clean(pose: CameraPose, aspect: number, pts: V3[], margin: number): CameraPose {
  const t = trimVoid(pose, aspect);
  return inFrame(t, aspect, pts, margin * 0.5) ? t : pose;
}

/**
 * A pose for a piece that is picked up at `at` and held up to the camera: it stays inside the frame all the way,
 * near a screen third, with room on the side it leaves to. `width` is its share of the frame.
 */
function pushed(at: { x: number; z: number }, w: number, ctx: DirectorContext, polar: number, yaw: number, width: number, lead: number, height = 0): CameraPose {
  const share = ctx.aspect < 1 ? Math.min(0.62, width / ctx.aspect) : width;
  const dist = w / share / (2 * Math.tan(LONG / 2) * ctx.aspect) + HELD * Math.cos(polar);
  const pose = place({ x: at.x, y: HELD * 0.55, z: at.z }, { x: -lead * 0.26, y: height }, yaw, polar, dist, ctx.aspect, LONG);
  const d = w * (CARD_D / CARD_W), pts = [...box(at.x, at.z, w, d, 0.002), ...box(at.x, at.z - d * 0.35, w * 1.1, 0.01, HELD + d * 0.45)];
  return clean(keepInFrame(pose, ctx.aspect, pts, 0.09), ctx.aspect, pts, 0.09);
}

/** The angle of a shot. Narrow frames look down more steeply, or half of them would show what is behind the table. */
const down = (ctx: DirectorContext, degrees: number): number => (ctx.aspect < 1.1 ? Math.min(degrees, 27) : degrees) * DEG;

/** The one event a step is about, in order of what is worth watching. */
const main = (step: Step): GameEvent | undefined =>
  step.events.find((e) => e.type === "noble") ?? step.events.find((e) => e.type === "buy" || e.type === "reserve") ?? step.events.find((e) => e.type === "take");

const HOLD = 0.65;
const WIDE = (ctx: DirectorContext): Scene => ({ shots: [{ at: 0, pose: ctx.contract, omega: 4 }], lead: 0, pace: 1, hold: 0 });

/**
 * Films one step. The camera leads: it is in place when the action starts, the action plays in slow motion inside
 * the composed frame, and the frame opens as pieces leave it.
 * - A take is seen low along the stacks that give, then opens toward the taker's edge.
 * - A bought card is met by a push in, held up on a screen third, and followed by its payment and the refill.
 * - A noble's visit is a crane down the row onto the tile.
 * Horizon level, yaw within 10 degrees, long lens when close. Above speed 2 everything stays in the wide view.
 * Between scenes that follow each other the camera travels straight on; nobody sends it home but the table.
 */
export function film(step: Step, plan: Plan, ctx: DirectorContext, state: DirectorState): Scene {
  if (ctx.speed > 2) return WIDE(ctx);
  const e = main(step), seats = ctx.before.seats, seat = e?.seat ?? step.seat;
  const chips = (leave: boolean): number[] => [...new Set(plan.moves.flatMap((m) => (m.kind === "chip" && m.leave === leave ? [m.color] : [])))].sort();
  const taken = chips(true), paid = chips(false);
  const edge = edgeOf(seat, seats), exit = seatExit(seat, seats, 0.6), far = seatSide(seat, seats).far;

  let at: { x: number; z: number } | null = null;
  if (e?.type === "noble") at = noblePos(ctx.before.nobles.indexOf(e.noble!), ctx.before.nobles.length);
  else if (e && (e.type === "buy" || e.type === "reserve") && e.source !== "reserve") at = e.source === "market" ? marketPos(e.slot!) : deckPos(e.tier!);
  const from = at ?? { x: stackPos(2).x + 0.042, z: BANK_Z };
  if (!ctx.continuous) state.side = exit.x < from.x ? -1 : 1;
  const side = state.side, lead = Math.sign(exit.x - from.x) || -side;
  const end = planEnd(plan);

  if (step.rev === 1) {
    return {
      lead: 1.1, pace: 0.7, hold: 0,
      shots: [
        { at: 0, pose: { ...ctx.contract, yaw: 9 * DEG * side, polar: down(ctx, 56), dist: ctx.contract.dist * 1.25 }, omega: 4, cut: true },
        { at: 0.05, pose: ctx.contract, omega: 1.7 },
      ],
    };
  }
  if (step.observation.to_move === null) {
    return {
      lead: 0.3, pace: 0.6, hold: 3.5,
      shots: [
        { at: 0, pose: ctx.contract, omega: 3 },
        { at: 0.3 + end / 0.6, pose: { ...ctx.contract, yaw: 6 * DEG * side, polar: down(ctx, 30), dist: ctx.contract.dist * 1.1 }, omega: 0.9 },
      ],
    };
  }

  if (e?.type === "noble" && at) {
    const row = ctx.before.nobles.flatMap((_, i) => { const p = noblePos(i, ctx.before.nobles.length); return box(p.x, p.z, NOBLE, NOBLE); });
    const pace = 0.5, start = plan.moves.find((m) => m.kind === "noble")!.start;
    // What earned the visit comes first, in a medium shot; the tile rises when the camera has come down on it.
    const early: Shot[] = start > 0.5 ? [{ at: 0, pose: over([...row, ...stacks(paid.length ? paid : [2, 3])], 3 * DEG * side, down(ctx, 42), ctx.aspect, 0.06, MEDIUM), omega: 4.6 }] : [];
    const ahead = 0.55, arrive = Math.max(0, ahead + start / pace - 0.75);
    return {
      lead: ahead, pace, hold: HOLD,
      shots: [...early, { at: early.length ? arrive : 0, pose: pushed(at, NOBLE * 1.3, ctx, down(ctx, 46), 5 * DEG * side, 0.27, lead, 0.24), omega: 4.6 },
        { at: ahead + end / pace - 0.35, pose: over([...row, edge], 3 * DEG * side, down(ctx, 40), ctx.aspect, 0.08, MEDIUM), omega: 2.2 }],
    };
  }
  if (at && e) {
    const big = e.type === "buy" && e.card != null && ctx.prestigeOf(e.card) >= 3;
    const pace = e.type === "buy" ? (big ? 0.5 : 0.62) : 0.6, ahead = big ? 0.55 : 0.42;
    const refill = plan.moves.find((m) => m.kind === "card" && m.how === "refill");
    const rest = [...slot(at), ...(refill ? slot(deckPos(e.tier ?? 1)) : []), ...stacks(paid), ...stacks(taken)];
    const opens = ahead + (e.type === "buy" ? 0.52 : 0.16) / pace;
    return {
      lead: ahead, pace, hold: HOLD,
      shots: [
        { at: 0, pose: pushed(at, CARD_W, ctx, down(ctx, 42), 4 * DEG * side, big ? 0.3 : 0.25, lead), omega: big ? 6.5 : 8 },
        { at: opens, pose: over(rest, 3 * DEG * side, down(ctx, 45), ctx.aspect, 0.08, MEDIUM), omega: 3.4 },
      ],
    };
  }
  if (taken.length || paid.length) {
    const mine = taken.length ? taken : paid, xs = mine.map((c) => stackPos(c).x);
    // At least three stacks wide: one chip alone in the frame says nothing about the table.
    const mid = (Math.min(...xs) + Math.max(...xs)) / 2, half = Math.max((Math.max(...xs) - Math.min(...xs)) / 2, 0.09);
    const lane = [...stacks(mine), { x: mid - half, y: 0, z: BANK_Z }, { x: mid + half, y: 0, z: BANK_Z }];
    const pace = 0.55, ahead = 0.45;
    return {
      lead: ahead, pace, hold: HOLD,
      shots: [
        { at: 0, pose: over([...lane, { x: mid, y: 0.1, z: BANK_Z }], 5 * DEG * side, down(ctx, 58), ctx.aspect, 0.08, LONG), omega: 7.5 },
        { at: ahead + 0.12 / pace, pose: over([...lane, { ...edge, y: far ? 0.02 : 0.05 }], 4 * DEG * side, down(ctx, 50), ctx.aspect, 0.06, MEDIUM), omega: 3.2 },
      ],
    };
  }
  return WIDE(ctx);
}
