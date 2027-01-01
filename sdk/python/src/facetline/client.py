"""Plays for a bot: connects, asks for games, answers with what the bot decides, and reconnects."""

from __future__ import annotations

import json
import logging
import os
import queue
import random
import re
import sys
import threading
import time
from datetime import datetime, timezone
from typing import Any, Literal, Protocol

from websockets.exceptions import ConnectionClosed, InvalidStatus
from websockets.sync.client import ClientConnection, connect

from . import catalog
from .types import Ack, Eliminated, GameEnd, GameStart, Move, Report, Request, Update

__all__ = ["ARENA", "Bot", "Refused", "run"]

log = logging.getLogger("facetline")

ARENA = "wss://play.facetline.dev/v1/bot"
"""Where bots connect unless FACETLINE_URL or `url` says otherwise."""

PROTOCOL = "facetline-bot-v1"


class Refused(Exception):
    """The arena does not let this bot play, and trying again would not change that."""


class Bot:
    """Override `decide`. Everything else is optional."""

    updates = False
    """Whether `update` is called while the others decide."""

    def decide(self, request: Request) -> Move:
        """Returns one of `request.legal`. An exception is logged, and a random legal move played instead."""
        raise NotImplementedError

    def report(self, request: Request, move: Move) -> Report | None:
        """What the bot thinks about the position, called after `decide`. It stays hidden until the game ends."""
        return None

    def game_start(self, game: GameStart) -> None:
        """A game starts, or goes on after the connection was lost (`game["resumed"]`)."""

    def update(self, update: Update) -> None: ...

    def ack(self, ack: Ack) -> None:
        """The arena's answer to a move."""

    def eliminated(self, message: Eliminated) -> None:
        """This bot lost its seat, and may have to wait before the next ranked game."""

    def game_end(self, game: GameEnd) -> None: ...


class Link(Protocol):
    """Where messages come from and go to."""

    binary: bool
    """Whether it can carry the binary form."""

    def receive(self, timeout: float | None) -> str | bytes | None:
        """The next frame, or None if none arrives in time. Raises EOFError at the end."""

    def send(self, frame: str | bytes) -> None: ...


class Socket:
    binary = True

    def __init__(self, connection: ClientConnection) -> None:
        self.connection = connection

    def receive(self, timeout: float | None) -> str | bytes | None:
        try:
            return self.connection.recv(timeout)
        except TimeoutError:
            return None

    def send(self, frame: str | bytes) -> None:
        self.connection.send(frame)


class Lines:
    """Standard input and output, one message per line, as `facetline local` and `facetline connect` start a program."""

    binary = False

    def __init__(self) -> None:
        self.out = sys.stdout
        sys.stdout = sys.stderr  # what the bot prints must not get between the messages
        self.lines: queue.SimpleQueue[str | None] = queue.SimpleQueue()
        threading.Thread(target=self._read, daemon=True).start()

    def _read(self) -> None:
        for line in sys.stdin:
            self.lines.put(line)
        self.lines.put(None)

    def receive(self, timeout: float | None) -> str | bytes | None:
        try:
            line = self.lines.get(timeout=timeout) if timeout is None or timeout > 0 else self.lines.get_nowait()
        except queue.Empty:
            return None
        if line is None:
            raise EOFError
        return line

    def send(self, frame: str | bytes) -> None:
        assert isinstance(frame, str)
        self.out.write(frame + "\n")
        self.out.flush()


