package web

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/names"
	"github.com/massun-onibakuchi/facetline/server/internal/rating"
	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

func (s *Server) getStatus(r *http.Request, q *query) (any, error) {
	if err := q.done(); err != nil {
		return nil, err
	}
	status, counts, err := s.activity(r.Context())
	if err != nil {
		return nil, err
	}
	type maintenance struct {
		StartsAt time.Time `json:"starts_at"`
		Note     string    `json:"note"`
	}
	var planned *maintenance
	rows, err := s.db.Query(r.Context(), `
		SELECT effective_at, title_en FROM announcements WHERE kind = 'maintenance' AND effective_at > now() ORDER BY effective_at LIMIT 1`)
	if err != nil {
		return nil, err
	}
	var m maintenance
	if _, err := pgx.ForEachRow(rows, []any{&m.StartsAt, &m.Note}, func() error { planned = &m; return nil }); err != nil {
		return nil, err
	}
	return map[string]any{
		"server_time": time.Now().UTC().Truncate(time.Second), "region": s.Region, "arena": status, "ladders": counts,
		"protocol": wire.Protocol, "build": s.Build, "maintenance": planned,
	}, nil
}

// activity returns what the arena is doing and every ladder's counts, which are null while the arena
// cannot be heard.
func (s *Server) activity(ctx context.Context) (status string, counts []ladderCounts, err error) {
	rows, err := s.db.Query(ctx, `SELECT id FROM ladders ORDER BY id`)
	if err != nil {
		return "", nil, err
	}
	ladders, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return "", nil, err
	}
	status, live := s.relay.counts()
	counts = make([]ladderCounts, len(ladders))
	for i, id := range ladders {
		counts[i].Ladder = id
		if c, ok := live[id]; ok {
			counts[i].Waiting, counts[i].Live = &c.Waiting, &c.Live
		}
	}
	return status, counts, nil
}

func (s *Server) listLadders(r *http.Request, q *query) (any, error) {
	if err := q.done(); err != nil {
		return nil, err
	}
	_, counts, err := s.activity(r.Context())
	if err != nil {
		return nil, err
	}
	type ladder struct {
		ID          string             `json:"id"`
		Seats       int                `json:"seats"`
		Ruleset     wire.Ruleset       `json:"ruleset"`
		TimeControl engine.TimeControl `json:"time_control"`
		Counts      ladderCounts       `json:"counts"`
		Anchor      *botRef            `json:"anchor"`
		Run         *ratingRun         `json:"run"`
	}
	rows, err := s.db.Query(r.Context(), `SELECT id, seats, initial_ms, increment_ms, coalesce(anchor_bot_id, 0) FROM ladders ORDER BY id`)
	if err != nil {
		return nil, err
	}
	ladders := []ladder{}
	var anchors []int64
	var l ladder
	var anchor int64
	if _, err := pgx.ForEachRow(rows, []any{&l.ID, &l.Seats, &l.TimeControl.InitialMS, &l.TimeControl.IncrementMS, &anchor}, func() error {
		l.Ruleset, l.Counts = s.contracts(l.Seats), counts[len(ladders)]
		ladders, anchors = append(ladders, l), append(anchors, anchor)
		return nil
	}); err != nil {
		return nil, err
	}
	bots, err := s.refs(r.Context(), anchors)
	if err != nil {
		return nil, err
	}
	for i := range ladders {
		if b, ok := bots[anchors[i]]; ok {
			ladders[i].Anchor = &b
		}
		if ladders[i].Run, err = s.currentRun(r.Context(), ladders[i].ID); err != nil {
			return nil, err
		}
	}
	return map[string]any{"ladders": ladders}, nil
}

// officialSQL selects the columns of an officialRating, of a row o of a run r. official scans them.
const officialSQL = ` o.rating, o.ci_low, o.ci_high, o.rank, o.rank_low, o.rank_high, o.listing::text, r.as_of `

func (o *officialRating) official() []any {
	return []any{&o.Rating, &o.Low, &o.High, &o.Rank, &o.RankLow, &o.RankHigh, &o.Listing, &o.AsOf}
}

// fullRanking is how many ranked bots a ladder needs to do without house bots (PRD [RAT-6]), and the
// most a chart compares.
const fullRanking = 8

