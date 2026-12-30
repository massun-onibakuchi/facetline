package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/massun-onibakuchi/facetline/server/internal/rating"
)

type (
	sanction struct {
		ID         int64      `json:"id"`
		Level      string     `json:"level"`
		Category   string     `json:"category"`
		StartsAt   time.Time  `json:"starts_at"`
		EndsAt     *time.Time `json:"ends_at"`
		InForce    bool       `json:"in_force"`
		PublicNote string     `json:"public_note"`
	}
	oldName struct {
		Name  string    `json:"name"`
		Until time.Time `json:"until"`
	}
	botProfile struct {
		Bot         botRef          `json:"bot"`
		Description string          `json:"description"`
		URL         *string         `json:"url"`
		Status      string          `json:"status"`
		CreatedAt   time.Time       `json:"created_at"`
		NameHistory []oldName       `json:"name_history"`
		Quick       quickRating     `json:"quick"`
		Official    *officialRating `json:"official"`
		Unmet       []string        `json:"unmet"`
		Ranked      int             `json:"ranked"`
		Career      struct {
			Games        int `json:"games"`
			Eliminations int `json:"eliminations"`
		} `json:"career"`
		Sanctions []sanction `json:"sanctions"`
	}
)

const sanctionSQL = `
	SELECT s.id, s.level::text, c.category, s.starts_at, s.ends_at,
		s.level <> 'warning' AND s.revoked_at IS NULL AND s.starts_at <= now() AND (s.ends_at IS NULL OR s.ends_at > now()), s.public_note
	FROM sanctions s JOIN cases c ON c.id = s.case_id `

