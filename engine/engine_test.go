package engine

import (
	"bytes"
	"encoding/json"
	"math/rand/v2"
	"slices"
	"testing"
	"time"
	"unsafe"
)

func newRand(seed uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, 0x9e3779b97f4a7c15)) }

func uniform(rng *rand.Rand) func([]Move) Move {
	return func(legal []Move) Move { return legal[rng.IntN(len(legal))] }
}

// The structs double as the wire layout, so their offsets are part of the contract.
func TestLayoutMatchesWire(t *testing.T) {
	var o Observation
	var e Event
	for name, got := range map[string][2]uintptr{
		"Observation":         {unsafe.Sizeof(o), ObservationSize},
		"Observation.Bank":    {unsafe.Offsetof(o.Bank), 12},
		"Observation.Market":  {unsafe.Offsetof(o.Market), 26},
		"Observation.Players": {unsafe.Offsetof(o.Players), 40},
		"Player":              {unsafe.Sizeof(o.Players[0]), playerSize},
		"Player.Nobles":       {unsafe.Offsetof(o.Players[0].Nobles), 20},
		"Player.Cards":        {unsafe.Offsetof(o.Players[0].Cards), 24},
		"Event":               {unsafe.Sizeof(e), EventSize},
		"Event.Turn":          {unsafe.Offsetof(e.Turn), 14},
		"Move":                {unsafe.Sizeof(Move{}), MoveSize},
		"Move.Gems":           {unsafe.Offsetof(Move{}.Gems), 4},
	} {
		if got[0] != got[1] {
			t.Errorf("%s is %d, want %d", name, got[0], got[1])
		}
	}
}

// slowMoves enumerates the moves of a decision from the rules' words, without the tables, the
// pruning and the ordering of Legal.
func slowMoves(s *State) []Move {
	var moves []Move
	p := &s.Players[s.ToMove]
	reserved := s.reserved(s.ToMove)
	if s.Pending == PhaseCleanup {
		nobles := s.eligible(p.Bonuses)
		choices := []uint8{None}
		if nobles&(nobles-1) != 0 {
			choices = nil
			for n := range uint8(NobleCount) {
				if nobles>>n&1 == 1 {
					choices = append(choices, n)
				}
			}
		}
		for _, noble := range choices {
			if p.Held() <= handLimit {
				moves = append(moves, CleanupMove([Colors]int8{}, noble))
				continue
			}
			for c := range Colors {
				if p.Tokens[c] > 0 {
					var back [Colors]int8
					back[c] = 1
					moves = append(moves, CleanupMove(back, noble))
				}
			}
		}
		return moves
	}
	// Takes: play every gross take, then every way to return down to ten, and keep the net changes.
	available := 0
	for c := range Gems {
		if s.Bank[c] > 0 {
			available++
		}
	}
	net := map[[Colors]int8]bool{}
	for mask := 1; mask < 1<<Gems; mask++ {
		var take [Colors]int8
		size, possible := 0, true
		for c := range Gems {
			if mask>>c&1 == 1 {
				take[c] = 1
				size++
				possible = possible && s.Bank[c] > 0
			}
		}
		if possible && size == min(3, available) {
			returns(p, take, net)
		}
	}
	for c := range Gems {
		if s.Bank[c] >= 4 {
			var take [Colors]int8
			take[c] = 2
			returns(p, take, net)
		}
	}
	for delta := range net {
		moves = append(moves, TakeMove(delta))
	}
	if p.Reservations() < reserveLimit {
		for slot, card := range s.Market {
			if card != None {
				moves = append(moves, ReserveMove(slot))
			}
		}
		for t, left := range s.Decks {
			if left > 0 {
				moves = append(moves, ReserveDeckMove(t+1))
			}
		}
	}
	buy := func(make func([Colors]int8) Move, card uint8) {
		var pay [Colors]int8
		var walk func(c int)
		walk = func(c int) {
			if c == Gems {
				short := int8(0)
				for i, cost := range Cards[card].Cost {
					short += max(0, int8(cost)-int8(p.Bonuses[i])) - pay[i]
				}
				if short <= int8(p.Tokens[Gold]) {
					pay[Gold] = short
					moves = append(moves, make(pay))
				}
				return
			}
			for n := int8(0); n <= max(0, int8(Cards[card].Cost[c])-int8(p.Bonuses[c])) && n <= int8(p.Tokens[c]); n++ {
				pay[c] = n
				walk(c + 1)
			}
			pay[c] = 0
		}
		walk(0)
	}
	for slot, card := range s.Market {
		if card != None {
			buy(func(pay [Colors]int8) Move { return BuyMove(slot, pay) }, card)
		}
	}
	for i := range p.Reservations() {
		buy(func(pay [Colors]int8) Move { return BuyReservedMove(i, pay) }, reserved[i])
	}
	if len(moves) == 0 {
		moves = append(moves, Pass)
	}
	return moves
}

