"""Decides for many games in one pass over NumPy arrays. A network would take the place of `scores`."""

import numpy as np
from numpy.typing import NDArray

import gemgate
from gemgate import layout

PRESTIGE = np.array([card["prestige"] for card in gemgate.CARDS] + [0], "f4")


class Batched(gemgate.BatchBot):
    def scores(self, batch: gemgate.Batch) -> NDArray[np.float32]:
        """How good every legal move of every decision looks."""
        moves, market = batch.moves, batch.positions["observation"]["market"]
        owner = batch.owners()
        buys = moves["main"] == layout.MAIN_CODES["buy"]
        reserved = moves["main"] == layout.MAIN_CODES["buy_reserved"]
        scores: NDArray[np.float32] = moves["gems"].sum(1).astype("f4") * (moves["main"] == layout.MAIN_CODES["take"])
        cards = np.where(market[owner[buys], moves["arg"][buys]] < 90, market[owner[buys], moves["arg"][buys]], 90)
        scores[buys] = 20 + 5 * PRESTIGE[cards] - moves["gems"][buys].sum(1) / 4
        scores[reserved] = 25
        scores += np.random.default_rng().random(len(scores), "f4") / 100
        return scores

    def decide(self, batch: gemgate.Batch) -> NDArray[np.int64]:
        scores = self.scores(batch)
        return np.array([scores[a:b].argmax() for a, b in zip(batch.offsets, batch.offsets[1:])])


if __name__ == "__main__":
    gemgate.run(Batched(), at_once=64)