// standingSQL is the condition that a row o of a run, of bot b of account a, stands in the official
// ranking: as a ranked bot or, where the parameter named fill is true, as a house bot without rank.
func standingSQL(fill string) string {
	return ` (o.listing = 'listed' AND ` + eligible + ` OR ` + fill + ` AND o.listing = 'house' AND b.status <> 'retired') `
}

func (s *Server) getStandings(r *http.Request, q *query) (any, error) {
	ctx, ladder := r.Context(), r.PathValue("ladder")
	search, best, fill, limit := q.text("q", 39), q.flag("top_per_owner"), q.choice("fill", "", "house"), q.limit()
	// A page keeps to the run its list began with, so that no row is skipped or seen twice.
	var after struct {
		Run    int64   `json:"r"`
		House  bool    `json:"h"`
		Rating float64 `json:"m"`
		Bot    int64   `json:"b"`
	}
	follows := q.cursor(&after)
	if err := q.done(); err != nil {
		return nil, err
	}
	var run *ratingRun
	var err error
	if follows {
		run, err = s.run(ctx, after.Run)
	} else {
		run, err = s.currentRun(ctx, ladder)
	}
	if err != nil {
		return nil, err
	}
	type row struct {
		Bot              botRef         `json:"bot"`
		Official         officialRating `json:"official"`
		Games            int            `json:"games"`
		PlacementCredits []float64      `json:"placement_credits"`
		Eliminations     int            `json:"eliminations"`
		LastPlayedAt     *time.Time     `json:"last_played_at"`
		HouseGames       int            `json:"house_games"`
		GeneralGames     int            `json:"general_games"`
		GeneralOwners    int            `json:"general_owners"`
	}
	type domain struct {
		Min float64 `json:"min"`
		Max float64 `json:"max"`
	}
	answer := struct {
		Ladder string     `json:"ladder"`
		Run    *ratingRun `json:"run"`
		Ranked int        `json:"ranked"`
		Total  int        `json:"total"`
		Domain *domain    `json:"domain"`
		Rows   []row      `json:"rows"`
		Next   *string    `json:"next"`
	}{Ladder: ladder, Run: run, Rows: []row{}}
	if run == nil {
		return answer, nil
	}
	// Ranks follow the ratings, so one order serves the ranked bots and the house bots after them.
	rows, err := s.db.Query(ctx, `
		WITH standing AS (
			SELECT o.*, b.account_id, b.name_key, a.login_key FROM official_ratings o JOIN bots b ON b.id = o.bot_id JOIN accounts a ON a.id = b.account_id
			WHERE o.run_id = $1 AND `+standingSQL("$9")+`),
		wanted AS (
			SELECT * FROM standing x WHERE ($2 = '' OR x.name_key LIKE $2 OR x.login_key LIKE $2)
				AND (x.rank IS NOT NULL OR (SELECT count(rank) FROM standing) < $10)
				AND NOT ($3 AND EXISTS (SELECT FROM standing y WHERE y.account_id = x.account_id AND (y.rank, y.bot_id) < (x.rank, x.bot_id)))),
		page AS (
			SELECT * FROM wanted WHERE NOT $4 OR (rank IS NULL, -rating, bot_id) > ($5, $6, $7) ORDER BY rank IS NULL, -rating, bot_id LIMIT $8)
		SELECT (SELECT count(rank) FROM standing), (SELECT count(*) FROM wanted), (SELECT min(ci_low) FROM wanted), (SELECT max(ci_high) FROM wanted),
			`+refSQL+`,`+officialSQL+`, o.games, o.placement_credits::float8[], o.eliminations, o.last_played_at, o.house_games, o.general_games, o.general_owners
		FROM page o JOIN rating_runs r ON r.id = o.run_id JOIN bots b ON b.id = o.bot_id JOIN accounts a ON a.id = b.account_id
		ORDER BY o.rank IS NULL, -o.rating, o.bot_id`,
		run.ID, pattern(search), best != nil && *best, follows, after.House, -after.Rating, after.Bot, limit+1, fill == "house", fullRanking)
	if err != nil {
		return nil, err
	}
	var x row
	var d domain
	into := append([]any{&answer.Ranked, &answer.Total, &d.Min, &d.Max}, x.Bot.ref()...)
	into = append(append(into, x.Official.official()...),
		&x.Games, &x.PlacementCredits, &x.Eliminations, &x.LastPlayedAt, &x.HouseGames, &x.GeneralGames, &x.GeneralOwners)
	if _, err := pgx.ForEachRow(rows, into, func() error {
		answer.Domain = &d
		answer.Rows = append(answer.Rows, x)
		x.PlacementCredits, x.LastPlayedAt = nil, nil
		return nil
	}); err != nil {
		return nil, err
	}
	if len(answer.Rows) == 0 { // so the rows could not say how many are ranked
		return answer, s.db.QueryRow(ctx, `
			SELECT count(*) FROM official_ratings o JOIN bots b ON b.id = o.bot_id JOIN accounts a ON a.id = b.account_id
			WHERE o.run_id = $1 AND o.listing = 'listed' AND `+eligible, run.ID).Scan(&answer.Ranked)
	}
	if len(answer.Rows) > limit {
		answer.Rows = answer.Rows[:limit]
		last := answer.Rows[limit-1]
		after.Run, after.House, after.Rating, after.Bot = run.ID, last.Official.Rank == nil, last.Official.Rating, last.Bot.ID
		answer.Next = q.next(after)
	}
	return answer, nil
}