func returns(p *Player, take [Colors]int8, net map[[Colors]int8]bool) {
	held := 0
	for c := range Colors {
		held += int(p.Tokens[c]) + int(take[c])
	}
	var walk func(c int, over int, delta [Colors]int8)
	walk = func(c int, over int, delta [Colors]int8) {
		if c == Colors {
			if over == 0 {
				net[delta] = true
			}
			return
		}
		for back := 0; back <= over && back <= int(p.Tokens[c])+int(take[c]); back++ {
			next := delta
			next[c] -= int8(back)
			walk(c+1, over-back, next)
		}
	}
	walk(0, max(0, held-handLimit), take)
}

func checkInvariants(t *testing.T, s *State) {
	t.Helper()
	gems := map[uint8]int{2: 4, 3: 5, 4: 7}[s.Seats]
	for c := range Colors {
		total := int(s.Bank[c])
		for i := range s.Players {
			total += int(s.Players[i].Tokens[c])
		}
		if want := map[bool]int{true: 5, false: gems}[c == Gold]; total != want {
			t.Fatalf("turn %d: %d %s tokens, want %d", s.Turn, total, ColorNames[c], want)
		}
	}
	var seen [CardCount]int
	for _, card := range s.Market {
		if card != None {
			seen[card]++
		}
	}
	for tier, left := range s.Decks {
		for _, card := range s.deck[tierStart[tier+1]-int(left) : tierStart[tier+1]] {
			seen[card]++
		}
	}
	for seat := range s.Seats {
		p := &s.Players[seat]
		points, bonuses := 0, [Gems]uint8{}
		for card := range Cards {
			if p.Cards[card/8]>>(card%8)&1 == 1 {
				seen[card]++
				points += int(Cards[card].Prestige)
				bonuses[Cards[card].Bonus]++
			}
		}
		for n := range Nobles {
			if p.Nobles>>n&1 == 1 {
				points += int(Nobles[n].Prestige)
			}
		}
		if points != int(p.Prestige) || bonuses != p.Bonuses {
			t.Fatalf("turn %d: seat %d has %d points and bonuses %v, cards say %d and %v", s.Turn, seat, p.Prestige, p.Bonuses, points, bonuses)
		}
		for _, card := range s.reserved(seat) {
			if card != None {
				seen[card]++
			}
		}
	}
	for card, n := range seen {
		if n != 1 {
			t.Fatalf("turn %d: card %d is in %d places", s.Turn, card, n)
		}
	}
}

