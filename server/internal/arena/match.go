package arena

import (
	"cmp"
	"math"
	"slices"
	"time"

	"github.com/massun-onibakuchi/facetline/server/internal/settings"
)

// entrant is a general bot waiting for a ranked game.
type entrant struct {
	bot, owner  int64
	mu          float64
	provisional bool
	since       time.Time
	lastMates   []int64 // bots at its last table
	needsHouse  bool    // none of its last games had a house bot
	needsPeer   bool    // none had another owner's general bot
}

// policy is a house bot with room for more games.
type policy struct {
	bot  int64
	mu   float64
	free int
}

// party is a table about to form: general bots and the house bots that fill it.
type party struct {
	general, house []int64
}

// form makes tables of the given size from a ladder's queue (PRD 7). The bot that has waited longest
// gets the first try. met returns how many games two owners shared in the last day.
func form(now time.Time, size int, queue []entrant, house []policy, met func(a, b int64) int, s *settings.Settings) []party {
	queue = slices.Clone(queue)
	house = slices.Clone(house)
	slices.SortStableFunc(queue, func(a, b entrant) int { return a.since.Compare(b.since) })
	taken := make([]bool, len(queue))
	var parties []party
	for i := range queue {
		if taken[i] {
			continue
		}
		seated, filled := gather(now, size, i, queue, taken, house, met, s)
		if seated == nil {
			continue
		}
		var p party
		for _, j := range seated {
			taken[j] = true
			p.general = append(p.general, queue[j].bot)
		}
		for _, h := range filled {
			house[h].free--
			p.house = append(p.house, house[h].bot)
		}
		parties = append(parties, p)
	}
	return parties
}

// gather seats queue[first] with others, as indexes of general and house bots, or returns nil if it
// has to go on waiting.
func gather(now time.Time, size, first int, queue []entrant, taken []bool, house []policy, met func(a, b int64) int, s *settings.Settings) (seated, filled []int) {
	anchor := &queue[first]
	waited := now.Sub(anchor.since)
	widest := s.MatchBands[len(s.MatchBands)-1].Difference
	reach := 0.0
	for _, band := range s.MatchBands {
		if waited >= time.Duration(band.AfterS)*time.Second {
			reach = band.Difference
		}
	}
	if anchor.provisional {
		reach = widest
	}
	free := 0
	nearest := math.Inf(1) // how far the closest house bot is
	for _, h := range house {
		if h.free > 0 {
			free += h.free
			nearest = min(nearest, math.Abs(h.mu-anchor.mu))
		}
	}

	type candidate struct {
		index    int
		distance float64
		again    bool
	}
	var candidates []candidate
	for j := range queue {
		if j != first && !taken[j] {
			candidates = append(candidates, candidate{j, math.Abs(queue[j].mu - anchor.mu),
				slices.Contains(anchor.lastMates, queue[j].bot) || slices.Contains(queue[j].lastMates, anchor.bot)})
		}
	}
	slices.SortStableFunc(candidates, func(a, b candidate) int {
		if a.again != b.again {
			if b.again {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.distance, b.distance) // the queue's order, longest wait first, breaks ties
	})

	seated = []int{first}
	wantHouse := anchor.needsHouse && free > 0
	// add seats candidates that may sit with everyone chosen so far and that pass allow: bots of
	// different owners, or only the anchor's own.
	add := func(limit int, own bool, allow func(candidate) bool) {
		for _, c := range candidates {
			if len(seated) >= limit {
				return
			}
			other := &queue[c.index]
			ok := own == (other.owner == anchor.owner) && allow(c) && !slices.Contains(seated, c.index)
			for _, j := range seated {
				ok = ok && own == (queue[j].owner == other.owner) && met(queue[j].owner, other.owner) < s.MatchPairCap
			}
			// Bringing in a bot that is due a house bot costs a seat.
			if needs := other.needsHouse && free > 0 && !wantHouse; ok && needs && len(seated)+1 >= size {
				ok = false
			} else if ok && needs {
				wantHouse = true
				limit = min(limit, size-1)
			}
			if ok {
				seated = append(seated, c.index)
			}
		}
	}
	limit := size
	if wantHouse {
		limit--
	}
	if anchor.needsPeer {
		// The nearest general bot, however far: a rating won only against fixed policies compares to
		// nobody's.
		add(min(limit, 2), false, func(candidate) bool { return true })
	}
	add(limit, false, func(c candidate) bool {
		return c.distance <= reach || queue[c.index].provisional && c.distance <= widest
	})
	if wantHouse {
		limit = size - 1
	}
	late := waited >= time.Duration(s.MatchHouseAfter)*time.Second
	if late && nearest > s.MatchHouseReach {
		// Beyond the staircase of house bots a distant general bot tells more than a distant policy.
		add(limit, false, func(c candidate) bool { return c.distance < nearest })
	}
	if late && len(seated) == 1 {
		// An owner's bots meet when nobody else's is there, and then only house bots join them: at a
		// larger table they could help each other at somebody's expense.
		add(limit, true, func(c candidate) bool { return c.distance <= widest || c.distance < nearest })
	}
	open := size - len(seated)
	if open == 0 {
		return seated, nil
	}
	if !late && !(wantHouse && open == 1) {
		return nil, nil
	}
	if filled = fill(house, open, anchor.mu); filled == nil {
		return nil, nil
	}
	return seated, filled
}

// fill picks house bots for seats, as indexes, or returns nil if there are not enough: the policies
// nearest to a strength first, and each once before any sits twice.
func fill(house []policy, seats int, near float64) []int {
	left := 0
	free := make([]int, len(house))
	order := make([]int, len(house))
	for i, h := range house {
		order[i], free[i] = i, h.free
		left += h.free
	}
	if left < seats {
		return nil
	}
	slices.SortStableFunc(order, func(a, b int) int {
		return cmp.Compare(math.Abs(house[a].mu-near), math.Abs(house[b].mu-near))
	})
	filled := make([]int, 0, seats)
	for len(filled) < seats {
		for _, i := range order {
			if free[i] > 0 && len(filled) < seats {
				free[i]--
				filled = append(filled, i)
			}
		}
	}
	return filled
}
