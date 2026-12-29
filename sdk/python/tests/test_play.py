"""Plays the samples at a real referee: `gemgate local` runs the arena's rules, clocks and protocol."""

import json
import os
import subprocess
import sys
import time
from pathlib import Path

import numpy as np
import pytest

import gemgate
from gemgate import layout
from gemgate.batch import _binary

GEMGATE = os.environ.get("GEMGATE", "gemgate")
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
    command = f"bot={sys.executable} -m gemgate gemgate.samples.{sample}"
    local = subprocess.Popen(
        [GEMGATE, "local", "-bot", command, *others(seats), "-seats", str(seats), "-games", "8", "-at-once", "4"],
        stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True,
    )  # fmt: skip
    finish(local, 8)


@pytest.mark.parametrize("sample", SAMPLES)
def test_connection(sample: str) -> None:
    listen = "127.0.0.1:7461"
    local = subprocess.Popen(
        [GEMGATE, "local", "-remote", "bot", *others(3), "-seats", "3", "-games", "6", "-at-once", "3", "-listen", listen],
        stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True,
    )  # fmt: skip
    time.sleep(0.5)
    module, name = sample.split(":")
    bot = getattr(__import__(f"gemgate.samples.{module}", fromlist=[name]), name)()
    gemgate.run(bot, "bot", games=6, at_once=3, url=f"ws://{listen}/v1/bot")
    finish(local, 6)


def test_a_failing_bot_still_answers(tmp_path: Path) -> None:
    program = tmp_path / "broken.py"
    program.write_text(
        "import gemgate\n\n\nclass Broken(gemgate.Bot):\n    def decide(self, request):\n        return 1 / 0\n\n\ngemgate.run(Broken())\n"
    )
    command = [GEMGATE, "local", "-bot", f"bot={sys.executable} {program}", "-policy", "uniform-v1", "-games", "2"]
    local = subprocess.run(command, capture_output=True, text=True, timeout=60, check=False)
    assert local.returncode == 0 and "2 of 2 games" in local.stderr, local.stderr
    assert "ZeroDivisionError" in local.stderr


def test_both_forms_say_the_same() -> None:
    """The arrays made from a request in JSON are byte for byte those of its binary form."""
    vectors = subprocess.run(
        [GEMGATE, "vectors", "-seats", "4", "-games", "2"], capture_output=True, text=True, check=True
    ).stdout
    seen = 0
    for line in vectors.splitlines():
        vector = json.loads(line)
        if "request" not in vector:
            continue
        seen += 1
        message, frame = vector["request"], bytes.fromhex(vector["request_hex"])
        request = gemgate.Request(
            message["game_id"], message["decision"], message["kind"], message["observation"], message["legal"],
            message["events"], message["clocks_ms"], message["time_left_ms"],
        )  # fmt: skip
        _, _, position, moves, _ = _binary(request)
        there = np.frombuffer(frame, layout.POSITION, 1, 16)
        position["events"] = there["events"]
        assert position.tobytes() == there.tobytes()
        assert moves.tobytes() == frame[-moves.nbytes :]
    assert seen > 50
