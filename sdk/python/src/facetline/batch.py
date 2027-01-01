"""Bots that decide for many games at once from NumPy arrays, as a neural network does."""

from __future__ import annotations

import logging
from collections.abc import Mapping
from dataclasses import dataclass
from typing import Any, NamedTuple

import numpy as np
from numpy.typing import NDArray

from . import layout
from .client import Session
from .types import Event, GameEnd, GameStart, Observation, Request, Update

__all__ = ["Batch", "BatchBot"]

log = logging.getLogger("facetline")

Array = NDArray[Any]

ACT = np.dtype([("header", layout.HEADER), ("move", layout.MOVE)])
STATUS_NAMES = {code: name for name, code in layout.STATUS_CODES.items()}

# Concatenating structured dtypes directly can repack fields or leave padding uninitialized.
POSITION_RECORD = np.dtype((np.void, layout.POSITION.itemsize))
MOVE_RECORD = np.dtype((np.void, layout.MOVE.itemsize))
EVENT_RECORD = np.dtype((np.void, layout.EVENT.itemsize))


class _BinaryRequest(NamedTuple):
    decision: int
    position: Array
    moves: Array
    events: Array


@dataclass(slots=True)
class Batch:
    """The decisions that are open now. Structured arrays, as described in `facetline.layout`."""

    games: Array
    decisions: Array
    positions: Array
    """One `layout.POSITION` per decision: the observation, the clocks, the time left."""
    moves: Array
    """The legal moves of all decisions one after another, as `layout.MOVE`."""
    offsets: Array
    """Those of decision i are `moves[offsets[i]:offsets[i + 1]]`."""
    events: Array
    """What happened in each game since its last request or update, one after another, as `layout.EVENT`."""
    event_offsets: Array
    """Those of decision i are `events[event_offsets[i]:event_offsets[i + 1]]`."""

    def __len__(self) -> int:
        return len(self.games)

    def owners(self) -> Array:
        """For every move, the decision it belongs to."""
        return np.repeat(np.arange(len(self)), np.diff(self.offsets))


class BatchBot:
    """Override `decide`. Ask for several games at once where the server allows it: `run(bot, at_once=64)`."""

    def decide(self, batch: Batch) -> Array:
        """Returns for every decision the index of the chosen one among its own legal moves."""
        raise NotImplementedError

    updates = False
    """Whether `update` is also called while the others decide."""

    def update(self, game: int, position: Array, events: Array) -> None:
        """What happened while another seat decides: one `layout.POSITION` and the `layout.EVENT`s that led to it.
        Called once after the connection was lost in a game, with everything that has happened in it."""

    def game_start(self, game: GameStart) -> None: ...

    def game_end(self, game: GameEnd) -> None: ...

    def eliminated(self, message: dict[str, Any]) -> None: ...


class BatchSession(Session):
    arrays = True

    def read(self, frame: str | bytes, requests: dict[int, Any]) -> None:
        if isinstance(frame, str):
            super().read(frame, requests)
            return
        at = 0
        while at < len(frame):
            header = np.frombuffer(frame, layout.HEADER, 1, at)[0]
            body, end = at + layout.HEADER.itemsize, at + int(header["length"])
            if not body <= end <= len(frame) or (end - at) % 8:
                raise ValueError("invalid binary message length")
            kind = header["type"]
            if kind in (layout.MESSAGE_CODES["request"], layout.MESSAGE_CODES["update"]):
                if body + layout.POSITION.itemsize > end:
                    raise ValueError("truncated binary request")
                position = np.frombuffer(frame, layout.POSITION, 1, body)
                happened, count = int(position["events"][0]), int(position["legal"][0])
                body += layout.POSITION.itemsize
                listed = body + happened * layout.EVENT.itemsize
                if listed + count * layout.MOVE.itemsize != end:
                    raise ValueError("invalid binary request length")
                events = np.frombuffer(frame, layout.EVENT, happened, body)
                game = int(header["game"])
                if game in requests:
                    self.flush(requests)
                if kind == layout.MESSAGE_CODES["update"]:
                    self.bot.update(game, position[0], events)
                else:
                    requests[game] = _BinaryRequest(
                        int(header["decision"]), position, np.frombuffer(frame, layout.MOVE, count, listed), events
                    )
            elif kind == layout.MESSAGE_CODES["ack"]:
                if body + layout.VERDICT.itemsize != end:
                    raise ValueError("invalid binary ack length")
                game = int(header["game"])
                if game in requests:
                    self.flush(requests)
                status = int(np.frombuffer(frame, layout.VERDICT, 1, body)["status"][0])
                if status:
                    log.warning("move refused in game %s: %s", game, STATUS_NAMES.get(status, status))
            at = end

    def updated(self, update: Update) -> None:
        position = _position(update["observation"], update["clocks_ms"])
        position["events"] = len(update["events"])
        self.bot.update(update["game_id"], position[0], _events(update["events"]))

    def answer(self, requests: dict[int, Any]) -> None:
        positions, moves, events = [], [], []
        for request in requests.values():
            if isinstance(request, Request):
                request = _binary(request)
            positions.append(request.position.view(POSITION_RECORD))
            moves.append(request.moves.view(MOVE_RECORD))
            events.append(request.events.view(EVENT_RECORD))
        offsets = _offsets(moves)
        counts = np.diff(offsets)
        batch = Batch(
            np.fromiter(requests, layout.HEADER["game"], len(requests)),
            np.fromiter((r.decision for r in requests.values()), layout.HEADER["decision"], len(requests)),
            np.concatenate(positions).view(layout.POSITION),
            np.concatenate(moves).view(layout.MOVE),
            offsets,
            np.concatenate(events).view(layout.EVENT),
            _offsets(events),
        )
        try:
            chosen = np.asarray(self.bot.decide(batch), "i8")
            if chosen.shape != counts.shape or (chosen < 0).any() or (chosen >= counts).any():
                raise ValueError(
                    f"decide() must return {len(counts)} indices, each below the number of its legal moves"
                )
        except Exception:
            log.exception("the bot failed on %d decisions", len(batch))
            chosen = np.random.default_rng().integers(0, counts)
        if not self.link.binary:
            for i, (game, request) in enumerate(requests.items()):
                self.send(
                    {"type": "act", "game_id": game, "decision": request.decision, "move": request.legal[chosen[i]]}
                )
            return
        acts = np.zeros(len(batch), ACT)
        acts["header"]["type"] = layout.MESSAGE_CODES["act"]
        acts["header"]["length"] = ACT.itemsize
        acts["header"]["decision"], acts["header"]["game"] = batch.decisions, batch.games
        acts["move"] = batch.moves[batch.offsets[:-1] + chosen]
        self.link.send(acts.tobytes())


