"""The messages of the bot protocol, as they arrive: plain dictionaries with these keys.

Token lists are ordered white, blue, green, red, black, gold; bonuses and costs are the first five.
"""

from __future__ import annotations

import time
from dataclasses import dataclass, field
from typing import Any, Literal, TypedDict

COLORS = ("white", "blue", "green", "red", "black", "gold")


class Move(TypedDict, total=False):
    """One key says what is done: take, reserve, reserve_deck, buy or buy_reserved, or, to a cleanup
    request, discard and noble. A main move may carry the discard and noble its turn needs."""

    take: list[int]
    reserve: int
    reserve_deck: int
    buy: int
    buy_reserved: int
    pay: list[int]
    discard: list[int]
    noble: int


class Reserved(TypedDict):
    tier: int
    card: int | None


class Player(TypedDict):
    tokens: list[int]
    bonuses: list[int]
    prestige: int
    cards: list[int]
    nobles: list[int]
    reserved: list[Reserved]
    eliminated: bool


class Observation(TypedDict):
    viewer: int | None
    turn: int
    turn_cap: int
    to_move: int | None
    pending: Literal["main", "cleanup"] | None
    final_round: bool
    bank: list[int]
    nobles: list[int]
    market: list[int | None]
    decks: list[int]
    players: list[Player]


class _Event(TypedDict):
    type: Literal["take", "reserve", "buy", "pass", "discard", "noble", "refill", "eliminated"]
    turn: int


class Event(_Event, total=False):
    seat: int
    decision: int
    auto: bool
    standin: bool
    elapsed_ms: int
    gems: list[int]
    card: int | None
    tier: int
    slot: int
    source: Literal["market", "deck", "reserve"]
    noble: int
    reason: Literal["timeout", "disconnect", "violation", "disqualified"]


class _Candidate(TypedDict):
    move: Move


class Candidate(_Candidate, total=False):
    value: float
    visits: int


class Report(TypedDict, total=False):
    """What a bot thinks, published when the game is over. At most 4 KB as JSON."""

    placement_probabilities: list[list[float]]
    """`[seat][place - 1]`: the chance of every seat to finish at every place. Each row sums to 1; a tie
    of k seats counts as 1/k for each place they share."""
    candidates: list[Candidate]
    nodes: int
    note: str


class TimeControl(TypedDict):
    initial_ms: int
    increment_ms: int


class _GameStart(TypedDict):
    game_id: int
    mode: Literal["ranked", "calibration", "practice"]
    seat: int
    seats: int
    ruleset: str
    time_control: TimeControl
    resumed: bool
    observation: Observation


class GameStart(_GameStart, total=False):
    opponents: list[str]


class Card(TypedDict):
    id: int
    tier: int
    bonus: str
    prestige: int
    cost: list[int]


class Noble(TypedDict):
    id: int
    prestige: int
    requires: list[int]


@dataclass(slots=True)
class Request:
    """A decision of this bot."""

    game_id: int
    decision: int
    kind: Literal["main", "cleanup"]
    observation: Observation
    legal: list[Move]
    """Every legal move. Answer with one of them, or join a main move with the cleanup its turn needs."""
    events: list[Event]
    """What happened since the last request of this game."""
    clocks_ms: list[int]
    time_left_ms: int
    received: float = field(default_factory=time.monotonic)

    @property
    def seat(self) -> int:
        seat = self.observation["viewer"]
        assert seat is not None
        return seat

    def time_left(self) -> float:
        """Seconds until this seat has lost on time, as of now. The way to the server costs some of them."""
        return self.time_left_ms / 1000 - (time.monotonic() - self.received)


GameEnd = dict[str, Any]
Eliminated = dict[str, Any]
Ack = dict[str, Any]
Update = dict[str, Any]