// profile reads the headline of a bot's page.
func (s *Server) profile(ctx context.Context, id int64) (*botProfile, error) {
	settings, err := s.settings.get(ctx)
	if err != nil {
		return nil, err
	}
	p := &botProfile{}
	var run *ratingRun
	var ladder string
	if err := s.db.QueryRow(ctx, `SELECT ladder_id FROM bots WHERE id = $1`, id).Scan(&ladder); err != nil {
		return nil, err
	}
	if run, err = s.currentRun(ctx, ladder); err != nil {
		return nil, err
	}
	var runID int64
	if run != nil {
		runID = run.ID
	}
	var quick rating.Quick
	var mu, sigma, rated, low, high *float64
	var last *time.Time
	var rank, rankLow, rankHigh *int
	var listing string
	var may, anchor bool
	var v volume
	err = s.db.QueryRow(ctx, `
		SELECT `+refSQL+`, b.description, b.url, CASE WHEN b.status <> 'retired' AND banned.yes THEN 'suspended' ELSE b.status::text END, b.created_at,
			q.mu, q.sigma, q.last_game_at, coalesce(q.games, 0) + late.games, coalesce(q.eliminations, 0) + late.eliminations,
			`+eligible+`, l.anchor_bot_id IS NOT DISTINCT FROM b.id, o.rating, o.ci_low, o.ci_high, o.rank, o.rank_low, o.rank_high, coalesce(o.listing::text, ''),
			(SELECT count(*) FROM official_ratings x JOIN bots b ON b.id = x.bot_id JOIN accounts a ON a.id = b.account_id
			 WHERE x.run_id = $1 AND x.listing = 'listed' AND `+eligible+`),`+volumeSQL+`
		FROM bots b JOIN accounts a ON a.id = b.account_id JOIN ladders l ON l.id = b.ladder_id LEFT JOIN quick_ratings q ON q.bot_id = b.id
		LEFT JOIN official_ratings o ON o.run_id = $1 AND o.bot_id = b.id
		CROSS JOIN LATERAL (SELECT EXISTS (SELECT FROM sanctions s WHERE s.account_id = a.id AND s.level <> 'warning' AND s.revoked_at IS NULL
			AND s.starts_at <= now() AND (s.ends_at IS NULL OR s.ends_at > now())) AS yes) banned
		-- The quick rating's counts miss what was decided after a result was final: they hold the games
		-- voided since, and lack those whose void was taken back since.
		CROSS JOIN LATERAL (SELECT coalesce(sum(x.sign), 0) AS games, coalesce(sum(x.sign) FILTER (WHERE x.out), 0) AS eliminations FROM (
			SELECT CASE WHEN g.void_kind IS NULL THEN 1 ELSE -1 END AS sign, bool_or(t.elimination_order > 0) AS out
			FROM games g JOIN game_seats t ON t.game_id = g.id AND t.bot_id = b.id
			WHERE g.ladder_id = b.ladder_id AND (g.void_kind IS NOT NULL OR g.quick_excluded) AND (g.void_kind IS NOT NULL) <> g.quick_excluded AND g.seq IS NOT NULL
			GROUP BY g.id) x) late
		WHERE b.id = $4`, runID, settings.Listing.Games, settings.Listing.RecentGames, id).
		Scan(slices.Concat(p.Bot.ref(), []any{&p.Description, &p.URL, &p.Status, &p.CreatedAt, &mu, &sigma, &last, &p.Career.Games, &p.Career.Eliminations,
			&may, &anchor, &rated, &low, &high, &rank, &rankLow, &rankHigh, &listing, &p.Ranked}, v.columns())...)
	if err != nil {
		return nil, err
	}
	class := rating.General
	if p.Bot.Kind == "house" {
		class = rating.House
	}
	if anchor {
		class = rating.Anchor
	}
	quick = settings.Quick.Start(class)
	if mu != nil {
		quick = rating.Quick{Mu: *mu, Sigma: *sigma, LastGame: *last}
	}
	p.Quick = quickOf(&settings.Quick, quick, time.Now())
	now, unmet := v.unmet(&settings.Listing, may, listing)
	if class != rating.General {
		now, unmet = "house", []string{}
	}
	p.Unmet = unmet
	if rated != nil {
		p.Official = &officialRating{Rating: *rated, Low: *low, High: *high, Listing: now, AsOf: run.AsOf}
		if now == "listed" {
			p.Official.Rank, p.Official.RankLow, p.Official.RankHigh = rank, rankLow, rankHigh
		}
	}
	rows, err := s.db.Query(ctx, `SELECT name, retired_at FROM bot_name_history WHERE bot_id = $1 ORDER BY retired_at DESC`, id)
	if err != nil {
		return nil, err
	}
	old, err := pgx.CollectRows(rows, pgx.RowToStructByPos[oldName])
	if err != nil {
		return nil, err
	}
	p.NameHistory = append([]oldName{}, old...)
	p.Sanctions, err = s.sanctions(ctx, p.Bot.Owner.ID)
	return p, err
}

func (s *Server) sanctions(ctx context.Context, account int64) ([]sanction, error) {
	rows, err := s.db.Query(ctx, sanctionSQL+`WHERE s.account_id = $1 AND s.revoked_at IS NULL ORDER BY s.starts_at DESC`, account)
	if err != nil {
		return nil, err
	}
	all, err := pgx.CollectRows(rows, pgx.RowToStructByPos[sanction])
	return append([]sanction{}, all...), err
}

func (s *Server) getBot(r *http.Request, q *query) (any, error) {
	id, err := pathID(r, "bot_id")
	if err != nil {
		return nil, err
	}
	if err := q.done(); err != nil {
		return nil, err
	}
	return s.profile(r.Context(), id)
}

// botGames is the FROM and WHERE of a bot's ranked games under the filters that several operations
// share. The bot is $1.
type botGames struct {
	where []string
	args  []any
}

func (b *botGames) add(condition string, value any) {
	b.args = append(b.args, value)
	b.where = append(b.where, strings.ReplaceAll(condition, "?", fmt.Sprintf("$%d", len(b.args))))
}

