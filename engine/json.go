package engine

import (
	"errors"
	"math/bits"
	"strconv"

	"github.com/massun-onibakuchi/gemgate/internal/scan"
)

// The JSON forms are those of api/bot-protocol.schema.yaml.

var (
	phaseNames     = [...]string{PhaseMain: "main", PhaseCleanup: "cleanup"}
	eventNames     = [...]string{EventTake: "take", EventReserve: "reserve", EventBuy: "buy", EventPass: "pass", EventDiscard: "discard", EventNoble: "noble", EventRefill: "refill", EventEliminated: "eliminated"}
	sourceNames    = [...]string{FromMarket: "market", FromDeck: "deck", FromReserve: "reserve"}
	reasonNames    = [...]string{Timeout: "timeout", Disconnect: "disconnect", Violation: "violation", Disqualified: "disqualified"}
	endNames       = [...]string{TargetScore: "target_score", CapReached: "turn_cap", ArenaEnd: "arena_end"}
	errUnknownName = errors.New("engine: unknown name")
)

func (p Phase) String() string       { return phaseNames[p] }
func (r Reason) String() string      { return reasonNames[r] }
func (t Termination) String() string { return endNames[t] }

func (r Reason) MarshalText() ([]byte, error)      { return []byte(r.String()), nil }
func (t Termination) MarshalText() ([]byte, error) { return []byte(t.String()), nil }

func (r *Reason) UnmarshalText(text []byte) error      { return lookup(reasonNames[:], text, r) }
func (t *Termination) UnmarshalText(text []byte) error { return lookup(endNames[:], text, t) }

func lookup[T ~uint8](names []string, text []byte, out *T) error {
	for i, name := range names {
		if name != "" && name == string(text) {
			*out = T(i)
			return nil
		}
	}
	return errUnknownName
}

// appendSmall appends a number that is usually below a hundred.
func appendCounts(b []byte, counts []uint8) []byte {
	b = append(b, '[')
	for i, n := range counts {
		if i > 0 {
			b = append(b, ',')
		}
		b = strconv.AppendUint(b, uint64(n), 10)
	}
	return append(b, ']')
}

func appendDeltas(b []byte, deltas *[Colors]int8) []byte {
	b = append(b, '[')
	for i, n := range deltas {
		if i > 0 {
			b = append(b, ',')
		}
		b = strconv.AppendInt(b, int64(n), 10)
	}
	return append(b, ']')
}

func appendID(b []byte, id uint8) []byte {
	if id == None {
		return append(b, "null"...)
	}
	return strconv.AppendUint(b, uint64(id), 10)
}

func appendMember(b []byte, name string, value uint64) []byte {
	b = append(b, name...)
	return strconv.AppendUint(b, value, 10)
}

// AppendJSON appends the observation's JSON form.
func (o *Observation) AppendJSON(b []byte) []byte {
	b = append(b, `{"viewer":`...)
	b = appendID(b, o.Viewer)
	b = appendMember(b, `,"turn":`, uint64(o.Turn))
	b = appendMember(b, `,"turn_cap":`, uint64(o.TurnCap))
	b = append(b, `,"to_move":`...)
	b = appendID(b, o.ToMove)
	if o.Pending == PhaseOver {
		b = append(b, `,"pending":null`...)
	} else {
		b = append(b, `,"pending":"`...)
		b = append(b, phaseNames[o.Pending]...)
		b = append(b, '"')
	}
	b = append(b, `,"final_round":`...)
	b = strconv.AppendBool(b, o.FinalRound)
	b = append(b, `,"bank":`...)
	b = appendCounts(b, o.Bank[:])
	b = append(b, `,"nobles":[`...)
	for i, noble := range o.Nobles {
		if noble == None {
			break
		}
		if i > 0 {
			b = append(b, ',')
		}
		b = strconv.AppendUint(b, uint64(noble), 10)
	}
	b = append(b, `],"market":[`...)
	for slot, card := range o.Market {
		if slot > 0 {
			b = append(b, ',')
		}
		b = appendID(b, card)
	}
	b = append(b, `],"decks":`...)
	b = appendCounts(b, o.Decks[:])
	b = append(b, `,"players":[`...)
	for seat := range o.Seats {
		if seat > 0 {
			b = append(b, ',')
		}
		b = o.Players[seat].appendJSON(b)
	}
	return append(b, "]}"...)
}

