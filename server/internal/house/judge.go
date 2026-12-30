package house

import "github.com/massun-onibakuchi/facetline/engine"

// weights say what a position's parts are worth, in thousandths of a point of prestige. They were
// found once by self-play and are part of every policy that uses them: other weights make other
// policies.
type weights struct {
	Bonus   int32    // a bonus of a color the seat does not have; bonuses matter less as the end nears
	Repeat  int32    // what the next bonus of the same color is worth of the one before, in percent
	Token   int32    // a gem
	Gold    int32    // a gold token
	Reserve int32    // a reserved card
	Card    [8]int32 // the best card in reach, in percent of its own worth, by tokens still missing
	Next    int32    // the next best card, in percent of the one before
	Noble   [8]int32 // a noble, in percent of its prestige, by bonuses still missing
	Rival   int32    // the best rival's score, in percent
}

const (
	point = 1000
	goal  = 15
	// decided is beyond any score of an unfinished game.
	decided = 1 << 24
)

// score is how a seat stands, looking at nobody else. The cards of blind reservations it has not
// seen count for nothing. It uses integers only: a policy has to play the same on every machine.
func (w *weights) score(o *engine.Observation, seat int) int32 {
	p := &o.Players[seat]
	total := int32(p.Prestige) * point
	leader := uint8(0)
	for i := range int(o.Seats) {
		leader = max(leader, o.Players[i].Prestige)
	}
	early := max(0, goal-int32(leader)) // of goal
	bonus := w.Bonus * early / goal
	for _, n := range p.Bonuses {
		worth := bonus
		for range n {
			total += worth
			worth = worth * w.Repeat / 100
		}
	}
	for c, n := range p.Tokens {
		if c == engine.Gold {
			total += int32(n) * w.Gold
		} else {
			total += int32(n) * w.Token
		}
	}
	var best [3]int32
	reach := func(id uint8) {
		card := &engine.Cards[id]
		missing := -int32(p.Tokens[engine.Gold])
		for c, cost := range card.Cost {
			missing += max(0, int32(cost)-int32(p.Bonuses[c])-int32(p.Tokens[c]))
		}
		worth := int32(card.Prestige)*point + bonus
		worth = worth * w.Card[min(max(missing, 0), int32(len(w.Card)-1))] / 100
		for i := range best {
			if worth > best[i] {
				worth, best[i] = best[i], worth
			}
		}
	}
	for _, id := range o.Market {
		if id != engine.None {
			reach(id)
		}
	}
	for i, id := range p.ReservedCard {
		if p.ReservedTier[i] != 0 {
			total += w.Reserve
			if id != engine.None {
				reach(id)
			}
		}
	}
	total += best[0] + best[1]*w.Next/100 + best[2]*w.Next/100*w.Next/100
	for _, id := range o.Nobles {
		if id == engine.None {
			break
		}
		missing := 0
		for c, need := range engine.Nobles[id].Requires {
			missing += max(0, int(need)-int(p.Bonuses[c]))
		}
		total += int32(engine.Nobles[id].Prestige) * point * w.Noble[min(missing, len(w.Noble)-1)] / 100
	}
	return total
}

// final is a seat's lead at the end of a game: beyond any other score, with the sign of the result.
func final(o *engine.Observation, seat int) int32 {
	merit := func(i int) int32 { return int32(o.Players[i].Prestige)*100 - int32(o.Players[i].Purchased()) }
	best := int32(-1 << 20)
	for i := range int(o.Seats) {
		if i != seat {
			best = max(best, merit(i))
		}
	}
	switch lead := merit(seat) - best; {
	case lead > 0:
		return decided + lead
	case lead < 0:
		return -decided + lead
	}
	return 0
}

// lead is how much better a seat stands than its best rival.
func (w *weights) lead(o *engine.Observation, seat int) int32 {
	if o.Pending == engine.PhaseOver {
		return final(o, seat)
	}
	rival := int32(-1 << 30)
	for i := range int(o.Seats) {
		if i != seat {
			rival = max(rival, w.score(o, i))
		}
	}
	return w.score(o, seat) - rival*w.Rival/100
}

// after is the lead a move leaves its seat with. A card turned up by the move counts for nothing:
// nobody could have known it.
func (w *weights) after(s *engine.State, m engine.Move, seat uint8) int32 {
	next := *s
	next.Apply(m)
	if m.Main == engine.Reserve || m.Main == engine.Buy {
		next.Market[m.Arg] = engine.None
	}
	return w.lead(&next.Observation, int(seat))
}
