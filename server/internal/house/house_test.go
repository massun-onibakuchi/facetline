package house

import (
	"hash/fnv"
	"math/rand/v2"
	"testing"

	"github.com/massun-onibakuchi/facetline/engine"
)

// What a policy plays under its id is what its rating was measured on. If this fails, the change
// needs a policy with a new id, not a new number here.
func TestPoliciesNeverChange(t *testing.T) {
	want := map[string]uint64{
		"uniform-v1":        0x3c4465921152834c,
		"greedy-slips80-v1": 0x42dfae279c7308ac,
		"greedy-slips50-v1": 0x1d4c5bedce095a91,
		"greedy-slips20-v1": 0xff8e8e3a603cff77,
		"greedy-v1":         0xd3b13cd8e95a2c0f,
		"search-100-v1":     0x1af6562cb7fe3b1a,
		"search-1600-v1":    0x264775b29e3a2a26,
	}
	for _, step := range Staircase(2) {
		played := fnv.New64a()
		for seats := 2; seats <= engine.MaxSeats; seats++ {
			rng := rand.New(rand.NewPCG(1, uint64(seats)))
			player := NewPlayer(step.Policy, rng)
			game, err := engine.NewState(engine.RulesetFor(seats), engine.Shuffle(seats, rng))
			if err != nil {
				t.Fatal(err)
			}
			var o engine.Observation
			for game.Pending != engine.PhaseOver {
				legal := game.Legal(nil)
				game.Observe(game.ToMove, &o)
				move := player.Choose(&o, legal)
				played.Write(move.AppendBinary(nil))
				game.Apply(move)
			}
		}
		if got := played.Sum64(); got != want[step.ID] {
			t.Errorf("%s plays differently: %#x", step.ID, got)
		}
	}
}
