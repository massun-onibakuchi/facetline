# /// script
# requires-python = ">=3.12"
# dependencies = ["splendor-game"]
#
# [tool.uv.sources]
# splendor-game = { path = "../extern/splendor-game" }
# ///
"""Plays random games with splendor-game and prints them in Facetline's terms, one JSON object per line.

`mise run check:engine` feeds them to engine/oracle_test.go, which replays each game with the Go
engine and compares every observation, every list of legal moves and the outcome. The two engines
share no code, so a rule they both get wrong would have to be got wrong twice.

usage: oracle_games.py GAMES_PER_SEAT_COUNT [FIRST_SEED]"""

import json
import random
import sys

from splendor_game import Catalog, Episode, derive64

TIER_START = (0, 40, 70, 90)
catalog = Catalog.standard()


def compact(items):
    return [item for item in items if item is not None]


def observation(episode: Episode, viewer: int | None) -> dict:
    raw = json.loads(episode.observation(viewer).to_json())
    over = episode.is_terminal()
    unseen = raw["unknown_card_ids"]
    hidden = [r["tier"] for p in raw["players"] for r in compact(p["reserves"]) if r["card_id"] is None]
    return {
        "viewer": viewer,
        "turn": raw["game_ply"],
        "turn_cap": raw["max_game_plies"],
        "to_move": None if over else raw["current_player"],
        "pending": None if over else raw["phase"],
        "final_round": raw["endgame_trigger_player"] is not None,
        "bank": raw["bank_tokens"],
        "nobles": sorted(compact(raw["noble_ids"])),
        "market": raw["market_card_ids"],
        "decks": [sum(TIER_START[t] <= c < TIER_START[t + 1] for c in unseen) - hidden.count(t + 1) for t in range(3)],
        "players": raw["players"],
    }


def move(key: str, reserved: list[int], table: list[int | None]) -> dict:
    """A choice key as a Move. Keys name a reserved card by id and a noble by its place on the table."""
    family, *fields = key.split("|")
    if family == "cleanup":
        values = dict(field.split("=") for field in fields)
        discard = [int(n) for n in values["d"].split(",")]
        result = {"discard": discard} if any(discard) else {}
        if values["n"] != "-":
            result["noble"] = table[int(values["n"])]
        return result
    kind, values = fields[0], dict(field.split("=") for field in fields[1:])
    delta, pay = ([int(n) for n in values[name].split(",")] for name in "dp")
    slot = (int(values.get("t", 1)) - 1) * 4 + int(values.get("s", 0))
    match kind:
        case "take":
            return {"take": delta}
        case "reserve_visible":
            return {"reserve": slot}
        case "reserve_blind":
            return {"reserve_deck": int(values["t"])}
        case "buy_visible":
            return {"buy": slot, "pay": pay}
        case "buy_reserved":
            return {"buy_reserved": reserved.index(int(values["c"])), "pay": pay}
    raise ValueError(key)


def play(seats: int, seed: int) -> dict | None:
    """One game, or None if forced turns drew several cards of a tier between two decisions, which
    hides their order in the deck."""
    rng = random.Random(seed)
    episode = Episode(catalog, seats, 80 * seats, derive64(seed, "setup"), derive64(seed, "episode"))
    opening = json.loads(episode.observation(None).to_json())
    market = opening["market_card_ids"]
    drawn = [market[4 * t : 4 * t + 4] for t in range(3)]
    orders: list[list[int]] = [[] for _ in range(seats)]  # each seat's reserves in reservation order
    log = []

    def sync(before: list[int | None]) -> bool:
        """Notes the cards that appeared: refilled market slots and blind reservations."""
        for seat in range(seats):
            raw = json.loads(episode.observation(seat).to_json())
            own = [r["card_id"] for r in compact(raw["players"][seat]["reserves"])]
            orders[seat] = [c for c in orders[seat] if c in own] + [c for c in own if c not in orders[seat]]
        now = json.loads(episode.observation(None).to_json())["market_card_ids"]
        known = {c for tier in drawn for c in tier}
        fresh = {c for old, c in zip(before, now) if c != old and c is not None}
        fresh = (fresh | {c for cards in orders for c in cards}) - known
        tiers = [(card >= 40) + (card >= 70) for card in fresh]
        for card, t in zip(fresh, tiers):
            drawn[t].append(card)
        left = observation(episode, None)["decks"]
        gone = [TIER_START[t + 1] - TIER_START[t] - left[t] for t in range(3)]
        return len(set(tiers)) == len(tiers) and [len(cards) for cards in drawn] == gone

    def shape(viewer: int | None) -> dict:
        o = observation(episode, viewer)
        for seat, p in enumerate(o["players"]):
            by_card = {r["card_id"]: r for r in compact(p["reserves"])}
            tiers = {c: 1 + (c >= 40) + (c >= 70) for c in orders[seat]}
            p_out = {
                "tokens": p["tokens"],
                "bonuses": p["bonuses"],
                "prestige": p["prestige"],
                "purchased": p["purchased_cards"],
                "reserved": [{"tier": tiers[c], "card": c if c in by_card else None} for c in orders[seat]],
            }
            o["players"][seat] = p_out
        return o

    while not episode.is_terminal():
        seat = episode.current_player()
        before = json.loads(episode.observation(None).to_json())
        keys = episode.choices()
        moves = [move(key, orders[seat], before["noble_ids"]) for key in keys]
        if len({m.get("noble") for m in moves}) == 1:
            # The only noble that qualifies is no choice. Its key names it all the same if tokens have to go back.
            for m in moves:
                m.pop("noble", None)
        buys = [i for i, m in enumerate(moves) if "pay" in m]
        # Uniform play rarely buys and seldom finishes; half the time a purchase is preferred.
        pick = rng.choice(buys) if buys and rng.random() < 0.5 else rng.randrange(len(keys))
        log.append({"seat": seat, "observation": shape(seat), "legal": moves, "move": moves[pick]})
        episode.select(keys[pick])
        if not sync(before["market_card_ids"]):
            return None

    result = episode.result()
    decks = [drawn[t] + [c for c in range(TIER_START[t], TIER_START[t + 1]) if c not in drawn[t]] for t in range(3)]
    return {
        "seats": seats,
        "seed": seed,
        "setup": {"decks": decks, "nobles": opening["noble_ids"]},
        "decisions": log,
        "final": shape(None),
        "target": result.reason == "target_score_equal_turns",
        "winners": list(result.winners),
    }


games, first = int(sys.argv[1]), int(sys.argv[2]) if len(sys.argv) > 2 else 1
for seats in (2, 3, 4):
    for seed in range(first, first + games):
        if game := play(seats, seed):
            print(json.dumps(game, separators=(",", ":")))
