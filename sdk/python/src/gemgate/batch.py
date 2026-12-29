"""Bots that decide for many games at once from NumPy arrays, as a neural network does."""

from __future__ import annotations

import logging
from dataclasses import dataclass
from typing import Any

import numpy as np
from numpy.typing import NDArray

from . import layout
from .client import Session
from .types import GameEnd, GameStart

__all__ = ["Batch", "BatchBot"]

log = logging.getLogger("gemgate")

Array = NDArray[Any]

ACT = np.dtype([("header", layout.HEADER), ("move", layout.MOVE)])


@dataclass(slots=True)
class Batch:
    """The decisions that are open now. Structured arrays, as described in `gemgate.layout`."""

    games: Array
    decisions: Array
    positions: Array
    """One `layout.POSITION` per decision: the observation, the clocks, the time left."""
    moves: Array
    """The legal moves of all decisions one after another, as `layout.MOVE`."""
    offsets: Array
    """Those of decision i are `moves[offsets[i]:offsets[i + 1]]`."""

    def __len__(self) -> int:
        return len(self.games)

    def owners(self) -> Array:
        """For every move, the decision it belongs to."""
        return np.repeat(np.arange(len(self)), np.diff(self.offsets))


class BatchBot:
    """Override `decide`. Ask for several games at once where the server allows it: `run(bot, at_once=64)`."""

    updates = False

    def decide(self, batch: Batch) -> Array:
        """Returns for every decision the index of the chosen one among its own legal moves."""
        raise NotImplementedError

    def game_start(self, game: GameStart) -> None: ...

    def game_end(self, game: GameEnd) -> None: ...

    def eliminated(self, message: dict[str, Any]) -> None: ...

    def ack(self, ack: dict[str, Any]) -> None: ...

    def update(self, update: dict[str, Any]) -> None: ...


class BatchSession(Session):
    arrays = True

    def read(self, frame: str | bytes, requests: list[Any]) -> None:
        if isinstance(frame, str):
            super().read(frame, requests)
            return
        at = 0
        while at < len(frame):
            header = np.frombuffer(frame, layout.HEADER, 1, at)[0]
            body, end = at + layout.HEADER.itemsize, at + int(header["length"])
            if header["type"] == layout.MESSAGE_CODES["request"]:
                position = np.frombuffer(frame, layout.POSITION, 1, body)
                body += layout.POSITION.itemsize + int(position[0]["events"]) * layout.EVENT.itemsize
                requests.append(
                    (
                        header["game"],
                        header["decision"],
                        position,
                        np.frombuffer(frame, layout.MOVE, int(position[0]["legal"]), body),
                    )
                )
            elif header["type"] == layout.MESSAGE_CODES["ack"]:
                verdict = np.frombuffer(frame, layout.VERDICT, 1, body)[0]
                if verdict["status"]:
                    log.warning(
                        "move refused in game %s: %s", header["game"], list(layout.STATUS_CODES)[verdict["status"]]
                    )
            at = end

    def answer(self, requests: list[Any]) -> None:
        if not isinstance(requests[0], tuple):  # the line transport has only the JSON form
            requests = [_binary(r) for r in requests]
        moves = [r[3] for r in requests]
        batch = Batch(
            np.array([r[0] for r in requests], "<u8"), np.array([r[1] for r in requests], "<u4"), np.concatenate([r[2] for r in requests]),
            np.concatenate(moves), np.concatenate([[0], np.cumsum([len(m) for m in moves])]),
        )  # fmt: skip
        counts = np.diff(batch.offsets)
        try:
            chosen = np.asarray(self.bot.decide(batch), "i8")
            if chosen.shape != counts.shape or (chosen < 0).any() or (chosen >= counts).any():
                raise ValueError(
                    f"decide() must return {len(counts)} indices, each below the number of its legal moves"
                )
        except Exception:
            log.exception("the bot failed on %d decisions", len(batch))
            chosen = np.random.default_rng().integers(0, counts)
        if not isinstance(requests[0][0], np.generic):
            for i, r in enumerate(requests):
                self.send({"type": "act", "game_id": r[0], "decision": r[1], "move": r[4][chosen[i]]})
            return
        acts = np.zeros(len(batch), ACT)
        acts["header"]["type"] = layout.MESSAGE_CODES["act"]
        acts["header"]["length"] = ACT.itemsize
        acts["header"]["decision"], acts["header"]["game"] = batch.decisions, batch.games
        acts["move"] = batch.moves[batch.offsets[:-1] + chosen]
        self.link.send(acts.tobytes())


def _binary(request: Any) -> tuple[Any, ...]:
    """A request in the JSON form as the arrays of the binary one."""
    position = np.zeros(1, layout.POSITION)
    p, o = position[0], request.observation
    p["kind"] = layout.PENDING_CODES[request.kind]
    p["legal"], p["time_left_ms"] = len(request.legal), request.time_left_ms
    p["clocks_ms"][: len(request.clocks_ms)] = request.clocks_ms
    into = p["observation"]
    into["seats"], into["pending"] = len(o["players"]), layout.PENDING_CODES[o["pending"] or "none"]
    for name in ("viewer", "to_move"):
        into[name] = layout.ABSENT if o[name] is None else o[name]
    for name in ("turn", "turn_cap", "final_round", "bank", "decks"):
        into[name] = o[name]
    into["market"] = [layout.ABSENT if card is None else card for card in o["market"]]
    into["nobles"] = (o["nobles"] + [layout.ABSENT] * 5)[:5]
    into["players"]["reserved_card"] = layout.ABSENT
    for seat, player in enumerate(o["players"]):
        to = into["players"][seat]
        for name in ("tokens", "bonuses", "prestige", "eliminated"):
            to[name] = player[name]
        for i, reserved in enumerate(player["reserved"]):
            to["reserved_tier"][i] = reserved["tier"]
            to["reserved_card"][i] = layout.ABSENT if reserved["card"] is None else reserved["card"]
        to["nobles"] = sum(1 << noble for noble in player["nobles"])
        for card in player["cards"]:
            to["cards"][card // 8] |= 1 << card % 8
    moves = np.zeros(len(request.legal), layout.MOVE)
    moves["arg"] = moves["noble"] = layout.ABSENT
    for i, move in enumerate(request.legal):
        for main in ("take", "reserve", "reserve_deck", "buy", "buy_reserved"):
            if main in move:
                moves["main"][i] = layout.MAIN_CODES[main]
                if main != "take":
                    moves["arg"][i] = move[main]
        moves["noble"][i] = move.get("noble", layout.ABSENT)
        for gems in ("take", "pay", "discard"):
            if gems in move:
                moves["gems"][i] = move[gems]
    return request.game_id, request.decision, position, moves, request.legal
