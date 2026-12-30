package wire

import (
	"bufio"
	"encoding/hex"
	"io"
	"math/rand/v2"
	"strconv"

	"github.com/massun-onibakuchi/facetline/engine"
)

// WriteVectors plays random games and writes every request with the act that answered it, in both
// forms, one JSON object per line. An implementation of the protocol in another language checks its
// codecs against the pairs, and an engine its legal moves and, over the lines of a game, its
// transitions. The same arguments always give the same lines.
func WriteVectors(w io.Writer, seats, games int, seed uint64) error {
	out := bufio.NewWriter(w)
	var line, frame []byte
	for game := range games {
		rng := rand.New(rand.NewPCG(seed, uint64(game)))
		// Purchases are preferred so that games reach nobles, gold payments and the target.
		choose := func(legal []engine.Move) engine.Move {
			if last := legal[len(legal)-1]; last.Main >= engine.Buy && rng.IntN(2) == 0 {
				return last
			}
			return legal[rng.IntN(len(legal))]
		}
		control := engine.TimeControl{InitialMS: 120_000, IncrementMS: 3000}
		r, err := engine.NewReferee(engine.RulesetFor(seats), control, engine.Shuffle(seats, rng), choose)
		if err != nil {
			return err
		}
		told := make([]int, seats)
		for !r.Over() {
			seat, decision, _ := r.Asked()
			request := Position{
				GameID: int64(game + 1), Decision: decision, Kind: r.Phase(), Events: r.Events()[told[seat]:],
				ClocksMS: r.Remaining(0), TimeLeftMS: uint32(r.Left(0).Milliseconds()), Legal: r.Legal(),
			}
			r.Observe(seat, &request.Observation)
			told[seat] = len(r.Events())
			move := choose(r.Legal())
			line = append(line[:0], `{"request":`...)
			line = AppendPosition(line, JSON, &request)
			line = append(line, `,"request_hex":`...)
			frame = AppendPosition(frame[:0], Binary, &request)
			line = strconv.AppendQuote(line, hex.EncodeToString(frame))
			line = append(line, `,"act":`...)
			line = AppendAct(line, JSON, request.GameID, decision, move)
			line = append(line, `,"act_hex":`...)
			frame = AppendAct(frame[:0], Binary, request.GameID, decision, move)
			line = strconv.AppendQuote(line, hex.EncodeToString(frame))
			line = append(line, "}\n"...)
			if _, err := out.Write(line); err != nil {
				return err
			}
			r.Act(seat, decision, move, 0)
		}
	}
	return out.Flush()
}
