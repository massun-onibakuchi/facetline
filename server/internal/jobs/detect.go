package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/massun-onibakuchi/gemgate/server/internal/rating"
	"github.com/massun-onibakuchi/gemgate/server/internal/settings"
)

// flag is a candidate for staff. Nothing follows from one by itself.
type flag struct {
	kind         string
	ladder       *string
	bot, other   *int64
	account, run *int64
	score        float64
	evidence     map[string]any
}

// raise stores flags, except about what is waiting for staff already or was decided lately.
func raise(ctx context.Context, tx pgx.Tx, flags []flag) error {
	batch := &pgx.Batch{}
	for _, f := range flags {
		evidence, err := json.Marshal(f.evidence)
		if err != nil {
			return err
		}
		batch.Queue(`
			INSERT INTO flags (kind, ladder_id, bot_id, other_bot_id, account_id, score, evidence, run_id)
			SELECT $1, $2, $3, $4, $5, $6, $7, $8 WHERE NOT EXISTS (
				SELECT FROM flags WHERE kind = $1 AND bot_id IS NOT DISTINCT FROM $3 AND other_bot_id IS NOT DISTINCT FROM $4
					AND account_id IS NOT DISTINCT FROM $5 AND (resolved_at IS NULL OR resolved_at > now() - interval '14 days'))`,
			f.kind, f.ladder, f.bot, f.other, f.account, f.score, evidence, f.run)
	}
	return tx.SendBatch(ctx, batch).Close()
}

// tested sums up how far results are from their predictions.
type tested struct {
	games                        int
	observed, expected, variance float64
}

func (t *tested) add(place, other int16, p float64) {
	switch {
	case place < other:
		t.observed++
	case place == other:
		t.observed += 0.5
	}
	t.expected += p
	t.variance += p * (1 - p)
}

func (t *tested) z() float64 {
	if t.variance == 0 {
		return 0
	}
	return (t.observed - t.expected) / math.Sqrt(t.variance)
}

func (t *tested) evidence() map[string]any {
	return map[string]any{"games": t.games, "observed": t.observed, "expected": t.expected}
}

