package arena

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/conduct"
	"github.com/massun-onibakuchi/facetline/server/internal/rating"
)

// store is what the arena reads and writes in the database. No game in progress waits for it.
type store struct{ db *pgxpool.Pool }

// profile is a bot as the database knows it.
type profile struct {
	id            int64
	name, ladder  string
	status        string
	owner         int64
	house, anchor bool
	added         bool // registered after its ladder had opened
	concurrent    int
	githubSince   time.Time
	gone          bool       // retired, or its account deleted or banned for good
	bannedUntil   *time.Time // from ranked play
	queueAfter    *time.Time // the latest penalty still running
	unproven      bool       // has to pass a validation game
	validatedAt   *time.Time
	rating        rating.Quick
	provisional   bool
}

// shownStatus is the status of the public API, in which a ban stands above the rest.
func (p *profile) shownStatus() string {
	if p.bannedUntil != nil {
		return "suspended"
	}
	return p.status
}

const selectProfile = `
	SELECT b.id, b.name, b.ladder_id, b.status::text, b.account_id, b.kind = 'house', l.anchor_bot_id IS NOT DISTINCT FROM b.id,
	       b.created_at > l.opened_at, b.concurrent_games, coalesce(a.github_created_at, '-infinity'), b.validated_at,
	       b.status = 'retired' OR a.deleted_at IS NOT NULL OR EXISTS (
	           SELECT FROM sanctions s WHERE s.account_id = a.id AND s.level = 'permanent_ban' AND s.revoked_at IS NULL),
	       (SELECT max(s.ends_at) FROM sanctions s WHERE s.account_id = a.id AND s.level = 'ranked_ban'
	           AND s.revoked_at IS NULL AND s.starts_at <= now() AND s.ends_at > now()),
	       (SELECT max(p.until) FROM bot_penalties p WHERE p.bot_id = b.id AND p.until > now()),
	       b.status IN ('pending', 'revalidate') OR EXISTS (
	           SELECT FROM bot_penalties p WHERE p.bot_id = b.id AND p.kind = 'revalidate' AND p.created_at > coalesce(b.validated_at, '-infinity')),
	       q.mu, q.sigma, q.last_game_at, coalesce(q.provisional, true)
	FROM bots b JOIN accounts a ON a.id = b.account_id JOIN ladders l ON l.id = b.ladder_id
	LEFT JOIN quick_ratings q ON q.bot_id = b.id `

func (s store) profile(ctx context.Context, quick *rating.QuickConstants, where string, args ...any) (*profile, error) {
	var p profile
	var mu, sigma *float64
	var last *time.Time
	err := s.db.QueryRow(ctx, selectProfile+where, args...).Scan(&p.id, &p.name, &p.ladder, &p.status, &p.owner, &p.house, &p.anchor,
		&p.added, &p.concurrent, (*infinite)(&p.githubSince), &p.validatedAt, &p.gone, &p.bannedUntil, &p.queueAfter, &p.unproven, &mu, &sigma, &last, &p.provisional)
	if err != nil {
		return nil, err
	}
	if mu == nil {
		p.rating = quick.Start(rating.ClassOf(p.house, p.anchor))
	} else {
		p.rating = rating.Quick{Mu: *mu, Sigma: *sigma}
		if last != nil {
			p.rating.LastGame = *last
		}
	}
	return &p, nil
}

func (s store) byToken(ctx context.Context, quick *rating.QuickConstants, hash []byte) (*profile, error) {
	return s.profile(ctx, quick, "WHERE b.token_hash = $1", hash)
}

func (s store) byID(ctx context.Context, quick *rating.QuickConstants, id int64) (*profile, error) {
	return s.profile(ctx, quick, "WHERE b.id = $1", id)
}

// infinite reads a timestamp whose minus infinity is the zero time.
type infinite time.Time

func (t *infinite) Scan(v any) error {
	if at, ok := v.(time.Time); ok {
		*t = infinite(at)
	}
	return nil
}

