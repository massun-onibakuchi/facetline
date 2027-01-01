// Package jobs is the process that works off everything no game waits for: publishing records,
// official ratings, recomputations, statistics, archives, notifications and expiry. What it writes can
// all be derived again from the result log and the records.
package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/massun-onibakuchi/facetline/server/internal/objects"
)

// Store is where files go. It is an objects.Bucket.
type Store interface {
	Put(ctx context.Context, key string, body []byte, f objects.File) error
	Get(ctx context.Context, key string) ([]byte, error)
}

// Config is what the process needs.
type Config struct {
	DB              *pgxpool.Pool
	Public, Private Store
	DataURL         string                                      // where Public can be read
	Purge           func(ctx context.Context, url string) error // removes a file from the CDN, or nil
	WebhookKey      *[32]byte                                   // opens the signing secrets of webhooks
	HeavyWorkers    int                                         // cores that rating runs may use
	Registry        prometheus.Registerer
}

// Worker runs jobs.
type Worker struct {
	Config
	db       *pgxpool.Pool
	done     *prometheus.CounterVec
	took     *prometheus.HistogramVec
	mismatch prometheus.Counter
}

// job is a claimed row.
type job struct {
	id        int64
	kind, key string
	payload   json.RawMessage
	requested time.Time
	started   time.Time // which claim of the row this is
	attempts  int
}

// kinds says how to do each kind of job. Heavy ones run one at a time.
func (w *Worker) kinds() (light, heavy map[string]func(context.Context, *job) error) {
	return map[string]func(context.Context, *job) error{
		"publish": w.publish, "notify": w.notify, "webhook": w.webhook,
	}, map[string]func(context.Context, *job) error{
		"redact":   w.redact, // two for the same game would undo each other
		"official": w.official, "recompute": w.recompute, "detect": w.detect, "style": w.style, "archive": w.archive,
		"conduct": w.conduct, "expire": w.expire,
	}
}

// schedule is a job that comes back.
type schedule struct {
	kind, key string
	every     time.Duration
}

func (s schedule) name() string { return s.kind + ":" + s.key }

var (
	globalSchedules = []schedule{{"conduct", "", 24 * time.Hour}, {"expire", "", 24 * time.Hour}}
	ladderSchedules = []schedule{{"official", "", time.Hour}, {"archive", "", time.Hour}}
)

func periodic(kind string) bool {
	matches := func(s schedule) bool { return s.kind == kind }
	return slices.ContainsFunc(globalSchedules, matches) || slices.ContainsFunc(ladderSchedules, matches)
}

// schedules lists the periodic jobs. Detection and style follow each official estimate.
func (w *Worker) schedules(ctx context.Context) ([]schedule, error) {
	rows, err := w.db.Query(ctx, `SELECT id FROM ladders ORDER BY id`)
	if err != nil {
		return nil, err
	}
	ladders, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	all := append(make([]schedule, 0, len(globalSchedules)+len(ladders)*len(ladderSchedules)), globalSchedules...)
	for _, l := range ladders {
		for _, s := range ladderSchedules {
			s.key = l
			all = append(all, s)
		}
	}
	return all, nil
}

const (
	lightWorkers = 8
	pollEvery    = 500 * time.Millisecond
)

// New prepares a worker.
func New(c Config) *Worker {
	w := &Worker{
		Config: c, db: c.DB,
		done:     prometheus.NewCounterVec(prometheus.CounterOpts{Name: "facetline_jobs_total", Help: "Finished attempts at jobs."}, []string{"kind", "result"}),
		took:     prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "facetline_job_seconds", Help: "Time taken by jobs.", Buckets: prometheus.ExponentialBuckets(0.005, 4, 10)}, []string{"kind"}),
		mismatch: prometheus.NewCounter(prometheus.CounterOpts{Name: "facetline_replay_failures_total", Help: "Records that did not replay to their result."}),
	}
	c.Registry.MustRegister(w.done, w.took, w.mismatch, backlog{w})
	return w
}

var errSecond = errors.New("jobs: another process runs the jobs already")

