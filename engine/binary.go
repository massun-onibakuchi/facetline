package engine

import (
	"encoding/binary"
	"errors"
)

// The binary forms are those of api/bot-wire.layout.yaml. Struct fields stand in wire order, so a
// form is the struct's bytes in little-endian order with zero padding.

// Sizes of the binary forms.
const (
	ObservationSize = 184
	EventSize       = 24
	MoveSize        = 16
	playerSize      = 36
)

var errBinary = errors.New("engine: malformed binary form")

func flag(set bool) uint8 {
	if set {
		return 1
	}
	return 0
}

// AppendBinary appends the observation's binary form.
func (o *Observation) AppendBinary(b []byte) []byte {
	b = append(b, o.Seats, o.Viewer, o.ToMove, uint8(o.Pending))
	b = binary.LittleEndian.AppendUint16(b, o.Turn)
	b = binary.LittleEndian.AppendUint16(b, o.TurnCap)
	b = append(b, flag(o.FinalRound), 0, 0, 0)
	b = append(b, o.Bank[:]...)
	b = append(b, o.Decks[:]...)
	b = append(b, o.Nobles[:]...)
	b = append(b, o.Market[:]...)
	b = append(b, 0, 0)
	for i := range o.Players {
		p := &o.Players[i]
		b = append(b, p.Tokens[:]...)
		b = append(b, p.Bonuses[:]...)
		b = append(b, p.Prestige, flag(p.Eliminated))
		b = append(b, p.ReservedTier[:]...)
		b = append(b, p.ReservedCard[:]...)
		b = append(b, 0)
		b = binary.LittleEndian.AppendUint16(b, p.Nobles)
		b = append(b, 0, 0)
		b = append(b, p.Cards[:]...)
	}
	return b
}

// UnmarshalBinary reads an observation sent by a referee. It checks what the rules index by, so that
// Legal and World are safe on the result.
func (o *Observation) UnmarshalBinary(b []byte) error {
	if len(b) != ObservationSize {
		return errBinary
	}
	*o = Observation{
		Seats: b[0], Viewer: b[1], ToMove: b[2], Pending: Phase(b[3]),
		Turn: binary.LittleEndian.Uint16(b[4:]), TurnCap: binary.LittleEndian.Uint16(b[6:]), FinalRound: b[8] != 0,
		Bank: [Colors]uint8(b[12:]), Decks: [Tiers]uint8(b[18:]), Nobles: [MaxSeats + 1]uint8(b[21:]), Market: [Slots]uint8(b[26:]),
	}
	valid := 2 <= o.Seats && o.Seats <= MaxSeats && o.Pending <= PhaseCleanup &&
		(o.ToMove < o.Seats || o.ToMove == None && o.Pending == PhaseOver)
	for _, noble := range o.Nobles {
		valid = valid && (noble < NobleCount || noble == None)
	}
	for _, card := range o.Market {
		valid = valid && (card < CardCount || card == None)
	}
	for i := range o.Players {
		q := b[40+i*playerSize:]
		p := &o.Players[i]
		*p = Player{
			Tokens: [Colors]uint8(q), Bonuses: [Gems]uint8(q[6:]), Prestige: q[11], Eliminated: q[12] != 0,
			ReservedTier: [reserveLimit]uint8(q[13:]), ReservedCard: [reserveLimit]uint8(q[16:]),
			Nobles: binary.LittleEndian.Uint16(q[20:]), Cards: [12]uint8(q[24:]),
		}
		for j, card := range p.ReservedCard {
			valid = valid && (card < CardCount || card == None) && p.ReservedTier[j] <= Tiers
		}
	}
	if !valid {
		return errBinary
	}
	return nil
}

// AppendBinary appends the event's binary form.
func (e *Event) AppendBinary(b []byte) []byte {
	b = append(b, uint8(e.Type), e.Seat, e.Flags, e.Tier, e.Slot, e.Card, e.Noble, e.Detail)
	for _, n := range e.Gems {
		b = append(b, uint8(n))
	}
	b = binary.LittleEndian.AppendUint16(b, e.Turn)
	b = binary.LittleEndian.AppendUint32(b, e.Decision)
	return binary.LittleEndian.AppendUint32(b, e.ElapsedMS)
}

// UnmarshalBinary reads an event sent by a referee.
func (e *Event) UnmarshalBinary(b []byte) error {
	if len(b) != EventSize || b[0] < uint8(EventTake) || b[0] > uint8(EventEliminated) {
		return errBinary
	}
	*e = Event{
		Type: EventType(b[0]), Seat: b[1], Flags: b[2], Tier: b[3], Slot: b[4], Card: b[5], Noble: b[6], Detail: b[7],
		Turn: binary.LittleEndian.Uint16(b[14:]), Decision: binary.LittleEndian.Uint32(b[16:]), ElapsedMS: binary.LittleEndian.Uint32(b[20:]),
	}
	for c := range e.Gems {
		e.Gems[c] = int8(b[8+c])
	}
	return nil
}

// AppendBinary appends the move's binary form.
func (m Move) AppendBinary(b []byte) []byte {
	return append(b, uint8(m.Main), m.Arg, m.Noble, 0,
		uint8(m.Gems[0]), uint8(m.Gems[1]), uint8(m.Gems[2]), uint8(m.Gems[3]), uint8(m.Gems[4]), uint8(m.Gems[5]),
		0, 0, 0, 0, 0, 0)
}

// UnmarshalBinary accepts exactly the byte strings of moves the JSON form can express: zero padding,
// and None or zeros in the fields the move does not use.
func (m *Move) UnmarshalBinary(b []byte) error {
	if len(b) != MoveSize || b[3] != 0 || [6]byte(b[10:]) != ([6]byte{}) {
		return errBinary
	}
	parsed := Move{Main: Main(b[0]), Arg: b[1], Noble: b[2]}
	low, high := int8(0), int8(handLimit)
	valid := parsed.Noble < NobleCount || parsed.Noble == None
	switch parsed.Main {
	case MainNone:
		valid = valid && parsed.Arg == None
	case Take:
		valid = valid && parsed.Arg == None
		low, high = -7, 2
	case Reserve, Buy:
		valid = valid && parsed.Arg < Slots
	case ReserveDeck:
		valid = valid && 1 <= parsed.Arg && parsed.Arg <= Tiers
	case BuyReserved:
		valid = valid && parsed.Arg < reserveLimit
	default:
		valid = false
	}
	for c := range parsed.Gems {
		n := int8(b[4+c])
		parsed.Gems[c] = n
		valid = valid && low <= n && n <= high
	}
	if !valid || parsed == Pass {
		return errBinary
	}
	*m = parsed
	return nil
}
