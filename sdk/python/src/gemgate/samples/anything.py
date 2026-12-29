"""The smallest bot there is."""

import random

import gemgate


class Anything(gemgate.Bot):
    def decide(self, request: gemgate.Request) -> gemgate.Move:
        return random.choice(request.legal)


if __name__ == "__main__":
    gemgate.run(Anything())