// record reads what the penalties of a bot depend on.
func (s store) record(ctx context.Context, p *profile) (conduct.Record, error) {
	var r conduct.Record
	since := time.Time{}
	if p.validatedAt != nil {
		since = *p.validatedAt
	}
	rows, err := s.db.Query(ctx, `
		SELECT dropped FROM (
			-- For an eliminated bot the game ended with that: it may have finished others before this one was over.
			SELECT s.elimination_order > 0 AS dropped, coalesce(s.eliminated_at, s.finished_at) AS ended
			FROM game_seats s JOIN games g ON g.id = s.game_id
			WHERE s.bot_id = $1 AND s.mode = 'ranked' AND s.finished_at > $2 AND g.void_kind IS DISTINCT FROM 'fault'
			ORDER BY ended DESC LIMIT 20) recent
		ORDER BY ended`, p.id, since)
	if err != nil {
		return r, err
	}
	if r.Dropped, err = pgx.CollectRows(rows, pgx.RowTo[bool]); err != nil {
		return r, err
	}
	rows, err = s.db.Query(ctx, `
		SELECT created_at FROM bot_penalties WHERE bot_id = $1 AND kind = 'revalidate' AND created_at > now() - interval '7 days' ORDER BY created_at`, p.id)
	if err != nil {
		return r, err
	}
	r.Revalidations, err = pgx.CollectRows(rows, pgx.RowTo[time.Time])
	return r, err
}

// mate is a bot met at a table.
type mate struct {
	bot, owner int64
	house      bool
}

// meetings reads the tables of a bot's last valid ranked games, oldest first.
func (s store) meetings(ctx context.Context, bot int64, games int) ([][]mate, error) {
	rows, err := s.db.Query(ctx, `
		WITH last AS (
			SELECT s.game_id, s.finished_at FROM game_seats s JOIN games g ON g.id = s.game_id
			WHERE s.bot_id = $1 AND s.mode = 'ranked' AND g.void_kind IS NULL
			ORDER BY s.finished_at DESC, s.game_id DESC LIMIT $2)
		SELECT l.game_id, b.id, b.account_id, b.kind = 'house'
		FROM last l JOIN game_seats o ON o.game_id = l.game_id AND o.bot_id <> $1 JOIN bots b ON b.id = o.bot_id
		ORDER BY l.finished_at, l.game_id`, bot, games)
	if err != nil {
		return nil, err
	}
	var all [][]mate
	var game, previous int64
	var m mate
	_, err = pgx.ForEachRow(rows, []any{&game, &m.bot, &m.owner, &m.house}, func() error {
		if len(all) == 0 || game != previous {
			all, previous = append(all, nil), game
		}
		all[len(all)-1] = append(all[len(all)-1], m)
		return nil
	})
	return all, err
}

// met reads when general owners met in ranked games of the last day, per ladder.
func (s store) met(ctx context.Context) (map[string]map[[2]int64][]time.Time, error) {
	rows, err := s.db.Query(ctx, `
		SELECT DISTINCT g.ladder_id, x.account_id, y.account_id, g.started_at, g.id
		FROM games g
		JOIN game_seats a ON a.game_id = g.id JOIN bots x ON x.id = a.bot_id AND x.kind = 'user'
		JOIN game_seats b ON b.game_id = g.id AND b.seat > a.seat JOIN bots y ON y.id = b.bot_id AND y.kind = 'user'
		WHERE g.mode = 'ranked' AND g.finished_at > now() - interval '1 day' AND g.void_kind IS DISTINCT FROM 'fault'
		ORDER BY g.started_at`)
	if err != nil {
		return nil, err
	}
	all := map[string]map[[2]int64][]time.Time{}
	var ladder string
	var x, y int64
	var at time.Time
	var game int64
	_, err = pgx.ForEachRow(rows, []any{&ladder, &x, &y, &at, &game}, func() error {
		if all[ladder] == nil {
			all[ladder] = map[[2]int64][]time.Time{}
		}
		all[ladder][pair(x, y)] = append(all[ladder][pair(x, y)], at)
		return nil
	})
	return all, err
}

func pair(a, b int64) [2]int64 { return [2]int64{min(a, b), max(a, b)} }

// quota tells how many games counted against a limit, and when the next one is free of it.
type quota struct {
	used  int
	again *time.Time
}

func (s store) rankedQuota(ctx context.Context, p *profile, perDay int) (ranked quota, err error) {
	err = s.db.QueryRow(ctx, `
		SELECT count(*), max(finished_at) FILTER (WHERE n = $2) + interval '1 day' FROM (
			SELECT finished_at, row_number() OVER (ORDER BY finished_at DESC) AS n FROM game_seats
			WHERE bot_id = $1 AND mode = 'ranked' AND finished_at > now() - interval '1 day') day`,
		p.id, perDay).Scan(&ranked.used, &ranked.again)
	return ranked, err
}