// pattern is the LIKE pattern for a search text, or "" for none.
func pattern(text string) string {
	if text == "" {
		return ""
	}
	return like(names.Key(text))
}

// volumeSQL selects the columns behind the volume conditions, of a bot b and its row o in the run $1,
// which may be missing. The last is how many other owners have a bot that meets the first condition,
// which needs $2 games and $3 recent ones.
const volumeSQL = ` coalesce(o.games, 0), coalesce(o.games_7d, 0), coalesce(o.house_games, 0), coalesce(o.general_games, 0), coalesce(o.general_owners, 0),
	(SELECT count(DISTINCT y.account_id) FROM official_ratings x JOIN bots y ON y.id = x.bot_id
	 WHERE x.run_id = $1 AND x.listing <> 'house' AND x.games >= $2 AND x.games_7d >= $3 AND y.account_id <> b.account_id) `

type volume struct {
	estimate rating.Estimate
	rivals   int
}

func (v *volume) columns() []any {
	return []any{&v.estimate.Games, &v.estimate.Recent, &v.estimate.House, &v.estimate.General, &v.estimate.Owners, &v.rivals}
}

// unmet says why a bot has no rank.
func (v *volume) unmet(c *rating.ListingConditions, eligible bool, listing string) (string, []string) {
	switch {
	case !eligible:
		return "inactive", []string{"inactive"}
	case listing == "review":
		return "review", []string{"review"}
	case listing == "listed":
		return "listed", []string{}
	}
	return "few_games", c.Volume(&v.estimate, v.rivals)
}

// quickSQL is the condition that a bot b of account a, with its row o in the current run, which may be
// missing, is on the list of quick ratings: every general bot, or where the parameter named unlisted is
// true, those without a place in the official ranking.
func quickSQL(unlisted string) string {
	return ` (b.kind = 'user' AND b.status <> 'retired' AND NOT (` + unlisted + ` AND coalesce(o.listing = 'listed', false) AND ` + eligible + `)) `
}

