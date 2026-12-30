package engine

import (
	"encoding/binary"
	"errors"
	"math/bits"
	"math/rand/v2"
)

// Phase says what the seat to move is asked for.
type Phase uint8

const (
	PhaseOver    Phase = iota // the game has ended, nobody moves
	PhaseMain                 // a turn starts: take, reserve or buy
	PhaseCleanup              // the main action is done: return a token, choose a noble
)

// Player is what an Observation knows about one seat. The layout is the binary form's.
type Player struct {
	Tokens     [Colors]uint8
	Bonuses    [Gems]uint8
	Prestige   uint8
	Eliminated bool
	// Reserved cards in reservation order: tier 0 marks an empty place, and a tier without a
	// card is a reservation the viewer has not seen.
	ReservedTier [reserveLimit]uint8
	ReservedCard [reserveLimit]uint8
	_            uint8
	Nobles       uint16 // bit n: noble n visited
	_            uint16
	Cards        [12]uint8 // bit c%8 of byte c/8: card c was bought
}

// Observation is a position as one seat, or the public, knows it. The layout is the binary
// form's: 184 bytes without pointers or implicit padding. Seats beyond Seats are empty.
type Observation struct {
	Seats      uint8
	Viewer     uint8 // None for the public view
	ToMove     uint8 // None once the game is over
	Pending    Phase
	Turn       uint16 // completed turns
	TurnCap    uint16
	FinalRound bool // a seat has reached the target; the game ends when the round does
	_          [3]uint8
	Bank       [Colors]uint8
	Decks      [Tiers]uint8        // cards left
	Nobles     [MaxSeats + 1]uint8 // ascending, then None
	Market     [Slots]uint8
	_          [2]uint8
	Players    [MaxSeats]Player
}

// State is a whole position, secrets included. The embedded Observation is the public view, in
// which blind reservations have no card. A State is a value: assign it to branch.
type State struct {
	Observation
	blind [MaxSeats][reserveLimit]uint8 // cards of blind reservations, by place
	deck  [CardCount]uint8              // each tier's cards, top first, dealt ones included
}

// Ruleset names a version of the rules for one number of seats.
type Ruleset struct {
	ID      string
	Seats   int
	TurnCap int // completed turns after which an unfinished game is drawn
}

// Rulesets are the rulesets this package plays, for two, three and four seats.
var Rulesets = [...]Ruleset{
	{ID: "facetline-splendor-2p-v1", Seats: 2, TurnCap: 160},
	{ID: "facetline-splendor-3p-v1", Seats: 3, TurnCap: 240},
	{ID: "facetline-splendor-4p-v1", Seats: 4, TurnCap: 320},
}

// Names of the contracts shared by all rulesets of this package.
const (
	ActionContract      = "facetline-action-v1"
	ObservationContract = "facetline-observation-v1"
	RecordContract      = "facetline-record-v1"
)

// RulesetFor returns the ruleset for a number of seats from 2 to 4.
func RulesetFor(seats int) Ruleset { return Rulesets[seats-2] }

// LookupRuleset finds a ruleset by id.
func LookupRuleset(id string) (Ruleset, bool) {
	for _, r := range Rulesets {
		if r.ID == id {
			return r, true
		}
	}
	return Ruleset{}, false
}

// Setup is the outcome of the shuffle: all a game's chance, fixed before it starts.
type Setup struct {
	Decks  [Tiers][]uint8 // whole tiers, top card first; the first four fill the market
	Nobles []uint8        // one more than there are seats
}

// Shuffle draws a setup.
func Shuffle(seats int, rng *rand.Rand) Setup {
	var setup Setup
	for t := range Tiers {
		deck := make([]uint8, tierStart[t+1]-tierStart[t])
		for i := range deck {
			deck[i] = uint8(tierStart[t] + i)
		}
		rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
		setup.Decks[t] = deck
	}
	for _, id := range rng.Perm(NobleCount)[:seats+1] {
		setup.Nobles = append(setup.Nobles, uint8(id))
	}
	return setup
}

