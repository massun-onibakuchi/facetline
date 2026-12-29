package engine

// EventType says what an Event did.
type EventType uint8

const (
	EventTake EventType = iota + 1
	EventReserve
	EventBuy
	EventPass
	EventDiscard
	EventNoble
	EventRefill
	EventEliminated
)

// Source says where a bought or reserved card came from. It is the Detail of those events.
type Source uint8

const (
	FromMarket Source = iota + 1
	FromDeck
	FromReserve
)

// Reason says why a seat was eliminated. It is the Detail of EventEliminated.
type Reason uint8

const (
	Timeout Reason = iota + 1
	Disconnect
	Violation
	Disqualified
)

// Event flags.
const (
	FlagAuto     uint8 = 1 << iota // the seat was not asked: it had one legal move
	FlagStandin                    // the stand-in chose for an eliminated seat
	FlagDecision                   // Decision holds the number of the decision the event answers
)

// Event is one step of a game and the change it made. The layout is the binary form's 24 bytes.
// Fields an event does not use hold None (Seat, Slot, Card, Noble) or zero.
type Event struct {
	Type      EventType
	Seat      uint8
	Flags     uint8
	Tier      uint8
	Slot      uint8 // market slot, or the index of a bought reserved card
	Card      uint8
	Noble     uint8
	Detail    uint8        // Source or Reason
	Gems      [Colors]int8 // how the seat's tokens changed
	Turn      uint16
	Decision  uint32
	ElapsedMS uint32
}

// For returns the event as viewer may see it: a card reserved from a deck is known only to the
// seat that reserved it.
func (e Event) For(viewer uint8) Event {
	if e.Type == EventReserve && Source(e.Detail) == FromDeck && e.Seat != viewer {
		e.Card = None
	}
	return e
}
