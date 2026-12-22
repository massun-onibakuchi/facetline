# /// script
# requires-python = ">=3.12"
# dependencies = ["pyyaml>=6", "numpy>=2"]
# ///
"""Checks api/bot-wire.layout.yaml against api/bot-protocol.schema.yaml.

The binary form must be the natural layout of a C struct and carry exactly the values of the
JSON form: declared sizes, alignment, the names of every property and enum value, and the main
action table behind the `legal` mask. The NumPy dtypes built here are the ones a bot would use
to read a frame, so a layout that NumPy would pad differently fails."""

import itertools
import pathlib
import sys

import numpy as np
import yaml

api = pathlib.Path(__file__).parent.parent / "api"
layout = yaml.safe_load((api / "bot-wire.layout.yaml").read_text())
defs = yaml.safe_load((api / "bot-protocol.schema.yaml").read_text())["$defs"]
structs = layout["structs"]
SCALARS = {"u8": 1, "u16": 2, "u32": 4, "u64": 8}
failures: list[str] = []


def names(value) -> list[str]:
    return [value] if isinstance(value, str) else list(value or [])


def measure(name: str) -> tuple[int, int]:
    """Size and alignment of a struct, failing on any field that needs implicit padding."""
    offset = align = 0
    for field in structs[name]["fields"]:
        size, need = (SCALARS[field["type"]],) * 2 if field["type"] in SCALARS else measure(field["type"])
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
        base = np.dtype(f"<u{SCALARS[field['type']]}") if field["type"] in SCALARS else dtype(field["type"])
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

same_values = {
    "pending": ["none", *defs["DecisionKind"]["enum"]],
    "event": defs["Event"]["properties"]["type"]["enum"],
    "source": ["none", *defs["Event"]["properties"]["source"]["enum"]],
    "reason": defs["EliminationReason"]["enum"],
    "status": ["accepted", *defs["Ack"]["properties"]["error"]["enum"]],
    "main": ["none", *(branch["required"][0] for branch in defs["Move"]["oneOf"] if "required" in branch)],
}
for enum, values in same_values.items():
    codes = layout["enums"][enum]
    if set(codes) != set(values):
        failures.append(f"enum {enum}: layout {sorted(codes)} differs from schema {sorted(values)}")
    if len(set(codes.values())) != len(codes):
        failures.append(f"enum {enum}: two names share a code")

# The main action table: every index is one distinct move, and all of them fit the 64-bit mask.
table: list[tuple] = []
for row in layout["main_actions"]:
    if row["move"] == "take" and row["of"] == "two of one color":
        entries = [("take", tuple(2 if c == color else 0 for c in range(5))) for color in range(5)]
    elif row["move"] == "take":
        picked = {"three colors": 3, "two colors": 2, "one color": 1}[row["of"]]
        entries = [("take", tuple(int(c in combo) for c in range(5))) for combo in itertools.combinations(range(5), picked)]
    else:
        entries = [(row["move"], index) for index in range({"market slot": 12, "tier": 3, "reserved index": 3}[row["of"]])]
    if len(entries) != row["count"]:
        failures.append(f"main_actions {row['move']} of {row['of']}: {len(entries)} actions, declared {row['count']}")
    table += entries
if len(set(table)) != len(table) or len(table) > 64:
    failures.append(f"main_actions: {len(table)} entries, {len(set(table))} distinct, mask holds 64")
if {move for move, _ in table} != set(layout["enums"]["main"]) - {"none"}:
    failures.append("main_actions does not cover every main action")

if failures:
    sys.exit("\n".join(failures))
sizes = ", ".join(f"{name} {struct['size']}" for name, struct in structs.items())
fixed = structs["Header"]["size"] + structs["Position"]["size"]
print(f"bot wire: {sizes} bytes; request {fixed} + {structs['Event']['size']} per event; {len(table)} main actions")