var errSetup = errors.New("engine: setup is not a shuffle of the catalog")

// NewState deals the opening position. It fails unless setup is a permutation of the catalog.
func NewState(rules Ruleset, setup Setup) (State, error) {
	var s State
	s.Seats, s.Viewer, s.Pending = uint8(rules.Seats), None, PhaseMain
	s.TurnCap = uint16(rules.TurnCap)
	gems := [...]uint8{2: 4, 3: 5, 4: 7}[rules.Seats]
	s.Bank = [Colors]uint8{gems, gems, gems, gems, gems, 5}
	for t, deck := range setup.Decks {
		start, end := tierStart[t], tierStart[t+1]
		if len(deck) != end-start {
			return State{}, errSetup
		}
		var seen uint64
		for i, card := range deck {
			if int(card) < start || int(card) >= end || seen>>(int(card)-start)&1 == 1 {
				return State{}, errSetup
			}
			seen |= 1 << (int(card) - start)
			s.deck[start+i] = card
		}
		s.Decks[t] = uint8(len(deck))
		for column := range Columns {
			s.Market[t*Columns+column] = s.draw(t)
		}
	}
	if len(setup.Nobles) != rules.Seats+1 {
		return State{}, errSetup
	}
	var present uint16
	for _, noble := range setup.Nobles {
		if noble >= NobleCount || present>>noble&1 == 1 {
			return State{}, errSetup
		}
		present |= 1 << noble
	}
	s.Nobles = [...]uint8{None, None, None, None, None}
	for i := range setup.Nobles {
		s.Nobles[i] = uint8(bits.TrailingZeros16(present))
		present &= present - 1
	}
	for i := range s.Players {
		s.Players[i].ReservedCard = [...]uint8{None, None, None}
	}
	return s, nil
}

// draw takes the top card of tier t+1's deck, or None from an empty one.
func (s *State) draw(t int) uint8 {
	left := int(s.Decks[t])
	if left == 0 {
		return None
	}
	s.Decks[t]--
	return s.deck[tierStart[t+1]-left]
}

// Observe writes the position as viewer knows it; None is the public.
func (s *State) Observe(viewer uint8, o *Observation) {
	*o = s.Observation
	if viewer >= s.Seats {
		return
	}
	o.Viewer = viewer
	o.Players[viewer].ReservedCard = s.reserved(viewer)
}

// reserved returns the identities of a seat's reserved cards.
func (s *State) reserved(seat uint8) [reserveLimit]uint8 {
	cards := s.Players[seat].ReservedCard
	for i, card := range cards {
		if card == None && s.Players[seat].ReservedTier[i] != 0 {
			cards[i] = s.blind[seat][i]
		}
	}
	return cards
}

// Reservations returns how many cards the player holds in reserve.
func (p *Player) Reservations() int {
	for i, tier := range p.ReservedTier {
		if tier == 0 {
			return i
		}
	}
	return reserveLimit
}

// Purchased returns how many cards the player has bought.
func (p *Player) Purchased() int {
	return bits.OnesCount64(binary.LittleEndian.Uint64(p.Cards[:8])) +
		bits.OnesCount32(binary.LittleEndian.Uint32(p.Cards[8:]))
}

// Held returns the player's token count.
func (p *Player) Held() int {
	n := 0
	for _, count := range p.Tokens {
		n += int(count)
	}
	return n
}

// Legal appends every legal move of the pending decision to buf, each once, in move order. A main
// move is listed without the cleanup it may carry. A seat with nothing else to do has Pass.
func (s *State) Legal(buf []Move) []Move {
	if s.Pending == PhaseOver {
		return buf
	}
	return s.legal(buf, s.reserved(s.ToMove))
}