// MarshalJSON returns the observation's JSON form.
func (o *Observation) MarshalJSON() ([]byte, error) { return o.AppendJSON(nil), nil }

func (p *Player) appendJSON(b []byte) []byte {
	b = append(b, `{"tokens":`...)
	b = appendCounts(b, p.Tokens[:])
	b = append(b, `,"bonuses":`...)
	b = appendCounts(b, p.Bonuses[:])
	b = appendMember(b, `,"prestige":`, uint64(p.Prestige))
	b = append(b, `,"cards":[`...)
	comma := false
	for i, byte := range p.Cards {
		for ; byte != 0; byte &= byte - 1 {
			if comma {
				b = append(b, ',')
			}
			comma = true
			b = strconv.AppendUint(b, uint64(i*8+bits.TrailingZeros8(byte)), 10)
		}
	}
	b = append(b, `],"nobles":[`...)
	comma = false
	for set := p.Nobles; set != 0; set &= set - 1 {
		if comma {
			b = append(b, ',')
		}
		comma = true
		b = strconv.AppendUint(b, uint64(bits.TrailingZeros16(set)), 10)
	}
	b = append(b, `],"reserved":[`...)
	for i, tier := range p.ReservedTier {
		if tier == 0 {
			break
		}
		if i > 0 {
			b = append(b, ',')
		}
		b = appendMember(b, `{"tier":`, uint64(tier))
		b = append(b, `,"card":`...)
		b = appendID(b, p.ReservedCard[i])
		b = append(b, '}')
	}
	b = append(b, `],"eliminated":`...)
	b = strconv.AppendBool(b, p.Eliminated)
	return append(b, '}')
}

// AppendJSON appends the event's JSON form.
func (e *Event) AppendJSON(b []byte) []byte {
	b = append(b, `{"type":"`...)
	b = append(b, eventNames[e.Type]...)
	b = appendMember(b, `","turn":`, uint64(e.Turn))
	if e.Seat != None {
		b = appendMember(b, `,"seat":`, uint64(e.Seat))
	}
	if e.Flags&FlagDecision != 0 {
		b = appendMember(b, `,"decision":`, uint64(e.Decision))
	}
	if e.Flags&FlagAuto != 0 {
		b = append(b, `,"auto":true`...)
	}
	if e.Flags&FlagStandin != 0 {
		b = append(b, `,"standin":true`...)
	}
	if e.ElapsedMS != 0 {
		b = appendMember(b, `,"elapsed_ms":`, uint64(e.ElapsedMS))
	}
	switch e.Type {
	case EventTake, EventReserve, EventBuy, EventDiscard:
		b = append(b, `,"gems":`...)
		b = appendDeltas(b, &e.Gems)
	}
	switch e.Type {
	case EventReserve, EventBuy, EventRefill:
		b = append(b, `,"card":`...)
		b = appendID(b, e.Card)
		b = appendMember(b, `,"tier":`, uint64(e.Tier))
		if e.Slot != None {
			b = appendMember(b, `,"slot":`, uint64(e.Slot))
		}
	}
	switch e.Type {
	case EventReserve, EventBuy:
		b = append(b, `,"source":"`...)
		b = append(b, sourceNames[e.Detail]...)
		b = append(b, '"')
	case EventNoble:
		b = appendMember(b, `,"noble":`, uint64(e.Noble))
	case EventEliminated:
		b = append(b, `,"reason":"`...)
		b = append(b, reasonNames[e.Detail]...)
		b = append(b, '"')
	}
	return append(b, '}')
}

