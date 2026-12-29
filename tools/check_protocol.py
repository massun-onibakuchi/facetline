# /// script
# requires-python = ">=3.12"
# dependencies = ["pyyaml>=6", "jsonschema[format]>=4.23"]
# ///
"""Checks api/bot-protocol.schema.yaml: the schema is valid, every embedded example matches the
message it documents, and actions parse strictly while other messages tolerate unknown fields."""

import pathlib
import sys

import yaml
from jsonschema import Draft202012Validator

schema = yaml.safe_load(pathlib.Path(__file__).parent.parent.joinpath("api/bot-protocol.schema.yaml").read_text())
Draft202012Validator.check_schema(schema)
defs = schema["$defs"]


def errors(name: str, value: object) -> list[str]:
    validator = Draft202012Validator(
        {"$ref": f"#/$defs/{name}", "$defs": defs}, format_checker=Draft202012Validator.FORMAT_CHECKER
    )
    return [error.message[:200] for error in validator.iter_errors(value)]


def act(move: dict) -> dict:
    return {"type": "act", "game_id": 1, "decision": 0, "move": move}


failures: list[str] = []
examples = 0
for name, definition in defs.items():
    for example in definition.get("examples", []):
        examples += 1
        if found := errors(name, example):
            failures.append(f"example of {name}: {found[0]}")

request = defs["Request"]["examples"][0]
ZERO = [0, 0, 0, 0, 0, 0]
refused = {
    "take with five counts": ("Act", act({"take": [1, 1, 1, 0, 0]})),
    "take of three of one color": ("Act", act({"take": [3, 0, 0, 0, 0, 0]})),
    "negative discard": ("Act", act({"discard": [0, 0, -1, 0, 0, 0]})),
    "negative payment": ("Act", act({"buy": 3, "pay": [0, 0, -1, 0, 0, 0]})),
    "two main actions": ("Act", act({"take": [1, 1, 1, 0, 0, 0], "reserve": 3})),
    "payment without a purchase": ("Act", act({"take": [1, 1, 1, 0, 0, 0], "pay": [0, 0, 0, 0, 0, 1]})),
    "take with a separate discard": ("Act", act({"take": [0, 0, 0, 2, 0, 0], "discard": [1, 0, 0, 0, 0, 1]})),
    "purchase with a discard": ("Act", act({"buy": 5, "pay": [0, 1, 0, 0, 2, 1], "discard": [0, 0, 0, 0, 0, 1]})),
    "empty move": ("Act", act({})),
    "unknown move field": ("Act", act({"buy": 3, "pay": ZERO, "card": 13})),
    "purchase without payment": ("Act", act({"buy": 3})),
    "reserved purchase without payment": ("Act", act({"buy_reserved": 0, "noble": 2})),
    "market slot out of range": ("Act", act({"buy": 12, "pay": ZERO})),
    "fourth reserved card": ("Act", act({"buy_reserved": 3, "pay": ZERO})),
    "act without decision number": ("Act", {"type": "act", "game_id": 1, "move": {"buy": 0, "pay": ZERO}}),
    "refusal without reason": ("Ack", {"type": "ack", "game_id": 1, "decision": 0, "accepted": False, "time_left_ms": 1, "violations": 0}),
    "queue refusal without reason": ("Notice", {"type": "notice", "code": "queue_refused", "message": "no"}),
    "refill without slot": ("Request", request | {"events": [{"type": "refill", "turn": 1, "tier": 1, "card": 2}]}),
    "legal list of one move": ("Request", request | {"legal": [{"reserve": 0}]}),
    "nine report candidates": ("Act", act({"buy": 0, "pay": ZERO}) | {"report": {"candidates": [{"move": {"buy": 0, "pay": ZERO}}] * 9}}),
}
accepted = {
    "unknown field on ready": ("Ready", {"type": "ready", "mode": "ranked", "future": 1}),
    "unknown field on request": ("Request", request | {"future": 1}),
    "main move": ("Act", act({"reserve_deck": 3})),
    "take that returns tokens": ("Act", act({"take": [1, 1, 0, -1, 0, -1]})),
    "take that changes nothing": ("Act", act({"take": ZERO})),
    "free purchase": ("Act", act({"buy_reserved": 2, "pay": ZERO})),
    "cleanup move": ("Act", act({"discard": [0, 0, 1, 0, 0, 0], "noble": 2})),
    "noble alone": ("Act", act({"noble": 2})),
    "reservation with its cleanup": ("Act", act({"reserve": 5, "discard": [0, 0, 0, 0, 0, 1]})),
    "blind reservation with its cleanup": ("Act", act({"reserve_deck": 2, "discard": [0, 1, 0, 0, 0, 0], "noble": 4})),
    "purchase with its noble": ("Act", act({"buy": 5, "pay": [0, 1, 0, 0, 2, 1], "noble": 9})),
    "take with a noble": ("Act", act({"take": [1, 1, 1, 0, 0, 0], "noble": 4})),
    "request without legal list": ("Request", {key: value for key, value in request.items() if key != "legal"}),
    "notice without reason": ("Notice", {"type": "notice", "code": "maintenance", "message": "soon"}),
}
failures += [f"accepted: {label}" for label, (name, value) in refused.items() if not errors(name, value)]
failures += [f"refused: {label}: {found[0]}" for label, (name, value) in accepted.items() if (found := errors(name, value))]

if failures:
    sys.exit("\n".join(failures))
print(f"bot protocol: {examples} examples valid, {len(refused)} malformed messages refused, {len(accepted)} tolerated")
