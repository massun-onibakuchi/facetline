// Package house holds the policies the operators run themselves: the lower steps of the staircase
// that ratings are measured on, the anchor among them, and the client that plays them.
//
// A policy never changes. One that plays differently gets a new id, and a bot of its own.
package house

import (
	"fmt"
	"math"
	"math/rand/v2"

	"github.com/massun-onibakuchi/facetline/engine"
)

// Policy is a way to play. It keeps nothing from one decision to the next.
type Policy struct {
	ID string
	// Slips is how often, in percent, it makes a random move instead.
	Slips int
	// Rounds is how long it searches; 0 looks one move ahead, -1 never looks.
	Rounds int
}

// Player plays a policy. It is not safe for concurrent use.
type Player struct {
	policy Policy
	rng    *rand.Rand
	search search
}

// NewPlayer returns a player with its own source of chance.
func NewPlayer(p Policy, rng *rand.Rand) *Player {
	return &Player{policy: p, rng: rng, search: search{w: &tuned, rounds: p.Rounds}}
}

// tremble keeps a policy from playing the same game twice: moves closer than this are alike to it.
const tremble = 60

// Choose returns one of the legal moves.
func (p *Player) Choose(o *engine.Observation, legal []engine.Move) engine.Move {
	switch {
	case len(legal) == 1:
		return legal[0]
	case p.policy.Rounds < 0 || p.rng.IntN(100) < p.policy.Slips:
		return legal[p.rng.IntN(len(legal))]
	case p.policy.Rounds > 0:
		return p.search.choose(o, legal, p.rng)
	}
	world, err := o.World(p.rng)
	if err != nil {
		return legal[p.rng.IntN(len(legal))] // only an observation no game can reach
	}
	best, most := legal[0], int32(math.MinInt32)
	for _, m := range legal {
		if v := tuned.after(&world, m, o.ToMove) + p.rng.Int32N(tremble); v > most {
			best, most = m, v
		}
	}
	return best
}

// Step is a policy's place in a ladder's staircase.
type Step struct {
	Policy
	Name, About string
	AtOnce      int  // games at a time
	Anchor      bool // its rating is the origin of the scale
}

// Staircase returns a ladder's own policies, weakest first. Neighbours are 140 to 365 points apart on
// every ladder, measured over 600 games or more each, so that every step can still beat the next.
func Staircase(seats int) []Step {
	steps := []Step{
		{Policy: Policy{ID: "uniform-v1", Rounds: -1}, Name: "Talc", About: "Plays any legal move.", AtOnce: 200},
		{Policy: Policy{ID: "greedy-slips80-v1", Slips: 80}, Name: "Gypsum", About: "Looks one move ahead, but plays any move 80 times in 100.", AtOnce: 200},
		{Policy: Policy{ID: "greedy-slips50-v1", Slips: 50}, Name: "Calcite", About: "Looks one move ahead, but plays any move every other time.", AtOnce: 200},
		{Policy: Policy{ID: "greedy-slips20-v1", Slips: 20}, Name: "Fluorite", About: "Looks one move ahead, but plays any move 20 times in 100.", AtOnce: 200},
		{Policy: Policy{ID: "greedy-v1"}, Name: "Apatite", About: "Looks one move ahead. Its rating is fixed at 1500.", AtOnce: 200, Anchor: true},
		{Policy: Policy{ID: "search-100-v1", Rounds: 100}, Name: "Orthoclase", About: "Searches 100 lines a move.", AtOnce: 100},
		{Policy: Policy{ID: "search-1600-v1", Rounds: 1600}, Name: "Quartz", About: "Searches 1600 lines a move.", AtOnce: 30},
	}
	for i := range steps {
		steps[i].Name = fmt.Sprintf("%s %dP", steps[i].Name, seats)
	}
	return steps
}

var tuned = weights{
	Bonus: 1290, Repeat: 82, Token: 98, Gold: 123, Reserve: -164,
	Card: [8]int32{46, 32, 22, 15, 11, 8, 5, 4}, Next: 57,
	Noble: [8]int32{100, 31, 12, 5, 2, 1, 0, 0}, Rival: 72,
}
