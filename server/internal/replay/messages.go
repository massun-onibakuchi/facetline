package replay

import (
	"encoding/json"
	"errors"
	"strconv"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

// Facts is what the arena adds to a record, as far as a replay needs it.
type Facts struct {
	GameID int64  `json:"game_id"`
	Mode   string `json:"mode"`
	Seats  []struct {
		Bot int64 `json:"bot"`
	} `json:"seats"`
}

// Messages returns what one seat was told about its game, a message per line: game_start, the request
// of each of its decisions, and eliminated or game_end. A bot that reads lines cannot tell them from a
// game that is being played. Names are not on record.
func Messages(record engine.Record, facts Facts, seat uint8) ([]byte, error) {
	var b []byte
	say := func(message []byte) { b = append(append(b, message...), '\n') }
	told, asked, gone := 0, int64(-1), false
	r, err := engine.Restore(record, nil, func(r *engine.Referee) {
		if len(r.Steps()) == 0 {
			opening := *r.Opening()
			opening.Viewer = seat
			say(wire.Encode(&wire.GameStart{
				Type: "game_start", GameID: facts.GameID, Mode: facts.Mode, Seat: seat, Seats: r.Rules().Seats, Ruleset: r.Rules().ID,
				TimeControl: r.Control(), Observation: &opening,
			}))
		}
		if gone {
			return
		}
		for _, e := range r.Eliminations() {
			if e.Seat == seat {
				gone = true
				say(wire.Encode(&wire.Eliminated{Type: "eliminated", GameID: facts.GameID, Seat: seat, Reason: e.Reason, Decision: e.Decision}))
				return
			}
		}
		if who, decision, ok := r.Asked(); ok && who == seat && int64(decision) != asked {
			p := wire.Position{
				GameID: facts.GameID, Decision: decision, Kind: r.Phase(), Events: r.Events()[told:], ClocksMS: r.Remaining(0),
				TimeLeftMS: uint32(r.Left(0).Milliseconds()), Legal: r.Legal(),
			}
			r.Observe(seat, &p.Observation)
			say(wire.AppendPosition(nil, wire.JSON, &p))
			told, asked = len(r.Events()), int64(decision)
		}
	})
	if err != nil {
		return nil, err
	}
	if !r.Over() {
		return nil, errors.New("replay: the record ends in the middle of the game")
	}
	if !gone {
		end := wire.GameEnd{Type: "game_end", GameID: facts.GameID, Result: json.RawMessage(engine.AppendResultJSON(nil, r.Result(), r.Eliminations()))}
		for i, s := range facts.Seats {
			end.Seats = append(end.Seats, wire.EndSeat{Seat: i, Bot: wire.EndBot{ID: s.Bot, Name: "bot " + strconv.FormatInt(s.Bot, 10)}})
		}
		say(wire.Encode(&end))
	}
	return b, nil
}