def _offsets(parts: list[Array]) -> Array:
    """Where each part starts once they are joined, and the end of the last."""
    return np.cumsum([0, *map(len, parts)], dtype=np.intp)


def _binary(request: Request) -> _BinaryRequest:
    """A request in the JSON form as the arrays of the binary one."""
    position = _position(request.observation, request.clocks_ms)
    p = position[0]
    p["kind"] = layout.PENDING_CODES[request.kind]
    p["events"] = len(request.events)
    p["legal"], p["time_left_ms"] = len(request.legal), request.time_left_ms
    moves = np.zeros(len(request.legal), layout.MOVE)
    moves["arg"] = moves["noble"] = layout.ABSENT
    for i, move in enumerate(request.legal):
        fields: Mapping[str, Any] = move
        for main, code in layout.MAIN_CODES.items():
            if main in fields and main != "none":
                moves["main"][i] = code
                if main != "take":
                    moves["arg"][i] = fields[main]
        moves["noble"][i] = move.get("noble", layout.ABSENT)
        for gems in ("take", "pay", "discard"):
            if gems in fields:
                moves["gems"][i] = fields[gems]
    return _BinaryRequest(request.decision, position, moves, _events(request.events))


def _position(o: Observation, clocks_ms: list[int]) -> Array:
    position = np.zeros(1, layout.POSITION)
    p = position[0]
    p["clocks_ms"][: len(clocks_ms)] = clocks_ms
    into = p["observation"]
    into["seats"], into["pending"] = len(o["players"]), layout.PENDING_CODES[o["pending"] or "none"]
    into["viewer"] = layout.ABSENT if o["viewer"] is None else o["viewer"]
    into["to_move"] = layout.ABSENT if o["to_move"] is None else o["to_move"]
    into["turn"], into["turn_cap"] = o["turn"], o["turn_cap"]
    into["final_round"] = o["final_round"]
    into["bank"], into["decks"] = o["bank"], o["decks"]
    into["market"] = [layout.ABSENT if card is None else card for card in o["market"]]
    into["nobles"] = (o["nobles"] + [layout.ABSENT] * 5)[:5]
    into["players"]["reserved_card"] = layout.ABSENT
    for seat, player in enumerate(o["players"]):
        to = into["players"][seat]
        to["tokens"], to["bonuses"] = player["tokens"], player["bonuses"]
        to["prestige"], to["eliminated"] = player["prestige"], player["eliminated"]
        for i, reserved in enumerate(player["reserved"]):
            to["reserved_tier"][i] = reserved["tier"]
            to["reserved_card"][i] = layout.ABSENT if reserved["card"] is None else reserved["card"]
        to["nobles"] = sum(1 << noble for noble in player["nobles"])
        for card in player["cards"]:
            to["cards"][card // 8] |= 1 << card % 8
    return position


def _events(events: list[Event]) -> Array:
    out = np.zeros(len(events), layout.EVENT)
    for field in ("seat", "slot", "card", "noble"):
        out[field] = layout.ABSENT
    for to, event in zip(out, events):
        fields: Mapping[str, Any] = event
        to["type"], to["turn"] = layout.EVENT_CODES[event["type"]], event["turn"]
        to["flags"] = fields.get("auto", False) | fields.get("standin", False) << 1 | ("decision" in fields) << 2
        for field in ("seat", "tier", "slot", "card", "noble", "gems", "decision", "elapsed_ms"):
            if fields.get(field) is not None:
                to[field] = fields[field]
        if "source" in fields:
            to["detail"] = layout.SOURCE_CODES[fields["source"]]
        elif "reason" in fields:
            to["detail"] = layout.REASON_CODES[fields["reason"]]
    return out
