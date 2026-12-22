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


def act(action: dict) -> dict:
    return {"type": "act", "game_id": 1, "decision": 0, "action": action}


failures: list[str] = []
examples = 0
for name, definition in defs.items():
    for example in definition.get("examples", []):
        examples += 1
        if found := errors(name, example):
            failures.append(f"example of {name}: {found[0]}")

request = defs["Request"]["examples"][0]
refused = {
    "take with five counts": ("Act", act({"type": "take", "gems": [1, 1, 1, 0, 0]})),
    "negative count": ("Act", act({"type": "discard", "gems": [0, 0, -1, 0, 0, 0]})),
    "reserve by card and tier": ("Act", act({"type": "reserve", "card": 3, "tier": 1})),
    "reserve by neither": ("Act", act({"type": "reserve"})),
    "unknown action field": ("Act", act({"type": "buy", "card": 3, "slot": 1})),
    "unknown action type": ("Act", act({"type": "resign"})),
    "card outside the catalog": ("Act", act({"type": "buy", "card": 90})),
    "act without decision number": ("Act", {"type": "act", "game_id": 1, "action": {"type": "pass"}}),
    "refusal without reason": ("Ack", {"type": "ack", "game_id": 1, "decision": 0, "accepted": False, "time_left_ms": 1, "violations": 0}),
    "refill without slot": ("Request", request | {"events": [{"type": "refill", "turn": 1, "tier": 1, "card": 2}]}),
    "nine report candidates": ("Act", act({"type": "pass"}) | {"report": {"candidates": [{"action": {"type": "pass"}}] * 9}}),
}
accepted = {
    "unknown field on ready": ("Ready", {"type": "ready", "mode": "ranked", "future": 1}),
    "unknown field on request": ("Request", request | {"future": 1}),
    "unseen reserve": ("Act", act({"type": "reserve", "tier": 3})),
    "buy with default payment": ("Act", act({"type": "buy", "card": 0})),
    "noble choice": ("Act", act({"type": "noble", "noble": 9})),
}
failures += [f"accepted: {label}" for label, (name, value) in refused.items() if not errors(name, value)]
failures += [f"refused: {label}: {found[0]}" for label, (name, value) in accepted.items() if (found := errors(name, value))]

if failures:
    sys.exit("\n".join(failures))
print(f"bot protocol: {examples} examples valid, {len(refused)} malformed messages refused, {len(accepted)} tolerated")
