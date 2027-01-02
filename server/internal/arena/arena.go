// Package arena is the process bots connect to: it seats them, runs their games, stores the results
// and penalties, and tells spectators' servers what is public.
//
// One mutex guards who is connected, queued and playing. It is never held while waiting for the
// database, the disk or a table. A game's moves touch neither the database nor another game.
package arena

import (
	"context"
	cryptorand "crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/conduct"
	"github.com/massun-onibakuchi/facetline/server/internal/feed"
	"github.com/massun-onibakuchi/facetline/server/internal/link"
	"github.com/massun-onibakuchi/facetline/server/internal/settings"
	"github.com/massun-onibakuchi/facetline/server/internal/table"
	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

// Modes of a game, as in the game_mode type.
const (
	ranked      = "ranked"
	calibration = "calibration"
	practice    = "practice"
)

// Config is what an arena needs to run.
type Config struct {
	DB         *pgxpool.Pool
	JournalDir string
	PublicURL  string // of the web app and API
	DataURL    string // of the published files
	Registry   prometheus.Registerer
}

// Arena is the running process.
type Arena struct {
	config            Config
	store             store
	feed              *feed.Publisher
	metrics           *metrics
	badKeys, connects *perMinute

	background sync.WaitGroup
	ctx        context.Context // ends when the arena stops

	mu         sync.Mutex
	settings   settings.Settings
	quick      settings.QuickHistory
	ladders    []*ladder
	bots       map[int64]*bot
	games      map[int64]*game
	forming    int                   // tables on their way to become games
	rehearsals map[int64]int         // the practice tables among them, by owner
	rehearsed  map[int64][]time.Time // when an owner's practice games of the last hour ended, oldest first
	perIP      map[string]int        // connections
	links      int
	draining   bool
	stopping   bool
	outage     outage
}

// ladder is one ladder's queue-side state.
type ladder struct {
	id        string
	rules     engine.Ruleset
	control   engine.TimeControl
	met       map[[2]int64][]time.Time // when two owners shared a game in the last day
	calibrate time.Time                // when the next table of house bots is due
}

// bot is a registered bot that has connected since the arena started.
type bot struct {
	*profile
	serial   sync.Mutex // orders a bot's connections; taken before Arena.mu
	link     *link.WebSocket
	wait     *waiting
	check    *check
	games    map[int64]*game // in which it still plays
	busy     int             // seats it holds, or is about to
	record   conduct.Record
	meetings [][]mate // tables of its last ranked games, oldest first
	asks     int      // counts ready messages, so that only the last one counts
	chosen   table.Options
	unsaved  []conduct.Penalty // on their way to the database
	key      []byte            // hash of the token its link was opened with
	outdated bool              // games were voided while it played, so record and meetings have to be read again
}

// adopt takes over what the database says about the bot, except that it may not know the latest
// penalties yet.
func (b *bot) adopt(p *profile) {
	for _, u := range b.unsaved {
		if p.queueAfter == nil || p.queueAfter.Before(u.Until) {
			p.queueAfter = &u.Until
		}
		p.unproven = p.unproven || u.Kind == conduct.Revalidate
	}
	b.profile = p
}

// waiting is a standing ready.
type waiting struct {
	practice bool
	left     int
	options  table.Options
	since    time.Time
	held     bool // it has been told that no table forms for now
}

// check is a ready_check that is out.
type check struct {
	id      string
	ladder  *ladder
	members []*bot
	acked   map[int64]bool
	house   []*bot
	timer   *time.Timer
}

// New loads what the arena needs and takes up the games its predecessor left behind.
func New(ctx context.Context, config Config) (*Arena, error) {
	a := &Arena{
		config: config, store: store{config.DB}, ctx: ctx,
		bots: map[int64]*bot{}, games: map[int64]*game{}, rehearsals: map[int64]int{}, perIP: map[string]int{},
		badKeys: newPerMinute(maxBadKeys), connects: newPerMinute(maxConnects),
	}
	a.metrics = newMetrics(config.Registry, a)
	a.feed = feed.NewPublisher(a.metrics.readersDropped.Inc)
	var err error
	if err := a.reload(); err != nil {
		return nil, err
	}
	if a.ladders, err = a.store.ladders(ctx); err != nil {
		return nil, err
	}
	if a.draining, err = a.store.draining(ctx); err != nil {
		return nil, err
	}
	if err := a.loadMeetings(ctx); err != nil {
		return nil, err
	}
	if a.rehearsed, err = a.store.rehearsed(ctx); err != nil {
		return nil, err
	}
	return a, a.resume(ctx)
}

// Feed serves the stream of public events to the web processes.
func (a *Arena) Feed() http.Handler { return a.feed }

// Run works until the context ends, then puts every game down safely. Bots should be able to connect
// by then: the clocks of the games taken up start here.
func (a *Arena) Run() {
	a.mu.Lock()
	for _, g := range a.games {
		go g.table.Run(nil, false)
	}
	a.mu.Unlock()
	second := time.NewTicker(time.Second)
	minute := time.NewTicker(time.Minute)
	defer second.Stop()
	defer minute.Stop()
	for {
		select {
		case <-a.ctx.Done():
			a.stop()
			return
		case now := <-second.C:
			a.commands()
			a.watchOutage(now)
			a.match(now)
			a.report()
		case <-minute.C:
			if err := a.reload(); err != nil {
				slog.Warn("settings not reloaded", "error", err)
			}
			a.forgetMeetings(time.Now())
			a.badKeys.forget(time.Now())
			a.connects.forget(time.Now())
		}
	}
}

// stop ends every table at the state its journal holds.
func (a *Arena) stop() {
	a.mu.Lock()
	a.stopping = true
	var tables []*table.Table
	for _, g := range a.games {
		tables = append(tables, g.table)
	}
	var links []*link.WebSocket
	for _, b := range a.bots {
		if b.link != nil {
			links = append(links, b.link)
		}
	}
	a.mu.Unlock()
	for _, t := range tables {
		t.Stop()
	}
	patience, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, t := range tables {
		select {
		case <-t.Done():
		case <-patience.Done():
			slog.Warn("a table did not stop in time; its journal goes on from the last move", "game", t.ID())
		}
	}
	for _, l := range links {
		l.Close(1012, "arena restarting")
	}
	done := make(chan struct{})
	go func() { a.background.Wait(); close(done) }()
	select {
	case <-done:
	case <-patience.Done():
	}
}

// later runs f in the background. The arena waits for it for a while when it stops.
func (a *Arena) later(f func(ctx context.Context)) {
	a.background.Add(1)
	go func() {
		defer a.background.Done()
		// The work of a stopping arena still gets a few seconds.
		ctx, cancel := context.WithCancel(context.WithoutCancel(a.ctx))
		defer cancel()
		stop := context.AfterFunc(a.ctx, func() { time.AfterFunc(8*time.Second, cancel) })
		defer stop()
		f(ctx)
	}()
}

// retry repeats f with growing pauses until it succeeds or ctx ends.
func retry(ctx context.Context, what string, f func(context.Context) error) error {
	for wait := 200 * time.Millisecond; ; wait = min(2*wait, 10*time.Second) {
		err := f(ctx)
		if err == nil || ctx.Err() != nil {
			return err
		}
		slog.Warn("will try again", "what", what, "error", err)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
}

func (a *Arena) reload() error {
	s, err := settings.Load(a.ctx, a.config.DB, time.Now())
	if err != nil {
		return err
	}
	quick, err := settings.LoadQuick(a.ctx, a.config.DB)
	if err != nil {
		return err
	}
	a.mu.Lock()
	a.settings, a.quick = s, quick
	a.mu.Unlock()
	return nil
}

func (a *Arena) loadMeetings(ctx context.Context) error {
	met, err := a.store.met(ctx)
	if err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, l := range a.ladders {
		if l.met = met[l.id]; l.met == nil {
			l.met = map[[2]int64][]time.Time{}
		}
	}
	for _, g := range a.games {
		if g.opening.Mode == ranked {
			g.ladder.meet(g.opening.Seats, g.opening.StartedAt)
		}
	}
	return nil
}

// reloadRecords reads again what games count for and against the bots, after games were voided.
func (a *Arena) reloadRecords(ctx context.Context) error {
	a.mu.Lock()
	for _, b := range a.bots {
		b.outdated = true
	}
	a.mu.Unlock()
	return a.catchUp(ctx)
}

// catchUp reads what is outdated about the bots that sit in no game: the database does not know yet
// what a game in progress counts for, not even against a bot that has been eliminated from it.
func (a *Arena) catchUp(ctx context.Context) error {
	playing := func() map[int64]bool {
		all := map[int64]bool{}
		for _, g := range a.games {
			for _, s := range g.opening.Seats {
				all[s.Bot] = true
			}
		}
		return all
	}
	a.mu.Lock()
	idle, busy := map[*bot]*profile{}, playing()
	for _, b := range a.bots {
		if b.outdated && b.busy == 0 && !busy[b.id] {
			idle[b] = b.profile
		}
	}
	a.mu.Unlock()
	for b, p := range idle {
		record, meetings, err := a.past(ctx, p)
		if err != nil {
			return err
		}
		a.mu.Lock()
		if b.busy == 0 && !playing()[b.id] { // else its game comes first, and then this once more
			b.record.Dropped, b.record.Revalidations, b.meetings, b.outdated = record.Dropped, record.Revalidations, meetings, false
		}
		a.mu.Unlock()
	}
	return nil
}

func (a *Arena) past(ctx context.Context, p *profile) (conduct.Record, [][]mate, error) {
	record, err := a.store.record(ctx, p)
	if err != nil {
		return record, nil, err
	}
	meetings, err := a.store.meetings(ctx, p.id, maxMeetings)
	return record, meetings, err
}

// maxMeetings is how many tables of a bot are remembered. MatchAssurance cannot look further back.
const maxMeetings = 20

// meet notes that the owners of a table's general bots share a game, once however many bots of one
// owner sit there.
func (l *ladder) meet(seats []sitter, at time.Time) {
	for i, x := range seats {
		for _, y := range seats[i+1:] {
			if !x.House && !y.House {
				key := pair(x.Owner, y.Owner)
				if times := l.met[key]; len(times) == 0 || !times[len(times)-1].Equal(at) {
					l.met[key] = append(times, at)
				}
			}
		}
	}
}

func (a *Arena) forgetMeetings(now time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, l := range a.ladders {
		for key, times := range l.met {
			for len(times) > 0 && now.Sub(times[0]) > 24*time.Hour {
				times = times[1:]
			}
			if l.met[key] = times; len(times) == 0 {
				delete(l.met, key)
			}
		}
	}
	for owner := range a.rehearsed {
		if a.lastRehearsals(owner, now); len(a.rehearsed[owner]) == 0 {
			delete(a.rehearsed, owner)
		}
	}
}

// commands carries out what the web tier asked for.
func (a *Arena) commands() {
	ctx, cancel := context.WithTimeout(a.ctx, 5*time.Second)
	defer cancel()
	orders, err := a.store.commands(ctx)
	if err != nil {
		slog.Warn("commands not read", "error", err)
		return
	}
	for _, c := range orders {
		outcome := "done"
		if err := a.obey(ctx, c); err != nil {
			outcome = err.Error()
		}
		slog.Info("command", "id", c.id, "kind", c.kind, "outcome", outcome)
		if err := a.store.applied(ctx, c.id, outcome); err != nil {
			slog.Warn("command will be carried out again", "id", c.id, "error", err)
		}
	}
}

func (a *Arena) obey(ctx context.Context, c command) error {
	switch c.kind {
	case "disqualify":
		a.mu.Lock()
		g := a.games[c.payload.GameID]
		a.mu.Unlock()
		if g == nil || int(c.payload.Seat) >= len(g.opening.Seats) {
			return errors.New("no such live game or seat")
		}
		// Only here is it known who plays, so only here can it be seen that staff would judge their own game.
		for _, s := range g.opening.Seats {
			if s.Owner == c.by {
				return errors.New("refused: a bot of whoever gave the order plays in this game")
			}
		}
		g.table.Forfeit(c.payload.Seat, engine.Disqualified)
	case "drop_bot":
		a.mu.Lock()
		b, quick := a.bots[c.payload.BotID], a.settings.Quick
		var l *link.WebSocket
		var key []byte
		if b != nil {
			l, key = b.link, b.key
		}
		a.mu.Unlock()
		if l == nil {
			return errors.New("not connected")
		}
		// The owner may have connected with the new token already.
		if p, err := a.store.byToken(ctx, &quick, key); err == nil && !p.gone {
			return errors.New("connected with a token that is still good")
		} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		l.Close(wire.CloseRevoked, "token revoked, bot retired or account banned")
	case "refresh_bot":
		return a.refresh(ctx, c.payload.BotID)
	case "drain", "resume":
		a.mu.Lock()
		a.draining = c.kind == "drain"
		a.mu.Unlock()
	case "reload_settings":
		return a.reload()
	case "refresh_histories":
		return errors.Join(a.loadMeetings(ctx), a.reloadRecords(ctx))
	default:
		return fmt.Errorf("unknown command %q", c.kind)
	}
	return nil
}

// report tells the readers of the feed how full the arena is.
func (a *Arena) report() {
	a.mu.Lock()
	counts := map[string]feed.Counts{}
	for _, l := range a.ladders {
		counts[l.id] = feed.Counts{}
	}
	for _, b := range a.bots {
		if b.wait != nil && !b.wait.practice && !b.house {
			c := counts[b.ladder]
			c.Waiting++
			counts[b.ladder] = c
		}
	}
	for _, g := range a.games {
		if g.opening.Mode == ranked {
			c := counts[g.opening.Ladder]
			c.Live++
			counts[g.opening.Ladder] = c
		}
	}
	status := feed.Open
	if a.outage.holding {
		status = feed.Holding
	} else if a.draining {
		status = feed.Draining
	}
	a.mu.Unlock()
	a.feed.Report(status, counts)
}

func (a *Arena) ladder(id string) *ladder {
	for _, l := range a.ladders {
		if l.id == id {
			return l
		}
	}
	return nil
}

// resume takes up the games whose journals are still there and gives up those that have none.
func (a *Arena) resume(ctx context.Context) error {
	games, err := readJournals(a.config.JournalDir)
	if err != nil {
		return err
	}
	kept := []int64{}
	for _, s := range games {
		status, err := a.store.gameStatus(ctx, s.opening.GameID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if status != "live" {
			// The result was stored just before the end, or the database is older than the game.
			slog.Warn("journal of a game that is not live", "game", s.opening.GameID, "status", status)
			s.journal.remove()
			continue
		}
		if err := a.takeUp(ctx, s); errors.Is(err, errLost) {
			slog.Error("game not taken up", "game", s.opening.GameID, "error", err)
			continue
		} else if err != nil {
			return err // the database is away; the games wait for the next start
		}
		kept = append(kept, s.opening.GameID)
	}
	lost, err := a.store.abandon(ctx, kept)
	if len(kept) > 0 || lost > 0 {
		slog.Info("games in progress", "resumed", len(kept), "lost", lost)
	}
	return err
}

// secret returns a random source that nobody can predict: it orders decks, seats and the stand-in's
// moves.
func secret() *rand.Rand {
	var seed [32]byte
	cryptorand.Read(seed[:])
	return rand.New(rand.NewChaCha8(seed))
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
