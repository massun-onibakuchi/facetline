# /// script
# requires-python = ">=3.10"
# dependencies = ["facetline"]
# [tool.uv.sources]
# facetline = { path = "../sdk/python" }
# ///
"""Checks a deployed arena from outside, the way its users reach it: the API, the site and one practice game.

uv run tools/smoke.py <domain> <commit>, with the token of a bot in FACETLINE_TOKEN. A practice game leaves
nothing in the public record.
"""

import json
import random
import sys
import time
import urllib.request

import facetline
from facetline.types import Eliminated, GameEnd


class Player(facetline.Bot):
    ended = False
    lost_seat = False

    def decide(self, request: facetline.Request) -> facetline.Move:
        return random.choice(request.legal)

    def eliminated(self, message: Eliminated) -> None:
        self.lost_seat = True

    def game_end(self, game: GameEnd) -> None:
        self.ended = True


def get(url: str, *, max_age: int | None = None) -> bytes:
    request = urllib.request.Request(url, headers={"User-Agent": "facetline-smoke"})
    with urllib.request.urlopen(request, timeout=10) as response:
        if max_age is not None:
            # The CDN can lengthen the browser TTL even when its own cache respects the origin.
            policy = response.headers.get("Cache-Control", "")
            directives = {part.strip().lower() for part in policy.split(",")}
            if not {"public", f"max-age={max_age}"} <= directives:
                sys.exit(f"{url}: expected public, max-age={max_age}; got Cache-Control: {policy!r}")
        return response.read()


def main(domain: str, commit: str) -> None:
    status: object = None
    for _ in range(40):
        try:
            status = json.loads(get(f"https://{domain}/v1/status", max_age=5))
            if status["build"] == commit and status["arena"] == "open":
                break
        except (OSError, ValueError) as error:
            status = error
        time.sleep(3)
    else:
        sys.exit(f"the API does not run {commit}: {status}")
    get(f"https://{domain}/v1/ladders/2p/standings", max_age=60)
    print("api ok")

    get(f"https://{domain}/")
    print("site ok")

    player = Player()
    facetline.run(player, mode="practice", games=1, url=f"wss://play.{domain}/v1/bot")
    if not player.ended or player.lost_seat:
        sys.exit("the practice game did not end well")
    print("practice game ok")


if __name__ == "__main__":
    main(*sys.argv[1:])
