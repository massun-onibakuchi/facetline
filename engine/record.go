package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"
)

// Record is a game as its referee kept it. It replays without random numbers, and with nothing but
// the rules.
type Record struct {
	Ruleset      string
	Control      TimeControl
	Setup        Setup
	Decisions    []Decision
	Eliminations []Elimination
	Result       *Result // nil while the game goes on
}

// Record returns the game so far. It shares memory with the referee.
func (r *Referee) Record() Record {
	return Record{r.rules.ID, r.control, r.setup, r.decisions, r.eliminations, r.result}
}

var (
	errRuleset = errors.New("engine: unknown ruleset")
	errCatalog = errors.New("engine: record names another catalog")
	errReplay  = errors.New("engine: record does not replay")
)

// Restore replays a record and returns its referee, finished or waiting at the decision the record
// stops at. It accepts only what a referee can have written: legal moves in time by the seats asked,
// timeouts that had run out, and the very result the replay leads to. watch, if not nil, sees the
// referee at the opening, where it has no Steps, and after every change.
func Restore(record Record, standin func(legal []Move) Move, watch func(*Referee)) (*Referee, error) {
	rules, ok := LookupRuleset(record.Ruleset)
	if !ok {
		return nil, errRuleset
	}
	// The stand-in's recorded moves come up where it made them; past the end the live one takes over.
	next := 0
	var failed bool
	scripted := func(legal []Move) Move {
		if next < len(record.Decisions) {
			d := record.Decisions[next]
			next++
			if d.ElapsedMS == 0 && slices.Contains(legal, d.Move) {
				return d.Move
			}
			failed = true
		} else if standin != nil {
			return standin(legal)
		} else {
			failed = true
		}
		return legal[0]
	}
	r, err := NewReferee(rules, record.Control, record.Setup, scripted)
	if err != nil {
		return nil, err
	}
	visit := func() {
		if watch != nil {
			watch(r)
		}
	}
	visit()
	gone := record.Eliminations
	for {
		for len(gone) > 0 && gone[0].Decision == r.decision && !r.Over() {
			e := gone[0]
			gone = gone[1:]
			if int(e.Seat) >= rules.Seats || e.Reason < Timeout || e.Reason > Disqualified {
				return nil, errReplay
			}
			seat, _, _ := r.Asked()
			r.Spend(e.ElapsedMS)
			if expired := r.Left(0) == 0; e.Seat != seat && (e.ElapsedMS != 0 || e.Reason == Timeout) || e.Reason == Timeout && !expired {
				return nil, errReplay
			}
			if !r.Forfeit(e.Seat, e.Reason, 0) {
				return nil, errReplay
			}
			visit()
		}
		if r.Over() || failed || next >= len(record.Decisions) {
			break
		}
		if len(gone) > 0 && gone[0].Decision < r.decision {
			break
		}
		d := record.Decisions[next]
		next++
		r.Spend(d.ElapsedMS)
		if status, _ := r.Act(d.Seat, r.decision, d.Move, 0); status != Accepted {
			return nil, fmt.Errorf("%w: decision %d", errReplay, next-1)
		}
		visit()
	}
	if failed || next < len(record.Decisions) || len(gone) > 0 {
		return nil, errReplay
	}
	if record.Result != nil && (r.result == nil || !record.Result.equal(r.result)) {
		return nil, fmt.Errorf("%w: another result", errReplay)
	}
	r.standin = standin
	return r, nil
}

func (r *Result) equal(other *Result) bool {
	return r.Termination == other.Termination && slices.Equal(r.Placements, other.Placements) &&
		slices.Equal(r.Prestige, other.Prestige) && slices.Equal(r.Purchased, other.Purchased)
}

// counts is a list of small numbers that JSON shows as numbers, where a byte slice would become a
// string.
type counts []uint8

func (c counts) MarshalJSON() ([]byte, error) { return appendCounts(nil, c), nil }

func (c *counts) UnmarshalJSON(text []byte) error {
	var wide []uint16
	if err := json.Unmarshal(text, &wide); err != nil {
		return err
	}
	*c = make(counts, len(wide))
	for i, n := range wide {
		if n > 0xFF {
			return errors.New("engine: number out of range")
		}
		(*c)[i] = uint8(n)
	}
	return nil
}

// AppendResultJSON appends the protocol's form of the result, which repeats the eliminations.
func AppendResultJSON(b []byte, result *Result, eliminations []Elimination) []byte {
	b = append(b, `{"termination":"`...)
	b = append(b, result.Termination.String()...)
	b = append(b, `","placements":`...)
	b = appendCounts(b, result.Placements)
	b = append(b, `,"prestige":`...)
	b = appendCounts(b, result.Prestige)
	b = append(b, `,"purchased_cards":`...)
	b = appendCounts(b, result.Purchased)
	b = append(b, `,"eliminations":[`...)
	for i, e := range eliminations {
		if i > 0 {
			b = append(b, ',')
		}
		b = appendMember(b, `{"seat":`, uint64(e.Seat))
		b = append(b, `,"reason":"`...)
		b = append(b, e.Reason.String()...)
		b = appendMember(b, `","decision":`, uint64(e.Decision))
		b = append(b, '}')
	}
	return append(b, "]}"...)
}

