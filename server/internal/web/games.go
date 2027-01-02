package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/objects"
	"github.com/massun-onibakuchi/facetline/server/internal/standin"
)

// gameSQL selects the columns of finished games g, one row per seat; scanGames gathers them. The
// quick rating's change is that of today's calculation, and absent for a void game.
const gameSQL = `
	SELECT g.id, g.ladder_id, g.seats, g.mode::text, g.status::text, g.started_at, g.finished_at, coalesce(g.decisions, 0), coalesce(g.turns, 0), g.rating_band,
		g.termination::text, g.void_kind::text, g.seq IS NOT NULL AND NOT g.quick_excluded, g.upset_p::float8, g.comeback_deficit,
		s.seat, s.prestige, s.elimination_reason::text, s.placement, s.purchased_cards, q.mu_before, q.mu_after,` + refSQL + `
	FROM games g LEFT JOIN game_seats s ON s.game_id = g.id LEFT JOIN bots b ON b.id = s.bot_id LEFT JOIN accounts a ON a.id = b.account_id
	LEFT JOIN quick_rating_log q ON q.ladder_id = g.ladder_id AND q.seq = g.seq AND q.seat = s.seat `

func (s *Server) scanGames(ctx context.Context, sql string, args ...any) ([]game, error) {
	rows, err := s.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	all := []game{}
	for rows.Next() {
		var g game
		var low *int16
		var input bool
		var seat, prestige, placement, cards *int
		var reason, name, ladder, kind, login, avatar *string
		var before, after *float64
		var bot, account *int64
		var staff *bool
		if err := rows.Scan(&g.ID, &g.Ladder, &g.Seats, &g.Mode, &g.Status, &g.StartedAt, &g.FinishedAt, &g.Decision, &g.Turn, &low,
			&g.Termination, &g.Void, &input, &g.UpsetP, &g.ComebackDeficit, &seat, &prestige, &reason, &placement, &cards, &before, &after,
			&bot, &name, &ladder, &kind, &account, &login, &avatar, &staff); err != nil {
			return nil, err
		}
		if len(all) == 0 || all[len(all)-1].ID != g.ID {
			g.Band, g.QuickInput, g.Players = bandOf(low), &input, []gameSeat{}
			all = append(all, g)
		}
		if seat == nil {
			continue // lost with its host: nobody knows who sat there
		}
		p := gameSeat{Seat: *seat, Prestige: *prestige, Eliminated: reason, Placement: *placement, PurchasedCards: cards,
			Bot: &botRef{ID: *bot, Name: *name, Ladder: *ladder, Kind: *kind, Owner: owner{ID: *account, Login: *login, AvatarURL: avatar, Staff: *staff}}}
		if before != nil && g.Void == nil {
			p.Quick = &quickChange{*before, *after}
		}
		last := &all[len(all)-1]
		last.Players = append(last.Players, p)
	}
	return all, rows.Err()
}

// matching returns the bots whose name, or whose owner's, holds a text. Where more match than anybody
// would look through, it takes the ones that played last.
func (s *Server) matching(ctx context.Context, text string) ([]int64, error) {
	rows, err := s.db.Query(ctx, `
		SELECT b.id FROM bots b JOIN accounts a ON a.id = b.account_id LEFT JOIN quick_ratings q ON q.bot_id = b.id
		WHERE b.name_key LIKE $1 OR a.login_key LIKE $1 ORDER BY q.last_game_at DESC NULLS LAST, b.id LIMIT 200`, pattern(text))
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	return append([]int64{}, ids...), err
}

func (s *Server) getArena(r *http.Request, q *query) (any, error) {
	status, seats, search, limit := q.choice("status", "all", "all", "live", "finished"), q.number("seats", 2, 4), q.text("q", 39), q.limit()
	before := int64(1) << 62
	q.cursor(&before)
	if status == "live" && search != "" {
		q.fail("q", "live games have no names")
	}
	if err := q.done(); err != nil {
		return nil, err
	}
	return s.arenaPage(r.Context(), status, seats, search, before, limit, q.next)
}

