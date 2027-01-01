package arena

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/replay"
	"github.com/massun-onibakuchi/facetline/server/internal/settings"
)

// Published is a rated game read back from its files.
type Published struct {
	Ladder string
	Seq    int64
	GameID int64

	facts   replay.Facts
	record  engine.Record
	referee *engine.Referee
	reports []byte
	notes   []replay.Report[json.RawMessage]
}

// Read checks a published record, and the reports that belong to it, if there are any.
func Read(record, reports []byte) (*Published, error) {
	var file struct{ Arena replay.Facts }
	if err := json.Unmarshal(record, &file); err != nil {
		return nil, err
	}
	p := &Published{facts: file.Arena, reports: reports, Ladder: file.Arena.Ladder, GameID: file.Arena.GameID}
	if p.facts.Seq == nil {
		return nil, errors.New("arena: not the record of a rated game")
	}
	p.Seq = *p.facts.Seq
	var err error
	if p.record, err = engine.ParseRecord(record); err != nil {
		return nil, err
	}
	if p.referee, err = engine.Restore(p.record, nil, nil); err != nil {
		return nil, err
	}
	if !p.referee.Over() || len(p.facts.Seats) != p.referee.Rules().Seats {
		return nil, errors.New("arena: the record is not complete")
	}
	if reports != nil {
		var file replay.Reports[json.RawMessage]
		if err := json.Unmarshal(reports, &file); err != nil {
			return nil, err
		}
		for _, note := range file.Reports {
			if int(note.Seat) >= len(p.facts.Seats) {
				return nil, fmt.Errorf("arena: report of seat %d", note.Seat)
			}
		}
		p.notes = file.Reports
	}
	return p, nil
}

// ErrForeign says that a published game cannot be stored in this database, however often it is tried.
var ErrForeign = errors.New("arena: the game does not fit this database")

// Import stores a published game in a database that has lost it: what a host finished in its last
// moments exists only as files. The games of a ladder have to come in the order of its log. It is the
// finish transaction once more, so that ratings go on as if nothing had happened.
func Import(ctx context.Context, db *pgxpool.Pool, p *Published) error {
	history, err := settings.LoadQuick(ctx, db)
	if err != nil {
		return err
	}
	f := &p.facts
	control := p.referee.Control()
	g := &game{
		opening: &opening{GameID: f.GameID, Ladder: f.Ladder, Mode: f.Mode, Ruleset: p.record.Ruleset, Control: control, StartedAt: f.StartedAt},
		reports: p.notes, refused: make([]int, len(f.Seats)), dropped: map[uint8]time.Time{},
	}
	for _, s := range f.Seats {
		g.opening.Seats = append(g.opening.Seats, sitter{Bot: s.Bot})
	}
	for _, e := range p.record.Eliminations {
		g.dropped[e.Seat] = f.FinishedAt // when exactly is not in the files
	}
	o := g.outcome(p.referee, p.reports)
	o.finishedAt = f.FinishedAt
	err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		ids := make([]int64, len(f.Seats))
		for i, s := range f.Seats {
			ids[i] = s.Bot
		}
		var strangers int
		err := tx.QueryRow(ctx, `
			SELECT count(*) FROM unnest($1::bigint[]) seat (bot) WHERE NOT EXISTS (SELECT FROM bots WHERE id = seat.bot AND ladder_id = $2)`, ids, f.Ladder).Scan(&strangers)
		if err != nil {
			return err
		}
		if strangers > 0 {
			return fmt.Errorf("%w: it knows nothing of %d of the bots", ErrForeign, strangers)
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO games (id, ladder_id, ruleset_id, mode, seats, initial_ms, increment_ms, started_at) OVERRIDING SYSTEM VALUE
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8) ON CONFLICT (id) DO NOTHING`,
			f.GameID, f.Ladder, p.record.Ruleset, f.Mode, len(f.Seats), control.InitialMS, control.IncrementMS, f.StartedAt)
		if err != nil {
			return err
		}
		var status string
		if err := tx.QueryRow(ctx, `SELECT status FROM games WHERE id = $1`, f.GameID).Scan(&status); err != nil {
			return err
		}
		if status == "finished" {
			return errFinished
		}
		// The game takes its old place in the log. A place before it that stays empty belonged to a game
		// nobody can restore.
		tag, err := tx.Exec(ctx, `UPDATE ladders SET next_seq = $2 WHERE id = $1 AND next_seq <= $2`, f.Ladder, p.Seq)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("%w: the ladder's log has gone on without it", ErrForeign)
		}
		return finishTx(ctx, tx, o, history.At(f.FinishedAt))
	})
	if errors.Is(err, errFinished) {
		return nil
	}
	return err
}
