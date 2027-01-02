package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/massun-onibakuchi/facetline/server/internal/rating"
	"github.com/massun-onibakuchi/facetline/server/internal/settings"
)

// contender is a bot of a ladder as an official run sees it.
type contender struct {
	rating.Rated
	id           int64
	name         string
	active       bool
	quick        *float64
	ranked       *bool  // whether the run before ranked it, nil if it had none
	review       string // the latest review of its results against house bots: open, upheld or cleared, or ""
	reviewed     *time.Time
	eliminations int
	lastGame     time.Time
}

type runWindow struct {
	id          int64
	start, asOf time.Time
}

// currentRunWindow reads the published run that downstream jobs work from.
func (w *Worker) currentRunWindow(ctx context.Context, ladder string) (run runWindow, err error) {
	err = w.db.QueryRow(ctx, `
		SELECT r.id, r.window_start, r.as_of FROM ladders l JOIN rating_runs r ON r.id = l.current_run_id WHERE l.id = $1`, ladder).
		Scan(&run.id, &run.start, &run.asOf)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return run, err
}

// official makes one simultaneous estimate of a ladder and everything that is read together with it:
// listing, ranks, pairwise results and the comparison of predictions with results.
func (w *Worker) official(ctx context.Context, j *job) error {
	asOf := time.Now().UTC().Truncate(time.Millisecond)
	s, err := settings.Load(ctx, w.db, asOf)
	if err != nil {
		return err
	}
	bots, err := w.contenders(ctx, j.key)
	if err != nil || len(bots) == 0 {
		return err
	}
	start := asOf.AddDate(0, 0, -s.Official.WindowDays)
	window, maxSeq, err := w.window(ctx, j.key, start, asOf, bots)
	if err != nil {
		return err
	}
	estimates := rating.Official(window, &s.Official, &s.Listing, rating.Seed(asOf), w.HeavyWorkers)

	unmet, doubts := list(&s.Listing, start, bots, window.Bots, estimates)
	ranks := make([]*rating.Rank, len(bots))
	var listed []int
	for b := range bots {
		if estimates[b].Resamples != nil && bots[b].Class == rating.General && len(unmet[b]) == 0 {
			listed = append(listed, b)
		}
	}
	for i, r := range rating.Ranks(estimates, listed) {
		ranks[listed[i]] = &r
	}
	health, err := json.Marshal(healthOf(window, estimates, bots))
	if err != nil {
		return err
	}
	constants, err := json.Marshal(map[string]any{"rating_official": s.Official, "rating_listing": s.Listing, "seed": rating.Seed(asOf)})
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, w.db, func(tx pgx.Tx) error {
		var run int64
		var last *time.Time
		err := tx.QueryRow(ctx, `SELECT r.as_of FROM ladders l LEFT JOIN rating_runs r ON r.id = l.current_run_id WHERE l.id = $1`, j.key).Scan(&last)
		if err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `
			INSERT INTO rating_runs (ladder_id, as_of, window_start, max_seq, games, constants, health, status, started_at, finished_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, 'published', $2, now()) RETURNING id`,
			j.key, asOf, start, maxSeq, len(window.Games), constants, health).Scan(&run)
		if err != nil {
			return err
		}
		batch := &pgx.Batch{}
		for b, e := range estimates {
			if e.Resamples == nil {
				continue
			}
			var rank, low, high *int
			if r := ranks[b]; r != nil {
				rank, low, high = &r.Rank, &r.Low, &r.High
			}
			batch.Queue(`
				INSERT INTO official_ratings (run_id, bot_id, rating, ci_low, ci_high, unmet, listing, rank, rank_low, rank_high, games, games_7d,
					house_games, general_games, general_owners, house_z, placement_credits, eliminations, last_played_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19)`,
				run, bots[b].id, e.Rating, e.Low, e.High, unmet[b], listing(bots[b].Class, unmet[b]), rank, low, high, e.Games, e.Recent,
				e.House, e.General, e.Owners, e.HouseZ, e.Credits[:seatsOf(window)], bots[b].eliminations, bots[b].lastGame)
			if was := bots[b].ranked; was != nil && *was != (rank != nil) {
				kind := "bot_listed"
				if *was {
					kind = "bot_unlisted"
				}
				tell(batch, bots[b].Owner, kind, map[string]any{"bot_id": bots[b].id, "bot": bots[b].name, "rank": rank, "unmet": unmet[b]})
			}
		}
		for _, b := range doubts {
			batch.Queue(`INSERT INTO listing_reviews (bot_id, opened_run_id, house_z) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, bots[b].id, run, estimates[b].HouseZ)
		}
		batch.Queue(`DELETE FROM head_to_head WHERE ladder_id = $1`, j.key)
		batch.Queue(`UPDATE ladders SET current_run_id = $2 WHERE id = $1`, j.key, run)
		for _, kind := range []string{"detect", "style"} {
			batch.Queue(`INSERT INTO jobs (kind, key) VALUES ($1, $2) ON CONFLICT (kind, key) DO UPDATE SET requested_at = now()`, kind, j.key)
		}
		if err := tx.SendBatch(ctx, batch).Close(); err != nil {
			return err
		}
		pairs := pairwise(window)
		_, err = tx.CopyFrom(ctx, pgx.Identifier{"head_to_head"}, []string{"ladder_id", "bot_id", "opponent_id", "games", "ahead", "tied"},
			pgx.CopyFromSlice(len(pairs), func(i int) ([]any, error) {
				p := pairs[i]
				return []any{j.key, bots[p.bot].id, bots[p.opponent].id, p.games, p.ahead, p.tied}, nil
			}))
		if err != nil {
			return err
		}
		if last != nil && last.UTC().Day() != asOf.Day() {
			return rankNews(ctx, tx, j.key, run, asOf)
		}
		return nil
	})
}

func seatsOf(w *rating.Window) int {
	if len(w.Games) == 0 {
		return 0
	}
	return len(w.Games[0].Seats)
}

// list says what keeps each bot from a rank, and which results against house bots staff have to look
// at. A decision of staff holds for as long as the games it was about are in the window.
func list(c *rating.ListingConditions, start time.Time, bots []contender, rated []rating.Rated, estimates []rating.Estimate) (unmet [][]string, doubts []int) {
	rivals := c.Rivals(rated, estimates)
	unmet = make([][]string, len(bots))
	for b := range bots {
		e, me := &estimates[b], &bots[b]
		unmet[b] = []string{}
		if e.Resamples == nil || me.Class != rating.General {
			continue
		}
		if !me.active {
			unmet[b] = []string{"inactive"}
			continue
		}
		if unmet[b] = c.Volume(e, rivals[b]); len(unmet[b]) > 0 {
			continue
		}
		decision := "" // of staff on games still in the window
		if me.reviewed != nil && me.reviewed.After(start) {
			decision = me.review
		}
		doubtful := e.HouseZ != nil && *e.HouseZ < c.HouseZ
		if me.review == "open" || decision == "upheld" || doubtful && decision == "" {
			unmet[b] = []string{"review"}
			if me.review != "open" && decision == "" {
				doubts = append(doubts, b)
			}
		}
	}
	return unmet, doubts
}

// listing is what the release before this one reads in place of rank and unmet.
func listing(class rating.Class, unmet []string) string {
	switch {
	case class != rating.General:
		return "house"
	case len(unmet) == 0:
		return "listed"
	case unmet[0] == "review" || unmet[0] == "inactive":
		return unmet[0]
	}
	return "provisional"
}

// contenders reads the bots of a ladder.
func (w *Worker) contenders(ctx context.Context, ladder string) ([]contender, error) {
	rows, err := w.db.Query(ctx, `
		SELECT b.id, b.account_id, b.name, b.kind = 'house', l.anchor_bot_id IS NOT DISTINCT FROM b.id,
			b.status = 'active' AND a.deleted_at IS NULL AND NOT EXISTS (
				SELECT FROM sanctions s WHERE s.account_id = a.id AND s.level <> 'warning' AND s.revoked_at IS NULL
					AND s.starts_at <= now() AND (s.ends_at IS NULL OR s.ends_at > now())),
			q.mu, CASE WHEN o.bot_id IS NOT NULL THEN o.rank IS NOT NULL END, CASE WHEN r.id IS NULL THEN '' ELSE coalesce(r.outcome, 'open') END, r.decided_at
		FROM bots b JOIN accounts a ON a.id = b.account_id JOIN ladders l ON l.id = b.ladder_id
		LEFT JOIN quick_ratings q ON q.bot_id = b.id
		LEFT JOIN official_ratings o ON o.run_id = l.current_run_id AND o.bot_id = b.id
		LEFT JOIN LATERAL (SELECT id, outcome, decided_at FROM listing_reviews WHERE bot_id = b.id ORDER BY opened_at DESC LIMIT 1) r ON true
		WHERE b.ladder_id = $1 ORDER BY b.id`, ladder)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (c contender, err error) {
		var house, anchor bool
		err = row.Scan(&c.id, &c.Owner, &c.name, &house, &anchor, &c.active, &c.quick, &c.ranked, &c.review, &c.reviewed)
		c.Class = rating.ClassOf(house, anchor)
		return c, err
	})
}

// window reads the valid games of a time range in the order of the log.
func (w *Worker) window(ctx context.Context, ladder string, from, to time.Time, bots []contender) (window *rating.Window, maxSeq int64, err error) {
	index := make(map[int64]int32, len(bots))
	window = &rating.Window{Bots: make([]rating.Rated, len(bots))}
	for b := range bots {
		index[bots[b].id] = int32(b)
		window.Bots[b] = bots[b].Rated
	}
	rows, err := w.db.Query(ctx, `
		SELECT g.seq, g.finished_at, array_agg(s.bot_id ORDER BY s.seat), array_agg(s.placement ORDER BY s.seat),
			array_agg(s.elimination_order > 0 ORDER BY s.seat)
		FROM games g JOIN game_seats s ON s.game_id = g.id
		WHERE g.ladder_id = $1 AND g.status = 'finished' AND g.mode IN ('ranked', 'calibration') AND g.void_kind IS NULL
			AND g.finished_at > $2 AND g.finished_at < $3
		GROUP BY g.id ORDER BY g.seq`, ladder, from, to)
	if err != nil {
		return nil, 0, err
	}
	var at time.Time
	var ids []int64
	var places []int16
	var out []bool
	_, err = pgx.ForEachRow(rows, []any{&maxSeq, &at, &ids, &places, &out}, func() error {
		game := rating.Played{Day: uint8(to.Sub(at) / (24 * time.Hour)), Seats: make([]rating.Entry, len(ids))}
		for i, id := range ids {
			b, ok := index[id]
			if !ok {
				return errors.New("jobs: a game names a bot of another ladder")
			}
			game.Seats[i] = rating.Entry{Bot: b, Place: uint8(places[i])}
			if at.After(bots[b].lastGame) {
				bots[b].lastGame = at
			}
			if out[i] {
				bots[b].eliminations++
			}
		}
		window.Games = append(window.Games, game)
		return nil
	})
	return window, maxSeq, err
}

type pairing struct {
	bot, opponent      int32
	games, ahead, tied int32
}

// pairwise counts, for every ordered pair of bots that met, who finished ahead. A policy in several
// seats counts with its best one.
func pairwise(w *rating.Window) []pairing {
	at := map[[2]int32]int{}
	var all []pairing
	var best [4]rating.Entry
	for _, g := range w.Games {
		n := 0
		for _, s := range g.Seats {
			i := slices.IndexFunc(best[:n], func(e rating.Entry) bool { return e.Bot == s.Bot })
			if i < 0 {
				best[n], n = s, n+1
			} else {
				best[i].Place = min(best[i].Place, s.Place)
			}
		}
		for _, a := range best[:n] {
			for _, b := range best[:n] {
				if a.Bot == b.Bot {
					continue
				}
				i, ok := at[[2]int32{a.Bot, b.Bot}]
				if !ok {
					i = len(all)
					at[[2]int32{a.Bot, b.Bot}] = i
					all = append(all, pairing{bot: a.Bot, opponent: b.Bot})
				}
				all[i].games++
				if a.Place < b.Place {
					all[i].ahead++
				} else if a.Place == b.Place {
					all[i].tied++
				}
			}
		}
	}
	return all
}

// health compares what the estimate predicts with what happened. It is stored with the run in the form
// of RatingHealth in api/openapi.yaml, with ids for bots.
type health struct {
	ByDifference []bucket      `json:"by_difference"`
	QuickGap     []gap         `json:"quick_gap"`
	House        []houseHealth `json:"house"`
}

type bucket struct {
	From      float64 `json:"from"`
	To        float64 `json:"to"`
	Pairs     int     `json:"pairs"`
	Predicted float64 `json:"predicted"`
	Observed  float64 `json:"observed"`
}

type gap struct {
	From float64 `json:"from"`
	To   float64 `json:"to"`
	Bots int     `json:"bots"`
}

type houseHealth struct {
	Bot           int64   `json:"bot"`
	Pairs         int     `json:"pairs"`
	Predicted     float64 `json:"predicted"`
	Observed      float64 `json:"observed"`
	StandardError float64 `json:"standard_error"`
}

const (
	differenceStep = 50.0
	differences    = 16 // the last one is open-ended
	gapStep        = 25.0
	gaps           = 8 // to each side
)

func healthOf(w *rating.Window, estimates []rating.Estimate, bots []contender) *health {
	h := &health{QuickGap: []gap{}, House: []houseHealth{}}
	buckets := make([]bucket, differences)
	house := make([]houseHealth, len(bots))
	for _, g := range w.Games {
		for i, a := range g.Seats {
			for _, b := range g.Seats[i+1:] {
				if a.Bot == b.Bot {
					continue
				}
				strong, weak := a, b
				if estimates[weak.Bot].Rating > estimates[strong.Bot].Rating {
					strong, weak = weak, strong
				}
				difference := estimates[strong.Bot].Rating - estimates[weak.Bot].Rating
				p, o := rating.Ahead(difference, 0), 0.5
				if strong.Place < weak.Place {
					o = 1
				} else if strong.Place > weak.Place {
					o = 0
				}
				at := &buckets[min(differences-1, int(difference/differenceStep))]
				at.Pairs++
				at.Predicted += p
				at.Observed += o
				for _, side := range []struct {
					me, other int32
					p, o      float64
				}{{strong.Bot, weak.Bot, p, o}, {weak.Bot, strong.Bot, 1 - p, 1 - o}} {
					if bots[side.me].Class != rating.General && bots[side.other].Class == rating.General {
						house[side.me].Pairs++
						house[side.me].Predicted += side.p
						house[side.me].Observed += side.o
					}
				}
			}
		}
	}
	for i, b := range buckets {
		if b.Pairs > 0 {
			b.From, b.To = float64(i)*differenceStep, float64(i+1)*differenceStep
			b.Predicted, b.Observed = b.Predicted/float64(b.Pairs), b.Observed/float64(b.Pairs)
			h.ByDifference = append(h.ByDifference, b)
		}
	}
	if h.ByDifference == nil {
		h.ByDifference = []bucket{}
	}
	apart := make([]int, 2*gaps)
	for b := range bots {
		if estimates[b].Resamples == nil {
			continue
		}
		if bots[b].Class != rating.General {
			x := house[b]
			x.Bot, x.StandardError = bots[b].id, estimates[b].Error
			if x.Pairs > 0 {
				x.Predicted, x.Observed = x.Predicted/float64(x.Pairs), x.Observed/float64(x.Pairs)
			}
			h.House = append(h.House, x)
		} else if bots[b].quick != nil {
			d := math.Floor((*bots[b].quick - estimates[b].Rating) / gapStep)
			apart[int(min(max(d, -gaps), gaps-1))+gaps]++
		}
	}
	for i, n := range apart {
		h.QuickGap = append(h.QuickGap, gap{From: float64(i-gaps) * gapStep, To: float64(i-gaps+1) * gapStep, Bots: n})
	}
	return h
}

// rankNews tells, with the first run of a day, whose rank differs from a day before.
func rankNews(ctx context.Context, tx pgx.Tx, ladder string, run int64, asOf time.Time) error {
	rows, err := tx.Query(ctx, `
		SELECT b.account_id, b.id, b.name, old.rank, new.rank
		FROM official_ratings new JOIN bots b ON b.id = new.bot_id
		JOIN official_ratings old ON old.bot_id = new.bot_id AND old.run_id = (
			SELECT id FROM rating_runs WHERE ladder_id = $1 AND as_of <= $3 AND status = 'published' ORDER BY as_of DESC LIMIT 1)
		WHERE new.run_id = $2 AND old.rank <> new.rank`, ladder, run, asOf.Add(-23*time.Hour))
	if err != nil {
		return err
	}
	batch := &pgx.Batch{}
	var account, bot int64
	var name string
	var before, after int
	_, err = pgx.ForEachRow(rows, []any{&account, &bot, &name, &before, &after}, func() error {
		tell(batch, account, "rank_changed", map[string]any{"bot_id": bot, "bot": name, "before": before, "after": after})
		return nil
	})
	if err != nil {
		return err
	}
	return tx.SendBatch(ctx, batch).Close()
}
