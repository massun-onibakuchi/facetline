package jobs

import (
	"context"
	"fmt"
)

// expiries delete what has been kept long enough, a part at a time.
var expiries = []struct{ what, sql string }{
	{"practice games", `DELETE FROM games WHERE id IN (
		SELECT id FROM games WHERE mode = 'practice' AND coalesce(finished_at, started_at) < now() - interval '30 days' AND status <> 'live' LIMIT 5000)`},
	{"play facts", `DELETE FROM game_seat_facts WHERE (game_id, seat) IN (
		SELECT f.game_id, f.seat FROM game_seat_facts f JOIN games g ON g.id = f.game_id WHERE g.finished_at < now() - interval '400 days' LIMIT 5000)`},
	{"connections", `DELETE FROM connection_log WHERE id IN (
		SELECT id FROM connection_log WHERE connected_at < now() - interval '90 days' LIMIT 5000)`},
	{"commands", `DELETE FROM arena_commands WHERE id IN (
		SELECT id FROM arena_commands WHERE applied_at < now() - interval '90 days' LIMIT 5000)`},
	{"notifications", `DELETE FROM notifications WHERE id IN (
		SELECT id FROM notifications WHERE created_at < now() - interval '180 days' LIMIT 5000)`},
	{"sessions", `DELETE FROM web_sessions WHERE expires_at < now()`},
	{"tokens", `DELETE FROM api_tokens WHERE expires_at < now()`},
	// Every run is kept for 30 days, and the last of each day for good.
	{"rating runs", `DELETE FROM rating_runs WHERE id IN (
		SELECT id FROM (
			SELECT r.id, r.as_of, l.current_run_id IS NOT DISTINCT FROM r.id AS current,
				row_number() OVER (PARTITION BY r.ladder_id, (r.as_of AT TIME ZONE 'UTC')::date ORDER BY r.as_of DESC) AS n
			FROM rating_runs r JOIN ladders l ON l.id = r.ladder_id WHERE r.as_of < now() - interval '30 days') old
		WHERE n > 1 AND NOT current LIMIT 200)`},
}

func (w *Worker) expire(ctx context.Context, _ *job) error {
	for _, e := range expiries {
		for {
			tag, err := w.db.Exec(ctx, e.sql)
			if err != nil {
				return fmt.Errorf("%s: %w", e.what, err)
			}
			if tag.RowsAffected() < 200 {
				break
			}
		}
	}
	return nil
}