// AppendJSON appends the move's JSON form.
func (m Move) AppendJSON(b []byte) []byte {
	next := byte('{')
	member := func(name string) {
		b = append(b, next, '"')
		b = append(b, name...)
		b = append(b, '"', ':')
		next = ','
	}
	gems := "discard"
	switch m.Main {
	case Take:
		gems = "take"
	case Reserve:
		member("reserve")
	case ReserveDeck:
		member("reserve_deck")
	case Buy:
		member("buy")
		gems = "pay"
	case BuyReserved:
		member("buy_reserved")
		gems = "pay"
	}
	if m.Main > Take {
		b = strconv.AppendUint(b, uint64(m.Arg), 10)
	}
	if gems != "discard" || m.Gems != ([Colors]int8{}) {
		member(gems)
		b = appendDeltas(b, &m.Gems)
	}
	if m.Noble != None {
		member("noble")
		b = strconv.AppendUint(b, uint64(m.Noble), 10)
	}
	if next == '{' {
		b = append(b, '{')
	}
	return append(b, '}')
}

// MarshalJSON returns the move's JSON form.
func (m Move) MarshalJSON() ([]byte, error) { return m.AppendJSON(nil), nil }

var errMove = errors.New("engine: not a move")

// UnmarshalJSON accepts exactly the moves the schema allows: known members, each once, in one of
// the six combinations, with values in range. Whether the move is legal is another question.
func (m *Move) UnmarshalJSON(text []byte) error {
	s := scan.New(text)
	parsed, ok := ScanMove(&s)
	if !ok || !s.End() {
		return errMove
	}
	*m = parsed
	return nil
}

// Members of a move, as bits.
const (
	memberTake = 1 << iota
	memberReserve
	memberReserveDeck
	memberBuy
	memberBuyReserved
	memberPay
	memberDiscard
	memberNoble
)

// ScanMove reads a move as UnmarshalJSON does from a message being scanned.
func ScanMove(s *scan.Scanner) (Move, bool) {
	m := Pass
	if !s.Take('{') {
		return m, false
	}
	seen := 0
	for first := true; ; {
		more, ok := s.More('}', &first)
		if !ok {
			return m, false
		}
		if !more {
			break
		}
		name, ok := s.Key()
		if !ok {
			return m, false
		}
		member := 0
		switch string(name) {
		case "take":
			member, m.Main = memberTake, Take
			ok = scanGems(s, &m.Gems, -7, 2)
		case "reserve":
			member, m.Main = memberReserve, Reserve
			m.Arg, ok = scanByte(s, 0, Slots-1)
		case "reserve_deck":
			member, m.Main = memberReserveDeck, ReserveDeck
			m.Arg, ok = scanByte(s, 1, Tiers)
		case "buy":
			member, m.Main = memberBuy, Buy
			m.Arg, ok = scanByte(s, 0, Slots-1)
		case "buy_reserved":
			member, m.Main = memberBuyReserved, BuyReserved
			m.Arg, ok = scanByte(s, 0, reserveLimit-1)
		case "pay":
			member = memberPay
			ok = scanGems(s, &m.Gems, 0, handLimit)
		case "discard":
			member = memberDiscard
			ok = scanGems(s, &m.Gems, 0, handLimit)
		case "noble":
			member = memberNoble
			m.Noble, ok = scanByte(s, 0, NobleCount-1)
		}
		if !ok || member == 0 || seen&member != 0 {
			return m, false
		}
		seen |= member
	}
	switch seen &^ memberNoble {
	case memberTake, memberReserve, memberReserveDeck,
		memberReserve | memberDiscard, memberReserveDeck | memberDiscard,
		memberBuy | memberPay, memberBuyReserved | memberPay, memberDiscard:
		return m, true
	case 0:
		return m, seen != 0
	}
	return m, false
}

func scanByte(s *scan.Scanner, low, high int64) (uint8, bool) {
	n, ok := s.Int()
	return uint8(n), ok && low <= n && n <= high
}

func scanGems(s *scan.Scanner, gems *[Colors]int8, low, high int64) bool {
	if !s.Take('[') {
		return false
	}
	for c := range gems {
		if c > 0 && !s.Take(',') {
			return false
		}
		n, ok := s.Int()
		if !ok || n < low || n > high {
			return false
		}
		gems[c] = int8(n)
	}
	return s.Take(']')
}
