"""Plays the samples at a real referee: `facetline local` runs the arena's rules, clocks and protocol."""

import json
import os
import subprocess
import sys
import time
from pathlib import Path

import numpy as np
import pytest

import facetline
from facetline import layout
from facetline.batch import BatchSession
from facetline.client import Session

FACETLINE = os.environ.get("FACETLINE", "facetline")
SAMPLES = ["anything:Anything", "greedy:Greedy", "batched:Batched"]


def others(seats: int) -> list[str]:
    """Players for the other seats."""
    return [
        flag for policy in ["greedy-v1", "uniform-v1", "greedy-slips50-v1"][: seats - 1] for flag in ("-policy", policy)
    ]


def finish(process: subprocess.Popen[str], games: int) -> None:
    """Waits for the summary, whose row for the bot counts its games, eliminations and refused moves."""
    out, _ = process.communicate(timeout=60)
    assert process.returncode == 0, out
    row = next(line.split() for line in out.splitlines() if line.split()[:1] == ["bot"])
    assert (row[1], row[-5], row[-4]) == (str(games), "0", "0"), out


@pytest.mark.parametrize("sample", SAMPLES)
@pytest.mark.parametrize("seats", [2, 4])
def test_lines(sample: str, seats: int) -> None:
    command = f"bot={sys.executable} -m facetline facetline.samples.{sample}"
    local = subprocess.Popen(
        [FACETLINE, "local", "-bot", command, *others(seats), "-seats", str(seats), "-games", "8", "-at-once", "4"],
        stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True,
    )  # fmt: skip
    finish(local, 8)


@pytest.mark.parametrize("sample", SAMPLES)
def test_connection(sample: str) -> None:
    listen = "127.0.0.1:7461"
    local = subprocess.Popen(
        [FACETLINE, "local", "-remote", "bot", *others(3), "-seats", "3", "-games", "6", "-at-once", "3", "-listen", listen],
        stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True,
    )  # fmt: skip
    time.sleep(0.5)
    module, name = sample.split(":")
    bot = getattr(__import__(f"facetline.samples.{module}", fromlist=[name]), name)()
    facetline.run(bot, "bot", games=6, at_once=3, url=f"ws://{listen}/v1/bot")
    finish(local, 6)


def test_a_failing_bot_still_answers(tmp_path: Path) -> None:
    program = tmp_path / "broken.py"
    program.write_text(
        "import facetline\n\n\nclass Broken(facetline.Bot):\n    def decide(self, request):\n        return 1 / 0\n\n\nfacetline.run(Broken())\n"
    )
    command = [FACETLINE, "local", "-bot", f"bot={sys.executable} {program}", "-policy", "uniform-v1", "-games", "2"]
    local = subprocess.run(command, capture_output=True, text=True, timeout=60, check=False)
    assert local.returncode == 0 and "2 of 2 games" in local.stderr, local.stderr
    assert "ZeroDivisionError" in local.stderr


def test_a_program_gets_every_ending_and_no_token(tmp_path: Path) -> None:
    program = tmp_path / "my bot.py"
    program.write_text(
        """
import os
import facetline
from facetline.samples.anything import Anything

class Counting(Anything):
    def game_end(self, game):
        with open(__file__ + ".seen", "a") as file:
            file.write(f"{game['type']} {'FACETLINE_TOKEN' in os.environ}\\n")

facetline.run(Counting())
"""
    )
    command = [
        FACETLINE,
        "local",
        "-bot",
        f"bot='{sys.executable}' '{program}'",
        "-policy",
        "uniform-v1",
        "-games",
        "3",
    ]
    subprocess.run(command, env={**os.environ, "FACETLINE_TOKEN": "secret"}, timeout=60, check=True)
    assert Path(f"{program}.seen").read_text() == "game_end False\n" * 3