type arenaPage struct {
	Activity []ladderCounts `json:"activity"`
	Tiles    []game         `json:"tiles"`
	Next     *string        `json:"next"`
}

// arenaPage mixes live and finished ranked games, newest table first.
func (s *Server) arenaPage(ctx context.Context, status string, seats *int, search string, before int64, limit int, next func(any) *string) (*arenaPage, error) {
	_, counts, err := s.activity(ctx)
	if err != nil {
		return nil, err
	}
	var tiles []game
	if status != "finished" && search == "" {
		tiles = s.relay.current(before, seats)
	}
	if status != "live" {
		filters := `g.mode = 'ranked' AND g.status = 'finished' AND g.void_kind IS NULL AND g.id < $1 AND ($2::int IS NULL OR g.seats = $2)`
		args := []any{before, seats, limit + 1}
		if search != "" {
			bots, err := s.matching(ctx, search)
			if err != nil {
				return nil, err
			}
			filters += ` AND EXISTS (SELECT FROM game_seats x WHERE x.game_id = g.id AND x.bot_id = ANY($4))`
			args = append(args, bots)
		}
		finished, err := s.scanGames(ctx, gameSQL+`WHERE g.id IN (SELECT g.id FROM games g WHERE `+filters+` ORDER BY g.id DESC LIMIT $3) ORDER BY g.id DESC, s.seat`, args...)
		if err != nil {
			return nil, err
		}
		// A game may be stored already and still be live to the relay for a moment.
		tiles = slices.DeleteFunc(tiles, func(t game) bool { return slices.ContainsFunc(finished, func(f game) bool { return f.ID == t.ID }) })
		tiles = append(tiles, finished...)
		slices.SortFunc(tiles, func(a, b game) int { return int(b.ID - a.ID) })
	}
	page := &arenaPage{Activity: counts, Tiles: append([]game{}, tiles...)}
	if len(tiles) > limit {
		page.Tiles, page.Next = page.Tiles[:limit], next(tiles[limit-1].ID)
	}
	return page, nil
}

// front keeps the first page of the grid for a second, for all the streams that start with it.
type front struct {
	mu    sync.Mutex
	at    time.Time
	frame *frame
}

func (f *front) get(ctx context.Context, s *Server) (*frame, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if time.Since(f.at) < time.Second {
		return f.frame, nil
	}
	started := time.Now()
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, "/v1/arena", nil)
	if err != nil {
		return nil, err
	}
	page, err := s.arenaPage(ctx, "all", nil, "", 1<<62, 30, s.query(r).next)
	if err != nil {
		return nil, err
	}
	f.at, f.frame = started, event("sync", "", page)
	return f.frame, nil
}

// forget makes the next stream read the page anew.
func (f *front) forget() {
	go func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.at = time.Time{}
	}()
}

