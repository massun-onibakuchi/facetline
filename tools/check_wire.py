# /// script
# requires-python = ">=3.12"
# dependencies = ["pyyaml>=6", "numpy>=2"]
# ///
"""Checks api/bot-wire.layout.yaml against api/bot-protocol.schema.yaml.

The binary form must be the natural layout of a C struct and carry exactly the values of the
JSON form: declared sizes, alignment, the names of every property and enum value. Every example
move must have one byte string, and every `legal` list must be in the order of those bytes. The
NumPy dtypes built here are the ones a bot would use to read a frame, so a layout that NumPy
would pad differently fails."""

import pathlib
import sys

import numpy as np
import yaml

api = pathlib.Path(__file__).parent.parent / "api"
layout = yaml.safe_load((api / "bot-wire.layout.yaml").read_text())
defs = yaml.safe_load((api / "bot-protocol.schema.yaml").read_text())["$defs"]
structs = layout["structs"]
SCALARS = {"u8": "<u1", "i8": "<i1", "u16": "<u2", "u32": "<u4", "u64": "<u8"}
failures: list[str] = []


def names(value) -> list[str]:
    return [value] if isinstance(value, str) else list(value or [])


def measure(name: str) -> tuple[int, int]:
    """Size and alignment of a struct, failing on any field that needs implicit padding."""
    offset = align = 0
    for field in structs[name]["fields"]:
        size, need = (np.dtype(SCALARS[field["type"]]).itemsize,) * 2 if field["type"] in SCALARS else measure(field["type"])
        if offset % need:
            failures.append(f"{name}.{field['name']} at {offset} is not aligned to {need}")
        offset += size * field.get("count", 1)
        align = max(align, need)
    if offset % align:
        failures.append(f"{name} is {offset} bytes, not a multiple of {align}")
    if offset != structs[name]["size"]:
        failures.append(f"{name} is {offset} bytes, declared {structs[name]['size']}")
    return offset, align


def dtype(name: str) -> np.dtype:
    fields = []
    for field in structs[name]["fields"]:
        base = np.dtype(SCALARS[field["type"]]) if field["type"] in SCALARS else dtype(field["type"])
        fields.append((field["name"], base, field["count"]) if "count" in field else (field["name"], base))
    return np.dtype(fields, align=True)


for name, struct in structs.items():
    size, _ = measure(name)
    if dtype(name).itemsize != size:
        failures.append(f"{name}: NumPy lays it out in {dtype(name).itemsize} bytes, not {size}")
    for field in struct["fields"]:
        if "enum" in field and field["enum"] not in layout["enums"]:
            failures.append(f"{name}.{field['name']}: unknown enum {field['enum']}")
    if "schema" not in struct:
        continue
    carried = {json for field in struct["fields"] for json in names(field.get("json"))}
    wanted = set(defs[struct["schema"]]["properties"])
    header = {json for field in structs["Header"]["fields"] for json in names(field.get("json"))}
    in_header = header if struct["schema"] in {"Request", "Ack"} else set()
    if missing := wanted - carried - in_header:
        failures.append(f"{name} carries no {sorted(missing)} of {struct['schema']}")
    if extra := carried - wanted:
        failures.append(f"{name} names {sorted(extra)}, which {struct['schema']} does not have")

for message, spec in layout["messages"].items():
    if message not in layout["enums"]["message"]:
        failures.append(f"message {message} has no type code")
    carried = {json for part in ("Header", spec["body"]) for field in structs[part]["fields"] for json in names(field.get("json"))}
    carried |= set(spec.get("carries", []))
    if missing := set(defs[spec["schema"]]["properties"]) - carried:
        failures.append(f"message {message} carries no {sorted(missing)} of {spec['schema']}")
    if (length := structs["Header"]["size"] + structs[spec["body"]]["size"]) % 8:
        failures.append(f"message {message} is {length} bytes before its tail, not a multiple of 8")
    for tail in spec.get("then", []):
        if structs[tail]["size"] % 8:
            failures.append(f"{tail} follows {message} but is not a multiple of 8 bytes")

main_moves = [branch["required"][0] for branch in defs["Move"]["oneOf"] if "required" in branch]
same_values = {
    "pending": ["none", *defs["DecisionKind"]["enum"]],
    "event": defs["Event"]["properties"]["type"]["enum"],
    "source": ["none", *defs["Event"]["properties"]["source"]["enum"]],
    "reason": defs["EliminationReason"]["enum"],
    "status": ["accepted", *defs["Ack"]["properties"]["error"]["enum"]],
    "main": ["none", *main_moves],
}
for enum, values in same_values.items():
    codes = layout["enums"][enum]
    if set(codes) != set(values):
        failures.append(f"enum {enum}: layout {sorted(codes)} differs from schema {sorted(values)}")
    if len(set(codes.values())) != len(codes):
        failures.append(f"enum {enum}: two names share a code")


def encode(move: dict) -> bytes:
    """The one byte string of a move, built from the layout's own field list."""
    main = next((name for name in main_moves if name in move), "none")
    record = np.zeros((), dtype("Move"))
    record["main"] = layout["enums"]["main"][main]
    record["arg"] = move[main] if main not in ("none", "take") else layout["absent"]
    record["noble"] = move.get("noble", layout["absent"])
    gems = [move[name] for name in ("take", "pay", "discard") if name in move]
    if len(gems) > 1:
        failures.append(f"move {move} has two token arrays for one field")
    record["gems"] = gems[0] if gems else 0
    return record.tobytes()


moves = list(defs["Move"]["examples"])
ordered = 0
for example in defs["Request"]["examples"]:
    listed = [encode(move) for move in example.get("legal", [])]
    moves += example.get("legal", [])
    ordered += len(listed)
    if any(a >= b for a, b in zip(listed, listed[1:])):
        failures.append(f"legal list of request {example['decision']} is not in ascending order of the binary form")
encoded = {}
for move in moves:
    if encoded.setdefault(encode(move), move) != move:
        failures.append(f"moves {encoded[encode(move)]} and {move} share one byte string")

if failures:
    sys.exit("\n".join(failures))
sizes = ", ".join(f"{name} {struct['size']}" for name, struct in structs.items())
fixed = structs["Header"]["size"] + structs["Position"]["size"]
print(
    f"bot wire: {sizes} bytes; request {fixed} + {structs['Event']['size']} per event + {structs['Move']['size']} per legal move; "
    f"{len(encoded)} example moves distinct, {ordered} listed in order"
)
