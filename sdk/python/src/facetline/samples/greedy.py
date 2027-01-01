"""Values every legal move by what it brings this turn, plays the best, and reports its guess of the standing."""

import math
from itertools import permutations

import facetline
from facetline import CARDS, COLORS, NOBLES


def missing(cost: list[int], player: facetline.Player) -> int:
    """How many tokens a player still needs for a card. Gold stands in for any gem."""
    short = sum(max(0, price - player["bonuses"][c] - player["tokens"][c]) for c, price in enumerate(cost))
    return max(0, short - player["tokens"][5])


class Greedy(facetline.Bot):
    def value(self, move: facetline.Move, o: facetline.Observation, me: facetline.Player) -> float:
        value = 0.0
        if "buy" in move or "buy_reserved" in move:
            source = o["market"][move["buy"]] if "buy" in move else me["reserved"][move["buy_reserved"]]["card"]
            assert source is not None
            card = CARDS[source]
            bonus = COLORS.index(card["bonus"])
            wanted = sum(1 for n in o["nobles"] if NOBLES[n]["requires"][bonus] > me["bonuses"][bonus])
            value += (
                40
                + 12 * card["prestige"]
                + 3 * wanted
                - 1.5 * me["bonuses"][bonus]
                - sum(move["pay"])
                - 2 * move["pay"][5]
            )
            if me["prestige"] + card["prestige"] >= 15:
                value += 1000
        elif "take" in move:
            after: facetline.Player = {
                **me,
                "tokens": [have + change for have, change in zip(me["tokens"], move["take"])],
            }
            value += sum(move["take"])
            for card_id in [*o["market"], *(r["card"] for r in me["reserved"])]:
                if card_id is not None:
                    card = CARDS[card_id]
                    closer = missing(card["cost"], me) - missing(card["cost"], after)
                    value += closer * (1 + 1.5 * card["prestige"]) / (1 + missing(card["cost"], after))
        elif "reserve" in move:
            target = o["market"][move["reserve"]]
            assert target is not None
            value += CARDS[target]["prestige"] - missing(CARDS[target]["cost"], me) / 2 + (1 if o["bank"][5] else 0)
        elif "noble" in move:
            value += 1
        return value

    def decide(self, request: facetline.Request) -> facetline.Move:
        o = request.observation
        me = o["players"][request.seat]
        return max(request.legal, key=lambda move: self.value(move, o, me))

    def report(self, request: facetline.Request, move: facetline.Move) -> facetline.Report:
        # Plackett-Luce: each place goes to one of the seats still without one, in proportion to its strength.
        strength = [
            math.exp((p["prestige"] + sum(p["bonuses"])) / 4) if not p["eliminated"] else 1e-9
            for p in request.observation["players"]
        ]
        seats = range(len(strength))
        chances = [[0.0 for _ in seats] for _ in seats]
        for order in permutations(seats):
            chance = math.prod(strength[seat] / sum(strength[s] for s in order[i:]) for i, seat in enumerate(order))
            for place, seat in enumerate(order):
                chances[seat][place] += chance
        return {"placement_probabilities": [[round(p, 3) for p in row] for row in chances]}


if __name__ == "__main__":
    facetline.run(Greedy())