// Legal is State.Legal for the observation of the seat to move, which knows its own reserves.
func (o *Observation) Legal(buf []Move) []Move {
	if o.Pending == PhaseOver {
		return buf
	}
	return o.legal(buf, o.Players[o.ToMove].ReservedCard)
}

func (o *Observation) legal(buf []Move, reserved [reserveLimit]uint8) []Move {
	p := &o.Players[o.ToMove]
	if o.Pending == PhaseCleanup {
		return o.appendCleanups(buf, p)
	}
	none := len(buf)
	buf = o.appendTakes(buf, p)
	if p.Reservations() < reserveLimit {
		for slot, card := range o.Market {
			if card != None {
				buf = append(buf, ReserveMove(slot))
			}
		}
		for t, left := range o.Decks {
			if left > 0 {
				buf = append(buf, ReserveDeckMove(t+1))
			}
		}
	}
	w := p.purse()
	for slot, card := range o.Market {
		if card != None {
			buf = appendPayments(buf, BuyMove(slot, [Colors]int8{}), card, &w)
		}
	}
	for i, card := range reserved {
		if p.ReservedTier[i] != 0 {
			buf = appendPayments(buf, BuyReservedMove(i, [Colors]int8{}), card, &w)
		}
	}
	if len(buf) == none {
		buf = append(buf, Pass)
	}
	return buf
}

// bankColors returns the gem colors the bank has, and those it has four or more of, as bits.
func (o *Observation) bankColors() (some, four int) {
	for c := range Gems {
		if o.Bank[c] > 0 {
			some |= 1 << c
		}
		if o.Bank[c] >= 4 {
			four |= 1 << c
		}
	}
	return some, four
}

// overflows reports whether some take the bank allows would leave a seat holding held tokens
// with more than ten. Then every legal take ends at exactly ten.
func overflows(some, four, held int) bool {
	largest := min(3, bits.OnesCount(uint(some)))
	if largest == 1 && four != 0 {
		largest = 2
	}
	return held+largest > handLimit
}

func (o *Observation) appendTakes(buf []Move, p *Player) []Move {
	some, four := o.bankColors()
	if some == 0 {
		return buf
	}
	if held := p.Held(); overflows(some, four, held) {
		onto, singles, pairs := &takesOnto[handLimit-held], &takesSingles[some], &takesPairs[four]
		w := &takesWithin[White][p.Tokens[White]&7]
		b := &takesWithin[Blue][p.Tokens[Blue]&7]
		g := &takesWithin[Green][p.Tokens[Green]&7]
		r := &takesWithin[Red][p.Tokens[Red]&7]
		k := &takesWithin[Black][p.Tokens[Black]&7]
		y := &takesWithin[Gold][p.Tokens[Gold]&7]
		for i := range onto {
			for set := onto[i] & singles[i] & pairs[i] & w[i] & b[i] & g[i] & r[i] & k[i] & y[i]; set != 0; set &= set - 1 {
				buf = append(buf, takes[i*64+bits.TrailingZeros64(set)])
			}
		}
		return buf
	}
	plain, double := &takesPlain[some], &takesDouble[four]
	for i := range plain {
		for set := plain[i] | double[i]; set != 0; set &= set - 1 {
			buf = append(buf, takes[i*64+bits.TrailingZeros64(set)])
		}
	}
	return buf
}

// purse is what a seat pays with, packed for price.
type purse struct {
	bonuses, tokens uint64
	gold            int8
}

func (p *Player) purse() purse {
	return purse{pack(p.Bonuses), pack([Gems]uint8(p.Tokens[:Gems])), int8(p.Tokens[Gold])}
}

// price splits what a card costs into the gems the seat can pay itself, packed, and the gold it
// then needs.
func (w *purse) price(card uint8) (gems uint64, gold int8) {
	due := lessPacked(cardCosts[card], w.bonuses)
	short := lessPacked(due, w.tokens)
	return due - short, int8(short * 0x0101010101 >> 32)
}