// Random games visit every rule: full hands, empty decks, blind reserves, gold payments, several
// nobles. At each decision the legal list must be the one the rules' words give, in move order, and
// Check must accept exactly it and its joins with the cleanup that follows.
func TestRandomGames(t *testing.T) {
	longest, cleanups, joined := 0, 0, 0
	for seed := range uint64(240) {
		rng := newRand(seed)
		rules := RulesetFor(2 + int(seed%3))
		s, err := NewState(rules, Shuffle(rules.Seats, rng))
		if err != nil {
			t.Fatal(err)
		}
		var all map[Move]bool
		for s.Pending != PhaseOver {
			checkInvariants(t, &s)
			legal := s.Legal(nil)
			longest = max(longest, len(legal))
			want := slowMoves(&s)
			slices.SortFunc(want, func(a, b Move) int { return bytes.Compare(a.AppendBinary(nil), b.AppendBinary(nil)) })
			if !slices.Equal(legal, want) {
				t.Fatalf("seed %d turn %d: legal\n%v\nwant\n%v", seed, s.Turn, legal, want)
			}
			var own Observation
			s.Observe(s.ToMove, &own)
			if !slices.Equal(own.Legal(nil), legal) {
				t.Fatalf("seed %d turn %d: the seat's own observation gives other moves", seed, s.Turn)
			}
			for _, m := range legal {
				if !s.Check(m) {
					t.Fatalf("seed %d turn %d: Check refuses legal %s", seed, s.Turn, m.AppendJSON(nil))
				}
				after := s
				after.Apply(m)
				if s.Pending == PhaseMain && after.Pending == PhaseCleanup {
					cleanups++
					for _, c := range after.Legal(nil) {
						carried := m
						carried.Noble = c.Noble
						if m.Main == Reserve || m.Main == ReserveDeck {
							carried.Gems = c.Gems
						}
						if !s.Check(carried) {
							t.Fatalf("seed %d turn %d: Check refuses %s", seed, s.Turn, carried.AppendJSON(nil))
						}
						once, twice := s, after
						once.Apply(carried)
						twice.Apply(c)
						if once != twice {
							t.Fatalf("seed %d turn %d: %s differs from its two halves", seed, s.Turn, carried.AppendJSON(nil))
						}
						joined++
					}
				}
			}
			// Moves legal at some other decision are refused unless listed here too.
			listed := map[Move]bool{}
			for _, m := range legal {
				listed[m] = true
			}
			for m := range all {
				if s.Check(m) && !listed[m] && m.Noble == None && (m.Main != Reserve && m.Main != ReserveDeck || m.Gems == [Colors]int8{}) {
					t.Fatalf("seed %d turn %d: Check accepts unlisted %s", seed, s.Turn, m.AppendJSON(nil))
				}
			}
			all = listed
			s.Apply(legal[rng.IntN(len(legal))])
		}
		checkInvariants(t, &s)
	}
	t.Logf("longest legal list %d, %d cleanups, %d joined moves", longest, cleanups, joined)
	if cleanups == 0 || longest < 100 {
		t.Error("the games missed the cases they are for")
	}
}

func playGame(t testing.TB, seed uint64, control TimeControl) *Referee {
	t.Helper()
	rng := newRand(seed)
	rules := RulesetFor(2 + int(seed%3))
	r, err := NewReferee(rules, control, Shuffle(rules.Seats, rng), uniform(rng))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Duration(0)
	for !r.Over() {
		seat, decision, ok := r.Asked()
		if !ok {
			t.Fatal("a game in progress asks nobody")
		}
		r.Start(now)
		now += time.Duration(rng.IntN(9000)) * time.Millisecond
		if rng.IntN(70) == 0 {
			r.Forfeit(uint8(rng.IntN(rules.Seats)), Disconnect, now)
			continue
		}
		legal := r.Legal()
		status, _ := r.Act(seat, decision, legal[rng.IntN(len(legal))], now)
		if status == TimedOut {
			if !r.Expire(now) {
				t.Fatal("timed out but not expired")
			}
		} else if status != Accepted {
			t.Fatalf("status %d", status)
		}
	}
	return r
}

// A record replays to the same game through its JSON form, and to nothing else once altered.
func TestRecordReplays(t *testing.T) {
	control := TimeControl{InitialMS: 60_000, IncrementMS: 3_000}
	ends := map[Termination]int{}
	for seed := range uint64(90) {
		r := playGame(t, seed, control)
		ends[r.Result().Termination]++
		record := r.Record()
		text := record.AppendJSON(nil, []byte(`{"game_id":7}`))
		if !json.Valid(text) {
			t.Fatalf("seed %d: invalid JSON", seed)
		}
		parsed, err := ParseRecord(text)
		if err != nil {
			t.Fatal(err)
		}
		again, err := Restore(parsed, nil, nil)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		if again.state != r.state || !slices.Equal(again.events, r.events) || again.rev != r.rev {
			t.Fatalf("seed %d: the replay is another game", seed)
		}
		if len(parsed.Decisions) < 3 {
			continue
		}
		cut := parsed
		cut.Result, cut.Decisions, cut.Eliminations = nil, parsed.Decisions[:len(parsed.Decisions)/2], nil
		for _, e := range parsed.Eliminations {
			if int(e.Decision) < len(cut.Decisions) {
				cut.Eliminations = append(cut.Eliminations, e)
			}
		}
		if _, err := Restore(cut, uniform(newRand(1)), nil); err != nil {
			t.Fatalf("seed %d: a prefix does not restore: %v", seed, err)
		}
		cut = parsed
		cut.Decisions = slices.Clone(parsed.Decisions)
		cut.Decisions[1].Move = CleanupMove([Colors]int8{}, 3)
		if _, err := Restore(cut, nil, nil); err == nil {
			t.Fatalf("seed %d: an altered record restores", seed)
		}
	}
	t.Logf("terminations %v", ends)
}