func (s *Server) getQuickStandings(r *http.Request, q *query) (any, error) {
	ctx, ladder := r.Context(), r.PathValue("ladder")
	search, unlisted, limit := q.text("q", 39), q.flag("unlisted"), q.limit()
	var after struct {
		Mu  float64 `json:"m"`
		Bot int64   `json:"b"`
	}
	follows := q.cursor(&after)
	if err := q.done(); err != nil {
		return nil, err
	}
	run, err := s.currentRun(ctx, ladder)
	if err != nil {
		return nil, err
	}
	settings, err := s.settings.get(ctx)
	if err != nil {
		return nil, err
	}
	type row struct {
		Bot     botRef      `json:"bot"`
		Quick   quickRating `json:"quick"`
		Games   int         `json:"games"`
		Rank    *int        `json:"rank"`
		Listing string      `json:"listing"`
		Unmet   []string    `json:"unmet"`
	}
	var id int64
	if run != nil {
		id = run.ID
	}
	rows, err := s.db.Query(ctx, `
		SELECT `+refSQL+`, q.mu, q.sigma, q.last_game_at,`+eligible+`, coalesce(o.listing::text, ''), o.rank,`+volumeSQL+`
		FROM bots b JOIN accounts a ON a.id = b.account_id JOIN quick_ratings q ON q.bot_id = b.id
		LEFT JOIN official_ratings o ON o.run_id = $1 AND o.bot_id = b.id
		WHERE b.ladder_id = $4 AND `+quickSQL("$10")+`
			AND ($5 = '' OR b.name_key LIKE $5 OR a.login_key LIKE $5) AND (NOT $6 OR (q.mu, b.id) < ($7, $8))
		ORDER BY q.mu DESC, b.id DESC LIMIT $9`,
		id, settings.Listing.Games, settings.Listing.RecentGames, ladder, pattern(search), follows, after.Mu, after.Bot, limit+1, unlisted != nil && *unlisted)
	if err != nil {
		return nil, err
	}
	all := []row{}
	var x row
	var mu rating.Quick
	var last *time.Time
	var may bool
	var listing string
	var rank *int
	var v volume
	into := append(append(x.Bot.ref(), &mu.Mu, &mu.Sigma, &last, &may, &listing, &rank), v.columns()...)
	now := time.Now()
	if _, err := pgx.ForEachRow(rows, into, func() error {
		mu.LastGame = time.Time{}
		if last != nil {
			mu.LastGame = *last
		}
		x.Quick, x.Games = quickOf(&settings.Quick, mu, now), v.estimate.Games
		x.Listing, x.Unmet = v.unmet(&settings.Listing, may, listing)
		x.Rank = nil
		if x.Listing == "listed" {
			x.Rank = rank
		}
		rank = nil
		all = append(all, x)
		return nil
	}); err != nil {
		return nil, err
	}
	var next *string
	if len(all) > limit {
		all = all[:limit]
		after.Mu, after.Bot = all[limit-1].Quick.Rating, all[limit-1].Bot.ID
		next = q.next(after)
	}
	return map[string]any{"run": run, "rows": all, "next": next}, nil
}

func (s *Server) getHouseStandings(r *http.Request, q *query) (any, error) {
	ctx, ladder := r.Context(), r.PathValue("ladder")
	if err := q.done(); err != nil {
		return nil, err
	}
	run, err := s.currentRun(ctx, ladder)
	if err != nil {
		return nil, err
	}
	settings, err := s.settings.get(ctx)
	if err != nil {
		return nil, err
	}
	type row struct {
		Bot      botRef          `json:"bot"`
		Policy   string          `json:"policy"`
		Anchor   bool            `json:"anchor"`
		Official *officialRating `json:"official"`
		Quick    quickRating     `json:"quick"`
	}
	rows, err := s.db.Query(ctx, `
		SELECT `+refSQL+`, b.policy_id, l.anchor_bot_id IS NOT DISTINCT FROM b.id, q.mu, q.sigma, o.rating, o.ci_low, o.ci_high, r.as_of
		FROM bots b JOIN accounts a ON a.id = b.account_id JOIN ladders l ON l.id = b.ladder_id LEFT JOIN quick_ratings q ON q.bot_id = b.id
		LEFT JOIN official_ratings o ON o.run_id = l.current_run_id AND o.bot_id = b.id LEFT JOIN rating_runs r ON r.id = o.run_id
		WHERE b.ladder_id = $1 AND b.kind = 'house' AND b.status <> 'retired' ORDER BY coalesce(o.rating, q.mu) DESC NULLS LAST, b.id`, ladder)
	if err != nil {
		return nil, err
	}
	all := []row{}
	var x row
	var mu, sigma, rated, low, high *float64
	var asOf *time.Time
	if _, err := pgx.ForEachRow(rows, append(x.Bot.ref(), &x.Policy, &x.Anchor, &mu, &sigma, &rated, &low, &high, &asOf), func() error {
		quick := settings.Quick.Start(rating.ClassOf(true, x.Anchor))
		if mu != nil {
			quick.Mu, quick.Sigma = *mu, *sigma
		}
		x.Quick, x.Official = quickOf(&settings.Quick, quick, time.Now()), nil
		if rated != nil {
			x.Official = &officialRating{Rating: *rated, Low: *low, High: *high, Listing: "house", AsOf: *asOf}
		}
		all = append(all, x)
		return nil
	}); err != nil {
		return nil, err
	}
	return map[string]any{"run": run, "rows": all}, nil
}

type ratingPoint struct {
	AsOf   time.Time `json:"as_of"`
	Rating float64   `json:"rating"`
	Low    float64   `json:"low"`
	High   float64   `json:"high"`
	Rank   *int      `json:"rank"`
}