// appendPayments lists buy with every payment for card. Each gem kept back costs one more gold.
func appendPayments(buf []Move, buy Move, card uint8, w *purse) []Move {
	packed, gold := w.price(card)
	spare := w.gold - gold
	if spare < 0 {
		return buf
	}
	most := [Gems]int8{int8(packed), int8(packed >> 8), int8(packed >> 16), int8(packed >> 24), int8(packed >> 32)}
	if spare == 0 {
		copy(buy.Gems[:], most[:])
		buy.Gems[Gold] = gold
		return append(buf, buy)
	}
	for w := min(spare, most[White]); w >= 0; w-- {
		left := spare - w
		buy.Gems[White] = most[White] - w
		for b := min(left, most[Blue]); b >= 0; b-- {
			left := left - b
			buy.Gems[Blue] = most[Blue] - b
			for g := min(left, most[Green]); g >= 0; g-- {
				left := left - g
				buy.Gems[Green] = most[Green] - g
				for r := min(left, most[Red]); r >= 0; r-- {
					left := left - r
					buy.Gems[Red] = most[Red] - r
					for k := min(left, most[Black]); k >= 0; k-- {
						buy.Gems[Black] = most[Black] - k
						buy.Gems[Gold] = gold + spare - left + k
						buf = append(buf, buy)
					}
				}
			}
		}
	}
	return buf
}

// Five counts packed a byte apart compare at once: subtracting borrows a guard bit exactly where
// the left count is smaller.
const guards = 0x8080808080

var (
	nobleRequires [NobleCount]uint64
	cardCosts     [CardCount]uint64
)

func init() {
	for i, noble := range Nobles {
		nobleRequires[i] = pack(noble.Requires)
	}
	for i, card := range Cards {
		cardCosts[i] = pack(card.Cost)
	}
}

func pack(counts [Gems]uint8) uint64 {
	return uint64(counts[0]) | uint64(counts[1])<<8 | uint64(counts[2])<<16 | uint64(counts[3])<<24 | uint64(counts[4])<<32
}

// lessPacked subtracts packed counts, stopping at zero.
func lessPacked(a, b uint64) uint64 {
	difference := (a | guards) - b
	kept := difference & guards >> 7 * 0xFF // the bytes that did not borrow
	return difference & kept &^ guards
}

// eligible returns the nobles on the table, as bits, whose requirement the bonuses meet.
func (o *Observation) eligible(bonuses [Gems]uint8) uint16 {
	have := pack(bonuses) | guards
	var set uint16
	for _, noble := range o.Nobles {
		if noble == None {
			break
		}
		if (have-nobleRequires[noble])&guards == guards {
			set |= 1 << noble
		}
	}
	return set
}

func (o *Observation) appendCleanups(buf []Move, p *Player) []Move {
	nobles := o.eligible(p.Bonuses)
	discard := p.Held() > handLimit
	several := bits.OnesCount16(nobles) > 1
	for {
		m := Pass
		if several {
			m.Noble = uint8(bits.TrailingZeros16(nobles))
		}
		if discard {
			for c := Gold; c >= 0; c-- {
				if p.Tokens[c] > 0 {
					m.Gems = [Colors]int8{}
					m.Gems[c] = 1
					buf = append(buf, m)
				}
			}
		} else {
			buf = append(buf, m)
		}
		if nobles &= nobles - 1; !several || nobles == 0 {
			return buf
		}
	}
}

// Check reports whether m is legal now: one of the moves Legal lists, or one of those main moves
// joined with the whole cleanup it leads to.
func (s *State) Check(m Move) bool {
	if s.Pending == PhaseOver {
		return false
	}
	return s.check(m, s.reserved(s.ToMove))
}