// Folding a seat's events over its opening position must give the position the referee shows it:
// that is what lets a bot follow a game without the rules.
func TestEventsFoldToObservations(t *testing.T) {
	for seed := range uint64(60) {
		r := playGame(t, seed, TimeControl{InitialMS: 600_000, IncrementMS: 3_000})
		for viewer := range uint8(r.rules.Seats) + 1 {
			if int(viewer) == r.rules.Seats {
				viewer = None
			}
			o := r.opening
			o.Viewer = viewer
			for _, e := range r.events {
				fold(&o, e.For(viewer))
			}
			var want Observation
			r.Observe(viewer, &want)
			o.ToMove, o.Pending, o.Turn, o.FinalRound = want.ToMove, want.Pending, want.Turn, want.FinalRound
			if o != want {
				t.Fatalf("seed %d viewer %d:\n%s\nwant\n%s", seed, viewer, o.AppendJSON(nil), want.AppendJSON(nil))
			}
		}
	}
}

func fold(o *Observation, e Event) {
	if e.Type == EventRefill {
		o.Market[e.Slot] = e.Card
		if e.Card != None {
			o.Decks[e.Tier-1]--
		}
		return
	}
	p := &o.Players[e.Seat]
	for c, n := range e.Gems {
		p.Tokens[c] += uint8(n)
		o.Bank[c] -= uint8(n)
	}
	switch e.Type {
	case EventReserve:
		place := p.Reservations()
		p.ReservedTier[place], p.ReservedCard[place] = e.Tier, e.Card
		if Source(e.Detail) == FromDeck {
			o.Decks[e.Tier-1]--
		} else {
			o.Market[e.Slot] = None
		}
	case EventBuy:
		card := Cards[e.Card]
		p.Cards[e.Card/8] |= 1 << (e.Card % 8)
		p.Bonuses[card.Bonus]++
		p.Prestige += card.Prestige
		if Source(e.Detail) == FromReserve {
			tiers := append(slices.Delete(p.ReservedTier[:], int(e.Slot), int(e.Slot)+1), 0)
			cards := append(slices.Delete(p.ReservedCard[:], int(e.Slot), int(e.Slot)+1), None)
			copy(p.ReservedTier[:], tiers)
			copy(p.ReservedCard[:], cards)
		} else {
			o.Market[e.Slot] = None
		}
	case EventNoble:
		p.Nobles |= 1 << e.Noble
		p.Prestige += Nobles[e.Noble].Prestige
		nobles := append(slices.DeleteFunc(slices.Clone(o.Nobles[:]), func(n uint8) bool { return n == e.Noble }), None)
		copy(o.Nobles[:], nobles)
	case EventEliminated:
		p.Eliminated = true
	}
}