// Run works until ctx ends.
func (w *Worker) Run(ctx context.Context) error {
	lock, err := w.db.Acquire(ctx)
	if err != nil {
		return err
	}
	defer lock.Release()
	var alone bool
	if err := lock.QueryRow(ctx, `SELECT pg_try_advisory_lock(hashtext('facetline jobs'))`).Scan(&alone); err != nil {
		return err
	}
	if !alone {
		return errSecond
	}
	if _, err := w.db.Exec(ctx, `UPDATE jobs SET started_at = NULL WHERE started_at IS NOT NULL`); err != nil {
		return err
	}
	light, heavy := w.kinds()
	ctx, stop := context.WithCancel(ctx)
	var all sync.WaitGroup
	defer all.Wait()
	defer stop()
	for range lightWorkers {
		all.Go(func() { w.work(ctx, light) })
	}
	all.Go(func() { w.work(ctx, heavy) })
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	for {
		if err := w.plan(ctx); err != nil && ctx.Err() == nil {
			slog.Warn("schedules not checked", "error", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
		}
		// Whoever holds the lock may work. A lost connection has lost it.
		if err := lock.Ping(ctx); err != nil && ctx.Err() == nil {
			return fmt.Errorf("jobs: the lock is gone: %w", err)
		}
	}
}

// plan enqueues the periodic jobs that are due.
func (w *Worker) plan(ctx context.Context) error {
	all, err := w.schedules(ctx)
	if err != nil {
		return err
	}
	for _, s := range all {
		_, err := w.db.Exec(ctx, `
			INSERT INTO jobs (kind, key)
			SELECT $1, $2 WHERE NOT EXISTS (SELECT FROM schedules WHERE name = $3 AND succeeded_at > now() - $4::interval)
			ON CONFLICT DO NOTHING`, s.kind, s.key, s.name(), s.every)
		if err != nil {
			return err
		}
	}
	return nil
}

func (w *Worker) work(ctx context.Context, kinds map[string]func(context.Context, *job) error) {
	names := make([]string, 0, len(kinds))
	for name := range kinds {
		names = append(names, name)
	}
	for ctx.Err() == nil {
		j, err := w.claim(ctx, names)
		if err != nil || j == nil {
			if err != nil && ctx.Err() == nil {
				slog.Warn("no job claimed", "error", err)
			}
			select {
			case <-ctx.Done():
			case <-time.After(pollEvery):
			}
			continue
		}
		w.do(ctx, j, kinds[j.kind])
	}
}

const dueJob = `started_at IS NULL AND run_at <= now()`

func (w *Worker) claim(ctx context.Context, kinds []string) (*job, error) {
	var j job
	err := w.db.QueryRow(ctx, `
		UPDATE jobs SET started_at = now(), attempts = attempts + 1
		WHERE id = (SELECT id FROM jobs WHERE `+dueJob+` AND kind = ANY($1)
			ORDER BY run_at, id LIMIT 1 FOR UPDATE SKIP LOCKED)
		RETURNING id, kind, key, payload, requested_at, started_at, attempts`, kinds).
		Scan(&j.id, &j.kind, &j.key, &j.payload, &j.requested, &j.started, &j.attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &j, err
}

// errGiveUp marks a failure that trying again cannot mend.
var errGiveUp = errors.New("given up")

func (w *Worker) do(ctx context.Context, j *job, f func(context.Context, *job) error) {
	started := time.Now()
	err := func() (err error) {
		defer func() {
			if p := recover(); p != nil {
				err = fmt.Errorf("panic: %v", p)
			}
		}()
		return f(ctx, j)
	}()
	took := time.Since(started)
	w.took.WithLabelValues(j.kind).Observe(took.Seconds())
	if took > time.Second {
		slog.Info("job", "kind", j.kind, "key", j.key, "took", took.Round(time.Millisecond))
	}
	var settle func(context.Context) error
	switch {
	case err == nil:
		w.done.WithLabelValues(j.kind, "ok").Inc()
		settle = func(ctx context.Context) error {
			return pgx.BeginFunc(ctx, w.db, func(tx pgx.Tx) error {
				if periodic(j.kind) {
					_, err := tx.Exec(ctx, `
						INSERT INTO schedules (name, succeeded_at) VALUES ($1, $2)
						ON CONFLICT (name) DO UPDATE SET succeeded_at = excluded.succeeded_at`, schedule{kind: j.kind, key: j.key}.name(), started)
					if err != nil {
						return err
					}
				}
				tag, err := tx.Exec(ctx, `DELETE FROM jobs WHERE id = $1 AND started_at = $2 AND requested_at = $3`, j.id, j.started, j.requested)
				if err == nil && tag.RowsAffected() == 0 {
					_, err = tx.Exec(ctx, `UPDATE jobs SET started_at = NULL, attempts = 0, run_at = now() WHERE id = $1 AND started_at = $2`, j.id, j.started)
				}
				return err
			})
		}
	case errors.Is(err, errGiveUp):
		w.done.WithLabelValues(j.kind, "given_up").Inc()
		slog.Error("job given up", "kind", j.kind, "key", j.key, "error", err)
		settle = func(ctx context.Context) error {
			_, err := w.db.Exec(ctx, `DELETE FROM jobs WHERE id = $1 AND started_at = $2`, j.id, j.started)
			return err
		}
	default:
		w.done.WithLabelValues(j.kind, "failed").Inc()
		wait, reason := min(time.Hour, 5*time.Second<<min(j.attempts-1, 10)), err.Error()
		slog.Error("job failed", "kind", j.kind, "key", j.key, "attempt", j.attempts, "again_in", wait.String(), "error", err)
		settle = func(ctx context.Context) error {
			_, err := w.db.Exec(ctx, `UPDATE jobs SET started_at = NULL, run_at = now() + $2::interval, last_error = left($3, 1000) WHERE id = $1 AND started_at = $4`,
				j.id, wait, reason, j.started)
			return err
		}
	}
	// Nobody else takes a job that has been started, so its end has to be put down: once more while the
	// process is stopping, and otherwise until it works. The next process frees what is left.
	for wait := time.Second; ; wait = min(2*wait, time.Minute) {
		once, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		err := settle(once)
		cancel()
		if err == nil {
			return
		}
		slog.Error("the end of a job not put down", "kind", j.kind, "key", j.key, "error", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}