func (o *Observation) check(m Move, reserved [reserveLimit]uint8) bool {
	p := &o.Players[o.ToMove]
	if o.Pending == PhaseCleanup {
		return m.Main == MainNone && m.Arg == None && o.checkCleanup(m, p.Tokens, p.Bonuses)
	}
	tokens, bonuses := p.Tokens, p.Bonuses
	carries := m.Noble != None
	switch m.Main {
	case Take:
		if m.Arg != None || !o.checkTake(&m.Gems, p) {
			return false
		}
		if !carries {
			return true
		}
		// A take ends at ten or fewer, so only a noble can be left to settle.
		m.Gems = [Colors]int8{}
		return o.checkCleanup(m, [Colors]uint8{}, bonuses)
	case Reserve, ReserveDeck:
		if p.Reservations() == reserveLimit {
			return false
		}
		if m.Main == Reserve {
			if m.Arg >= Slots || o.Market[m.Arg] == None {
				return false
			}
		} else if m.Arg < 1 || m.Arg > Tiers || o.Decks[m.Arg-1] == 0 {
			return false
		}
		if !carries && m.Gems == ([Colors]int8{}) {
			return true
		}
		if o.Bank[Gold] > 0 {
			tokens[Gold]++
		}
		return o.checkCleanup(m, tokens, bonuses)
	case Buy, BuyReserved:
		var card uint8 = None
		if m.Main == Buy && m.Arg < Slots {
			card = o.Market[m.Arg]
		} else if m.Main == BuyReserved && m.Arg < reserveLimit && p.ReservedTier[m.Arg] != 0 {
			card = reserved[m.Arg]
		}
		if card == None || !checkPayment(&m.Gems, card, p) {
			return false
		}
		if !carries {
			return true
		}
		bonuses[Cards[card].Bonus]++
		m.Gems = [Colors]int8{}
		return o.checkCleanup(m, [Colors]uint8{}, bonuses)
	case MainNone:
		var room [8]Move
		return m == Pass && o.legal(room[:0], reserved)[0] == Pass
	}
	return false
}

// checkCleanup reports whether m settles all that a turn ending with these tokens and bonuses
// leaves open, and nothing else.
func (o *Observation) checkCleanup(m Move, tokens [Colors]uint8, bonuses [Gems]uint8) bool {
	nobles := o.eligible(bonuses)
	if several := bits.OnesCount16(nobles) > 1; several != (m.Noble != None) || several && (m.Noble >= NobleCount || nobles>>m.Noble&1 == 0) {
		return false
	}
	held, back := 0, 0
	for c, n := range m.Gems {
		if n < 0 || n > int8(tokens[c]) {
			return false
		}
		held += int(tokens[c])
		back += int(n)
	}
	return back == max(0, held-handLimit)
}

func (o *Observation) checkTake(gems *[Colors]int8, p *Player) bool {
	ones, twos, sum, returns := 0, 0, 0, false
	for c, n := range gems {
		sum += int(n)
		switch {
		case n == 0:
		case n < 0:
			if -int(n) > int(p.Tokens[c]) {
				return false
			}
			returns = true
		case c == Gold:
			return false
		case n == 1 && o.Bank[c] >= 1:
			ones++
		case n == 2 && o.Bank[c] >= 4:
			twos++
		default:
			return false
		}
	}
	if ones > 3 || twos > 1 || twos == 1 && ones > 0 {
		return false
	}
	some, four := o.bankColors()
	if some == 0 {
		return false
	}
	held := p.Held()
	if overflows(some, four, held) {
		return held+sum == handLimit
	}
	return !returns && (twos == 1 || ones == min(3, bits.OnesCount(uint(some))))
}

func checkPayment(pay *[Colors]int8, card uint8, p *Player) bool {
	due := int8(0)
	for c, cost := range Cards[card].Cost {
		need := max(0, int8(cost)-int8(p.Bonuses[c]))
		if pay[c] < 0 || pay[c] > need || pay[c] > int8(p.Tokens[c]) {
			return false
		}
		due += need - pay[c]
	}
	return pay[Gold] == due && due <= int8(p.Tokens[Gold])
}

