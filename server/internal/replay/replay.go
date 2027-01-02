// Package replay turns refereed games into what a viewer draws: public steps, each with the position
// after it, as the live stream sends them and as the replay bundle of a finished game holds them.
package replay

import (
	"errors"
	"strconv"
	"time"

	"github.com/massun-onibakuchi/facetline/engine"
)

// Format names the replay bundle's form.
const Format = "facetline-replay-v1"

// AppendPosition appends a PublicPosition of api/openapi.yaml.
func AppendPosition(b []byte, p *engine.Position, asOf time.Time) []byte {
	b = append(b, '{')
	b = appendPosition(b, p, asOf)
	return append(b, '}')
}

func appendPosition(b []byte, p *engine.Position, asOf time.Time) []byte {
	b = append(b, `"rev":`...)
	b = strconv.AppendUint(b, uint64(p.Rev), 10)
	b = append(b, `,"open_decision":`...)
	b = appendOptional(b, p.Asking, uint64(p.Decision))
	b = append(b, `,"observation":`...)
	b = p.Observation.AppendJSON(b)
	b = append(b, `,"clocks":`...)
	b = AppendClocks(b, p, asOf)
	return b
}

// AppendClocks appends a Clocks of api/openapi.yaml.
func AppendClocks(b []byte, p *engine.Position, asOf time.Time) []byte {
	b = append(b, `{"remaining_ms":[`...)
	for seat := range p.Observation.Seats {
		if seat > 0 {
			b = append(b, ',')
		}
		b = strconv.AppendUint(b, uint64(p.RemainingMS[seat]), 10)
	}
	b = append(b, `],"running":`...)
	b = appendOptional(b, p.Running != engine.None, uint64(p.Running))
	b = append(b, `,"as_of":"`...)
	b = asOf.UTC().AppendFormat(b, "2006-01-02T15:04:05.000Z07:00")
	return append(b, `"}`...)
}

// AppendStep appends a Step of api/openapi.yaml.
func AppendStep(b []byte, s *engine.Step, asOf time.Time) []byte {
	b = append(b, '{')
	b = appendPosition(b, &s.Position, asOf)
	b = append(b, `,"seat":`...)
	b = strconv.AppendUint(b, uint64(s.Seat), 10)
	b = append(b, `,"decision":`...)
	b = appendOptional(b, s.Decided, uint64(s.Decision))
	b = append(b, `,"standin":`...)
	b = strconv.AppendBool(b, s.Standin)
	b = append(b, `,"elapsed_ms":`...)
	b = strconv.AppendUint(b, uint64(s.ElapsedMS), 10)
	b = append(b, `,"events":`...)
	b = AppendEvents(b, s.Events, engine.None)
	return append(b, '}')
}

// AppendEvents appends events as viewer may see them.
func AppendEvents(b []byte, events []engine.Event, viewer uint8) []byte {
	b = append(b, '[')
	for i, e := range events {
		if i > 0 {
			b = append(b, ',')
		}
		shown := e.For(viewer)
		b = shown.AppendJSON(b)
	}
	return append(b, ']')
}

func appendOptional(b []byte, present bool, value uint64) []byte {
	if !present {
		return append(b, "null"...)
	}
	return strconv.AppendUint(b, value, 10)
}

// concealment is a card reserved from a deck and the steps between which only its owner knew it.
type concealment struct {
	seat, card uint8
	from, to   uint32 // to is 0 if the card was never bought
}

var errUnfinished = errors.New("replay: the record ends in the middle of the game")

// Bundle replays a finished game's record and returns its referee and its replay bundle. A record
// that does not replay to its own result has no bundle. watch, if not nil, sees the steps as well.
func Bundle(record engine.Record, gameID int64, startedAt time.Time, watch func([]engine.Step)) (*engine.Referee, []byte, error) {
	b := append([]byte(nil), `{"format":"`+Format+`","game_id":`...)
	b = strconv.AppendInt(b, gameID, 10)
	b = append(b, `,"ruleset":"`...)
	b = append(b, record.Ruleset...)
	b = append(b, `","catalog_sha256":"`+engine.CatalogSHA256+`","initial":`...)

	// Time in a bundle is the time charged since the start: nothing else is on record.
	asOf := startedAt
	var hidden []concealment
	r, err := engine.Restore(record, nil, func(r *engine.Referee) {
		steps := r.Steps()
		if watch != nil {
			watch(steps)
		}
		if len(steps) == 0 {
			opening := r.Position(0)
			b = AppendPosition(b, &opening, startedAt)
			b = append(b, `,"steps":[`...)
		}
		for i := range steps {
			step := &steps[i]
			asOf = asOf.Add(time.Duration(step.ElapsedMS) * time.Millisecond)
			for _, e := range step.Events {
				switch {
				case e.Type == engine.EventReserve && engine.Source(e.Detail) == engine.FromDeck:
					hidden = append(hidden, concealment{seat: e.Seat, card: e.Card, from: step.Position.Rev})
				case e.Type == engine.EventBuy && engine.Source(e.Detail) == engine.FromReserve:
					for j := range hidden {
						if hidden[j].card == e.Card {
							hidden[j].to = step.Position.Rev
						}
					}
				}
			}
			if step.Position.Rev > 1 {
				b = append(b, ',')
			}
			b = AppendStep(b, step, asOf)
		}
	})
	if err != nil {
		return nil, nil, err
	}
	if !r.Over() {
		return nil, nil, errUnfinished
	}
	b = append(b, `],"concealed":[`...)
	for i, h := range hidden {
		if i > 0 {
			b = append(b, ',')
		}
		b = append(b, `{"seat":`...)
		b = strconv.AppendUint(b, uint64(h.seat), 10)
		b = append(b, `,"card":`...)
		b = strconv.AppendUint(b, uint64(h.card), 10)
		b = append(b, `,"from_rev":`...)
		b = strconv.AppendUint(b, uint64(h.from), 10)
		b = append(b, `,"to_rev":`...)
		b = appendOptional(b, h.to != 0, uint64(h.to))
		b = append(b, '}')
	}
	b = append(b, `],"result":`...)
	b = engine.AppendResultJSON(b, r.Result(), r.Eliminations())
	return r, append(b, '}'), nil
}