def test_a_record_tells_what_the_seat_was_told(tmp_path: Path) -> None:
    program = tmp_path / "raw.py"
    program.write_text(
        """
import json, sys

with open(__file__ + ".seen", "w") as seen:
    for line in sys.stdin:
        message = json.loads(line)
        answer = {}
        if message["type"] == "hello":
            answer = {"type": "ready", "mode": "practice"}
        elif message["type"] == "ready_check":
            answer = {"type": "ready_ack", "check": message["check"]}
        elif message["type"] in ("game_start", "request", "game_end"):
            print(line.strip(), file=seen, flush=True)
        if message["type"] == "request":
            answer = {"type": "act", "game_id": message["game_id"], "decision": message["decision"], "move": message["legal"][-1]}
        if answer:
            print(json.dumps(answer), flush=True)
"""
    )
    subprocess.run(
        [FACETLINE, "local", "-bot", f"bot='{sys.executable}' '{program}'", "-policy", "greedy-v1", "-games", "1", "-out", str(tmp_path)],
        timeout=60, check=True,
    )  # fmt: skip
    live = [json.loads(line) for line in Path(f"{program}.seen").read_text().splitlines()]
    replayed = subprocess.run(
        [FACETLINE, "replay", "-seat", str(live[0]["seat"]), str(tmp_path / "000001.record.json")], capture_output=True, text=True, check=True
    )  # fmt: skip
    again = [json.loads(line) for line in replayed.stdout.splitlines()]
    del live[0]["opponents"]  # a record holds no names
    assert again[:-1] == live[:-1]
    assert again[-1]["result"] == live[-1]["result"] and len(live) > 10


def test_a_bot_goes_through_a_record_in_order(tmp_path: Path) -> None:
    subprocess.run(
        [FACETLINE, "local", "-policy", "greedy-v1", "-policy", "uniform-v1", "-games", "1", "-out", str(tmp_path)],
        check=True,
    )
    messages = tmp_path / "messages.jsonl"
    with messages.open("w") as file:
        subprocess.run(
            [FACETLINE, "replay", "-seat", "0", str(tmp_path / "000001.record.json")], stdout=file, check=True
        )
    program = tmp_path / "order.py"
    program.write_text(
        """
import facetline

class Order(facetline.Bot):
    seen = []
    def game_start(self, game): self.seen.append("start")
    def decide(self, request):
        self.seen.append(request.decision)
        return request.legal[0]
    def game_end(self, game): self.seen.append("end"); print(*self.seen)

facetline.run(Order())
"""
    )
    with messages.open() as file:
        played = subprocess.run(
            [sys.executable, str(program)], stdin=file, env={**os.environ, "FACETLINE_LINES": "1"}, capture_output=True, text=True, check=True
        )  # fmt: skip
    asked = [json.loads(line) for line in messages.read_text().splitlines()]
    decisions = [str(m["decision"]) for m in asked if m["type"] == "request"]
    assert played.stderr.split() == ["start", *decisions, "end"]
    assert [json.loads(line)["decision"] for line in played.stdout.splitlines()] == [int(d) for d in decisions]


class Recorded:
    """A link that brings the given messages, ends, and remembers what is sent."""

    binary = False

    def __init__(self, *messages: dict[str, object]) -> None:
        self.messages = list(messages)
        self.sent: list[dict[str, object] | bytes] = []

    def receive(self, timeout: float | None) -> str | bytes | None:
        if not self.messages:
            raise EOFError
        return json.dumps(self.messages.pop(0))

    def send(self, frame: str | bytes) -> None:
        self.sent.append(frame if isinstance(frame, bytes) else json.loads(frame))


def test_a_resumed_bot_asks_again() -> None:
    link = Recorded()
    session = Session(facetline.Bot(), link, "ranked", None, 1)
    session.limit = 1
    session.ask()
    session.ask()
    assert len(link.sent) == 1
    session.handle({"type": "notice", "code": "status_changed", "status": "paused", "message": ""}, {})
    session.ask()
    refusal = {
        "type": "notice",
        "code": "queue_refused",
        "reason": "cooldown",
        "message": "",
        "until": "2099-01-01T00:00:00.12345Z",
    }
    session.handle(refusal, {})
    assert len(link.sent) == 2 and session.again is not None
    session.handle({"type": "notice", "code": "status_changed", "status": "active", "message": ""}, {})
    session.ask()
    assert len(link.sent) == 3


