package recovery_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/massun-onibakuchi/facetline/server/internal/arena"
	"github.com/massun-onibakuchi/facetline/server/internal/house"
	"github.com/massun-onibakuchi/facetline/server/internal/jobs"
	"github.com/massun-onibakuchi/facetline/server/internal/objects"
	"github.com/massun-onibakuchi/facetline/server/internal/pgtest"
	"github.com/massun-onibakuchi/facetline/server/internal/recovery"
	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

type shelf struct {
	mu   sync.Mutex
	kept map[string][]byte
}

func (s *shelf) Put(_ context.Context, key string, body []byte, _ objects.File) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.kept[key] = body
	return nil
}

func (s *shelf) Get(_ context.Context, key string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if body, ok := s.kept[key]; ok {
		return body, nil
	}
	return nil, objects.ErrNotFound
}

// shaky fails one request in a hundred, and answers it the next time.
type shaky struct {
	recovery.Store
	asked atomic.Int64
}

func (s *shaky) Get(ctx context.Context, key string) ([]byte, error) {
	if s.asked.Add(1)%100 == 1 {
		return nil, errors.New("500 Internal Server Error")
	}
	return s.Store.Get(ctx, key)
}

// Calibration games are played and published; then a database that has never heard of them, with the
// same bots, has to come to the same results and ratings from the files alone.
func TestImport(t *testing.T) {
	ctx := t.Context()
	first := pgtest.Open(t)
	owner, arenaDB, jobsDB := first.As(""), first.As("arena"), first.As("jobs")
	// Games start far faster than a small machine plays them: without a limit none would ever end.
	for key, value := range map[string]string{"calibration_per_day": "100000", "games_max": "8", "ready_check_ms": "1000"} {
		_, err := owner.Exec(ctx, `INSERT INTO settings_changes (key, value, announced_at, effective_at) VALUES ($1, $2, now() - interval '1 hour', now() - interval '1 hour')`, key, json.RawMessage(value))
		if err != nil {
			t.Fatal(err)
		}
	}
	public, private := &shelf{kept: map[string][]byte{}}, &shelf{kept: map[string][]byte{}}
	running, stop := context.WithCancel(ctx)
	var all sync.WaitGroup
	a, err := arena.New(running, arena.Config{DB: arenaDB, JournalDir: t.TempDir(), Registry: prometheus.NewRegistry()})
	if err != nil {
		t.Fatal(err)
	}
	all.Go(a.Run)
	entrance := httptest.NewServer(a.Handler(arena.Entrance{House: true}))
	defer entrance.Close()
	all.Go(func() {
		house.Run(running, "ws"+strings.TrimPrefix(entrance.URL, "http")+wire.Path, pgtest.HouseKey, 4)
	})
	published := `SELECT count(*) FROM games WHERE published_at IS NOT NULL`
	worker := jobs.New(jobs.Config{DB: jobsDB, Public: public, Private: private, HeavyWorkers: 1, Registry: prometheus.NewRegistry()})
	working, rest := context.WithCancel(ctx)
	worked := make(chan error, 1)
	go func() { worked <- worker.Run(working) }()
	wait := func(sql string, enough int) {
		for deadline := time.Now().Add(3 * time.Minute); count(t, owner, sql) < enough; time.Sleep(50 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatalf("%s: %d", sql, count(t, owner, sql))
			}
		}
	}
	// How fast games end depends on the machine. What follows needs a few, of 2p and of another ladder.
	wait(published, 6)
	wait(`SELECT count(DISTINCT ladder_id = '2p') FROM games WHERE published_at IS NOT NULL`, 2)
	stop()
	all.Wait()
	wait(published+` OR status <> 'finished'`, count(t, owner, `SELECT count(*) FROM games`))
	rest()
	if err := <-worked; err != nil {
		t.Fatal(err)
	}

	// The first run comes no further than one ladder, whose games have ids among those of the others.
	some := &shelf{kept: map[string][]byte{}}
	rows, err := owner.Query(ctx, `SELECT id FROM games WHERE ladder_id = '2p' AND published_at IS NOT NULL`)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		some.kept[objects.RecordKey(id)] = public.kept[objects.RecordKey(id)]
	}
	second := pgtest.Open(t).As("")
	before, err := recovery.Import(ctx, second, some, private)
	if err != nil {
		t.Fatal(err)
	}
	if len(before.Stored) != len(ids) {
		t.Fatalf("%d of %d games of one ladder stored", len(before.Stored), len(ids))
	}
	outcome, err := recovery.Import(ctx, second, &shaky{Store: public}, private)
	if err != nil {
		t.Fatal(err)
	}
	if played := count(t, owner, `SELECT count(*) FROM games WHERE status = 'finished'`); len(ids)+len(outcome.Stored) != played || len(outcome.Lost) > 0 {
		t.Errorf("%d of %d games stored, and lost %v", len(ids)+len(outcome.Stored), played, outcome.Lost)
	}
	for name, sql := range map[string]string{
		"games":   `SELECT id, ladder_id, mode::text, seq, started_at, finished_at, termination::text, decisions, turns, upset_p::text FROM games WHERE status = 'finished' ORDER BY id`,
		"seats":   `SELECT game_id, seat, bot_id, placement, prestige, purchased_cards, elimination_order, elimination_reason::text, used_ms FROM game_seats ORDER BY game_id, seat`,
		"ratings": `SELECT * FROM quick_ratings ORDER BY bot_id`,
		"log":     `SELECT * FROM quick_rating_log ORDER BY ladder_id, seq, seat`,
		"ladders": `SELECT id, next_seq FROM ladders ORDER BY id`,
	} {
		if before, after := dump(t, owner, sql), dump(t, second, sql); before != after {
			t.Errorf("the %s differ:\n%s\n%s", name, before, after)
		}
	}
	// Another run finds nothing to do, and no id comes up again.
	if outcome, err = recovery.Import(ctx, second, public, private); err != nil || len(outcome.Lost) > 0 {
		t.Errorf("the second run: %v %v", outcome, err)
	}
	if next, used := count(t, second, `SELECT nextval(pg_get_serial_sequence('games', 'id'))`), count(t, owner, `SELECT max(id) FROM games`); next <= used {
		t.Errorf("the next game would be number %d again", next)
	}
}

func count(t *testing.T, db *pgxpool.Pool, sql string) (n int) {
	t.Helper()
	if err := db.QueryRow(t.Context(), sql).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func dump(t *testing.T, db *pgxpool.Pool, sql string) string {
	t.Helper()
	rows, err := db.Query(t.Context(), `SELECT coalesce(string_agg(x::text, E'\n'), '') FROM (`+sql+`) x`)
	if err != nil {
		t.Fatal(err)
	}
	text, err := pgx.CollectExactlyOneRow(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return text
}