// ratingPoints reads the official ratings of bots over time, oldest first: of every step, the last run.
func (s *Server) ratingPoints(ctx context.Context, ladder string, bots []int64, from time.Time, step time.Duration) (map[int64][]ratingPoint, error) {
	rows, err := s.db.Query(ctx, `
		SELECT o.bot_id, r.as_of, round(o.rating::numeric, 1)::float8, round(o.ci_low::numeric, 1)::float8, round(o.ci_high::numeric, 1)::float8, o.rank
		FROM (SELECT DISTINCT ON (date_bin($4, as_of, 'epoch')) id, as_of FROM rating_runs
			WHERE ladder_id = $2 AND as_of >= $3 AND status = 'published' ORDER BY date_bin($4, as_of, 'epoch'), as_of DESC) r
		JOIN official_ratings o ON o.run_id = r.id AND o.bot_id = ANY($1) ORDER BY r.as_of`, bots, ladder, from, step)
	if err != nil {
		return nil, err
	}
	points := map[int64][]ratingPoint{}
	var bot int64
	var p ratingPoint
	_, err = pgx.ForEachRow(rows, []any{&bot, &p.AsOf, &p.Rating, &p.Low, &p.High, &p.Rank}, func() error {
		points[bot] = append(points[bot], p)
		p.Rank = nil
		return nil
	})
	return points, err
}

func (s *Server) getRatingHistory(r *http.Request, q *query) (any, error) {
	ctx, ladder := r.Context(), r.PathValue("ladder")
	bots, fill := q.ids("bot", fullRanking), q.choice("fill", "", "house")
	period, from := q.period(time.Now())
	if err := q.done(); err != nil {
		return nil, err
	}
	run, err := s.currentRun(ctx, ladder)
	if err != nil {
		return nil, err
	}
	if len(bots) == 0 && run != nil {
		if bots, err = s.topBots(ctx, run.ID, fullRanking, fill == "house"); err != nil {
			return nil, err
		}
	}
	refs, err := s.refs(ctx, bots)
	if err != nil {
		return nil, err
	}
	step := 6 * time.Hour // eight bots by the hour would be more points than a chart has pixels
	if period == "7d" {
		step = time.Hour
	}
	points, err := s.ratingPoints(ctx, ladder, bots, from, step)
	if err != nil {
		return nil, err
	}
	type series struct {
		Bot    botRef        `json:"bot"`
		Points []ratingPoint `json:"points"`
	}
	all := []series{}
	for _, id := range bots {
		if b, ok := refs[id]; ok && b.Ladder == ladder {
			all = append(all, series{b, append([]ratingPoint{}, points[id]...)})
		}
	}
	return map[string]any{"ladder": ladder, "period": period, "series": all}, nil
}

// quickSteps are the distances there can be between the points of a quick rating's line.
var quickSteps = []time.Duration{5 * time.Minute, 15 * time.Minute, time.Hour, 6 * time.Hour, 24 * time.Hour, 48 * time.Hour}

// quickStep returns the shortest step that gives a line over a span at most 200 points.
func quickStep(span time.Duration) time.Duration {
	for _, step := range quickSteps {
		if span <= 200*step {
			return step
		}
	}
	return quickSteps[len(quickSteps)-1]
}

func (s *Server) getQuickRatingHistory(r *http.Request, q *query) (any, error) {
	ctx, ladder, now := r.Context(), r.PathValue("ladder"), time.Now()
	bots, unlisted := q.ids("bot", fullRanking), q.flag("unlisted")
	period, from := q.period(now)
	if err := q.done(); err != nil {
		return nil, err
	}
	run, err := s.currentRun(ctx, ladder)
	if err != nil {
		return nil, err
	}
	if len(bots) == 0 {
		var id int64
		if run != nil {
			id = run.ID
		}
		rows, err := s.db.Query(ctx, `
			SELECT b.id FROM bots b JOIN accounts a ON a.id = b.account_id JOIN quick_ratings q ON q.bot_id = b.id
			LEFT JOIN official_ratings o ON o.run_id = $1 AND o.bot_id = b.id
			WHERE b.ladder_id = $2 AND `+quickSQL("$5")+` AND q.last_game_at >= $3
			ORDER BY q.mu DESC, b.id DESC LIMIT $4`, id, ladder, from, fullRanking, unlisted != nil && *unlisted)
		if err != nil {
			return nil, err
		}
		if bots, err = pgx.CollectRows(rows, pgx.RowTo[int64]); err != nil {
			return nil, err
		}
	}
	refs, err := s.refs(ctx, bots)
	if err != nil {
		return nil, err
	}
	points, err := s.quickPoints(ctx, ladder, bots, from, now)
	if err != nil {
		return nil, err
	}
	type series struct {
		Bot    botRef       `json:"bot"`
		Points []quickPoint `json:"points"`
	}
	all := []series{}
	for _, id := range bots {
		if b, ok := refs[id]; ok && b.Ladder == ladder {
			all = append(all, series{b, append([]quickPoint{}, points[id]...)})
		}
	}
	return map[string]any{"ladder": ladder, "period": period, "series": all}, nil
}

