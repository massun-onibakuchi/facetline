// Package recovery brings a database restored from a backup up to the games that were published after
// it (docs/specs/infrastructure.md).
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

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/massun-onibakuchi/gemgate/server/internal/arena"
	"github.com/massun-onibakuchi/gemgate/server/internal/objects"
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
	// gap is how many ids without a file say that there are no more games: more than are ever in
	// progress at once.
	gap    = 2000
	atOnce = 64
)

// Import stores the published games that the database does not have, and sees to it that no game gets
// an id that has been used. The arena must not run yet.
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
	for from := last + 1; from <= max(last, s.last)+gap; from += atOnce {
		ids := make([]int64, atOnce)
		for i := range ids {
			ids[i] = from + int64(i)
		}
		if err := s.read(ctx, ids); err != nil {
			return nil, err
		}
	}
	slices.SortFunc(s.games, func(a, b *arena.Published) int {
		return cmp.Or(cmp.Compare(a.Ladder, b.Ladder), cmp.Compare(a.Seq, b.Seq))
	})
	o := &Outcome{Lost: map[int64]error{}}
	for _, g := range s.games {
		if err := arena.Import(ctx, db, g); err != nil {
			if ctx.Err() != nil {
				return o, err
			}
			o.Lost[g.GameID] = err
			continue
		}
		o.Stored = append(o.Stored, g.GameID)
	}
	_, err = db.Exec(ctx, `SELECT setval(pg_get_serial_sequence('games', 'id'), $1)`, max(last, s.last)+gap)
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

// fetch returns a file's text, or nil if there is none.
func fetch(ctx context.Context, from Store, key string) ([]byte, error) {
	data, err := from.Get(ctx, key)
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