// Apply plays a legal move and what follows from it: the refill, a lone noble's visit, the end of
// the turn. It does not check the move; Check moves that come from elsewhere.
func (s *State) Apply(m Move) { s.apply(m, nil) }

// apply also appends the events to trace, if there is one.
func (s *State) apply(m Move, trace *[]Event) {
	seat := s.ToMove
	p := &s.Players[seat]
	refill := -1
	if s.Pending == PhaseCleanup {
		s.settle(m.Gems, m.Noble, trace)
		return
	}
	switch m.Main {
	case Take:
		for c, n := range m.Gems {
			p.Tokens[c] += uint8(n)
			s.Bank[c] -= uint8(n)
		}
		s.emit(trace, Event{Type: EventTake, Seat: seat, Slot: None, Card: None, Noble: None, Gems: m.Gems})
	case Reserve, ReserveDeck:
		e := Event{Type: EventReserve, Seat: seat, Slot: None, Noble: None}
		place := p.Reservations()
		if m.Main == Reserve {
			refill = int(m.Arg)
			e.Card, e.Slot, e.Detail = s.Market[m.Arg], m.Arg, uint8(FromMarket)
			p.ReservedCard[place] = e.Card
			e.Tier = Cards[e.Card].Tier
		} else {
			e.Card, e.Tier, e.Detail = s.draw(int(m.Arg)-1), m.Arg, uint8(FromDeck)
			s.blind[seat][place] = e.Card
		}
		p.ReservedTier[place] = e.Tier
		if s.Bank[Gold] > 0 {
			s.Bank[Gold]--
			p.Tokens[Gold]++
			e.Gems[Gold] = 1
		}
		s.emit(trace, e)
	case Buy, BuyReserved:
		e := Event{Type: EventBuy, Seat: seat, Slot: m.Arg, Noble: None}
		if m.Main == Buy {
			refill = int(m.Arg)
			e.Card, e.Detail = s.Market[m.Arg], uint8(FromMarket)
		} else {
			e.Card, e.Detail = s.release(seat, int(m.Arg)), uint8(FromReserve)
		}
		for c, n := range m.Gems {
			p.Tokens[c] -= uint8(n)
			s.Bank[c] += uint8(n)
			e.Gems[c] = -n
		}
		card := &Cards[e.Card]
		e.Tier = card.Tier
		p.Bonuses[card.Bonus]++
		p.Prestige += card.Prestige
		p.Cards[e.Card/8] |= 1 << (e.Card % 8)
		s.emit(trace, e)
	default:
		s.emit(trace, Event{Type: EventPass, Seat: seat, Slot: None, Card: None, Noble: None})
	}
	if refill >= 0 {
		t := refill / Columns
		s.Market[refill] = s.draw(t)
		s.emit(trace, Event{Type: EventRefill, Seat: None, Tier: uint8(t + 1), Slot: uint8(refill), Card: s.Market[refill], Noble: None})
	}

	var discard [Colors]int8
	if m.Main == Reserve || m.Main == ReserveDeck {
		discard = m.Gems
	}
	open := bits.OnesCount16(s.eligible(p.Bonuses)) > 1 || p.Held() > handLimit
	if open && m.Noble == None && discard == ([Colors]int8{}) {
		s.Pending = PhaseCleanup
		return
	}
	s.settle(discard, m.Noble, trace)
}

// release removes a reserved card and closes the gap.
func (s *State) release(seat uint8, place int) uint8 {
	p := &s.Players[seat]
	card := p.ReservedCard[place]
	if card == None {
		card = s.blind[seat][place]
	}
	for ; place < reserveLimit-1; place++ {
		p.ReservedTier[place] = p.ReservedTier[place+1]
		p.ReservedCard[place] = p.ReservedCard[place+1]
		s.blind[seat][place] = s.blind[seat][place+1]
	}
	p.ReservedTier[place], p.ReservedCard[place] = 0, None
	return card
}

