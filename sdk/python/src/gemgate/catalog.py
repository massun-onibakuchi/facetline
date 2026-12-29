"""The 90 development cards and 10 nobles, by id."""

from __future__ import annotations

import hashlib
import json
from importlib.resources import files

from .types import Card, Noble

_text = files(__package__).joinpath("catalog.json").read_bytes()
SHA256 = hashlib.sha256(_text).hexdigest()

_catalog = json.loads(_text)
CARDS: list[Card] = _catalog["cards"]
NOBLES: list[Noble] = _catalog["nobles"]