def test_the_last_game_ends_the_session() -> None:
    """The server may leave right after the last result. Taken for a lost connection, that means trying forever."""
    end = {"type": "game_end", "game_id": 7, "result": {"placements": [1, 2]}, "urls": {"game": ""}}
    session = Session(facetline.Bot(), Recorded(end), "ranked", 1, 1)
    session.playing = {7: 0}
    session.serve()
    assert session.done


def test_both_forms_say_the_same() -> None:
    """BatchBot sees identical structured records and can choose the same move in either form."""
    vectors = subprocess.run(
        [FACETLINE, "vectors", "-seats", "4", "-games", "2"], capture_output=True, text=True, check=True
    ).stdout

    class Choosing(facetline.BatchBot):
        def decide(self, batch: facetline.Batch) -> np.ndarray:
            self.batch = batch
            return self.chosen

    def selection(vector: dict) -> int:
        return vector["request"]["legal"].index(vector["act"]["move"])

    bot = Choosing()
    lines, socket = Recorded(), Recorded()
    socket.binary = True
    json_session = BatchSession(bot, lines, "ranked", None, 2)
    binary_session = BatchSession(bot, socket, "ranked", None, 2)
    first = {}
    seen = 0
    for line in vectors.splitlines():
        vector = json.loads(line)
        if "request" not in vector:
            continue
        seen += 1
        message, frame = vector["request"], bytes.fromhex(vector["request_hex"])
        first.setdefault(message["game_id"], vector)
        bot.chosen = np.array([selection(vector)])
        for session, payload in ((json_session, json.dumps(message)), (binary_session, frame)):
            pending = {}
            session.read(payload, pending)
            session.flush(pending)
            batch = bot.batch
            start = layout.HEADER.itemsize
            assert batch.positions.dtype == layout.POSITION
            assert batch.positions.tobytes() == frame[start : start + layout.POSITION.itemsize]
            assert batch.moves.dtype == layout.MOVE
            assert batch.moves.tobytes() == frame[-len(message["legal"]) * layout.MOVE.itemsize :]
            assert batch.events.dtype == layout.EVENT
            listed = start + layout.POSITION.itemsize
            assert batch.events.tobytes() == frame[listed : listed + len(message["events"]) * layout.EVENT.itemsize]
            assert batch.event_offsets.tolist() == [0, len(message["events"])]
        assert lines.sent.pop() == vector["act"]
        assert socket.sent.pop() == bytes.fromhex(vector["act_hex"])
    assert seen > 50

    # A resumed game retains its old wire form even if this connection selected another for new games.
    left, right = first.values()
    bot.chosen = np.array([selection(left), selection(right)])
    pending = {}
    binary_session.read(json.dumps(left["request"]), pending)
    binary_session.read(bytes.fromhex(right["request_hex"]), pending)
    binary_session.flush(pending)
    assert socket.sent == [bytes.fromhex(left["act_hex"] + right["act_hex"])]


def test_a_binary_request_cannot_read_past_its_end() -> None:
    header = np.zeros(1, layout.HEADER)
    position = np.zeros(1, layout.POSITION)
    header["type"] = layout.MESSAGE_CODES["request"]
    header["length"] = layout.HEADER.itemsize + layout.POSITION.itemsize
    position["legal"] = 1
    frame = header.tobytes() + position.tobytes()
    header["type"] = 0  # unknown, but otherwise a valid message that follows the request
    header["length"] = layout.HEADER.itemsize
    session = BatchSession(facetline.BatchBot(), Recorded(), "ranked", None, 1)
    with pytest.raises(ValueError, match="invalid binary request length"):
        session.read(frame + header.tobytes(), {})