// detect looks through the games of a ladder's current run for results that the ratings do not
// explain: a bot that does badly against one opponent only, that does well at tables shared with one
// other bot only, that contradicts its results against house bots, or whose strength jumps.
func (w *Worker) detect(ctx context.Context, j *job) error {
	s, err := settings.Load(ctx, w.db, time.Now())
	if err != nil {
		return err
	}
	limits := s.Detection
	var run int64
	var from, to time.Time
	err = w.db.QueryRow(ctx, `SELECT r.id, r.window_start, r.as_of FROM ladders l JOIN rating_runs r ON r.id = l.current_run_id WHERE l.id = $1`, j.key).Scan(&run, &from, &to)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	// The quick rating before each game is the bot's strength at the time.
	rows, err := w.db.Query(ctx, `
		SELECT array_agg(s.bot_id ORDER BY s.seat), array_agg(s.placement ORDER BY s.seat), array_agg(q.mu_before ORDER BY s.seat),
			array_agg(CASE WHEN b.kind = 'house' THEN 0 ELSE b.account_id END ORDER BY s.seat)
		FROM games g JOIN game_seats s ON s.game_id = g.id JOIN bots b ON b.id = s.bot_id
		JOIN quick_rating_log q ON q.ladder_id = g.ladder_id AND q.seq = g.seq AND q.seat = s.seat
		WHERE g.ladder_id = $1 AND g.mode = 'ranked' AND g.void_kind IS NULL AND g.finished_at >= $2 AND g.finished_at < $3
		GROUP BY g.id`, j.key, from, to)
	if err != nil {
		return err
	}
	pairs, shared := map[[2]int64]*tested{}, map[[2]int64]*tested{}
	at := func(m map[[2]int64]*tested, a, b int64) *tested {
		t := m[[2]int64{a, b}]
		if t == nil {
			t = &tested{}
			m[[2]int64{a, b}] = t
		}
		return t
	}
	var ids, owners []int64
	var places []int16
	var mu []float64
	_, err = pgx.ForEachRow(rows, []any{&ids, &places, &mu, &owners}, func() error {
		for a := range ids {
			for b := range ids {
				if a == b || owners[a] == 0 || owners[b] == 0 {
					continue // house bots have no friends
				}
				t := at(pairs, ids[a], ids[b])
				t.games++
				t.add(places[a], places[b], rating.Ahead(mu[a], mu[b]))
				if len(ids) == 2 {
					continue
				}
				t = at(shared, ids[a], ids[b])
				t.games++
				for c := range ids {
					if c != a && c != b {
						t.add(places[a], places[c], rating.Ahead(mu[a], mu[c]))
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	var flags []flag
	for ids, t := range pairs {
		if z := t.z(); t.games >= limits.PairGames && z <= -limits.PairZ {
			flags = append(flags, flag{kind: "pair_residual", ladder: &j.key, bot: &ids[0], other: &ids[1], run: &run, score: z, evidence: t.evidence()})
		}
	}
	for ids, t := range shared {
		if z := t.z(); t.games >= limits.PairGames && z >= limits.CoplayZ {
			flags = append(flags, flag{kind: "coplay_placement", ladder: &j.key, bot: &ids[0], other: &ids[1], run: &run, score: z, evidence: t.evidence()})
		}
	}
	return pgx.BeginFunc(ctx, w.db, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT o.bot_id, o.house_z, o.house_games, o.rating, old.rating,
				sqrt(power(o.ci_high - o.ci_low, 2) + power(old.ci_high - old.ci_low, 2)) / 3.92
			FROM official_ratings o LEFT JOIN official_ratings old ON old.bot_id = o.bot_id AND old.run_id = (
				SELECT id FROM rating_runs WHERE ladder_id = $1 AND as_of <= $3 ORDER BY as_of DESC LIMIT 1)
			WHERE o.run_id = $2 AND o.listing <> 'house'`, j.key, run, to.AddDate(0, 0, -7))
		if err != nil {
			return err
		}
		var bot int64
		var z, old, spread *float64
		var games int
		var now float64
		_, err = pgx.ForEachRow(rows, []any{&bot, &z, &games, &now, &old, &spread}, func() error {
			me := bot
			if z != nil && *z <= -limits.HouseZ {
				flags = append(flags, flag{kind: "house_residual", ladder: &j.key, bot: &me, run: &run, score: *z, evidence: map[string]any{"games": games}})
			}
			if old != nil && math.Abs(now-*old) >= limits.SwingPoints && math.Abs(now-*old) >= limits.SwingErrors**spread {
				flags = append(flags, flag{kind: "strength_swing", ladder: &j.key, bot: &me, run: &run, score: now - *old,
					evidence: map[string]any{"rating": now, "a_week_ago": *old}})
			}
			return nil
		})
		if err != nil {
			return err
		}
		return raise(ctx, tx, flags)
	})
}

// conduct looks for accounts whose bots connect from the same addresses, and for bots that keep
// having to be validated again.
func (w *Worker) conduct(ctx context.Context, _ *job) error {
	s, err := settings.Load(ctx, w.db, time.Now())
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, w.db, func(tx pgx.Tx) error {
		var flags []flag
		rows, err := tx.Query(ctx, `
			WITH seen AS (
				SELECT DISTINCT b.account_id, c.ip, (c.connected_at AT TIME ZONE 'UTC')::date AS day
				FROM connection_log c JOIN bots b ON b.id = c.bot_id
				WHERE b.kind = 'user' AND c.connected_at > now() - interval '30 days'),
			pairs AS (
				SELECT x.account_id, y.account_id AS other, count(DISTINCT x.day) AS days
				FROM seen x JOIN seen y ON y.ip = x.ip AND y.day = x.day AND y.account_id <> x.account_id
				GROUP BY 1, 2 HAVING count(DISTINCT x.day) >= $1)
			SELECT account_id, max(days), jsonb_agg(jsonb_build_object('account', other, 'days', days) ORDER BY days DESC, other) FROM pairs GROUP BY 1`,
			s.Detection.SharedIPDays)
		if err != nil {
			return err
		}
		var id int64
		var count int
		var with json.RawMessage
		_, err = pgx.ForEachRow(rows, []any{&id, &count, &with}, func() error {
			account := id
			flags = append(flags, flag{kind: "shared_origin", account: &account, score: float64(count), evidence: map[string]any{"accounts": with}})
			return nil
		})
		if err != nil {
			return err
		}
		rows, err = tx.Query(ctx, `
			SELECT p.bot_id, count(*) FROM bot_penalties p LEFT JOIN games g ON g.id = p.game_id
			WHERE p.kind = 'revalidate' AND p.created_at > now() - interval '30 days' AND g.void_kind IS DISTINCT FROM 'fault'
			GROUP BY 1 HAVING count(*) >= $1`, s.Detection.Revalidations)
		if err != nil {
			return err
		}
		_, err = pgx.ForEachRow(rows, []any{&id, &count}, func() error {
			bot := id
			flags = append(flags, flag{kind: "revalidations", bot: &bot, score: float64(count), evidence: map[string]any{"days": 30}})
			return nil
		})
		if err != nil {
			return err
		}
		return raise(ctx, tx, flags)
	})
}