// quickPoints reads the quick ratings of bots over time, oldest first: of every step, the one after the
// last game. The step fits the time since the first game, so that the line of a new bot has its detail.
func (s *Server) quickPoints(ctx context.Context, ladder string, bots []int64, from, to time.Time) (map[int64][]quickPoint, error) {
	var first *time.Time
	if err := s.db.QueryRow(ctx, `
		SELECT min(x.finished_at) FROM unnest($1::bigint[]) AS b (id) CROSS JOIN LATERAL (
			SELECT finished_at FROM game_seats WHERE bot_id = b.id AND mode <> 'practice' AND finished_at >= $2 ORDER BY finished_at LIMIT 1) x`,
		bots, from).Scan(&first); err != nil || first == nil {
		return nil, err
	}
	// One index probe for each bot and step: the cost does not grow with the games played.
	rows, err := s.db.Query(ctx, `
		SELECT b.id, p.* FROM bots b
		CROSS JOIN generate_series(date_bin($4, $3, 'epoch'), $5, $4) AS step (start)
		CROSS JOIN LATERAL (
			SELECT s.game_id, l.seq, s.finished_at, round(l.mu_after::numeric, 3)::float8, round(l.sigma_after::numeric, 3)::float8
			FROM game_seats s JOIN games g ON g.id = s.game_id JOIN quick_rating_log l ON l.ladder_id = g.ladder_id AND l.seq = g.seq AND l.seat = s.seat
			WHERE s.bot_id = b.id AND s.finished_at >= greatest(step.start, $3) AND s.finished_at < step.start + $4
			ORDER BY s.finished_at DESC, s.game_id DESC LIMIT 1) p
		WHERE b.id = ANY($1) AND b.ladder_id = $2 ORDER BY b.id, step.start`, bots, ladder, *first, quickStep(to.Sub(*first)), to)
	if err != nil {
		return nil, err
	}
	points := map[int64][]quickPoint{}
	var bot int64
	var p quickPoint
	_, err = pgx.ForEachRow(rows, []any{&bot, &p.GameID, &p.Seq, &p.FinishedAt, &p.Rating, &p.Sigma}, func() error {
		points[bot] = append(points[bot], p)
		return nil
	})
	return points, err
}

