// Package local is an arena on a developer's own machine: the same protocol, rules, clocks and
// tables, without a database, accounts or ratings.
package local

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/house"
	"github.com/massun-onibakuchi/facetline/server/internal/standin"
	"github.com/massun-onibakuchi/facetline/server/internal/table"
	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

// Player is somebody to seat. At most one of Command and Policy is set; a player with neither is
// whoever connects with the name as its token.
type Player struct {
	Name    string
	Command []string      // a program that speaks the protocol line by line
	Policy  *house.Policy // one of our own
}

// Config describes a series of games.
type Config struct {
	Seats   int
	Games   int
	AtOnce  int
	Control engine.TimeControl
	Seed    uint64
	Players []Player
	// Finished receives the games in the order they end, one at a time.
	Finished func(*Game)
}

// Game is a finished game.
type Game struct {
	Number    int64
	Players   []int // indexes of Config.Players by seat
	StartedAt time.Time
	Referee   *engine.Referee
	Refused   []int // malformed and illegal moves by seat
}

// A seat that is away or sends refused moves is given up as in the arena.
const (
	grace      = 30 * time.Second
	violations = 3
)

// Hall seats the players and runs their games.
type Hall struct {
	config Config
	ctx    context.Context
	guests []*guest

	mu      sync.Mutex
	changed *sync.Cond // somebody became ready, a game ended, or there is no going on
	games   map[int64]*match
	failure error
}

// match is one game and the host of its table.
type match struct {
	Game
	hall  *Hall
	table *table.Table
}

// New prepares a hall. If any player is neither a program nor a policy its Handler has to be served.
func New(ctx context.Context, config Config) (*Hall, error) {
	if config.Seats < 2 || config.Seats > engine.MaxSeats {
		return nil, fmt.Errorf("%d seats: there are games for 2, 3 and 4", config.Seats)
	}
	if len(config.Players) < config.Seats {
		return nil, fmt.Errorf("%d players for %d seats", len(config.Players), config.Seats)
	}
	h := &Hall{config: config, ctx: ctx, games: map[int64]*match{}}
	h.changed = sync.NewCond(&h.mu)
	for i, p := range config.Players {
		h.guests = append(h.guests, &guest{hall: h, index: i, name: p.Name})
	}
	return h, nil
}

// Run plays the series. It returns when that is over and everybody knows, when ctx ends, or when a
// program fails.
func (h *Hall) Run() error {
	ctx, cancel := context.WithCancel(h.ctx)
	var programs sync.WaitGroup
	defer programs.Wait()
	defer cancel()
	defer context.AfterFunc(ctx, func() { h.fail(ctx.Err()) })()
	for i, p := range h.config.Players {
		switch g := h.guests[i]; {
		case p.Policy != nil:
			s := newSparring(g, *p.Policy, h.config.Seed+uint64(i)+1)
			g.link, g.wanted, g.options = s, h.config.Games, table.Options{Form: wire.Binary}
		case p.Command != nil:
			time.AfterFunc(5*time.Second, func() {
				h.mu.Lock()
				defer h.mu.Unlock()
				if !g.checked && h.failure == nil {
					slog.Warn(`waiting for the program to ask for games with {"type":"ready"}`, "player", p.Name)
				}
			})
			programs.Go(func() {
				if err := g.program(ctx, p.Command); ctx.Err() == nil {
					h.fail(fmt.Errorf("%s ended: %w", p.Name, err))
				}
			})
		}
	}
	if err := h.play(); err != nil {
		return err
	}
	h.farewell()
	return nil
}

// farewell lets the players read to the end, and gives them a moment to leave by themselves.
func (h *Hall) farewell() {
	away := func() bool {
		h.mu.Lock()
		defer h.mu.Unlock()
		return !slices.ContainsFunc(h.guests, func(g *guest) bool { _, ours := g.link.(*sparring); return g.link != nil && !ours })
	}
	h.mu.Lock()
	for _, g := range h.guests {
		if l, ok := g.link.(interface{ Finish() }); ok {
			l.Finish()
		}
	}
	h.mu.Unlock()
	for until := time.Now().Add(2 * time.Second); !away() && time.Now().Before(until); {
		time.Sleep(10 * time.Millisecond)
	}
}

