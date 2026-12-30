package jobs

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/massun-onibakuchi/facetline/server/internal/rating"
	"github.com/massun-onibakuchi/facetline/server/internal/settings"
)

const (
	// rowsAtOnce is how many rows of the rating log one transaction rewrites. The job rests as long as
	// it took after each, so that it never takes more than half of the disk.
	rowsAtOnce = 10_000
	// lockedGames is how many new games may be left to rate while the ladder is locked: well under the
	// 200 ms that a finishing game may have to wait.
	lockedGames = 200
)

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
	for {
		started := time.Now()
		var games int
		err := pgx.BeginFunc(ctx, w.db, func(tx pgx.Tx) (err error) {
			next, games, err = rate(ctx, tx, ladder, next, rowsAtOnce/4, quick, at)
			return err
		})
		if err != nil {
			return false, err
		}
		if replayed += games; games <= lockedGames {
			break
		}
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-time.After(time.Since(started)):
		}
	}
	err = pgx.BeginFunc(ctx, w.db, func(tx pgx.Tx) error {
		// From here on no game of the ladder can finish.
		if _, err := tx.Exec(ctx, `SELECT FROM ladders WHERE id = $1 FOR UPDATE`, ladder); err != nil {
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
		for {
			var games int
			if next, games, err = rate(ctx, tx, ladder, next, rowsAtOnce/4, quick, at); err != nil {
				return err
			}
			if replayed += games; games == 0 {
				break
			}
		}
		if err := putStandings(ctx, tx, quick.At(time.Now()), at); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE rating_recomputations SET games_replayed = $2, finished_at = now() WHERE id = ANY($1)`, ids, replayed)
		done = err == nil
		return err
	})
	return done, err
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
			array_agg(CASE WHEN l.anchor_bot_id = b.id THEN $4::smallint WHEN b.kind = 'house' THEN $5::smallint ELSE $6::smallint END ORDER BY s.seat)
		FROM (SELECT * FROM games WHERE ladder_id = $1 AND seq >= $2 ORDER BY seq LIMIT $3) g JOIN game_seats s ON s.game_id = g.id
			JOIN bots b ON b.id = s.bot_id JOIN ladders l ON l.id = b.ladder_id
		GROUP BY g.id, g.seq, g.quick_excluded, g.finished_at ORDER BY g.seq`, ladder, next, limit, int16(rating.Anchor), int16(rating.House), int16(rating.General))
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
	var classes []int16
	var fresh [][]any
	_, err = pgx.ForEachRow(rows, []any{&seq, &excluded, &ended, &ids, &places, &out, &classes}, func() error {
		games++
		next = seq + 1
		if excluded {
			return nil
		}
		constants := quick.At(ended)
		seats, placements := make([]rating.Seat, len(ids)), make([]uint8, len(ids))
		for i, id := range ids {
			class := rating.Class(classes[i])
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

// putStandings replaces the current quick ratings of a ladder.
func putStandings(ctx context.Context, tx pgx.Tx, quick *rating.QuickConstants, at map[int64]*standing) error {
	batch := &pgx.Batch{}
	for _, id := range slices.Sorted(maps.Keys(at)) {
		s := at[id]
		if s.lastSeq == 0 {
			batch.Queue(`DELETE FROM quick_ratings WHERE bot_id = $1`, id)
			continue
		}
		batch.Queue(`
			INSERT INTO quick_ratings (bot_id, mu, sigma, provisional, games, eliminations, last_seq, last_game_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (bot_id) DO UPDATE SET mu = excluded.mu, sigma = excluded.sigma, provisional = excluded.provisional, games = excluded.games,
				eliminations = excluded.eliminations, last_seq = excluded.last_seq, last_game_at = excluded.last_game_at`,
			id, s.Mu, s.Sigma, s.Sigma > quick.Provisional, s.games, s.eliminations, s.lastSeq, s.LastGame)
	}
	return tx.SendBatch(ctx, batch).Close()
}
