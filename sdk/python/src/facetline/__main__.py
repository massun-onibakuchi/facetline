"""python -m facetline mybot:MyBot [--practice] [--games N] [--at-once N] [--url URL]"""

import argparse
import importlib
import logging
import os
import sys

from .client import Refused, run


def main() -> None:
    parser = argparse.ArgumentParser(
        prog="python -m facetline", description="Play at the arena with the bot in a module."
    )
    parser.add_argument("bot", help="module:Class, such as facetline.samples.greedy:Greedy")
    parser.add_argument("--practice", action="store_true", help="unrated games against house bots")
    parser.add_argument("--games", type=int, help="stop after this many games")
    parser.add_argument(
        "--at-once", type=int, default=1, help="games to play at once, where the server allows more than one"
    )
    parser.add_argument("--url", help="another server, such as the one of facetline local -listen")
    options = parser.parse_args()
    logging.basicConfig(level=logging.INFO, format="%(asctime)s %(message)s", stream=sys.stderr)
    module, _, name = options.bot.partition(":")
    sys.path.insert(0, os.getcwd())
    bot = getattr(importlib.import_module(module), name)()
    try:
        run(
            bot,
            mode="practice" if options.practice else "ranked",
            games=options.games,
            at_once=options.at_once,
            url=options.url,
        )
    except Refused as reason:
        sys.exit(f"facetline: {reason}")
    except KeyboardInterrupt:
        pass


main()