func (h *Hall) play() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	for number := int64(1); number <= int64(h.config.Games); number++ {
		var seats []*guest
		for seats == nil {
			if h.failure != nil {
				return h.failure
			}
			if len(h.games) < h.config.AtOnce {
				seats = h.pick(number)
			}
			if seats == nil {
				h.changed.Wait()
			}
		}
		if err := h.open(number, seats); err != nil {
			return err
		}
	}
	for len(h.games) > 0 && h.failure == nil {
		h.changed.Wait()
	}
	return h.failure
}

func (h *Hall) fail(err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.failure == nil {
		h.failure = err
	}
	h.changed.Broadcast()
}

// chance is the random source of a round: as many games as there are seats, played with the same
// cards, so that luck of the deck and of the seat falls on everybody alike.
func (h *Hall) chance(number int64) (rng *rand.Rand, turn int) {
	game, seats := int(number-1), h.config.Seats
	return rand.New(rand.NewPCG(h.config.Seed, uint64(game/seats))), game % seats
}

// pick chooses who plays a game and where they sit, or returns nil while too few are ready. More
// players than seats take part in turn.
func (h *Hall) pick(number int64) []*guest {
	n := h.config.Seats
	rng, turn := h.chance(number)
	order := rng.Perm(len(h.guests))
	sort.SliceStable(order, func(a, b int) bool {
		return h.guests[order[a]].rounds(n) < h.guests[order[b]].rounds(n)
	})
	seats := make([]*guest, n)
	for i := range seats {
		g := h.guests[order[(i+turn)%n]]
		if g.wanted == 0 || g.link == nil {
			return nil
		}
		seats[i] = g
	}
	return seats
}

func (h *Hall) open(number int64, seats []*guest) error {
	rules := engine.RulesetFor(h.config.Seats)
	rng, _ := h.chance(number)
	setup := engine.Shuffle(rules.Seats, rng)
	ref, err := engine.NewReferee(rules, h.config.Control, setup, standin.Player(rng))
	if err != nil {
		return err
	}
	m := &match{hall: h, Game: Game{Number: number, StartedAt: time.Now(), Referee: ref, Refused: make([]int, len(seats))}}
	config := table.Config{GameID: number, Mode: "practice", Grace: grace, Violations: violations}
	links := make([]table.Link, len(seats))
	for i, g := range seats {
		m.Players = append(m.Players, g.index)
		config.Opponents = append(config.Opponents, g.name)
		config.Options = append(config.Options, g.options)
		links[i] = g.link
		g.wanted--
		g.played++
	}
	m.table = table.New(config, ref, m)
	h.games[number] = m
	go m.table.Run(links, false)
	return nil
}

// Eliminated implements table.Host.
func (m *match) Eliminated(_ *table.Table, e engine.Elimination, _ time.Time) *time.Time {
	slog.Warn("eliminated", "game", m.Number, "player", m.hall.guests[m.Players[e.Seat]].name, "reason", e.Reason)
	return nil
}

// Changed implements table.Host.
func (m *match) Changed(_ *table.Table, c *table.Change) {
	if c.Violation >= 0 {
		m.Refused[c.Violation]++
		reason := "malformed"
		if c.Refusal == engine.IllegalMove {
			reason = "illegal"
		}
		slog.Warn("move refused", "game", m.Number, "player", m.hall.guests[m.Players[c.Violation]].name, "reason", reason)
	}
}

// Clocks, Stopped and Answered implement table.Host.
func (m *match) Clocks(*table.Table, *engine.Position, time.Time) {}
func (m *match) Stopped(*table.Table, uint32)                     {}
func (m *match) Answered(time.Duration)                           {}

// Finished implements table.Host.
func (m *match) Finished(t *table.Table) {
	end := wire.GameEnd{Type: "game_end", GameID: m.Number, Result: engine.AppendResultJSON(nil, m.Referee.Result(), m.Referee.Eliminations())}
	for seat, i := range m.Players {
		end.Seats = append(end.Seats, wire.EndSeat{
			Seat: seat, Bot: wire.EndBot{ID: int64(i + 1), Name: m.hall.guests[i].name}, Owner: wire.EndOwner{ID: int64(i + 1), Login: "local"},
		})
	}
	go func() {
		t.Close(wire.Encode(&end))
		<-t.Done() // so everybody's last message is on its way
		m.hall.mu.Lock()
		delete(m.hall.games, m.Number)
		m.hall.config.Finished(&m.Game)
		m.hall.changed.Broadcast()
		m.hall.mu.Unlock()
	}()
}