func (s *Server) listGames(r *http.Request, q *query) (any, error) {
	ctx := r.Context()
	ladder, bots, owners, search := q.text("ladder", 16), q.ids("bot", 8), q.ids("owner", 8), q.text("q", 39)
	from, to, termination := q.time("from"), q.time("to"), q.choice("termination", "", "target_score", "turn_cap", "arena_end")
	placement, highlight := q.number("placement", 1, 4), q.choice("highlight", "", "upset", "comeback")
	mode, void, limit := q.choice("mode", "ranked", "ranked", "calibration"), q.choice("void", "exclude", "exclude", "only"), q.limit()
	named := len(bots) > 0 || len(owners) > 0 || search != ""
	if placement != nil && !named {
		q.fail("placement", "whose? Give bot, owner or q as well")
	}
	var after struct {
		At time.Time `json:"t"`
		ID int64     `json:"g"`
	}
	follows := q.cursor(&after)
	if err := q.done(); err != nil {
		return nil, err
	}
	var where []string
	var args []any
	add := func(condition string, value any) {
		args = append(args, value)
		where = append(where, strings.ReplaceAll(condition, "?", fmt.Sprintf("$%d", len(args))))
	}
	add("g.mode = ?::game_mode", mode)
	where = append(where, "g.status = 'finished'", map[string]string{"exclude": "g.void_kind IS NULL", "only": "g.void_kind IS NOT NULL"}[void])
	if ladder != "" {
		add("g.ladder_id = ?", ladder)
	}
	if from != nil {
		add("g.finished_at >= ?", from)
	}
	if to != nil {
		add("g.finished_at < ?", to)
	}
	if termination != "" {
		add("g.termination = ?::game_termination", termination)
	}
	switch highlight {
	case "upset":
		where = append(where, "g.upset_p < 0.2")
	case "comeback":
		where = append(where, "g.comeback_deficit >= 6")
	}
	var picked string
	if !named {
		if follows {
			add("g.id < ?", after.ID)
		}
		args = append(args, limit+1)
		picked = fmt.Sprintf(`SELECT g.id FROM games g WHERE %s ORDER BY g.id DESC LIMIT $%d`, strings.Join(where, " AND "), len(args))
	} else {
		if search != "" {
			found, err := s.matching(ctx, search)
			if err != nil {
				return nil, err
			}
			bots = append(bots, found...)
		}
		// Each bot's history is one index scan: take a page from each and the newest of all.
		args = append(args, bots, owners, limit+1)
		n := len(args)
		seat := "true"
		if placement != nil {
			args = append(args, *placement)
			seat = fmt.Sprintf("s.placement = $%d", len(args))
		}
		if follows {
			args = append(args, after.At, after.ID)
			seat += fmt.Sprintf(" AND (s.finished_at, s.game_id) < ($%d, $%d)", len(args)-1, len(args))
		}
		picked = fmt.Sprintf(`
			SELECT DISTINCT page.game_id, page.finished_at FROM (SELECT id FROM bots WHERE id = ANY($%d) OR account_id = ANY($%d)) who CROSS JOIN LATERAL (
				SELECT DISTINCT s.game_id, s.finished_at FROM game_seats s JOIN games g ON g.id = s.game_id -- a house bot may have had two seats
				WHERE s.bot_id = who.id AND %s AND %s ORDER BY s.finished_at DESC, s.game_id DESC LIMIT $%d) page
			ORDER BY page.finished_at DESC, page.game_id DESC LIMIT $%d`, n-2, n-1, seat, strings.Join(where, " AND "), n, n)
		picked = "SELECT game_id FROM (" + picked + ") newest"
	}
	order := "g.id DESC"
	if named {
		order = "g.finished_at DESC, g.id DESC"
	}
	games, err := s.scanGames(ctx, gameSQL+`WHERE g.id IN (`+picked+`) ORDER BY `+order+`, s.seat`, args...)
	if err != nil {
		return nil, err
	}
	games, next := paged(q, games, limit, func(g game) any {
		after.ID = g.ID
		if g.FinishedAt != nil {
			after.At = *g.FinishedAt
		}
		return after
	})
	return map[string]any{"games": games, "next": next}, nil
}

// reportsSQL is the condition that the published game g has thought reports. They exist for 400 days.
const reportsSQL = `(g.has_reports AND g.finished_at > now() - interval '400 days')`

// finished returns a stored game. Practice games are nobody's business: it does not find them.
func (s *Server) finished(ctx context.Context, id int64) (*gameDetail, error) {
	return s.stored(ctx, publicSQL, id)
}

// publicSQL is the condition that anybody may see the game g.
const publicSQL = `g.mode <> 'practice'`