// settle ends the turn: the returned tokens go to the bank and the chosen noble visits. When none
// was chosen there was nothing to choose, and a lone eligible noble visits unasked.
func (s *State) settle(discard [Colors]int8, noble uint8, trace *[]Event) {
	seat := s.ToMove
	p := &s.Players[seat]
	if discard != ([Colors]int8{}) {
		e := Event{Type: EventDiscard, Seat: seat, Slot: None, Card: None, Noble: None}
		for c, n := range discard {
			p.Tokens[c] -= uint8(n)
			s.Bank[c] += uint8(n)
			e.Gems[c] = -n
		}
		s.emit(trace, e)
	}
	flags := uint8(0)
	if noble == None {
		if lone := s.eligible(p.Bonuses); lone != 0 {
			noble, flags = uint8(bits.TrailingZeros16(lone)), FlagAuto
		}
	}
	if noble != None {
		p.Nobles |= 1 << noble
		p.Prestige += Nobles[noble].Prestige
		i := 0
		for s.Nobles[i] != noble {
			i++
		}
		copy(s.Nobles[i:], s.Nobles[i+1:])
		s.Nobles[len(s.Nobles)-1] = None
		s.emit(trace, Event{Type: EventNoble, Seat: seat, Flags: flags, Slot: None, Card: None, Noble: noble})
	}
	s.endTurn()
}

func (s *State) endTurn() {
	if s.Players[s.ToMove].Prestige >= targetScore {
		s.FinalRound = true
	}
	s.Turn++
	if s.FinalRound && s.Turn%uint16(s.Seats) == 0 || s.Turn >= s.TurnCap {
		s.stop()
		return
	}
	s.Pending = PhaseMain
	if s.ToMove++; s.ToMove == s.Seats {
		s.ToMove = 0
	}
}

func (s *State) stop() { s.ToMove, s.Pending = None, PhaseOver }

func (s *State) emit(trace *[]Event, e Event) {
	if trace != nil {
		e.Turn = s.Turn
		*trace = append(*trace, e)
	}
}

var errObservation = errors.New("engine: observation does not account for every card")

// World draws a position the observation allows: the cards nobody has shown the viewer are
// shuffled into the decks and the blind reservations of the other seats. A bot searches such
// worlds with the same rules the referee applies. The viewer's own reservations count as seen by
// everybody, since an observation does not say which were blind.
func (o *Observation) World(rng *rand.Rand) (State, error) {
	s := State{Observation: *o}
	s.Viewer = None
	var seen [CardCount]bool
	see := func(card uint8) {
		if card != None {
			seen[card] = true
		}
	}
	for _, card := range o.Market {
		see(card)
	}
	for i := range o.Players[:o.Seats] {
		p := &o.Players[i]
		for card := range CardCount {
			if p.Cards[card/8]>>(card%8)&1 == 1 {
				seen[card] = true
			}
		}
		for _, card := range p.ReservedCard {
			see(card)
		}
	}
	for t := range Tiers {
		var unseen [40]uint8
		n := 0
		for card := tierStart[t]; card < tierStart[t+1]; card++ {
			if !seen[card] {
				unseen[n] = uint8(card)
				n++
			}
		}
		rng.Shuffle(n, func(i, j int) { unseen[i], unseen[j] = unseen[j], unseen[i] })
		for seat := range o.Seats {
			p := &o.Players[seat]
			for i, tier := range p.ReservedTier {
				if int(tier) == t+1 && p.ReservedCard[i] == None {
					if n == 0 {
						return State{}, errObservation
					}
					n--
					s.blind[seat][i] = unseen[n]
				}
			}
		}
		if n != int(o.Decks[t]) {
			return State{}, errObservation
		}
		copy(s.deck[tierStart[t+1]-n:], unseen[:n])
	}
	return s, nil
}
