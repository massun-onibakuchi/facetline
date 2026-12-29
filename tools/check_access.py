# /// script
# requires-python = ">=3.12"
# dependencies = ["pyyaml>=6"]
# ///
"""Checks that a path prefix of api/openapi.yaml decides who may call it.

The CDN shares or refuses to share an answer, and the edge asks for a staff sign-in, by prefix
alone. An operation that asks for more or less than its prefix promises is a private answer in a
shared cache, or an open door."""

import pathlib
import sys

import yaml

spec = yaml.safe_load((pathlib.Path(__file__).parent.parent / "api/openapi.yaml").read_text())
failures: list[str] = []
counts = {"public": 0, "session": 0, "management": 0, "admin": 0}

if spec["security"] != []:
    failures.append("operations must be public unless they say otherwise")

for path, item in spec["paths"].items():
    for method, operation in item.items():
        if method == "servers":
            continue
        security = operation.get("security", [])
        name = f"{method.upper()} {path}"
        token = "read" if method == "get" else "write"
        if path.startswith("/v1/admin/"):
            kind, allowed = "admin", [[{"session": ["staff"]}], [{"session": ["admin"]}]]
        elif path == "/v1/me" or path.startswith("/v1/me/"):
            kind, allowed = "management", [[{"session": []}], [{"session": []}, {"token": [token]}]]
        elif path.startswith("/v1/auth/"):
            kind, allowed = "session", [[], [{"session": []}]]
        else:
            kind, allowed = "public", [[]]
            if method != "get":
                failures.append(f"{name}: a public operation changes state")
        counts[kind] += 1
        if security not in allowed:
            failures.append(f"{name}: asks for {security}, but a {kind} path allows {allowed}")

if failures:
    sys.exit("\n".join(failures))
print("api access: " + ", ".join(f"{count} {kind}" for kind, count in counts.items()) + " operations match their paths")
