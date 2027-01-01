// Package standin supplies the same replacement player to local and hosted games.
package standin

import (
	"math/rand/v2"

	"github.com/massun-onibakuchi/facetline/engine"
)

// Policy identifies the replacement in records and game details.
const Policy = "standin-uniform-v1"

// Player chooses uniformly among legal moves using the game's own source of chance.
func Player(rng *rand.Rand) func([]engine.Move) engine.Move {
	return func(legal []engine.Move) engine.Move { return legal[rng.IntN(len(legal))] }
}
