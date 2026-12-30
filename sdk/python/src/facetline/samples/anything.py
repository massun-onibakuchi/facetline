"""The smallest bot there is."""

import random

import facetline


class Anything(facetline.Bot):
    def decide(self, request: facetline.Request) -> facetline.Move:
        return random.choice(request.legal)


if __name__ == "__main__":
    facetline.run(Anything())