func (b *botGames) sql() string {
	return ` FROM game_seats s JOIN games g ON g.id = s.game_id WHERE s.bot_id = $1 AND s.mode = 'ranked' AND ` + strings.Join(b.where, " AND ")
}

// class keeps the games shared with at least one opponent of a class.
func (b *botGames) class(name string) {
	if name != "all" {
		b.add(`EXISTS (SELECT FROM game_seats x JOIN bots y ON y.id = x.bot_id WHERE x.game_id = s.game_id AND x.bot_id <> $1 AND y.kind = ?::bot_kind)`,
			map[string]string{"house": "house", "general": "user"}[name])
	}
}

func (s *Server) listBotGames(r *http.Request, q *query) (any, error) {
	ctx := r.Context()
	id, err := pathID(r, "bot_id")
	if err != nil {
		return nil, err
	}
	opponents, owners := q.ids("opponent", 8), q.ids("opponent_owner", 8)
	from, to, seat := q.time("from"), q.time("to"), q.number("seat", 0, 3)
	placement, credited := q.number("placement", 1, 4), q.number("credited_place", 1, 4)
	class, eliminated := q.choice("opponent_class", "all", "all", "house", "general"), q.flag("eliminated")
	termination, void := q.choice("termination", "", "target_score", "turn_cap", "arena_end"), q.choice("void", "exclude", "exclude", "only")
	sort := q.choice("sort", "finished_at", "finished_at", "placement", "prestige", "purchased_cards", "quick_delta")
	order, limit := q.choice("order", "desc", "asc", "desc"), q.limit()
	// The list is as long as it was on its first page, however many games finish meanwhile.
	page := struct {
		Skip  int       `json:"n"`
		Until time.Time `json:"t"`
	}{Until: time.Now().UTC()}
	q.cursor(&page)
	if err := q.done(); err != nil {
		return nil, err
	}
	if _, err := s.refsOne(ctx, id); err != nil {
		return nil, err
	}
	b := botGames{args: []any{id}}
	b.where = append(b.where, map[string]string{"exclude": "g.void_kind IS NULL", "only": "g.void_kind IS NOT NULL"}[void])
	b.add("s.finished_at <= ?", page.Until)
	if from != nil {
		b.add("s.finished_at >= ?", from)
	}
	if to != nil {
		b.add("s.finished_at < ?", to)
	}
	if seat != nil {
		b.add("s.seat = ?", seat)
	}
	if placement != nil {
		b.add("s.placement = ?", placement)
	}
	const sharing = `(SELECT count(*) FROM game_seats x WHERE x.game_id = s.game_id AND x.placement = s.placement)`
	if credited != nil {
		b.add("s.placement <= ? AND s.placement + "+sharing+" > ?", credited)
	}
	if eliminated != nil {
		b.add("(s.elimination_order > 0) = ?", eliminated)
	}
	if termination != "" {
		b.add("g.termination = ?::game_termination", termination)
	}
	if len(opponents) > 0 {
		b.add("EXISTS (SELECT FROM game_seats x WHERE x.game_id = s.game_id AND x.bot_id <> $1 AND x.bot_id = ANY(?))", opponents)
	}
	if len(owners) > 0 {
		b.add("EXISTS (SELECT FROM game_seats x JOIN bots y ON y.id = x.bot_id WHERE x.game_id = s.game_id AND x.bot_id <> $1 AND y.account_id = ANY(?))", owners)
	}
	b.class(class)

	var total int
	if err := s.db.QueryRow(ctx, `SELECT count(*)`+b.sql(), b.args...).Scan(&total); err != nil {
		return nil, err
	}
	const delta = `(SELECT l.mu_after - l.mu_before FROM quick_rating_log l WHERE l.ladder_id = g.ladder_id AND l.seq = g.seq AND l.seat = s.seat AND g.void_kind IS NULL)`
	key := map[string]string{"finished_at": "s.finished_at", "placement": "s.placement", "prestige": "s.prestige", "purchased_cards": "s.purchased_cards", "quick_delta": delta}[sort]
	type row struct {
		Game           *game    `json:"game"`
		Seat           int      `json:"seat"`
		Placement      int      `json:"placement"`
		SharedPlace    bool     `json:"shared_place"`
		Prestige       int      `json:"prestige"`
		PurchasedCards int      `json:"purchased_cards"`
		Eliminated     *string  `json:"eliminated"`
		QuickDelta     *float64 `json:"quick_delta"`
	}
	args := append(b.args, limit+1, page.Skip)
	rows, err := s.db.Query(ctx, fmt.Sprintf(`SELECT s.game_id, s.seat, s.placement, %s > 1, s.prestige, s.purchased_cards, s.elimination_reason::text, %s%s
		ORDER BY %s %s NULLS LAST, s.game_id %s LIMIT $%d OFFSET $%d`, sharing, delta, b.sql(), key, order, order, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, err
	}
	all := []row{}
	var ids []int64
	var game int64
	var x row
	if _, err := pgx.ForEachRow(rows, []any{&game, &x.Seat, &x.Placement, &x.SharedPlace, &x.Prestige, &x.PurchasedCards, &x.Eliminated, &x.QuickDelta}, func() error {
		all, ids = append(all, x), append(ids, game)
		return nil
	}); err != nil {
		return nil, err
	}
	games, err := s.scanGames(ctx, gameSQL+`WHERE g.id = ANY($1) ORDER BY g.id, s.seat`, ids)
	if err != nil {
		return nil, err
	}
	for i, id := range ids {
		at := slices.IndexFunc(games, func(g gameT) bool { return g.ID == id })
		if at < 0 {
			return nil, errBusy // gone since
		}
		all[i].Game = &games[at]
	}
	all, next := paged(q, all, limit, func(row) any { page.Skip += limit; return page })
	return map[string]any{"total": total, "games": all, "next": next}, nil
}

type gameT = game

// refsOne reads one bot or fails with not found.
func (s *Server) refsOne(ctx context.Context, id int64) (botRef, error) {
	refs, err := s.refs(ctx, []int64{id})
	if err != nil {
		return botRef{}, err
	}
	if b, ok := refs[id]; ok {
		return b, nil
	}
	return botRef{}, errNotFound
}

type quickPoint struct {
	GameID     int64     `json:"game_id"`
	Seq        int64     `json:"seq"`
	FinishedAt time.Time `json:"finished_at"`
	Rating     float64   `json:"rating"`
	Sigma      float64   `json:"sigma"`
}

func (s *Server) getBotRatings(r *http.Request, q *query) (any, error) {
	ctx := r.Context()
	id, err := pathID(r, "bot_id")
	if err != nil {
		return nil, err
	}
	_, from := q.period(time.Now())
	if err := q.done(); err != nil {
		return nil, err
	}
	bot, err := s.refsOne(ctx, id)
	if err != nil {
		return nil, err
	}
	official, err := s.ratingPoints(ctx, bot.Ladder, []int64{id}, from, time.Hour)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, `
		SELECT s.game_id, l.seq, s.finished_at, l.mu_after, l.sigma_after
		FROM game_seats s JOIN games g ON g.id = s.game_id JOIN quick_rating_log l ON l.ladder_id = g.ladder_id AND l.seq = g.seq AND l.seat = s.seat
		WHERE s.bot_id = $1 AND s.finished_at >= $2 ORDER BY l.seq`, id, from)
	if err != nil {
		return nil, err
	}
	quick, err := pgx.CollectRows(rows, pgx.RowToStructByPos[quickPoint])
	if err != nil {
		return nil, err
	}
	return map[string]any{"official": append([]ratingPoint{}, official[id]...), "quick": thin(quick, 1000), "quick_games": len(quick)}, nil
}

