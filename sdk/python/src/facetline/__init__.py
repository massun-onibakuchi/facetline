"""Play Splendor at the Facetline arena.

    import random, facetline

    class Anything(facetline.Bot):
        def decide(self, request):
            return random.choice(request.legal)

    facetline.run(Anything())          # with the bot's token in FACETLINE_TOKEN

The same file plays on your own machine: facetline local -bot 'mine=python anything.py' -policy greedy-v1
"""

from typing import TYPE_CHECKING, Any

from .catalog import CARDS, NOBLES
from .client import ARENA, Bot, Refused, run
from .types import COLORS, Card, Event, GameStart, Move, Noble, Observation, Player, Report, Request, Reserved

if TYPE_CHECKING:
    from .batch import Batch, BatchBot

__all__ = [
    "ARENA", "CARDS", "COLORS", "NOBLES", "Batch", "BatchBot", "Bot", "Card", "Event", "GameStart", "Move", "Noble",
    "Observation", "Player", "Refused", "Report", "Request", "Reserved", "run",
]  # fmt: skip


def __getattr__(name: str) -> Any:
    if name in ("Batch", "BatchBot"):  # they need NumPy
        from . import batch

        return getattr(batch, name)
    raise AttributeError(name)
