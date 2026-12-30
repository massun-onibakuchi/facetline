import type { Observation } from "@facetline/client";

/** What the table itself shows of a position. Seats' holdings live in the app's panels. */
export interface Board {
  seats: number;
  market: (number | null)[];
  decks: number[];
  nobles: number[];
  bank: number[];
}

export const boardOf = (o: Observation): Board => ({
  seats: o.players.length,
  market: [...o.market],
  decks: [...o.decks],
  nobles: [...o.nobles],
  bank: [...o.bank],
});

export const cloneBoard = (b: Board): Board => ({
  seats: b.seats, market: [...b.market], decks: [...b.decks], nobles: [...b.nobles], bank: [...b.bank],
});

const same = (a: readonly (number | null)[], b: readonly (number | null)[]): boolean =>
  a.length === b.length && a.every((v, i) => v === b[i]);

export const sameBoard = (a: Board, b: Board): boolean =>
  a.seats === b.seats && same(a.market, b.market) && same(a.decks, b.decks) && same(a.nobles, b.nobles) && same(a.bank, b.bank);
