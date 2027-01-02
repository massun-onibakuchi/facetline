package web

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/objects"
	"github.com/massun-onibakuchi/facetline/server/internal/rating"
	"github.com/massun-onibakuchi/facetline/server/internal/settings"
	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

// The schemas of api/openapi.yaml that several operations share.
type (
	owner struct {
		ID        int64   `json:"id"`
		Login     string  `json:"login"`
		AvatarURL *string `json:"avatar_url"`
		Staff     bool    `json:"staff"`
	}
	botRef struct {
		ID     int64  `json:"id"`
		Name   string `json:"name"`
		Ladder string `json:"ladder"`
		Kind   string `json:"kind"`
		Owner  owner  `json:"owner"`
	}
	quickRating struct {
		Rating      float64 `json:"rating"`
		Sigma       float64 `json:"sigma"`
		Low         float64 `json:"low"`
		High        float64 `json:"high"`
		Provisional bool    `json:"provisional"`
	}
	officialRating struct {
		Rating   float64   `json:"rating"`
		Low      float64   `json:"low"`
		High     float64   `json:"high"`
		Rank     *int      `json:"rank"`
		RankLow  *int      `json:"rank_low"`
		RankHigh *int      `json:"rank_high"`
		AsOf     time.Time `json:"as_of"`
	}
	ratingRun struct {
		ID          int64     `json:"id"`
		AsOf        time.Time `json:"as_of"`
		WindowStart time.Time `json:"window_start"`
		Games       int       `json:"games"`
	}
	ladderCounts struct {
		Ladder  string `json:"ladder"`
		Waiting *int   `json:"waiting"`
		Live    *int   `json:"live"`
	}
	band struct {
		Low  int `json:"low"`
		High int `json:"high"`
	}
	quickChange struct {
		Before float64 `json:"before"`
		After  float64 `json:"after"`
	}
	gameSeat struct {
		Seat           int          `json:"seat"`
		Prestige       int          `json:"prestige"`
		Eliminated     *string      `json:"eliminated"`
		Bot            *botRef      `json:"bot,omitempty"`
		Placement      int          `json:"placement,omitempty"`
		PurchasedCards *int         `json:"purchased_cards,omitempty"`
		Quick          *quickChange `json:"quick,omitempty"`
	}
	game struct {
		ID              int64      `json:"id"`
		Ladder          string     `json:"ladder"`
		Seats           int        `json:"seats"`
		Mode            string     `json:"mode"`
		Status          string     `json:"status"`
		StartedAt       time.Time  `json:"started_at"`
		FinishedAt      *time.Time `json:"finished_at"`
		Decision        int        `json:"decision"`
		Turn            int        `json:"turn"`
		Band            *band      `json:"band"`
		Termination     *string    `json:"termination"`
		Void            *string    `json:"void"`
		QuickInput      *bool      `json:"quick_input,omitempty"`
		UpsetP          *float64   `json:"upset_p"`
		ComebackDeficit *int       `json:"comeback_deficit"`
		Players         []gameSeat `json:"players"`
	}
	gameFiles struct {
		Record  string `json:"record,omitempty"`
		Replay  string `json:"replay,omitempty"`
		Reports string `json:"reports,omitempty"`
	}
	gameDetail struct {
		game
		Ruleset       wire.Ruleset       `json:"ruleset"`
		TimeControl   engine.TimeControl `json:"time_control"`
		Result        json.RawMessage    `json:"result"`
		Published     bool               `json:"published"`
		StandinPolicy *string            `json:"standin_policy"`
		Files         gameFiles          `json:"files"`
	}
)

func bandOf(low *int16) *band {
	if low == nil {
		return nil
	}
	return &band{int(*low), int(*low) + 200}
}

// quickOf makes the public form of a quick rating as it is now: idle time widens it.
func quickOf(c *rating.QuickConstants, class rating.Class, q rating.Quick, now time.Time) quickRating {
	sigma := c.Idle(class, q, now)
	return quickRating{Rating: q.Mu, Sigma: sigma, Low: q.Mu - 2*sigma, High: q.Mu + 2*sigma, Provisional: sigma > c.Provisional}
}

// refSQL selects the columns of a botRef, of a bot b and its account a. ref scans them.
const refSQL = ` b.id, b.name, b.ladder_id, b.kind::text, a.id, a.login, a.avatar_url, a.staff_affiliated `

