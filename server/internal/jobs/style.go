package jobs

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"math"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
)

// features are what a bot's way to play is described by, with how each is computed from its sums over
// the games of the window.
var features = []struct{ key, sql string }{
	{"turns_per_game", `sum(f.own_turns) FILTER (WHERE s.elimination_order = 0)::float8 / nullif(count(*) FILTER (WHERE s.elimination_order = 0), 0)`},
	{"seconds_per_turn", `sum(s.used_ms)::float8 / 1000 / nullif(sum(f.own_turns), 0)`},
	{"double_takes_per_100_turns", `100.0 * sum(f.takes_double) / nullif(sum(f.own_turns), 0)`},
	{"reserves_per_100_turns", `100.0 * sum(f.reserves_visible + f.reserves_blind) / nullif(sum(f.own_turns), 0)`},
	{"blind_reserve_share", `sum(f.reserves_blind)::float8 / nullif(sum(f.reserves_visible + f.reserves_blind), 0)`},
	{"reserves_bought_share", `sum(f.reserves_visible_bought + f.reserves_blind_bought)::float8 / nullif(sum(f.reserves_visible + f.reserves_blind), 0)`},
	{"tier1_share", `sum(f.purchases_tier1)::float8 / nullif(sum(f.purchases_tier1 + f.purchases_tier2 + f.purchases_tier3), 0)`},
	{"tier3_share", `sum(f.purchases_tier3)::float8 / nullif(sum(f.purchases_tier1 + f.purchases_tier2 + f.purchases_tier3), 0)`},
	{"gold_per_purchase", `sum(f.gold_spent)::float8 / nullif(sum(f.purchases_tier1 + f.purchases_tier2 + f.purchases_tier3), 0)`},
	{"gems_returned_per_100_turns", `100.0 * sum(f.gems_returned) / nullif(sum(f.own_turns), 0)`},
	{"noble_prestige_share", `sum(f.noble_prestige)::float8 / nullif(sum(f.noble_prestige + f.card_prestige), 0)`},
}

const (
	styleGames      = 30 // fewer say little
	styleNeighbours = 5
)

type feature struct {
	Key        string  `json:"key"`
	Value      float64 `json:"value"`
	Percentile float64 `json:"ladder_percentile"`
}

// style describes how each bot of a ladder plays, compared with the others, and who plays most alike.
func (w *Worker) style(ctx context.Context, j *job) error {
	var run int64
	var from, to time.Time
	err := w.db.QueryRow(ctx, `SELECT r.id, r.window_start, r.as_of FROM ladders l JOIN rating_runs r ON r.id = l.current_run_id WHERE l.id = $1`, j.key).Scan(&run, &from, &to)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	sql := `SELECT s.bot_id, count(*), sum(f.own_turns)`
	for _, f := range features {
		sql += ", coalesce(" + f.sql + ", 0)"
	}
	rows, err := w.db.Query(ctx, sql+`
		FROM games g JOIN game_seats s ON s.game_id = g.id JOIN game_seat_facts f ON f.game_id = s.game_id AND f.seat = s.seat
		WHERE g.ladder_id = $1 AND g.mode IN ('ranked', 'calibration') AND g.void_kind IS NULL AND g.finished_at >= $2 AND g.finished_at < $3
		GROUP BY s.bot_id HAVING count(*) >= $4 ORDER BY s.bot_id`, j.key, from, to, styleGames)
	if err != nil {
		return err
	}
	type profile struct {
		bot          int64
		games, turns int
		values       []float64
	}
	bots, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (p profile, err error) {
		p.values = make([]float64, len(features))
		into := []any{&p.bot, &p.games, &p.turns}
		for i := range p.values {
			into = append(into, &p.values[i])
		}
		return p, row.Scan(into...)
	})
	if err != nil {
		return err
	}
	percentiles, scaled := make([][]float64, len(bots)), make([][]float64, len(bots))
	for b := range bots {
		percentiles[b], scaled[b] = make([]float64, len(features)), make([]float64, len(features))
	}
	for i := range features {
		mean, square := 0.0, 0.0
		for _, p := range bots {
			mean += p.values[i] / float64(len(bots))
			square += p.values[i] * p.values[i] / float64(len(bots))
		}
		spread := math.Sqrt(max(square-mean*mean, 1e-12))
		for b, p := range bots {
			below, same := 0, 0
			for _, q := range bots {
				if q.values[i] < p.values[i] {
					below++
				} else if q.values[i] == p.values[i] {
					same++
				}
			}
			percentiles[b][i] = 100 * (float64(below) + float64(same)/2) / float64(len(bots))
			scaled[b][i] = (p.values[i] - mean) / spread
		}
	}
	batch := &pgx.Batch{}
	batch.Queue(`DELETE FROM bot_style_profiles p USING bots b WHERE b.id = p.bot_id AND b.ladder_id = $1`, j.key)
	for b, p := range bots {
		described := make([]feature, len(features))
		for i, f := range features {
			described[i] = feature{f.key, p.values[i], percentiles[b][i]}
		}
		text, err := json.Marshal(described)
		if err != nil {
			return err
		}
		type near struct {
			bot      int64
			distance float64
		}
		var others []near
		for o, q := range bots {
			if o == b {
				continue
			}
			d := 0.0
			for i := range features {
				d += (scaled[b][i] - scaled[o][i]) * (scaled[b][i] - scaled[o][i])
			}
			others = append(others, near{q.bot, d})
		}
		slices.SortFunc(others, func(x, y near) int { return cmp.Or(cmp.Compare(x.distance, y.distance), cmp.Compare(x.bot, y.bot)) })
		alike := []int64{}
		for _, o := range others[:min(len(others), styleNeighbours)] {
			alike = append(alike, o.bot)
		}
		batch.Queue(`INSERT INTO bot_style_profiles (bot_id, run_id, games, turns, features, neighbours) VALUES ($1, $2, $3, $4, $5, $6)`,
			p.bot, run, p.games, p.turns, text, alike)
	}
	return pgx.BeginFunc(ctx, w.db, func(tx pgx.Tx) error { return tx.SendBatch(ctx, batch).Close() })
}
