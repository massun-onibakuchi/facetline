// Package recovery brings a database restored from a backup up to the games that were published after
// it (ARCHITECTURE.md, section 5.6).
package recovery

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"slices"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/massun-onibakuchi/facetline/server/internal/arena"
	"github.com/massun-onibakuchi/facetline/server/internal/objects"
)

// Store is where files are read from. It is an objects.Bucket.
type Store interface {
	Get(ctx context.Context, key string) ([]byte, error)
}

// Outcome is what an import did.
type Outcome struct {
	Stored []int64
	Lost   map[int64]error // published games the database cannot take, such as those of a bot it does not know
}

const (
	// ahead is how far an import moves the ids on, so that none comes up again: more than there are
	// games in the minutes a backup may lack.
	ahead = 2000
	// gap is how many ids without a file say that there are no more games. An import that was itself
	// lost with its database has left a hole of ahead ids.
	gap    = 2*ahead + 500
	atOnce = 64
)

// Import stores the published games that the database does not have, and sees to it that no game gets
// an id that has been used. The arena must not run yet. If it fails half way it can be run again.
func Import(ctx context.Context, db *pgxpool.Pool, public, private Store) (*Outcome, error) {
	rows, err := db.Query(ctx, `SELECT id FROM games WHERE status = 'live'`)
	if err != nil {
		return nil, err
	}
	live, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, err
	}
	var last int64
	if err := db.QueryRow(ctx, `SELECT coalesce(max(id), 0) FROM games`).Scan(&last); err != nil {
		return nil, err
	}
	s := &search{public: public, private: private}
	if err := s.read(ctx, live); err != nil {
		return nil, err
	}
	// The games of a ladder are stored in the order in which they ended, not that of their ids: a run
	// that broke off has left holes below the last one.
	rows, err = db.Query(ctx, `
		SELECT i FROM generate_series(greatest(1, $1::bigint - $2::bigint), $1::bigint) i WHERE NOT EXISTS (SELECT FROM games WHERE id = i)`, last, gap)
	if err != nil {
		return nil, err
	}
	holes, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, err
	}
	if err := s.read(ctx, holes); err != nil {
		return nil, err
	}
	for from := last + 1; from <= max(last, s.last)+gap; from += atOnce {
		ids := make([]int64, atOnce)
		for i := range ids {
			ids[i] = from + int64(i)
		}
		if err := s.read(ctx, ids); err != nil {
			return nil, err
		}
	}
	// In the order of each log, and across the ladders about in that of the ids, so that a run that
	// breaks off leaves no hole further back than the next one looks.
	slices.SortFunc(s.games, func(a, b *arena.Published) int {
		return cmp.Or(cmp.Compare(a.Ladder, b.Ladder), cmp.Compare(a.Seq, b.Seq))
	})
	reached, turn := map[string]int64{}, map[*arena.Published]int64{}
	for _, g := range s.games {
		reached[g.Ladder] = max(reached[g.Ladder], g.GameID)
		turn[g] = reached[g.Ladder]
	}
	slices.SortStableFunc(s.games, func(a, b *arena.Published) int { return cmp.Compare(turn[a], turn[b]) })
	o := &Outcome{Lost: map[int64]error{}}
	for _, g := range s.games {
		switch err := arena.Import(ctx, db, g); {
		case errors.Is(err, arena.ErrForeign):
			o.Lost[g.GameID] = err
			// Its place in the log is taken all the same: the file says so to everybody.
			if _, err := db.Exec(ctx, `UPDATE ladders SET next_seq = greatest(next_seq, $2::bigint + 1) WHERE id = $1`, g.Ladder, g.Seq); err != nil {
				return o, err
			}
		case err != nil:
			return o, err
		default:
			o.Stored = append(o.Stored, g.GameID)
		}
	}
	_, err = db.Exec(ctx, `
		SELECT setval(pg_get_serial_sequence('games', 'id'), greatest($1::bigint, (SELECT last_value FROM pg_sequences
			WHERE schemaname || '.' || sequencename = pg_get_serial_sequence('games', 'id'))))`, max(last, s.last)+ahead)
	return o, err
}

// search collects what the buckets hold.
type search struct {
	public, private Store
	mu              sync.Mutex
	games           []*arena.Published
	last            int64 // the greatest id with a file
}

// read looks for the files of some games.
func (s *search) read(ctx context.Context, ids []int64) error {
	turns := make(chan struct{}, atOnce)
	failed := make([]error, len(ids))
	var all sync.WaitGroup
	for i, id := range ids {
		turns <- struct{}{}
		all.Go(func() {
			defer func() { <-turns }()
			failed[i] = s.one(ctx, id)
		})
	}
	all.Wait()
	return errors.Join(failed...)
}

func (s *search) one(ctx context.Context, id int64) error {
	record, err := fetch(ctx, s.public, objects.RecordKey(id))
	if err != nil {
		return err
	}
	var game *arena.Published
	if record == nil {
		// The file of a practice game is of no use without its owner, but its id is taken.
		if practice, err := fetch(ctx, s.private, objects.Practice+objects.RecordKey(id)); practice == nil {
			return err
		}
	} else {
		reports, err := fetch(ctx, s.public, objects.ReportsKey(id))
		if err != nil {
			return err
		}
		if game, err = arena.Read(record, reports); err != nil {
			return err
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.last = max(s.last, id)
	if game != nil {
		s.games = append(s.games, game)
	}
	return nil
}

// tries is how often a file is asked for. An import makes thousands of requests, among which an object
// store may well fail a few.
const tries = 5

// fetch returns a file's text, or nil if there is none.
func fetch(ctx context.Context, from Store, key string) ([]byte, error) {
	data, err := from.Get(ctx, key)
	for i := 1; i < tries && err != nil && !errors.Is(err, objects.ErrNotFound); i++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(100 * time.Millisecond << i):
		}
		data, err = from.Get(ctx, key)
	}
	if errors.Is(err, objects.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	z, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return io.ReadAll(z)
}