// thin leaves at most a number of points: of every stretch its highest, its lowest and its last.
func thin(points []quickPoint, most int) []quickPoint {
	if len(points) <= most {
		return append([]quickPoint{}, points...)
	}
	stretches := most / 3
	kept := make([]quickPoint, 0, most)
	for i := range stretches {
		part := points[i*len(points)/stretches : (i+1)*len(points)/stretches]
		high, low, last := 0, 0, len(part)-1
		for k, p := range part {
			if p.Rating > part[high].Rating {
				high = k
			}
			if p.Rating < part[low].Rating {
				low = k
			}
		}
		at := []int{high, low, last}
		slices.Sort(at)
		for _, k := range slices.Compact(at) {
			kept = append(kept, part[k])
		}
	}
	return kept
}

func (s *Server) getBotActivity(r *http.Request, q *query) (any, error) {
	ctx, now := r.Context(), time.Now()
	id, err := pathID(r, "bot_id")
	if err != nil {
		return nil, err
	}
	period, from := q.period(now)
	name := q.text("tz", 64)
	zone, err := time.LoadLocation(name)
	if name == "" || name == "Local" || err != nil {
		q.fail("tz", "want an IANA time zone, such as Asia/Tokyo")
	}
	if err := q.done(); err != nil {
		return nil, err
	}
	var created time.Time
	if err := s.db.QueryRow(ctx, `SELECT created_at FROM bots WHERE id = $1`, id).Scan(&created); err != nil {
		return nil, err
	}
	// Days, or weeks from Monday, of the viewer's calendar: a day has 23 to 25 hours.
	first, days := from.In(zone), 1
	day := time.Date(first.Year(), first.Month(), first.Day(), 0, 0, 0, 0, time.UTC) // of the calendar, in no zone
	if period == "1y" {
		day, days = day.AddDate(0, 0, -(int(day.Weekday())+6)%7), 7
	}
	start := midnight(day, zone)
	type bucket struct {
		From    time.Time `json:"from"`
		To      time.Time `json:"to"`
		Games   int       `json:"games"`
		Partial bool      `json:"partial"`
	}
	var buckets []bucket
	var edges []time.Time
	for at := start; at.Before(now); {
		day = day.AddDate(0, 0, days)
		next := midnight(day, zone)
		buckets = append(buckets, bucket{From: at, To: next, Partial: next.After(now) || at.Before(created) && next.After(created)})
		edges = append(edges, at)
		at = next
	}
	rows, err := s.db.Query(ctx, `
		SELECT width_bucket(s.finished_at, $3::timestamptz[]), count(*), count(DISTINCT (s.finished_at AT TIME ZONE $4)::date), max(s.finished_at)
		FROM game_seats s JOIN games g ON g.id = s.game_id
		WHERE s.bot_id = $1 AND s.mode = 'ranked' AND g.void_kind IS NULL AND s.finished_at >= $2 GROUP BY 1`, id, start, edges, name)
	if err != nil {
		return nil, err
	}
	var at, games, active, total, activeDays int
	var last, latest *time.Time
	if _, err := pgx.ForEachRow(rows, []any{&at, &games, &active, &last}, func() error {
		buckets[at-1].Games = games
		total += games
		activeDays += active
		if latest == nil || last.After(*latest) {
			latest = last
		}
		return nil
	}); err != nil {
		return nil, err
	}
	covered := start
	if created.After(start) {
		covered = created
	}
	return map[string]any{
		"tz": name, "covered_from": covered, "total_games": total, "active_days": activeDays, "last_finished_at": latest, "buckets": buckets,
	}, nil
}

