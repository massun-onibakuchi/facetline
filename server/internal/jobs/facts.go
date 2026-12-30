package jobs

import "github.com/massun-onibakuchi/facetline/engine"

// factsVersion changes when the same record would give other facts.
const factsVersion = 1

// facts are a seat's row in game_seat_facts: what the registered bot itself did.
type facts struct {
	OwnTurns, ForcedPasses                     int
	TakesDistinct, TakesDouble                 int
	BuysMarket, BuysReserved                   int
	ReservesVisible, ReservesBlind             int
	ReservesVisibleBought, ReservesBlindBought int
	Purchases                                  [engine.Tiers]int
	GemsTaken, GemsReturned                    int
	GoldReceived, GoldSpent, GoldReturned      int
	CardPrestige, NoblePrestige                int
	MaxDeficit                                 int
}

// tally derives the facts of every seat from the steps of a game.
type tally struct {
	seats []facts
	blind map[uint8]bool // reserved cards, by whether they came from a deck
	out   []bool
}

func newTally(seats int) *tally {
	return &tally{seats: make([]facts, seats), blind: map[uint8]bool{}, out: make([]bool, seats)}
}

func (t *tally) watch(steps []engine.Step) {
	for i := range steps {
		for _, e := range steps[i].Events {
			if e.Type == engine.EventEliminated {
				t.out[e.Seat] = true
			}
			if e.Seat != engine.None && e.Flags&engine.FlagStandin == 0 {
				t.count(&t.seats[e.Seat], &e)
			}
		}
		// Whoever trails, trails by what the leader is ahead once the step is over.
		o := &steps[i].Position.Observation
		lead := uint8(0)
		for seat := range t.seats {
			lead = max(lead, o.Players[seat].Prestige)
		}
		for seat := range t.seats {
			if !t.out[seat] {
				t.seats[seat].MaxDeficit = max(t.seats[seat].MaxDeficit, int(lead-o.Players[seat].Prestige))
			}
		}
	}
}

func (t *tally) count(f *facts, e *engine.Event) {
	gained, lost := 0, 0
	for _, n := range e.Gems[:engine.Gems] {
		gained += max(0, int(n))
		lost += max(0, -int(n))
	}
	gold := int(e.Gems[engine.Gold])
	switch e.Type {
	case engine.EventTake:
		f.OwnTurns++
		double := false
		for _, n := range e.Gems[:engine.Gems] {
			double = double || n == 2
		}
		if double {
			f.TakesDouble++
		} else {
			f.TakesDistinct++
		}
		f.GemsTaken += gained
		f.GemsReturned += lost
		f.GoldReturned += max(0, -gold)
	case engine.EventReserve:
		f.OwnTurns++
		f.GoldReceived += gold
		blind := engine.Source(e.Detail) == engine.FromDeck
		t.blind[e.Card] = blind
		if blind {
			f.ReservesBlind++
		} else {
			f.ReservesVisible++
		}
	case engine.EventBuy:
		f.OwnTurns++
		card := engine.Cards[e.Card]
		f.Purchases[card.Tier-1]++
		f.CardPrestige += int(card.Prestige)
		f.GoldSpent += max(0, -gold)
		if engine.Source(e.Detail) != engine.FromReserve {
			f.BuysMarket++
			return
		}
		f.BuysReserved++
		if t.blind[e.Card] {
			f.ReservesBlindBought++
		} else {
			f.ReservesVisibleBought++
		}
	case engine.EventPass:
		f.OwnTurns++
		f.ForcedPasses++
	case engine.EventDiscard:
		f.GemsReturned += lost
		f.GoldReturned += max(0, -gold)
	case engine.EventNoble:
		f.NoblePrestige += int(engine.Nobles[e.Noble].Prestige)
	}
}