// AppendJSON appends the record's JSON form. arena, if not empty, is the JSON object of facts the
// arena attaches to the record of a finished game.
func (r *Record) AppendJSON(b []byte, arena []byte) []byte {
	rules, _ := LookupRuleset(r.Ruleset)
	b = append(b, `{"record":"`+RecordContract+`","ruleset":"`...)
	b = append(b, r.Ruleset...)
	b = append(b, `","catalog_sha256":"`...)
	b = append(b, CatalogSHA256...)
	b = appendMember(b, `","seats":`, uint64(rules.Seats))
	b = appendMember(b, `,"turn_cap":`, uint64(rules.TurnCap))
	b = appendMember(b, `,"time_control":{"initial_ms":`, uint64(r.Control.InitialMS))
	b = appendMember(b, `,"increment_ms":`, uint64(r.Control.IncrementMS))
	b = append(b, `},"setup":`...)
	b = r.Setup.AppendJSON(b)
	b = append(b, `,"decisions":[`...)
	for i, d := range r.Decisions {
		if i > 0 {
			b = append(b, ',')
		}
		b = appendMember(b, `{"seat":`, uint64(d.Seat))
		b = append(b, `,"move":`...)
		b = d.Move.AppendJSON(b)
		b = appendMember(b, `,"elapsed_ms":`, uint64(d.ElapsedMS))
		b = append(b, '}')
	}
	b = append(b, `],"eliminations":[`...)
	for i, e := range r.Eliminations {
		if i > 0 {
			b = append(b, ',')
		}
		b = appendMember(b, `{"seat":`, uint64(e.Seat))
		b = append(b, `,"reason":"`...)
		b = append(b, e.Reason.String()...)
		b = appendMember(b, `","decision":`, uint64(e.Decision))
		b = appendMember(b, `,"elapsed_ms":`, uint64(e.ElapsedMS))
		b = append(b, '}')
	}
	b = append(b, ']')
	if r.Result != nil {
		b = append(b, `,"result":`...)
		b = AppendResultJSON(b, r.Result, r.Eliminations)
	}
	if len(arena) > 0 {
		b = append(b, `,"arena":`...)
		b = append(b, arena...)
	}
	return append(b, '}')
}

// AppendJSON appends the setup as a record holds it.
func (s *Setup) AppendJSON(b []byte) []byte {
	b = append(b, `{"decks":[`...)
	for t, deck := range s.Decks {
		if t > 0 {
			b = append(b, ',')
		}
		b = appendCounts(b, deck)
	}
	b = append(b, `],"nobles":`...)
	b = appendCounts(b, s.Nobles)
	return append(b, '}')
}

// UnmarshalJSON reads what AppendJSON wrote. NewState checks that it is a shuffle.
func (s *Setup) UnmarshalJSON(text []byte) error {
	var raw struct {
		Decks  [Tiers]counts `json:"decks"`
		Nobles counts        `json:"nobles"`
	}
	if err := json.Unmarshal(text, &raw); err != nil {
		return err
	}
	for t, deck := range raw.Decks {
		s.Decks[t] = deck
	}
	s.Nobles = raw.Nobles
	return nil
}

// ParseRecord reads the JSON form. Restore decides whether it is a game.
func ParseRecord(text []byte) (Record, error) {
	var raw struct {
		Record       string        `json:"record"`
		Ruleset      string        `json:"ruleset"`
		Catalog      string        `json:"catalog_sha256"`
		Control      TimeControl   `json:"time_control"`
		Setup        Setup         `json:"setup"`
		Decisions    []Decision    `json:"decisions"`
		Eliminations []Elimination `json:"eliminations"`
		Result       *struct {
			Termination Termination `json:"termination"`
			Placements  counts      `json:"placements"`
			Prestige    counts      `json:"prestige"`
			Purchased   counts      `json:"purchased_cards"`
		} `json:"result"`
	}
	if err := json.Unmarshal(text, &raw); err != nil {
		return Record{}, err
	}
	if raw.Record != RecordContract {
		return Record{}, errors.New("engine: not a " + RecordContract + " record: " + strconv.Quote(raw.Record))
	}
	if raw.Catalog != CatalogSHA256 {
		return Record{}, errCatalog
	}
	record := Record{raw.Ruleset, raw.Control, raw.Setup, raw.Decisions, raw.Eliminations, nil}
	if raw.Result != nil {
		record.Result = &Result{raw.Result.Termination, raw.Result.Placements, raw.Result.Prestige, raw.Result.Purchased}
	}
	return record, nil
}

// Charged returns the sum of all time charged in the game.
func (r *Record) Charged() time.Duration {
	var ms uint64
	for _, d := range r.Decisions {
		ms += uint64(d.ElapsedMS)
	}
	for _, e := range r.Eliminations {
		ms += uint64(e.ElapsedMS)
	}
	return time.Duration(ms) * time.Millisecond
}
