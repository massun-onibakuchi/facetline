import type { V3 } from "./math.ts";
import { unit } from "./rng.ts";

// Metres. x to the right, z toward the viewer, y up; the felt top is y = 0.
export const CARD_W = 0.088;
export const CARD_D = 0.063;
export const CARD_T = 0.0009;
export const DECK_LAYER = 0.0007;
export const NOBLE = 0.064;
export const NOBLE_T = 0.0018;
export const CHIP_R = 0.0195;
export const CHIP_H = 0.0043;
/** How high a piece is held up to the camera. */
export const HELD = 0.072;

const PITCH_X = 0.096;
const PITCH_Z = 0.074;
export const FELT = { hw: 0.254, z0: -0.197, z1: 0.213 };
export const RIM = { w: 0.028, h: 0.016 };
export const BANK_Z = 0.152;
const MARKET_X0 = -0.096;

export interface Spot { x: number; z: number }

export const tierOf = (slot: number): number => Math.floor(slot / 4) + 1;
const rowZ = (tier: number): number => (2 - tier) * PITCH_Z;

export const marketPos = (slot: number): Spot => ({ x: MARKET_X0 + (slot % 4) * PITCH_X, z: rowZ(tierOf(slot)) });
export const deckPos = (tier: number): Spot => ({ x: -0.192, z: rowZ(tier) });
export const noblePos = (i: number, n: number): Spot => ({ x: MARKET_X0 + 1.5 * PITCH_X + (i - (n - 1) / 2) * 0.082, z: -0.1475 });
export const stackPos = (color: number): Spot => ({ x: (color - 2.5) * 0.084, z: BANK_Z });

const jitter = (k: number): number => unit(k, 9);

/** Resting centre of the chip `index` (0 = bottom) in a bank stack: slightly untidy, as real chips are. */
export function chipRest(color: number, index: number): V3 & { yaw: number } {
  const s = stackPos(color), k = color * 16 + index;
  return { x: s.x + (jitter(k) - 0.5) * 0.0016, y: CHIP_H / 2 + index * CHIP_H, z: s.z + (jitter(k + 777) - 0.5) * 0.0016, yaw: (jitter(k + 31) - 0.5) * 0.6 };
}

/** Where the card on top of a deck of `n` cards lies. */
export const deckTopY = (n: number): number => (n - 0.5) * DECK_LAYER + (CARD_T - DECK_LAYER) / 2;

/** Where a seat's side of the table is: its x and whether it sits above (far from the viewer) the table. */
export function seatSide(seat: number, seats: number): { x: number; far: boolean } {
  if (seats === 4) return { x: seat % 2 ? 0.2 : -0.2, far: seat < 2 };
  if (seats === 3) return seat === 0 ? { x: 0, far: true } : { x: seat === 1 ? -0.2 : 0.2, far: false };
  return { x: 0, far: seat === 0 };
}

/** The point beyond the rim, below the felt, where things to and from `seat` pass out of view. */
export function seatExit(seat: number, seats: number, reach: number): V3 {
  const s = seatSide(seat, seats);
  return { x: s.x, y: -0.05, z: s.far ? -reach : reach };
}

/** Corners of the outer table, for fitting the camera. `sliver` lets the rim run off the sides, as on a phone. */
export function tableBounds(sliver = false): V3[] {
  const hx = sliver ? 0.246 : FELT.hw + RIM.w, z0 = FELT.z0 - RIM.w, z1 = FELT.z1 + RIM.w;
  return [-1, 1].flatMap((sx) => [z0, z1].flatMap((z) => [0, RIM.h].map((y) => ({ x: sx * hx, y, z }))));
}