func TestClock(t *testing.T) {
	rng := newRand(5)
	r, err := NewReferee(RulesetFor(2), TimeControl{InitialMS: 1000, IncrementMS: 100}, Shuffle(2, rng), uniform(rng))
	if err != nil {
		t.Fatal(err)
	}
	const ms = time.Millisecond
	if left := r.Left(0); left != 1100*ms {
		t.Fatalf("the first turn starts with %v", left)
	}
	r.Start(10 * ms)
	r.Hold(310 * ms)
	if left := r.Left(5000 * ms); left != 800*ms {
		t.Fatalf("a held clock shows %v", left)
	}
	r.Start(5000 * ms)
	r.Hold(4000 * ms) // an outage found out late costs nothing
	r.Start(6000 * ms)
	seat, decision, _ := r.Asked()
	if status, elapsed := r.Act(seat, decision, r.Legal()[0], 6000*ms+99*ms+999*time.Microsecond); status != Accepted || elapsed != 399 {
		t.Fatalf("status %d elapsed %d", status, elapsed)
	}
	if status, _ := r.Act(seat, decision, r.Legal()[0], 6100*ms); status != StaleDecision {
		t.Fatalf("a repeated answer is %d", status)
	}
	if status, _ := r.Act(seat, decision+1, r.Legal()[0], 6100*ms); status != NotYourTurn {
		t.Fatalf("an answer for the other seat is %d", status)
	}
	if left := r.Remaining(0); left[0] != 701 || left[1] != 1100 {
		t.Fatalf("banks %v", left)
	}
	r.Start(7000 * ms)
	if r.Expire(8099 * ms) {
		t.Fatal("expired early")
	}
	if status, _ := r.Act(1, 1, r.Legal()[0], 8100*ms); status != TimedOut {
		t.Fatal("a late move is taken")
	}
	if !r.Expire(8100*ms) || !r.Over() || r.Result().Termination != ArenaEnd || !slices.Equal(r.Result().Placements, []uint8{1, 2}) {
		t.Fatalf("result %+v", r.Result())
	}
}

func TestPlacements(t *testing.T) {
	rng := newRand(9)
	r, err := NewReferee(RulesetFor(4), TimeControl{InitialMS: 1000}, Shuffle(4, rng), uniform(rng))
	if err != nil {
		t.Fatal(err)
	}
	score := func(seat int, prestige uint8, cards int) {
		p := &r.state.Players[seat]
		p.Prestige, p.Cards = prestige, [12]uint8{}
		for c := range cards {
			p.Cards[c/8] |= 1 << (c % 8)
		}
	}
	score(0, 16, 12)
	score(1, 16, 11)
	score(2, 14, 9)
	score(3, 16, 12)
	weak := r.state.Players
	weak[2].Prestige = 0 // with more cards than any seat that never scores should need
	for c := range 40 {
		weak[2].Cards[c/8] |= 1 << (c % 8)
	}
	strong := r.state.Players
	for _, c := range []struct {
		end  Termination
		gone []uint8
		want []uint8
		of   *[MaxSeats]Player
	}{
		{TargetScore, nil, []uint8{2, 1, 4, 2}, nil},
		{TargetScore, []uint8{1}, []uint8{1, 4, 3, 1}, &weak},
		{TargetScore, []uint8{1}, []uint8{1, 4, 3, 1}, nil},
		{CapReached, nil, []uint8{1, 1, 1, 1}, nil},
		{CapReached, []uint8{2, 0}, []uint8{3, 1, 4, 1}, nil},
		{ArenaEnd, []uint8{3, 0, 1}, []uint8{3, 2, 1, 4}, nil},
	} {
		if r.state.Players = strong; c.of != nil {
			r.state.Players = *c.of
		}
		r.eliminations = nil
		for _, seat := range c.gone {
			r.eliminations = append(r.eliminations, Elimination{Seat: seat, Reason: Timeout})
		}
		r.finish(c.end)
		if !slices.Equal(r.result.Placements, c.want) {
			t.Errorf("%v without %v: %v, want %v", c.end, c.gone, r.result.Placements, c.want)
		}
	}
}