// topBots returns the first listed bots of a run and, if house bots may fill the places left, the
// strongest of those after them.
func (s *Server) topBots(ctx context.Context, run int64, most int, house bool) ([]int64, error) {
	rows, err := s.db.Query(ctx, `
		SELECT o.bot_id FROM official_ratings o JOIN bots b ON b.id = o.bot_id JOIN accounts a ON a.id = b.account_id
		WHERE o.run_id = $1 AND `+standingSQL("$3")+`
		ORDER BY o.rank NULLS LAST, o.rating DESC, o.bot_id LIMIT $2`, run, most, house)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

func (s *Server) getHeadToHead(r *http.Request, q *query) (any, error) {
	ctx, ladder := r.Context(), r.PathValue("ladder")
	bots := q.ids("bot", 24)
	if err := q.done(); err != nil {
		return nil, err
	}
	run, err := s.currentRun(ctx, ladder)
	if err != nil {
		return nil, err
	}
	if len(bots) == 0 && run != nil {
		if bots, err = s.topBots(ctx, run.ID, 12, false); err != nil {
			return nil, err
		}
	}
	refs, err := s.refs(ctx, bots)
	if err != nil {
		return nil, err
	}
	shown := []botRef{}
	for _, id := range bots {
		if b, ok := refs[id]; ok && b.Ladder == ladder {
			shown = append(shown, b)
		}
	}
	type cell struct {
		Bot      int64 `json:"bot"`
		Opponent int64 `json:"opponent"`
		Games    int   `json:"games"`
		Ahead    int   `json:"ahead"`
		Tied     int   `json:"tied"`
	}
	rows, err := s.db.Query(ctx, `
		SELECT bot_id, opponent_id, games, ahead, tied FROM head_to_head
		WHERE ladder_id = $1 AND bot_id = ANY($2) AND opponent_id = ANY($2) ORDER BY bot_id, opponent_id`, ladder, bots)
	if err != nil {
		return nil, err
	}
	cells, err := pgx.CollectRows(rows, pgx.RowToStructByPos[cell])
	if err != nil {
		return nil, err
	}
	return map[string]any{"run": run, "bots": shown, "cells": append([]cell{}, cells...)}, nil
}

func (s *Server) getRatingHealth(r *http.Request, q *query) (any, error) {
	ctx, ladder := r.Context(), r.PathValue("ladder")
	if err := q.done(); err != nil {
		return nil, err
	}
	run, err := s.currentRun(ctx, ladder)
	if err != nil {
		return nil, err
	}
	stored := struct {
		ByDifference []json.RawMessage `json:"by_difference"`
		QuickGap     []json.RawMessage `json:"quick_gap"`
		House        []struct {
			Bot           int64   `json:"bot"`
			Pairs         int     `json:"pairs"`
			Predicted     float64 `json:"predicted"`
			Observed      float64 `json:"observed"`
			StandardError float64 `json:"standard_error"`
		} `json:"house"`
	}{ByDifference: []json.RawMessage{}, QuickGap: []json.RawMessage{}}
	house := []map[string]any{}
	if run != nil {
		if err := s.db.QueryRow(ctx, `SELECT coalesce(health, '{}') FROM rating_runs WHERE id = $1`, run.ID).Scan(&stored); err != nil {
			return nil, err
		}
		var ids []int64
		for _, h := range stored.House {
			ids = append(ids, h.Bot)
		}
		refs, err := s.refs(ctx, ids)
		if err != nil {
			return nil, err
		}
		for _, h := range stored.House {
			house = append(house, map[string]any{
				"bot": refs[h.Bot], "pairs": h.Pairs, "predicted": h.Predicted, "observed": h.Observed, "standard_error": h.StandardError,
			})
		}
	}
	return map[string]any{"run": run, "by_difference": stored.ByDifference, "quick_gap": stored.QuickGap, "house": house}, nil
}

func (s *Server) listRecomputations(r *http.Request, q *query) (any, error) {
	ctx, ladder := r.Context(), r.PathValue("ladder")
	before := int64(1) << 62
	q.cursor(&before)
	if err := q.done(); err != nil {
		return nil, err
	}
	if _, err := s.currentRun(ctx, ladder); err != nil {
		return nil, err
	}
	type recomputation struct {
		ID            int64      `json:"id"`
		Ladder        string     `json:"ladder"`
		Reason        string     `json:"reason"`
		FromSeq       int64      `json:"from_seq"`
		GamesChanged  int        `json:"games_changed"`
		GamesReplayed int        `json:"games_replayed"`
		StartedAt     time.Time  `json:"started_at"`
		FinishedAt    *time.Time `json:"finished_at"`
	}
	const page = 30
	rows, err := s.db.Query(ctx, `
		SELECT id, ladder_id, reason, from_seq, games_changed, games_replayed, started_at, finished_at FROM rating_recomputations
		WHERE ladder_id = $1 AND id < $2 ORDER BY id DESC LIMIT $3`, ladder, before, page+1)
	if err != nil {
		return nil, err
	}
	all, err := pgx.CollectRows(rows, pgx.RowToStructByPos[recomputation])
	if err != nil {
		return nil, err
	}
	all, next := paged(q, all, page, func(r recomputation) any { return r.ID })
	return map[string]any{"recomputations": all, "next": next}, nil
}

// paged cuts a list that was read with one more than a page holds, and makes the cursor of the next
// page from its last item.
func paged[T any](q *query, items []T, page int, cursor func(T) any) ([]T, *string) {
	if len(items) <= page {
		return append([]T{}, items...), nil
	}
	return items[:page], q.next(cursor(items[page-1]))
}