class Session:
    """One connection's worth of play. It asks for games again whenever fewer than wanted are left."""

    arrays = False  # requests are wanted in the binary form

    def __init__(
        self, bot: Any, link: Link, mode: Literal["ranked", "practice"], games: int | None, at_once: int
    ) -> None:
        self.bot, self.link, self.mode, self.left, self.at_once = bot, link, mode, games, at_once
        self.updates = bot.updates
        self.playing: dict[int, int | None] = {}  # games in progress, and this bot's seat in them
        self.asked = 0
        self.unproven = False  # ranked play first needs a practice game
        self.limit = 0  # until the arena has said hello
        self.again: float | None = None  # when a refused request for games may be repeated

    @property
    def done(self) -> bool:
        return self.left is not None and self.left <= 0 and not self.playing

    def serve(self) -> None:
        """Plays until the wanted number of games is over. Raises when the link ends before that."""
        while not self.done:
            wait = None if self.again is None else max(0.0, self.again - time.monotonic())
            frame = self.link.receive(wait)
            if frame is None:
                self.again = None
            # Whatever has arrived is read before anything is thought about, so that a batch is as large
            # as it can be and a ready check is answered in time.
            requests: dict[int, Any] = {}
            over = False
            while frame is not None:
                self.read(frame, requests)
                if self.done:
                    return  # the other side may be gone by now, and that is no loss
                try:
                    frame = self.link.receive(0)
                except EOFError:
                    frame, over = None, True
            if requests:
                self.flush(requests)
            if over:
                raise EOFError
            if self.again is None:
                self.ask()

    def read(self, frame: str | bytes, requests: dict[int, Any]) -> None:
        messages = json.loads(frame)
        for message in messages if isinstance(messages, list) else [messages]:
            self.handle(message, requests)

    def handle(self, message: dict[str, Any], requests: dict[int, Any]) -> None:
        kind = message["type"]
        if message.get("game_id") in requests:
            self.flush(requests)
        if kind == "request":
            game = message["game_id"]
            requests[game] = Request(
                game, message["decision"], message["kind"], message["observation"], message.get("legal", []),
                message["events"], message["clocks_ms"], message["time_left_ms"],
            )  # fmt: skip
        elif kind == "ack":
            if not message["accepted"]:
                log.warning("move refused in game %s: %s", message["game_id"], message["error"])
            if isinstance(self.bot, Bot):
                self.bot.ack(message)
        elif kind == "update":
            self.updated(message)
        elif kind == "ready_check":
            self.send({"type": "ready_ack", "check": message["check"]})
        elif kind == "game_start":
            if message["game_id"] not in self.playing:
                self.asked = max(0, self.asked - 1)
            self.playing[message["game_id"]] = message["seat"]
            self.bot.game_start(message)
        elif kind == "game_end" or kind == "eliminated":
            self.leave(message)
        elif kind == "hello":
            self.greet(message)
        elif kind == "notice":
            self.notice(message)

    def updated(self, update: Any) -> None:
        self.bot.update(update)

    def greet(self, hello: dict[str, Any]) -> None:
        if hello["protocol"] != PROTOCOL:
            raise Refused(f"the arena speaks {hello['protocol']}; update the facetline package")
        if hello["ruleset"]["catalog"]["sha256"] != catalog.SHA256:
            raise Refused("the arena plays with other cards; update the facetline package")
        status = hello["bot"]["status"]
        if status == "retired":
            raise Refused("this bot is retired")
        self.unproven = status in ("pending", "revalidate")
        self.limit = hello["limits"]["concurrent_games"]
        self.playing = dict.fromkeys(hello["game_ids"])
        self.asked = 0
        log.info("connected as %s on %s", hello["bot"]["name"], hello["bot"]["ladder"])

    def ask(self) -> None:
        """Asks for as many games as there is room for. A `ready` replaces an earlier one that still waits."""
        free = min(self.at_once, self.limit) - len(self.playing)
        if self.unproven:
            free = min(free, 1 - len(self.playing))
        elif self.left is not None:
            if self.asked:
                return  # some of those may be starting right now, and none may start beyond the wanted number
            free = min(free, self.left - len(self.playing))
        if free <= 0 or free == self.asked:
            return
        self.asked = free
        practice = self.mode == "practice" or self.unproven
        wire = "binary" if self.arrays and self.link.binary else "json"
        self.send(
            {
                "type": "ready",
                "mode": "practice" if practice else "ranked",
                "count": free,
                "wire": wire,
                "updates": self.updates,
            }
        )

    def leave(self, message: dict[str, Any]) -> None:
        seat = self.playing.pop(message["game_id"], None)
        if message["type"] == "game_end":
            if self.unproven and self.mode == "ranked":
                self.unproven = False  # if it was not good enough, the arena says so
            elif self.left is not None:
                self.left -= 1
            place = message["result"]["placements"][seat] if seat is not None else "?"
            log.info("game %s ended, place %s %s", message["game_id"], place, message["urls"]["game"])
            self.bot.game_end(message)
        else:
            if self.left is not None:
                self.left -= 1
            log.warning("eliminated from game %s: %s", message["game_id"], message["reason"])
            self.bot.eliminated(message)
            self.wait(message["queue_after"])

    def notice(self, notice: dict[str, Any]) -> None:
        log.info("%s", notice["message"])
        if notice["code"] == "status_changed":
            # A bot that was paused or suspended has lost its place in the queue. Asking again keeps one it still has.
            self.asked, self.again = 0, None
        if notice["code"] != "queue_refused":
            return
        self.asked = 0
        if notice["reason"] == "unvalidated" and not self.unproven:
            self.unproven = True
        else:
            self.wait(notice.get("until"), 30)

    def wait(self, until: str | None, otherwise: float = 0) -> None:
        """Asks for games again at the given time."""
        if until is not None:
            at = datetime.fromisoformat(
                re.sub(r"(\.\d+)?Z$", "+00:00", until)
            )  # Python 3.10 reads few kinds of fractions
            otherwise = (at - datetime.now(timezone.utc)).total_seconds() + 1
        if otherwise > 0:
            self.again = time.monotonic() + otherwise

    def flush(self, requests: dict[int, Any]) -> None:
        # If the game goes on before the bot answers (a replay or a late answer), show each decision in turn.
        self.answer(requests)
        requests.clear()

    def answer(self, requests: dict[int, Any]) -> None:
        for request in requests.values():
            act: dict[str, Any] = {"type": "act", "game_id": request.game_id, "decision": request.decision}
            try:
                act["move"] = self.bot.decide(request)
                if (report := self.bot.report(request, act["move"])) is not None:
                    act["report"] = report
            except Exception:
                log.exception("the bot failed in game %s, decision %s", request.game_id, request.decision)
                act["move"] = act.get("move") or random.choice(request.legal)
            self.send(act)

    def send(self, message: dict[str, Any]) -> None:
        self.link.send(json.dumps(message, separators=(",", ":")))