// rehearsed reads when the practice games of the last hour ended, per owner.
func (s store) rehearsed(ctx context.Context) (map[int64][]time.Time, error) {
	rows, err := s.db.Query(ctx, `
		SELECT b.account_id, g.finished_at FROM games g JOIN game_seats s ON s.game_id = g.id JOIN bots b ON b.id = s.bot_id AND b.kind = 'user'
		WHERE g.mode = 'practice' AND g.finished_at > now() - interval '1 hour' ORDER BY g.finished_at`)
	if err != nil {
		return nil, err
	}
	all := map[int64][]time.Time{}
	var owner int64
	var at time.Time
	_, err = pgx.ForEachRow(rows, []any{&owner, &at}, func() error { all[owner] = append(all[owner], at); return nil })
	return all, err
}

func (s store) ladders(ctx context.Context) ([]*ladder, error) {
	rows, err := s.db.Query(ctx, `SELECT id, ruleset_id, initial_ms, increment_ms FROM ladders ORDER BY id`)
	if err != nil {
		return nil, err
	}
	var all []*ladder
	var id, ruleset string
	var control engine.TimeControl
	_, err = pgx.ForEachRow(rows, []any{&id, &ruleset, &control.InitialMS, &control.IncrementMS}, func() error {
		rules, ok := engine.LookupRuleset(ruleset)
		if !ok {
			return errors.New("arena: the engine does not know ruleset " + ruleset)
		}
		all = append(all, &ladder{id: id, rules: rules, control: control, met: map[[2]int64][]time.Time{}})
		return nil
	})
	return all, err
}

func (s store) openGame(ctx context.Context, o *opening) error {
	var band *int
	if o.Mode != practice {
		band = &o.Band
	}
	return s.db.QueryRow(ctx, `
		INSERT INTO games (ladder_id, ruleset_id, mode, seats, initial_ms, increment_ms, rating_band, started_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
		o.Ladder, o.Ruleset, o.Mode, len(o.Seats), o.Control.InitialMS, o.Control.IncrementMS, band, o.StartedAt).Scan(&o.GameID)
}

// abandon marks the games that the database believes to be live but that have no journal: they were
// lost with their host, which is nobody's fault at the table.
func (s store) abandon(ctx context.Context, kept []int64) (int64, error) {
	tag, err := s.db.Exec(ctx, `
		UPDATE games SET status = 'aborted', void_kind = 'fault', voided_at = now()
		WHERE status = 'live' AND id <> ALL($1)`, kept)
	return tag.RowsAffected(), err
}

func (s store) gameStatus(ctx context.Context, id int64) (status string, err error) {
	err = s.db.QueryRow(ctx, `SELECT status::text FROM games WHERE id = $1`, id).Scan(&status)
	return status, err
}

func (s store) penalize(ctx context.Context, bot int64, p conduct.Penalty) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO bot_penalties (bot_id, kind, created_at, until) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
		bot, string(p.Kind), p.From, p.Until)
	return err
}

func (s store) connected(ctx context.Context, bot int64, ip, agent string, at time.Time) (id int64, err error) {
	err = s.db.QueryRow(ctx, `
		INSERT INTO connection_log (bot_id, ip, user_agent, connected_at) VALUES ($1, $2, left($3, 200), $4) RETURNING id`,
		bot, ip, agent, at).Scan(&id)
	return id, err
}

func (s store) disconnected(ctx context.Context, id int64, code int, at time.Time) error {
	_, err := s.db.Exec(ctx, `UPDATE connection_log SET disconnected_at = $2, close_code = nullif($3, 0) WHERE id = $1`, id, at, code)
	return err
}

// command is an instruction from the web tier.
type command struct {
	id      int64
	kind    string
	by      int64 // the account that gave it, or 0
	payload struct {
		GameID int64 `json:"game_id"`
		Seat   uint8 `json:"seat"`
		BotID  int64 `json:"bot_id"`
	}
}

func (s store) commands(ctx context.Context) ([]command, error) {
	rows, err := s.db.Query(ctx, `SELECT id, kind, coalesce(issued_by, 0), payload FROM arena_commands WHERE applied_at IS NULL ORDER BY id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (c command, err error) {
		return c, row.Scan(&c.id, &c.kind, &c.by, &c.payload)
	})
}

func (s store) applied(ctx context.Context, id int64, outcome string) error {
	_, err := s.db.Exec(ctx, `UPDATE arena_commands SET applied_at = now(), outcome = $2 WHERE id = $1`, id, outcome)
	return err
}

// draining reads whether the last applied order was to stop forming tables.
func (s store) draining(ctx context.Context) (bool, error) {
	var kind string
	err := s.db.QueryRow(ctx, `
		SELECT kind FROM arena_commands WHERE kind IN ('drain', 'resume') AND applied_at IS NOT NULL ORDER BY id DESC LIMIT 1`).Scan(&kind)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return kind == "drain", err
}
