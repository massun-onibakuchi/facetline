package house

import (
	"math"
	"math/rand/v2"
	"slices"

	"github.com/massun-onibakuchi/facetline/engine"
)

// search looks ahead with a tree over the moves alone. Every round deals the unseen cards anew, so
// what a branch is worth is an average over what may turn up. Seats play for themselves.
type search struct {
	w      *weights
	rounds int

	nodes []node
	used  int
	legal []engine.Move
	path  []step
}

type node struct {
	visits float64
	edges  []edge // in move order
}

type edge struct {
	move   engine.Move
	prior  float64
	visits float64
	sum    float64 // of the values for the seat that makes the move
	child  int32   // 0 until it has been visited twice
}

type step struct {
	node, edge int32
	seat       uint8
}

// Found by self-play, like the weights, and part of the policies just as much.
const (
	explore = 0.5
	scale   = 4 * point // a lead of this much is worth half a win
	spread  = point / 2 // moves this much behind the best one are expected to be a quarter as good
	untried = 0.1       // a move nobody has tried is worth this much less than the average so far
)

func (s *search) choose(o *engine.Observation, legal []engine.Move, rng *rand.Rand) engine.Move {
	s.used = 0
	s.grow()
	for range s.rounds {
		world, err := o.World(rng)
		if err != nil {
			return legal[rng.IntN(len(legal))] // only an observation no game can reach
		}
		s.round(&world)
	}
	root, best := &s.nodes[0], 0
	for i := range root.edges {
		if root.edges[i].visits > root.edges[best].visits {
			best = i
		}
	}
	return root.edges[best].move
}

// grow takes a node into use, reusing the memory of earlier searches.
func (s *search) grow() int32 {
	if s.used == len(s.nodes) {
		s.nodes = append(s.nodes, node{})
	}
	n := &s.nodes[s.used]
	n.visits, n.edges = 0, n.edges[:0]
	s.used++
	return int32(s.used - 1)
}

func (s *search) round(world *engine.State) {
	s.path = s.path[:0]
	at := int32(0)
	for world.Pending != engine.PhaseOver {
		s.legal = world.Legal(s.legal[:0])
		if len(s.legal) == 1 {
			world.Apply(s.legal[0])
			continue
		}
		s.meet(at, world)
		pick := s.pick(at)
		e := &s.nodes[at].edges[pick]
		s.path = append(s.path, step{at, pick, world.ToMove})
		world.Apply(e.move)
		if e.visits == 0 {
			break
		}
		if e.child == 0 {
			child := s.grow() // may move the nodes
			s.nodes[at].edges[pick].child = child
			at = child
			continue
		}
		at = e.child
	}
	var values [engine.MaxSeats]float64
	s.value(world, &values)
	for _, p := range s.path {
		n := &s.nodes[p.node]
		n.visits++
		n.edges[p.edge].visits++
		n.edges[p.edge].sum += values[p.seat]
	}
}

// value is what a position is worth to every seat, from -1 to 1.
func (s *search) value(world *engine.State, values *[engine.MaxSeats]float64) {
	o := &world.Observation
	if o.Pending == engine.PhaseOver {
		for i := range int(o.Seats) {
			switch lead := final(o, i); {
			case lead > 0:
				values[i] = 1
			case lead < 0:
				values[i] = -1
			}
		}
		return
	}
	var scores [engine.MaxSeats]int32
	for i := range int(o.Seats) {
		scores[i] = s.w.score(o, i)
	}
	for i := range int(o.Seats) {
		rival := int32(math.MinInt32)
		for j := range int(o.Seats) {
			if j != i {
				rival = max(rival, scores[j])
			}
		}
		lead := float64(scores[i] - rival)
		values[i] = lead / (math.Abs(lead) + scale)
	}
}

// meet makes sure a node has an edge for every legal move of this round's world.
func (s *search) meet(at int32, world *engine.State) {
	n := &s.nodes[at]
	fresh := len(n.edges) == 0
	i := 0
	best := int32(math.MinInt32)
	for _, m := range s.legal {
		for i < len(n.edges) && before(n.edges[i].move, m) {
			i++
		}
		if i == len(n.edges) || n.edges[i].move != m {
			after := s.w.after(world, m, world.ToMove)
			best = max(best, after)
			n.edges = slices.Insert(n.edges, i, edge{move: m, prior: float64(after)})
			if !fresh {
				// It came up in a later round: as good as any until tried.
				n.edges[i].prior = 1 / float64(len(n.edges))
			}
		}
		i++
	}
	if !fresh {
		return
	}
	total := 0.0
	for i := range n.edges {
		behind := 1 + (float64(best)-n.edges[i].prior)/spread
		n.edges[i].prior = 1 / float64(behind*behind)
		total += n.edges[i].prior
	}
	for i := range n.edges {
		n.edges[i].prior /= total
	}
}

// before is the order of moves.
func before(a, b engine.Move) bool {
	if a.Main != b.Main {
		return a.Main < b.Main
	}
	if a.Arg != b.Arg {
		return a.Arg < b.Arg
	}
	if a.Noble != b.Noble {
		return a.Noble < b.Noble
	}
	for c := range a.Gems {
		if a.Gems[c] != b.Gems[c] {
			return uint8(a.Gems[c]) < uint8(b.Gems[c])
		}
	}
	return false
}

// pick chooses among the edges that are legal now: a good result so far, or few tries.
func (s *search) pick(at int32) int32 {
	n := &s.nodes[at]
	bold := explore * math.Sqrt(n.visits+1)
	mean := 0.0
	if n.visits > 0 {
		for i := range n.edges {
			mean += n.edges[i].sum
		}
		mean /= n.visits
	}
	best, pick, i := math.Inf(-1), 0, 0
	for _, m := range s.legal {
		for n.edges[i].move != m {
			i++
		}
		e := &n.edges[i]
		q := mean - untried
		if e.visits > 0 {
			q = e.sum / e.visits
		}
		if u := q + float64(bold*e.prior)/(1+e.visits); u > best {
			best, pick = u, i
		}
	}
	return int32(pick)
}