func TestMoveForms(t *testing.T) {
	refused := []string{
		`{}`, `[]`, `null`, `{"take":[1,1,1,0,0]}`, `{"take":[1,1,1,0,0,0,0]}`, `{"take":[3,0,0,0,0,0]}`, `{"discard":[0,0,-1,0,0,0]}`,
		`{"take":[1,1,1,0,0,0],"reserve":3}`, `{"take":[1,1,1,0,0,0],"take":[1,1,1,0,0,0]}`, `{"buy":3}`, `{"buy":12,"pay":[0,0,0,0,0,0]}`,
		`{"reserve":5,"pay":[0,0,0,0,0,1]}`, `{"reserve_deck":0}`, `{"noble":10}`, `{"noble":2.5}`, `{"noble":2,}`, `{"noble":2}x`,
		`{"take":[1,1,1,0,0,0],"card":4}`, `{"buy_reserved":0,"noble":2}`, `{"noble":-0.0e}`, `{"noble":02}`, `{"take":[1,1,1,0,0,0],"discard":[1,0,0,0,0,0]}`,
	}
	for _, text := range refused {
		var m Move
		if json.Unmarshal([]byte(text), &m) == nil {
			t.Errorf("accepted %s", text)
		}
	}
	for text, want := range map[string]string{
		`{"take":[1,1,0,0,-1,-1]}`:                             "",
		`{"take":[0,0,0,0,0,0]}`:                               "",
		`{"reserve":5,"discard":[0,0,0,0,0,1]}`:                "",
		`{"reserve_deck":2,"discard":[0,1,0,0,0,0],"noble":4}`: "",
		`{"buy":2,"pay":[0,0,1,0,2,1],"noble":4}`:              "",
		`{"discard":[0,0,0,0,0,1],"noble":4}`:                  "",
		`{"noble":4}`:                                          "",
		` { "pay" : [0,0,1.0,0,2,1e0], "b\u0075y" : 2 } `:      `{"buy":2,"pay":[0,0,1,0,2,1]}`,
		`{"reserve":5,"discard":[0,0,0,0,0,0]}`:                `{"reserve":5}`,
		`{"noble":4,"take":[1,1,1,0,0,0]}`:                     `{"take":[1,1,1,0,0,0],"noble":4}`,
	} {
		var m Move
		if err := m.UnmarshalJSON([]byte(text)); err != nil {
			t.Errorf("refused %s", text)
			continue
		}
		if want == "" {
			want = text
		}
		if got := string(m.AppendJSON(nil)); got != want {
			t.Errorf("%s became %s", text, got)
		}
		var again Move
		if err := again.UnmarshalBinary(m.AppendBinary(nil)); err != nil || again != m {
			t.Errorf("%s does not survive its binary form", text)
		}
	}
}

func TestWorldKeepsWhatIsKnown(t *testing.T) {
	for seed := range uint64(30) {
		rng := newRand(seed)
		rules := RulesetFor(2 + int(seed%3))
		s, _ := NewState(rules, Shuffle(rules.Seats, rng))
		for s.Pending != PhaseOver {
			var o Observation
			s.Observe(s.ToMove, &o)
			world, err := o.World(rng)
			if err != nil {
				t.Fatal(err)
			}
			checkInvariants(t, &world)
			if !slices.Equal(world.Legal(nil), s.Legal(nil)) {
				t.Fatal("a world changes the legal moves")
			}
			legal := s.Legal(nil)
			s.Apply(legal[rng.IntN(len(legal))])
		}
	}
}

func BenchmarkDecision(b *testing.B) {
	for _, seats := range []int{2, 4} {
		b.Run(RulesetFor(seats).ID, func(b *testing.B) {
			rng := newRand(1)
			var positions []State
			var moves []Move
			for len(positions) < 4096 {
				s, _ := NewState(RulesetFor(seats), Shuffle(seats, rng))
				for s.Pending != PhaseOver {
					legal := s.Legal(nil)
					m := legal[rng.IntN(len(legal))]
					positions, moves = append(positions, s), append(moves, m)
					s.Apply(m)
				}
			}
			buf := make([]Move, 0, 512)
			var o Observation
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				s := positions[i%len(positions)]
				if !s.Check(moves[i%len(positions)]) {
					b.Fatal("illegal")
				}
				s.Apply(moves[i%len(positions)])
				buf = s.Legal(buf[:0])
				s.Observe(0, &o)
				i++
			}
		})
	}
}

func BenchmarkPlayout(b *testing.B) {
	rng := newRand(1)
	setup := Shuffle(2, rng)
	start, _ := NewState(RulesetFor(2), setup)
	buf := make([]Move, 0, 512)
	b.ReportAllocs()
	turns := 0
	for b.Loop() {
		s := start
		for s.Pending != PhaseOver {
			buf = s.Legal(buf[:0])
			s.Apply(buf[rng.IntN(len(buf))])
		}
		turns += int(s.Turn)
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(turns), "ns/turn")
}
