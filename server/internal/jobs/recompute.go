package jobs

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/massun-onibakuchi/facetline/server/internal/rating"
	"github.com/massun-onibakuchi/facetline/server/internal/settings"
)

const (
	// rowsAtOnce is how many rows of the rating log one transaction rewrites. The job rests as long as
	// it took after each, so that it never takes more than half of the disk.
	rowsAtOnce = 10_000
	// lockedGames is how many new games may be left to rate while the ladder is locked, and lockedFor
	// how long a statement may take there: a finishing game waits for all of it.
	lockedGames = 200
	lockedFor   = 200 * time.Millisecond
	// lockings is how often the lock is tried before the job starts over later.
	lockings = 5
)

// errBehind says that too many games have finished to rate them under the lock.
var errBehind = errors.New("jobs: too many new games to rate under the lock")

// standing is a bot's quick rating while the log is read again.
type standing struct {
	rating.Quick
	games, eliminations int
	lastSeq             int64
}

// recompute reads a ladder's result log again from the first game whose membership in the input
// changed, and replaces the quick ratings from there on. Games go on finishing meanwhile: only the
// last few are rated under the lock that the arena's finishing transactions take.
func (w *Worker) recompute(ctx context.Context, j *job) error {
	for {
		rows, err := w.db.Query(ctx, `SELECT id, from_seq FROM rating_recomputations WHERE ladder_id = $1 AND finished_at IS NULL`, j.key)
		if err != nil {
			return err
		}
		var ids []int64
		var id, seq, from int64
		if _, err = pgx.ForEachRow(rows, []any{&id, &seq}, func() error {
			if ids = append(ids, id); from == 0 || seq < from {
				from = seq
			}
			return nil
		}); err != nil || len(ids) == 0 {
			return err
		}
		if done, err := w.replayLog(ctx, j.key, ids, from); done || err != nil {
			return err
		}
	}
}

// replayLog does the recomputations given by their ids at once. It returns false if another one came
// up meanwhile.
func (w *Worker) replayLog(ctx context.Context, ladder string, ids []int64, from int64) (done bool, err error) {
	quick, err := settings.LoadQuick(ctx, w.db)
	if err != nil {
		return false, err
	}
	at, err := w.standings(ctx, ladder, from)
	if err != nil {
		return false, err
	}
	next, replayed := from, 0
	for try := 1; ; try++ {
		var games int
		if next, games, err = w.catchUp(ctx, ladder, next, quick, at); err != nil {
			return false, err
		}
		replayed += games
		done, err = w.settle(ctx, ladder, ids, next, replayed, quick, at)
		var refused *pgconn.PgError
		const canceled = "57014"
		if slow := errors.As(err, &refused) && refused.Code == canceled; try == lockings || !slow && !errors.Is(err, errBehind) {
			return done, err
		}
		slog.Warn("ladder not locked any longer: the recomputation catches up first", "ladder", ladder, "try", try, "error", err)
		if err := rest(ctx, time.Duration(try)*lockedFor); err != nil {
			return false, err
		}
	}
}

