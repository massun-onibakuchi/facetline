package arena

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/botclient"
	"github.com/massun-onibakuchi/facetline/server/internal/house"
	"github.com/massun-onibakuchi/facetline/server/internal/link"
	"github.com/massun-onibakuchi/facetline/server/internal/pgtest"
	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

func TestPublishedReportSeat(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	ref, err := engine.NewReferee(engine.RulesetFor(2), engine.TimeControl{InitialMS: 1000}, engine.Shuffle(2, rng), nil)
	if err != nil {
		t.Fatal(err)
	}
	ref.Forfeit(0, engine.Disconnect, 0)
	record := ref.Record()
	text := record.AppendJSON(nil, []byte(`{"game_id":7,"seq":1,"seats":[{"bot":1},{"bot":2}]}`))
	if _, err := Read(text, []byte(`{"reports":[{"seat":1,"decision":0,"report":{"nodes":10}}]}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(text, []byte(`{"reports":[{"seat":2,"decision":0,"report":{"nodes":10}}]}`)); err == nil {
		t.Fatal("accepted a report that would index past the game's seats during import")
	}
}

// hall is an arena under test, which can be stopped and started again at the same addresses.
type hall struct {
	t       *testing.T
	db      *pgtest.DB
	owner   *pgxpool.Pool
	journal string

	arena         *Arena
	stop          context.CancelFunc
	stopped       chan struct{}
	public, house *httptest.Server
	mu            sync.Mutex // guards arena while it is replaced
}

// open starts an arena in which house bots fill up a table at once. set changes further settings, as
// pairs of names and JSON values.
func open(t *testing.T, set ...string) *hall {
	h := &hall{t: t, db: pgtest.Open(t), journal: t.TempDir()}
	h.owner = h.db.As("")
	set = append([]string{"match_house_after_s", "0", "calibration_per_day", "0"}, set...)
	for i := 0; i < len(set); i += 2 {
		h.exec(`INSERT INTO settings_changes (key, value, announced_at, effective_at) VALUES ($1, $2, now() - interval '1 hour', now() - interval '1 hour')`,
			set[i], json.RawMessage(set[i+1]))
	}
	entrance := func(house bool) *httptest.Server {
		return httptest.NewServer(handler(func() *Arena { h.mu.Lock(); defer h.mu.Unlock(); return h.arena }, house))
	}
	h.start()
	h.public, h.house = entrance(false), entrance(true)
	t.Cleanup(func() {
		h.halt()
		h.public.Close()
		h.house.Close()
	})
	return h
}

func (h *hall) start() {
	h.t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	a, err := New(ctx, Config{
		DB: h.db.As("arena"), JournalDir: h.journal, PublicURL: "https://facetline.test", DataURL: "https://data.facetline.test",
		Registry: prometheus.NewRegistry(),
	})
	if err != nil {
		h.t.Fatal(err)
	}
	h.mu.Lock()
	h.arena, h.stop, h.stopped = a, cancel, make(chan struct{})
	h.mu.Unlock()
	go func() { a.Run(); close(h.stopped) }()
}

func (h *hall) halt() {
	h.stop()
	<-h.stopped
}

func (h *hall) url(s *httptest.Server) string {
	return "ws" + strings.TrimPrefix(s.URL, "http") + wire.Path
}

// bot registers a bot of a new account and returns its token.
func (h *hall) bot(name, ladder string, validated bool) string {
	h.t.Helper()
	token := "ggb_" + name
	hash := sha256.Sum256([]byte(token))
	var since *time.Time
	status := "pending"
	if validated {
		now := time.Now().Add(-time.Hour)
		since, status = &now, "active"
	}
	_, err := h.owner.Exec(context.Background(), `
		WITH owner AS (
			INSERT INTO accounts (github_id, github_id_hmac, login, login_key, github_created_at)
			VALUES (hashtext($1), $2, $1, $1, now() - interval '1 year') RETURNING id)
		INSERT INTO bots (account_id, ladder_id, name, name_key, token_hash, status, validated_at)
		SELECT id, $3, $1, $1, $2, $4::bot_status, $5 FROM owner`, name, hash[:], ladder, status, since)
	if err != nil {
		h.t.Fatal(err)
	}
	return token
}

// houseBots connects the staircase.
func (h *hall) houseBots() {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { house.Run(ctx, h.url(h.house), pgtest.HouseKey, 4); close(done) }()
	h.t.Cleanup(func() { cancel(); <-done })
}

func (h *hall) query(sql string, args ...any) (n int) {
	h.t.Helper()
	if err := h.owner.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		h.t.Fatal(err)
	}
	return n
}

func (h *hall) exec(sql string, args ...any) {
	h.t.Helper()
	if _, err := h.owner.Exec(context.Background(), sql, args...); err != nil {
		h.t.Fatal(err)
	}
}

// eventually waits for a query to return at least want.
func (h *hall) eventually(want int, sql string, args ...any) {
	h.t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for h.query(sql, args...) < want {
		if time.Now().After(deadline) {
			h.t.Fatalf("%s: still %d, want %d", sql, h.query(sql, args...), want)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func anyMove(_ context.Context, p *wire.Position) engine.Move {
	return p.Legal[rand.IntN(len(p.Legal))]
}

func TestPracticeValidatesABot(t *testing.T) {
	t.Parallel()
	h := open(t)
	h.houseBots()
	token := h.bot("newcomer", "3p", false)
	var end wire.GameEnd
	err := botclient.Run(t.Context(), botclient.Config{
		URL: h.url(h.public), Token: token, Practice: true, Games: 1, Decide: anyMove, Ended: func(e *wire.GameEnd) { end = *e },
	})
	if err != nil {
		t.Fatal(err)
	}
	if end.GameID == 0 || len(end.Seats) != 3 || end.Seats[0].Quick != nil {
		t.Errorf("game_end is %+v", end)
	}
	if h.query(`SELECT count(*) FROM bots WHERE name = 'newcomer' AND status = 'active' AND validated_at IS NOT NULL`) != 1 {
		t.Error("a clean practice game did not validate the bot")
	}
	if n := h.query(`SELECT count(*) FROM jobs WHERE kind = 'publish' OR kind = 'notify'`); n != 2 {
		t.Errorf("%d jobs, want one to publish and one to notify", n)
	}
	if n := h.query(`SELECT count(*) FROM quick_ratings WHERE last_seq IS NOT NULL`); n != 0 {
		t.Errorf("a practice game rated %d bots", n)
	}
}

// The hour's practice games belong to the account: two of its bots that wait together get no more.
func TestPracticeQuota(t *testing.T) {
	t.Parallel()
	h := open(t, "practice_per_hour", "1")
	for i, name := range []string{"ann", "ann-too", "ann-again"} {
		token := h.bot(name, "2p", true)
		h.exec(`UPDATE bots SET account_id = (SELECT account_id FROM bots WHERE name = 'ann') WHERE name = $1`, name)
		if i == 2 {
			h.eventually(1, `SELECT count(*) FROM games WHERE mode = 'practice' AND status = 'finished'`)
			h.halt() // what has been played is not forgotten with the process
			h.start()
		}
		ctx, leave := context.WithCancel(t.Context())
		gone := make(chan struct{})
		go func() {
			defer close(gone)
			botclient.Run(ctx, botclient.Config{URL: h.url(h.public), Token: token, Practice: true, Decide: anyMove})
		}()
		t.Cleanup(func() { leave(); <-gone })
		h.eventually(1, `SELECT count(*) FROM connection_log c JOIN bots b ON b.id = c.bot_id WHERE b.name = $1`, name)
		if i == 1 {
			time.Sleep(300 * time.Millisecond) // both wait by now
			h.houseBots()
		}
	}
	time.Sleep(2500 * time.Millisecond) // two rounds of matchmaking
	if n := h.query(`SELECT count(*) FROM games WHERE mode = 'practice'`); n != 1 {
		t.Errorf("an account with one practice game an hour got %d", n)
	}
}

// A policy that joins an open ladder fills no seats until its rating is settled, and then it does.
func TestNewPolicy(t *testing.T) {
	l := &ladder{id: "2p"}
	house := func(id int64, added, provisional, anchor bool) *bot {
		p := &profile{id: id, ladder: l.id, house: true, added: added, provisional: provisional, anchor: anchor}
		return &bot{profile: p, link: &link.WebSocket{}, wait: &waiting{left: 1}}
	}
	a := &Arena{bots: map[int64]*bot{1: house(1, false, true, false), 2: house(2, true, true, false), 3: house(3, true, false, false), 4: house(4, true, true, true)}}
	for calibrating, want := range map[bool][]int64{false: {1, 3, 4}, true: {1, 2, 3, 4}} {
		var got []int64
		for _, p := range a.policies(l, calibrating) {
			got = append(got, p.bot)
		}
		if !slices.Equal(got, want) {
			t.Errorf("calibrating %v: policies %v, want %v", calibrating, got, want)
		}
	}
}

func TestRankedGames(t *testing.T) {
	t.Parallel()
	h := open(t)
	var players sync.WaitGroup
	for _, name := range []string{"ann", "bob", "cat", "dan"} {
		token := h.bot(name, "2p", true)
		players.Go(func() {
			if err := botclient.Run(t.Context(), botclient.Config{URL: h.url(h.public), Token: token, Games: 3, Decide: anyMove}); err != nil {
				t.Error(name, err)
			}
		})
	}
	players.Wait()
	h.eventually(6, `SELECT count(*) FROM games WHERE status = 'finished' AND mode = 'ranked'`)
	if n := h.query(`SELECT count(*) FROM games WHERE status = 'finished'`); n > 7 {
		t.Errorf("%d games for four bots with three games each", n)
	}
	// The log has no holes, every seat of it is rated, and each rating is what its last game left.
	for what, sql := range map[string]string{
		"holes in the log": `SELECT max(seq) - count(*) FROM games WHERE seq IS NOT NULL`,
		"unrated seats":    `SELECT 2 * (SELECT count(*) FROM games WHERE seq IS NOT NULL) - count(*) FROM quick_rating_log`,
		"wrong ratings": `SELECT count(*) FROM quick_ratings q JOIN quick_rating_log l ON l.bot_id = q.bot_id AND l.seq = q.last_seq
			WHERE l.mu_after <> q.mu OR l.sigma_after <> q.sigma`,
		"records missing": `SELECT count(*) FROM games g WHERE status = 'finished' AND NOT EXISTS (SELECT FROM record_spool r WHERE r.game_id = g.id)`,
	} {
		if n := h.query(sql); n != 0 {
			t.Errorf("%s: %d", what, n)
		}
	}
}

// A bot that misses a ready_check is told that it no longer waits: only so does it know to ask again.
func TestMissedReadyCheck(t *testing.T) {
	t.Parallel()
	h := open(t, "ready_check_ms", "50")
	h.houseBots()
	ws, _, err := websocket.Dial(t.Context(), h.url(h.public), &websocket.DialOptions{HTTPHeader: http.Header{"Authorization": {"Bearer " + h.bot("ann", "2p", true)}}})
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	for checks := 0; checks < 2; {
		_, text, err := ws.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var m struct{ Type, Reason string }
		if err := json.Unmarshal(text, &m); err != nil {
			t.Fatal(err)
		}
		if m.Type == "notice" && m.Reason == "ready_timeout" {
			checks++
		} else if m.Type != "hello" {
			continue
		}
		if err := ws.Write(ctx, websocket.MessageText, []byte(`{"type":"ready","mode":"ranked","count":1}`)); err != nil {
			t.Fatal(err)
		}
	}
}

// A restart in the middle of games loses nothing: the bots come back and play on.
func TestRestart(t *testing.T) {
	t.Parallel()
	h := open(t)
	var players sync.WaitGroup
	for _, name := range []string{"ann", "bob"} {
		token := h.bot(name, "2p", true)
		players.Go(func() {
			err := botclient.Run(t.Context(), botclient.Config{URL: h.url(h.public), Token: token, Games: 1,
				Decide: func(ctx context.Context, p *wire.Position) engine.Move {
					time.Sleep(20 * time.Millisecond)
					return anyMove(ctx, p)
				}})
			if err != nil {
				t.Error(name, err)
			}
		})
	}
	h.eventually(1, `SELECT count(*) FROM games WHERE status = 'live'`)
	time.Sleep(500 * time.Millisecond)
	for range 2 {
		h.halt()
		h.start()
		time.Sleep(300 * time.Millisecond)
	}
	players.Wait()
	if n := h.query(`SELECT count(*) FROM games WHERE status = 'finished' AND termination <> 'arena_end'`); n != 1 {
		t.Errorf("%d games ran to their end", n)
	}
	if n := h.query(`SELECT count(*) FROM games WHERE status <> 'finished'`); n != 0 {
		t.Errorf("%d games were lost", n)
	}
}

// The database can go away while games run: they go on, and their results arrive later.
func TestDatabaseOutage(t *testing.T) {
	t.Parallel()
	h := open(t)
	var players sync.WaitGroup
	over := make(chan struct{}, 2)
	slowly := func(ctx context.Context, p *wire.Position) engine.Move {
		time.Sleep(5 * time.Millisecond) // the game must not be over before the database is
		return anyMove(ctx, p)
	}
	for _, name := range []string{"ann", "bob"} {
		token := h.bot(name, "2p", true)
		players.Go(func() {
			botclient.Run(t.Context(), botclient.Config{URL: h.url(h.public), Token: token, Games: 1, Decide: slowly, Ended: func(*wire.GameEnd) { over <- struct{}{} }})
		})
	}
	h.eventually(1, `SELECT count(*) FROM games WHERE status = 'live'`)
	h.exec(`REVOKE UPDATE ON ladders FROM facetline_arena`)
	h.exec(`REVOKE UPDATE (next_seq) ON ladders FROM facetline_arena`)
	select {
	case <-over:
		t.Error("a game ended before its result was stored")
	case <-time.After(3 * time.Second):
	}
	h.exec(`GRANT UPDATE (next_seq) ON ladders TO facetline_arena`)
	players.Wait()
	if n := h.query(`SELECT count(*) FROM games WHERE status = 'finished'`); n != 1 {
		t.Errorf("%d results", n)
	}
}

// A bot that goes away in the middle of a game loses its seat after the grace period and has to wait;
// the public status does not tell before the game is over.
func TestElimination(t *testing.T) {
	t.Parallel()
	h := open(t, "disconnect_grace_ms", "300")
	h.houseBots()
	token := h.bot("quitter", "3p", true)
	ctx, leave := context.WithCancel(t.Context())
	moves := 0
	botclient.Run(ctx, botclient.Config{URL: h.url(h.public), Token: token, Decide: func(ctx context.Context, p *wire.Position) engine.Move {
		if moves++; moves == 3 {
			leave()
		}
		return anyMove(ctx, p)
	}})
	h.eventually(1, `SELECT count(*) FROM bot_penalties p JOIN bots b ON b.id = p.bot_id WHERE b.name = 'quitter' AND p.until > now()`)
	h.eventually(1, `SELECT count(*) FROM games WHERE status = 'finished'`)
	var placement, order int
	var reason string
	err := h.owner.QueryRow(t.Context(), `
		SELECT s.placement, s.elimination_order, s.elimination_reason::text FROM game_seats s JOIN bots b ON b.id = s.bot_id WHERE b.name = 'quitter'`).
		Scan(&placement, &order, &reason)
	if err != nil {
		t.Fatal(err)
	}
	if placement != 3 || order != 1 || reason != "disconnect" {
		t.Errorf("place %d, order %d, reason %s", placement, order, reason)
	}
	if n := h.query(`SELECT count(*) FROM bot_penalties WHERE game_id IS NOT NULL`); n != 1 {
		t.Errorf("%d penalties know their game", n)
	}
}

// Whoever gets hold of a house bot's token cannot use it from outside.
func TestEntrances(t *testing.T) {
	t.Parallel()
	h := open(t)
	token := house.Token(pgtest.HouseKey, house.Staircase(2)[0].ID, "2p")
	if err := botclient.Run(t.Context(), botclient.Config{URL: h.url(h.public), Token: token, Games: 1, Decide: anyMove}); err == nil {
		t.Error("the public entrance let a house bot in")
	}
	if err := botclient.Run(t.Context(), botclient.Config{URL: h.url(h.house), Token: h.bot("ann", "2p", true), Games: 1, Decide: anyMove}); err == nil {
		t.Error("the house entrance let a user's bot in")
	}
}

// A new token takes the old connection down, but not one that was made with it already.
func TestNewToken(t *testing.T) {
	t.Parallel()
	h := open(t)
	old, changed := h.bot("ann", "2p", true), "ggb_new"
	ctx, leave := context.WithCancel(t.Context())
	defer leave()
	connect := func(token string) chan error {
		over := make(chan error, 1)
		go func() {
			over <- botclient.Run(ctx, botclient.Config{URL: h.url(h.public), Token: token, Decide: anyMove})
		}()
		return over
	}
	first := connect(old)
	h.eventually(1, `SELECT count(*) FROM connection_log`)
	drop := func(applied int) {
		h.exec(`INSERT INTO arena_commands (kind, payload) SELECT 'drop_bot', jsonb_build_object('bot_id', id) FROM bots WHERE name = 'ann'`)
		h.eventually(applied, `SELECT count(*) FROM arena_commands WHERE applied_at IS NOT NULL`)
	}
	hash := sha256.Sum256([]byte(changed))
	h.exec(`UPDATE bots SET token_hash = $1 WHERE name = 'ann'`, hash[:])
	drop(1)
	if err := <-first; err == nil {
		t.Error("the old token still plays")
	}
	second := connect(changed)
	h.eventually(2, `SELECT count(*) FROM connection_log`)
	drop(2)
	select {
	case err := <-second:
		t.Errorf("the new token was turned away: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
}

func TestDisqualify(t *testing.T) {
	t.Parallel()
	h := open(t)
	h.houseBots()
	token := h.bot("cheat", "2p", true)
	ctx, leave := context.WithCancel(t.Context())
	defer leave()
	go botclient.Run(ctx, botclient.Config{URL: h.url(h.public), Token: token, Decide: func(ctx context.Context, p *wire.Position) engine.Move {
		<-ctx.Done()
		return p.Legal[0]
	}})
	var order struct {
		GameID int64 `json:"game_id"`
		Seat   int   `json:"seat"`
	}
	// The row of a game is there before the arena can find the game.
	for deadline := time.Now().Add(20 * time.Second); order.GameID == 0; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the bot got no game")
		}
		h.arena.mu.Lock()
		for id, g := range h.arena.games {
			for i, s := range g.opening.Seats {
				if s.Name == "cheat" {
					order.GameID, order.Seat = id, i
				}
			}
		}
		h.arena.mu.Unlock()
	}
	payload, _ := json.Marshal(order)
	h.exec(`INSERT INTO arena_commands (kind, payload) VALUES ('disqualify', $1)`, payload)
	h.eventually(1, `SELECT count(*) FROM game_seats WHERE elimination_reason = 'disqualified' AND placement = 2`)
	if n := h.query(`SELECT count(*) FROM bot_penalties`); n != 0 {
		t.Errorf("%d automatic penalties for a decision of staff", n)
	}
}

// When most owners lose their connection at once nobody is eliminated for it.
func TestOutage(t *testing.T) {
	t.Parallel()
	h := open(t, "disconnect_grace_ms", "1500")
	h.houseBots()
	ctx, cut := context.WithCancel(t.Context())
	defer cut()
	slow := func(ctx context.Context, p *wire.Position) engine.Move {
		time.Sleep(10 * time.Millisecond)
		return anyMove(ctx, p)
	}
	var tokens []string
	for _, name := range []string{"ann", "bob", "cat"} {
		tokens = append(tokens, h.bot(name, "3p", true))
		go botclient.Run(ctx, botclient.Config{URL: h.url(h.public), Token: tokens[len(tokens)-1], Decide: slow})
	}
	h.eventually(1, `SELECT count(*) FROM games WHERE status = 'live'`)
	time.Sleep(300 * time.Millisecond)
	cut()
	time.Sleep(3 * time.Second)
	var players sync.WaitGroup
	for _, token := range tokens {
		players.Go(func() {
			botclient.Run(t.Context(), botclient.Config{URL: h.url(h.public), Token: token, Games: 1, Decide: slow})
		})
	}
	players.Wait()
	if n := h.query(`SELECT count(*) FROM game_seats WHERE elimination_order > 0`); n != 0 {
		t.Errorf("%d seats were given up", n)
	}
}