def session_for(bot: Any) -> type[Session]:
    if isinstance(bot, Bot):
        return Session
    from .batch import BatchBot, BatchSession

    if isinstance(bot, BatchBot):
        return BatchSession
    raise TypeError("a bot is a facetline.Bot or a facetline.BatchBot")


def run(
    bot: Any,
    token: str | None = None,
    *,
    mode: Literal["ranked", "practice"] = "ranked",
    games: int | None = None,
    at_once: int = 1,
    url: str | None = None,
) -> None:
    """Plays with a bot until `games` are over, or for good.

    The token comes from the bot's page and is best kept in the environment, as FACETLINE_TOKEN. A bot that
    has not proven itself yet plays a practice game first. Started by `facetline local` or `facetline connect`,
    the same program plays over standard input and output instead.
    """
    kind = session_for(bot)
    if os.environ.get("FACETLINE_LINES"):
        try:
            kind(bot, Lines(), mode, games, at_once).serve()
        except EOFError:
            pass
        return
    token = token or os.environ.get("FACETLINE_TOKEN")
    if not token:
        raise Refused("no token: set FACETLINE_TOKEN to the one from your bot's page")
    url = url or os.environ.get("FACETLINE_URL", ARENA)
    pause = 1.0
    while True:
        session = None
        try:
            with connect(url, additional_headers={"Authorization": f"Bearer {token}"}, max_size=1 << 22) as connection:
                session = kind(bot, Socket(connection), mode, games, at_once)
                pause = 1.0
                session.serve()
                return
        except InvalidStatus as answer:
            if answer.response.status_code in (401, 403):
                raise Refused("the arena does not know this token") from None
            log.warning("the arena answered %s", answer.response.status_code)
        except ConnectionClosed as closed:
            code = closed.rcvd.code if closed.rcvd else None
            if code == 4001:
                raise Refused("another connection plays with this token now") from None
            if code == 4003:
                raise Refused("the token was revoked, or the bot retired or banned") from None
            log.warning("connection lost (%s)", code or "no reason given")
        except OSError as error:
            log.warning("the arena cannot be reached: %s", error)
        if session is not None:
            games = session.left
        time.sleep(pause / 2 + random.random() * pause / 2)
        pause = min(pause * 2, 30.0)
