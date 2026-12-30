import type { Move, Observation } from "@facetline/client";
import type { Summary } from "@facetline/viewer";

/** What a bot's candidate move would have done, in the position it was asked in. */
export function moveSummary(move: Move, observation: Observation, seat: number): Summary | null {
  if (move.take) return { kind: "take", gems: move.take };
  if (move.reserve !== undefined) return { kind: "reserve", card: observation.market[move.reserve] ?? null, tier: Math.floor(move.reserve / 4) + 1, source: "market", gold: false };
  if (move.reserve_deck !== undefined) return { kind: "reserve", card: null, tier: move.reserve_deck, source: "deck", gold: false };
  if (move.buy !== undefined) return { kind: "buy", card: observation.market[move.buy] ?? 0, tier: Math.floor(move.buy / 4) + 1, source: "market", paid: move.pay ?? [] };
  if (move.buy_reserved !== undefined) {
    const held = observation.players[seat]?.reserved[move.buy_reserved];
    return { kind: "buy", card: held?.card ?? 0, tier: held?.tier ?? 0, source: "reserve", paid: move.pay ?? [] };
  }
  if (move.discard) return { kind: "discard", gems: move.discard.map((n) => -n) };
  if (move.noble !== undefined) return { kind: "noble", noble: move.noble };
  return null;
}