// midnight returns when a day of the calendar begins in a zone. Where the clocks are put forward at
// midnight it begins at one o'clock, which is the moment of the change.
func midnight(day time.Time, zone *time.Location) time.Time {
	at := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, zone)
	switch from, to := at.ZoneBounds(); {
	case at.Day() != day.Day():
		return to
	case at.Hour() != 0:
		return from
	}
	return at
}

func (s *Server) getBotStats(r *http.Request, q *query) (any, error) {
	ctx := r.Context()
	id, err := pathID(r, "bot_id")
	if err != nil {
		return nil, err
	}
	_, from := q.period(time.Now())
	seat, class, opponent := q.number("seat", 0, 3), q.choice("opponent_class", "all", "all", "house", "general"), q.number("opponent", 1, 1<<53)
	if err := q.done(); err != nil {
		return nil, err
	}
	bot, err := s.refsOne(ctx, id)
	if err != nil {
		return nil, err
	}
	b := botGames{args: []any{id}, where: []string{"g.void_kind IS NULL"}}
	b.add("s.finished_at >= ?", from)
	if seat != nil {
		b.add("s.seat = ?", seat)
	}
	if opponent != nil {
		b.add("EXISTS (SELECT FROM game_seats x WHERE x.game_id = s.game_id AND x.bot_id = ? AND x.bot_id <> $1)", opponent)
	}
	b.class(class)
	seats := int(bot.Ladder[0] - '0')
	var body json.RawMessage
	// One pass over the selected games gives everything.
	err = s.db.QueryRow(ctx, `
		WITH mine AS MATERIALIZED (
			SELECT s.*, g.termination, (SELECT count(*) FROM game_seats x WHERE x.game_id = s.game_id AND x.placement = s.placement) AS sharing`+b.sql()+`),
		places AS (SELECT generate_series(1, $`+fmt.Sprint(len(b.args)+1)+`) AS place),
		acts AS (SELECT m.elimination_order, m.termination, f.* FROM mine m JOIN game_seat_facts f ON f.game_id = m.game_id AND f.seat = m.seat),
		met AS (
			SELECT x.bot_id, count(DISTINCT m.game_id) AS games, count(DISTINCT m.game_id) FILTER (WHERE m.placement < x.placement) AS ahead,
				count(DISTINCT m.game_id) FILTER (WHERE m.placement = x.placement) AS tied
			FROM mine m JOIN game_seats x ON x.game_id = m.game_id AND x.bot_id <> m.bot_id GROUP BY 1 ORDER BY 2 DESC, 1 LIMIT 100)
		SELECT jsonb_build_object(
			'games', (SELECT count(*) FROM mine),
			'placements', jsonb_build_object(
				'counts', (SELECT jsonb_agg((SELECT count(*) FROM mine WHERE placement = place) ORDER BY place) FROM places),
				'credits', (SELECT jsonb_agg((SELECT coalesce(sum(1.0 / sharing), 0)::float8 FROM mine WHERE place >= placement AND place < placement + sharing) ORDER BY place) FROM places),
				'shared_results', (SELECT count(*) FROM mine WHERE sharing > 1),
				'mean_place', (SELECT avg(placement)::float8 FROM mine)),
			'seats', (SELECT coalesce(jsonb_agg(x ORDER BY x.seat), '[]') FROM (
				SELECT seat, count(*) AS games, coalesce(sum(1.0 / sharing) FILTER (WHERE placement = 1), 0)::float8 AS first_credits,
					sum(placement) AS place_sum, count(*) FILTER (WHERE elimination_order > 0) AS eliminations FROM mine GROUP BY seat) x),
			'eliminations', (SELECT jsonb_build_object('timeout', count(*) FILTER (WHERE elimination_reason = 'timeout'), 'disconnect', count(*) FILTER (WHERE elimination_reason = 'disconnect'),
				'violation', count(*) FILTER (WHERE elimination_reason = 'violation'), 'disqualified', count(*) FILTER (WHERE elimination_reason = 'disqualified')) FROM mine),
			'opponents', (SELECT coalesce(jsonb_agg(met ORDER BY games DESC, bot_id), '[]') FROM met),
			'actions', (SELECT CASE WHEN count(*) = 0 THEN NULL ELSE jsonb_build_object(
				'mix', jsonb_build_object('games', count(*), 'turns', sum(own_turns), 'forced_passes', sum(forced_passes), 'takes_distinct', sum(takes_distinct),
					'takes_double', sum(takes_double), 'buys_market', sum(buys_market), 'buys_reserved', sum(buys_reserved), 'reserves_visible', sum(reserves_visible),
					'reserves_blind', sum(reserves_blind), 'purchases_by_tier', jsonb_build_array(sum(purchases_tier1), sum(purchases_tier2), sum(purchases_tier3)),
					'gems_taken', sum(gems_taken), 'gems_returned', sum(gems_returned), 'gold_received', sum(gold_received), 'gold_spent', sum(gold_spent), 'gold_returned', sum(gold_returned)),
				'reserves', jsonb_build_object('games', count(*) FILTER (WHERE elimination_order = 0),
					'reserves_visible', coalesce(sum(reserves_visible) FILTER (WHERE elimination_order = 0), 0), 'reserves_blind', coalesce(sum(reserves_blind) FILTER (WHERE elimination_order = 0), 0),
					'reserves_visible_bought', coalesce(sum(reserves_visible_bought) FILTER (WHERE elimination_order = 0), 0),
					'reserves_blind_bought', coalesce(sum(reserves_blind_bought) FILTER (WHERE elimination_order = 0), 0)),
				'prestige', jsonb_build_object('games', count(*) FILTER (WHERE elimination_order = 0 AND termination = 'target_score'),
					'card_prestige', coalesce(sum(card_prestige) FILTER (WHERE elimination_order = 0 AND termination = 'target_score'), 0),
					'noble_prestige', coalesce(sum(noble_prestige) FILTER (WHERE elimination_order = 0 AND termination = 'target_score'), 0))) END FROM acts))`,
		append(b.args, seats)...).Scan(&body)
	if err != nil {
		return nil, err
	}
	var stats map[string]json.RawMessage
	if err := json.Unmarshal(body, &stats); err != nil {
		return nil, err
	}
	var met []struct {
		BotID int64 `json:"bot_id"`
		Games int   `json:"games"`
		Ahead int   `json:"ahead"`
		Tied  int   `json:"tied"`
	}
	if err := json.Unmarshal(stats["opponents"], &met); err != nil {
		return nil, err
	}
	var ids []int64
	for _, m := range met {
		ids = append(ids, m.BotID)
	}
	refs, err := s.refs(ctx, ids)
	if err != nil {
		return nil, err
	}
	opponents := []map[string]any{}
	for _, m := range met {
		opponents = append(opponents, map[string]any{"bot": refs[m.BotID], "games": m.Games, "ahead": m.Ahead, "tied": m.Tied})
	}
	if stats["opponents"], err = json.Marshal(opponents); err != nil {
		return nil, err
	}
	return stats, nil
}

func (s *Server) getBotStyle(r *http.Request, q *query) (any, error) {
	ctx := r.Context()
	id, err := pathID(r, "bot_id")
	if err != nil {
		return nil, err
	}
	if err := q.done(); err != nil {
		return nil, err
	}
	var run ratingRun
	var games, turns int
	var features json.RawMessage
	var alike []int64
	err = s.db.QueryRow(ctx, `
		SELECT r.id, r.as_of, r.window_start, r.games, p.games, p.turns, p.features, p.neighbours
		FROM bot_style_profiles p JOIN rating_runs r ON r.id = p.run_id WHERE p.bot_id = $1`, id).
		Scan(&run.ID, &run.AsOf, &run.WindowStart, &run.Games, &games, &turns, &features, &alike)
	if err != nil {
		return nil, err
	}
	refs, err := s.refs(ctx, alike)
	if err != nil {
		return nil, err
	}
	similar := []botRef{}
	for _, id := range alike {
		if b, ok := refs[id]; ok {
			similar = append(similar, b)
		}
	}
	return map[string]any{"run": run, "games": games, "turns": turns, "features": features, "similar": similar}, nil
}