func rest(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

// catchUp rates the log from next on, without a lock, until few games are left. It returns where to go
// on and how many games it rated.
func (w *Worker) catchUp(ctx context.Context, ladder string, next int64, quick settings.QuickHistory, at map[int64]*standing) (_ int64, rated int, err error) {
	for {
		started := time.Now()
		var games int
		err := pgx.BeginFunc(ctx, w.db, func(tx pgx.Tx) (err error) {
			next, games, err = rate(ctx, tx, ladder, next, rowsAtOnce/4, quick, at)
			return err
		})
		if err != nil {
			return next, rated, err
		}
		if rated += games; games <= lockedGames {
			return next, rated, nil
		}
		if err := rest(ctx, time.Since(started)); err != nil {
			return next, rated, err
		}
	}
}

// settle locks the ladder, rates the games that are left and puts the new ratings in force. If that
// takes too long nothing has changed, at included. It returns false if another recomputation came up.
func (w *Worker) settle(ctx context.Context, ladder string, ids []int64, next int64, replayed int, quick settings.QuickHistory, at map[int64]*standing) (done bool, err error) {
	trial := make(map[int64]*standing, len(at))
	for id, s := range at {
		trial[id] = new(*s)
	}
	err = pgx.BeginFunc(ctx, w.db, func(tx pgx.Tx) error {
		// From here on no game of the ladder can finish.
		if _, err := tx.Exec(ctx, `SELECT FROM ladders WHERE id = $1 FOR UPDATE`, ladder); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT set_config('statement_timeout', $1, true)`, strconv.FormatInt(lockedFor.Milliseconds(), 10)); err != nil {
			return err
		}
		var others int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM rating_recomputations WHERE ladder_id = $1 AND finished_at IS NULL AND id <> ALL($2)`, ladder, ids).Scan(&others); err != nil {
			return err
		}
		if others > 0 {
			return nil
		}
		_, games, err := rate(ctx, tx, ladder, next, lockedGames+1, quick, trial)
		if err != nil {
			return err
		}
		if games > lockedGames {
			return errBehind
		}
		if err := putStandings(ctx, tx, quick.At(time.Now()), trial); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE rating_recomputations SET games_replayed = $2, finished_at = now() WHERE id = ANY($1)`, ids, replayed+games)
		done = err == nil
		return err
	})
	return done && err == nil, err
}

// standings returns every bot's quick rating as it was before a game of the log. A bot that had not
// played by then has none, which its lastSeq of 0 tells.
func (w *Worker) standings(ctx context.Context, ladder string, before int64) (map[int64]*standing, error) {
	rows, err := w.db.Query(ctx, `
		SELECT b.id, last.mu_after, last.sigma_after, last.seq, last.finished_at, coalesce(last.games, 0), coalesce(last.eliminations, 0)
		FROM bots b
		LEFT JOIN LATERAL (
			SELECT q.*, g.finished_at FROM quick_rating_log q JOIN games g ON g.ladder_id = q.ladder_id AND g.seq = q.seq
			WHERE q.bot_id = b.id AND q.seq < $2 ORDER BY q.seq DESC LIMIT 1) last ON true
		WHERE b.ladder_id = $1`, ladder, before)
	if err != nil {
		return nil, err
	}
	all := map[int64]*standing{}
	var id int64
	var mu, sigma *float64
	var seq *int64
	var last *time.Time
	var games, eliminations int
	_, err = pgx.ForEachRow(rows, []any{&id, &mu, &sigma, &seq, &last, &games, &eliminations}, func() error {
		s := &standing{games: games, eliminations: eliminations}
		if mu != nil {
			s.Quick, s.lastSeq = rating.Quick{Mu: *mu, Sigma: *sigma, LastGame: *last}, *seq
		}
		all[id] = s
		return nil
	})
	return all, err
}

// rate reads up to limit games of the log from next on, rates them, and rewrites their rows. It
// returns where to go on and how many games it read.
func rate(ctx context.Context, tx pgx.Tx, ladder string, next int64, limit int, quick settings.QuickHistory, at map[int64]*standing) (int64, int, error) {
	rows, err := tx.Query(ctx, `
		SELECT g.seq, g.quick_excluded, g.finished_at, array_agg(s.bot_id ORDER BY s.seat), array_agg(s.placement ORDER BY s.seat),
			array_agg(s.elimination_order > 0 ORDER BY s.seat),
			array_agg(b.kind = 'house' ORDER BY s.seat), l.anchor_bot_id
		FROM (SELECT * FROM games WHERE ladder_id = $1 AND seq >= $2 ORDER BY seq LIMIT $3) g JOIN game_seats s ON s.game_id = g.id
			JOIN bots b ON b.id = s.bot_id JOIN ladders l ON l.id = b.ladder_id
		GROUP BY g.id, g.seq, g.quick_excluded, g.finished_at, l.anchor_bot_id ORDER BY g.seq`, ladder, next, limit)
	if err != nil {
		return next, 0, err
	}
	first, games := next, 0
	var seq int64
	var excluded bool
	var ended time.Time
	var ids []int64
	var places []int16
	var out []bool
	var house []bool
	var anchor *int64
	var fresh [][]any
	_, err = pgx.ForEachRow(rows, []any{&seq, &excluded, &ended, &ids, &places, &out, &house, &anchor}, func() error {
		games++
		next = seq + 1
		if excluded {
			return nil
		}
		constants := quick.At(ended)
		seats, placements := make([]rating.Seat, len(ids)), make([]uint8, len(ids))
		for i, id := range ids {
			class := rating.ClassOf(house[i], anchor != nil && id == *anchor)
			s := at[id]
			if s == nil { // registered since the job began
				s = &standing{}
				at[id] = s
			}
			if s.lastSeq == 0 {
				s.Quick = constants.Start(class)
			}
			seats[i] = rating.Seat{ID: id, Class: class, Before: s.Quick}
			placements[i] = uint8(places[i])
		}
		for i, after := range constants.After(seats, placements, ended) {
			before, s := seats[i].Before, at[ids[i]]
			s.Quick = after
			if s.lastSeq != seq {
				s.games++
				s.lastSeq = seq
				if out[i] {
					s.eliminations++
				}
			}
			fresh = append(fresh, []any{ladder, seq, int16(i), ids[i], before.Mu, before.Sigma, after.Mu, after.Sigma, s.games, s.eliminations})
		}
		return nil
	})
	if err != nil || games == 0 {
		return next, games, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM quick_rating_log WHERE ladder_id = $1 AND seq >= $2 AND seq < $3`, ladder, first, next); err != nil {
		return next, games, err
	}
	_, err = tx.CopyFrom(ctx, pgx.Identifier{"quick_rating_log"},
		[]string{"ladder_id", "seq", "seat", "bot_id", "mu_before", "sigma_before", "mu_after", "sigma_after", "games", "eliminations"}, pgx.CopyFromRows(fresh))
	return next, games, err
}

// putStandings replaces the current quick ratings of a ladder where they differ.
func putStandings(ctx context.Context, tx pgx.Tx, quick *rating.QuickConstants, at map[int64]*standing) error {
	var without, bots, seqs []int64
	var mus, sigmas []float64
	var provisional []bool
	var games, eliminations []int
	var last []time.Time
	for _, id := range slices.Sorted(maps.Keys(at)) {
		s := at[id]
		if s.lastSeq == 0 {
			without = append(without, id)
			continue
		}
		bots, seqs, last = append(bots, id), append(seqs, s.lastSeq), append(last, s.LastGame)
		mus, sigmas, provisional = append(mus, s.Mu), append(sigmas, s.Sigma), append(provisional, s.Sigma > quick.Provisional)
		games, eliminations = append(games, s.games), append(eliminations, s.eliminations)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM quick_ratings WHERE bot_id = ANY($1)`, without); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO quick_ratings AS q (bot_id, mu, sigma, provisional, games, eliminations, last_seq, last_game_at)
		SELECT * FROM unnest($1::bigint[], $2::float8[], $3::float8[], $4::boolean[], $5::int[], $6::int[], $7::bigint[], $8::timestamptz[])
		ON CONFLICT (bot_id) DO UPDATE SET mu = excluded.mu, sigma = excluded.sigma, provisional = excluded.provisional, games = excluded.games,
			eliminations = excluded.eliminations, last_seq = excluded.last_seq, last_game_at = excluded.last_game_at
		WHERE (q.mu, q.sigma, q.provisional, q.games, q.eliminations, q.last_seq, q.last_game_at) IS DISTINCT FROM
			(excluded.mu, excluded.sigma, excluded.provisional, excluded.games, excluded.eliminations, excluded.last_seq, excluded.last_game_at)`,
		bots, mus, sigmas, provisional, games, eliminations, seqs, last)
	return err
}