// stored returns the game $1 once it is over, if a condition on it holds.
func (s *Server) stored(ctx context.Context, condition string, args ...any) (*gameDetail, error) {
	games, err := s.scanGames(ctx, gameSQL+`WHERE g.id = $1 AND g.status <> 'live' AND `+condition+` ORDER BY s.seat`, args...)
	if err != nil {
		return nil, err
	}
	if len(games) == 0 {
		return nil, errNotFound
	}
	d := &gameDetail{game: games[0]}
	id := d.ID
	var reports bool
	var rules string
	if err := s.db.QueryRow(ctx, `SELECT ruleset_id, initial_ms, increment_ms, published_at IS NOT NULL, `+reportsSQL+` FROM games g WHERE id = $1`, id).
		Scan(&rules, &d.TimeControl.InitialMS, &d.TimeControl.IncrementMS, &d.Published, &reports); err != nil {
		return nil, err
	}
	if d.Ruleset, err = s.ruleset(rules); err != nil {
		return nil, err
	}
	d.Result = []byte("null")
	if d.Termination != nil {
		result := engine.Result{}
		if err := result.Termination.UnmarshalText([]byte(*d.Termination)); err != nil {
			return nil, err
		}
		for _, p := range d.Players {
			result.Placements = append(result.Placements, uint8(p.Placement))
			result.Prestige = append(result.Prestige, uint8(p.Prestige))
			result.Purchased = append(result.Purchased, uint8(*p.PurchasedCards))
		}
		rows, err := s.db.Query(ctx, `
			SELECT seat, elimination_reason::text, elimination_decision FROM game_seats WHERE game_id = $1 AND elimination_order > 0 ORDER BY elimination_order`, id)
		if err != nil {
			return nil, err
		}
		var out []engine.Elimination
		var e engine.Elimination
		var reason string
		if _, err := pgx.ForEachRow(rows, []any{&e.Seat, &reason, &e.Decision}, func() error {
			out = append(out, e)
			return out[len(out)-1].Reason.UnmarshalText([]byte(reason))
		}); err != nil {
			return nil, err
		}
		d.Result = engine.AppendResultJSON(nil, &result, out)
		if len(out) > 0 {
			policy := standin.Policy
			d.StandinPolicy = &policy
		}
	}
	if d.Published {
		link := func(file string) string {
			if d.Mode == "practice" {
				return fmt.Sprintf("%s/v1/me/games/%d/files/%s", s.PublicURL, id, file)
			}
			return s.DataURL + "/" + fileKeys[file](id)
		}
		d.Files = gameFiles{Record: link("record"), Replay: link("replay")}
		if reports {
			d.Files.Reports = link("reports")
		}
	}
	return d, nil
}

func (s *Server) getGame(r *http.Request, q *query) (any, error) {
	id, err := pathID(r, "game_id")
	if err != nil {
		return nil, err
	}
	if err := q.done(); err != nil {
		return nil, err
	}
	d, err := s.finished(r.Context(), id)
	if errors.Is(err, errNotFound) {
		if live, _, ok := s.relay.watch(id); ok && live.Status == "live" {
			return kept{2 * time.Second, live}, nil
		}
	}
	if err != nil {
		return nil, err
	}
	if d.Published {
		return kept{5 * time.Minute, d}, nil
	}
	return kept{2 * time.Second, d}, nil
}

// fileKeys names a game's files in the buckets by their names in the API.
var fileKeys = map[string]func(game int64) string{"record": objects.RecordKey, "replay": objects.ReplayKey, "reports": objects.ReportsKey}

// fileOf returns the key of a file of the game $1, if it exists and a condition on the game holds.
func (s *Server) fileOf(ctx context.Context, file, condition string, args ...any) (string, error) {
	key, ok := fileKeys[file]
	if !ok {
		return "", errNotFound
	}
	if file == "reports" {
		condition += ` AND ` + reportsSQL
	}
	var id int64
	err := s.db.QueryRow(ctx, `SELECT g.id FROM games g WHERE g.id = $1 AND g.published_at IS NOT NULL AND `+condition, args...).Scan(&id)
	return key(id), err
}

func (s *Server) getGameFile(r *http.Request, q *query) (any, error) {
	id, err := pathID(r, "game_id")
	if err != nil {
		return nil, err
	}
	if err := q.done(); err != nil {
		return nil, err
	}
	key, err := s.fileOf(r.Context(), r.PathValue("file"), publicSQL, id)
	return redirect(s.DataURL + "/" + key), err
}

func (s *Server) getGameSnapshot(r *http.Request, q *query) (any, error) {
	id, err := pathID(r, "game_id")
	if err != nil {
		return nil, err
	}
	if err := q.done(); err != nil {
		return nil, err
	}
	_, snapshot, ok := s.relay.watch(id)
	if !ok {
		return nil, errNotFound
	}
	return snapshot, nil
}