func (b *botRef) ref() []any {
	return []any{&b.ID, &b.Name, &b.Ladder, &b.Kind, &b.Owner.ID, &b.Owner.Login, &b.Owner.AvatarURL, &b.Owner.Staff}
}

// sanctionInForce, of a sanction s, excludes warnings and sanctions that aren't in effect right now.
const sanctionInForce = `s.level <> 'warning' AND s.revoked_at IS NULL AND s.starts_at <= now() AND (s.ends_at IS NULL OR s.ends_at > now())`

const accountSuspended = `EXISTS (SELECT FROM sanctions s WHERE s.account_id = a.id AND ` + sanctionInForce + `)`

// botStatusSQL is the visible status of bot b of account a.
const botStatusSQL = `CASE WHEN b.status <> 'retired' AND ` + accountSuspended + ` THEN 'suspended' ELSE b.status::text END`

// eligible is the condition that a bot b of account a may be ranked right now. A run is up to an hour
// old; whoever has lost the right since is left out at once.
const eligible = ` (b.status = 'active' AND a.deleted_at IS NULL AND NOT ` + accountSuspended + `) `

// rankedSQL is the condition that a row o of a run, of bot b of account a, has a rank right now.
const rankedSQL = ` (o.rank IS NOT NULL AND ` + eligible + `) `

// unmetSQL selects why bot b of account a has no rank, from its row o of the current run, which is
// missing until a run has seen a game of the bot.
const unmetSQL = ` CASE WHEN b.kind = 'house' THEN '{}' WHEN NOT ` + eligible + ` THEN '{inactive}' ELSE coalesce(o.unmet, '{games}') END `

const refsSQL = `SELECT` + refSQL + `FROM bots b JOIN accounts a ON a.id = b.account_id WHERE b.id = ANY($1)`

// refs reads bots by id.
func (s *Server) refs(ctx context.Context, ids []int64) (map[int64]botRef, error) {
	return scanRefs(s.db.Query(ctx, refsSQL, ids))
}

func scanRefs(rows pgx.Rows, err error) (map[int64]botRef, error) {
	if err != nil {
		return nil, err
	}
	all := map[int64]botRef{}
	var b botRef
	_, err = pgx.ForEachRow(rows, b.ref(), func() error { all[b.ID] = b; return nil })
	return all, err
}

// currentRun returns the run a ladder's answers are read from, or nil before the first. It fails if
// there is no such ladder.
func (s *Server) currentRun(ctx context.Context, ladder string) (*ratingRun, error) {
	var id *int64
	var asOf, start *time.Time
	var games *int
	err := s.db.QueryRow(ctx, `
		SELECT r.id, r.as_of, r.window_start, r.games FROM ladders l LEFT JOIN rating_runs r ON r.id = l.current_run_id WHERE l.id = $1`, ladder).
		Scan(&id, &asOf, &start, &games)
	if err != nil || id == nil {
		return nil, err
	}
	return &ratingRun{*id, *asOf, *start, *games}, nil
}

// run is an earlier run by its id.
func (s *Server) run(ctx context.Context, id int64) (*ratingRun, error) {
	var r ratingRun
	err := s.db.QueryRow(ctx, `SELECT id, as_of, window_start, games FROM rating_runs WHERE id = $1`, id).Scan(&r.ID, &r.AsOf, &r.WindowStart, &r.Games)
	return &r, err
}

// ruleset describes a ruleset by its id, in the form of the protocol.
func (s *Server) ruleset(id string) (wire.Ruleset, error) {
	rules, ok := engine.LookupRuleset(id)
	if !ok {
		return wire.Ruleset{}, errors.New("web: the engine does not know ruleset " + id)
	}
	return wire.Contracts(rules, s.DataURL+"/"+objects.CatalogKey(engine.CatalogSHA256)), nil
}

// cached keeps the settings for a minute.
type cached struct {
	db      *pgxpool.Pool
	mu      sync.Mutex
	at      time.Time
	current settings.Settings
}

func (c *cached) get(ctx context.Context) (settings.Settings, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if now := time.Now(); now.Sub(c.at) > time.Minute {
		fresh, err := settings.Load(ctx, c.db, now)
		if err != nil {
			if c.at.IsZero() {
				return fresh, err
			}
			return c.current, nil // the old ones will do for a while
		}
		c.current, c.at = fresh, now
	}
	return c.current, nil
}
