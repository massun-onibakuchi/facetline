package web

import (
	"context"
	"encoding/json"
	"log/slog"
	"maps"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/massun-onibakuchi/facetline/server/internal/feed"
)

// relay holds the live games as the arena's feed describes them, and passes every change on to the
// spectators' streams. It knows of a live ranked game what the public may know: the arena sends
// nothing else.
type relay struct {
	server  *Server
	refused *prometheus.CounterVec

	mu      sync.Mutex
	up      bool
	status  feed.Status
	numbers map[string]feed.Counts
	live    map[int64]*watched
	arena   *audience // of the arena's grid
	streams int
	perIP   map[string]int
}

// watched is a live game, or one that ended a moment ago.
type watched struct {
	feed.Game
	position position
	history  json.RawMessage
	recent   []numbered // the last steps, for streams that come back
	audience *audience
	changed  bool // since its tile was last sent
	over     bool
}

// position is a PublicPosition in parts, with the few numbers a tile shows.
type position struct {
	Rev          int             `json:"rev"`
	OpenDecision *int            `json:"open_decision"`
	Observation  json.RawMessage `json:"observation"`
	Clocks       json.RawMessage `json:"clocks"`

	decisions, turn int
	players         []gameSeat
	reasons         map[int]string // why seats were eliminated
}

type numbered struct {
	rev   int
	frame *frame
}

const (
	recentSteps = 64
	afterwards  = 5 * time.Minute // for which a finished game can still be asked for
)

func newRelay(s *Server) *relay {
	r := &relay{
		server: s, live: map[int64]*watched{}, arena: newAudience(), perIP: map[string]int{},
		refused: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "facetline_streams_refused_total", Help: "Streams refused for lack of room."}, []string{"limit"}),
	}
	s.Registry.MustRegister(r.refused, prometheus.NewGaugeFunc(prometheus.GaugeOpts{Name: "facetline_streams", Help: "Open streams of spectators."}, func() float64 {
		r.mu.Lock()
		defer r.mu.Unlock()
		return float64(r.streams)
	}))
	return r
}

// connected notes whether the feed can be heard.
func (r *relay) connected(up bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.up && !up {
		slog.Warn("the arena's feed is lost")
		r.arena.send(event("activity", "", r.activityLocked(false)))
	}
	r.up = up
}

func (r *relay) counts() (status string, counts map[string]feed.Counts) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.up {
		return "down", nil
	}
	return string(r.status), maps.Clone(r.numbers)
}

// activityLocked is the payload of an activity event.
func (r *relay) activityLocked(up bool) []ladderCounts {
	all := []ladderCounts{}
	for _, id := range slices.Sorted(maps.Keys(r.numbers)) {
		c := ladderCounts{Ladder: id}
		if n := r.numbers[id]; up {
			c.Waiting, c.Live = &n.Waiting, &n.Live
		}
		all = append(all, c)
	}
	return all
}

// handle takes one message of the feed.
func (r *relay) handle(m *feed.Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch {
	case m.Sync != nil:
		r.status, r.numbers = m.Sync.Status, m.Sync.Counts
		here := map[int64]bool{}
		for _, s := range m.Sync.Games {
			here[s.Game.ID] = true
			if err := r.begin(s); err != nil {
				return err
			}
		}
		for id, g := range r.live {
			if !here[id] && !g.over {
				r.finish(g) // while nobody listened
			}
		}
		r.arena.send(event("activity", "", r.activityLocked(true)))
	case m.Start != nil:
		return r.begin(m.Start)
	case m.Counts != nil:
		r.status, r.numbers = m.Status, m.Counts
		r.arena.send(event("activity", "", r.activityLocked(true)))
	default:
		g := r.live[m.GameID]
		if g == nil || g.over {
			return nil
		}
		switch {
		case m.Step != nil:
			return r.step(g, m.Step)
		case m.Clocks != nil:
			g.position.Clocks = m.Clocks
			g.audience.send(event("clocks", "", m.Clocks))
		case m.Finish:
			r.finish(g)
		}
	}
	return nil
}

// begin starts to follow a game, or takes it up again after the feed was lost.
func (r *relay) begin(s *feed.State) error {
	g := &watched{Game: s.Game, history: s.History, audience: newAudience(), changed: true}
	if err := g.position.read(s.Position, s.History); err != nil {
		return err
	}
	if old := r.live[s.Game.ID]; old != nil {
		g.audience = old.audience
		g.audience.send(event("snapshot", itoa(g.position.Rev), g.snapshot()))
	}
	r.live[s.Game.ID] = g
	return nil
}

func (r *relay) step(g *watched, step json.RawMessage) error {
	var with struct {
		Events json.RawMessage `json:"events"`
	}
	if err := json.Unmarshal(step, &with); err != nil {
		return err
	}
	if err := g.position.read(step, with.Events); err != nil {
		return err
	}
	if n := len(g.history); n > 2 && len(with.Events) > 2 {
		g.history = append(append(slices.Clip(g.history[:n-1]), ','), with.Events[1:]...)
	} else if n <= 2 {
		g.history = with.Events
	}
	f := event("step", itoa(g.position.Rev), step)
	if g.recent = append(g.recent, numbered{g.position.Rev, f}); len(g.recent) > recentSteps {
		g.recent = slices.Delete(g.recent, 0, len(g.recent)-recentSteps)
	}
	g.changed = true
	g.audience.send(f)
	return nil
}

// read takes a PublicPosition, or a Step, which holds one, and the events that led to it.
func (p *position) read(text, events json.RawMessage) error {
	next := position{decisions: p.decisions, reasons: p.reasons}
	var happened []struct {
		Type   string `json:"type"`
		Seat   int    `json:"seat"`
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal(events, &happened); err != nil {
		return err
	}
	for _, e := range happened {
		if e.Type == "eliminated" {
			if next.reasons == nil {
				next.reasons = map[int]string{}
			}
			next.reasons[e.Seat] = e.Reason
		}
	}
	if err := json.Unmarshal(text, &next); err != nil {
		return err
	}
	var o struct {
		Turn    int `json:"turn"`
		Players []struct {
			Prestige int `json:"prestige"`
		} `json:"players"`
	}
	if err := json.Unmarshal(next.Observation, &o); err != nil {
		return err
	}
	if next.OpenDecision != nil {
		next.decisions = *next.OpenDecision
	}
	next.turn = o.Turn
	for i, player := range o.Players {
		seat := gameSeat{Seat: i, Prestige: player.Prestige}
		if reason, ok := next.reasons[i]; ok {
			seat.Eliminated = &reason
		}
		next.players = append(next.players, seat)
	}
	*p = next
	return nil
}

// finish follows a game to its result, which the database has by now, and tells everybody.
func (r *relay) finish(g *watched) {
	g.over = true
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		detail, err := r.server.finished(ctx, g.ID)
		r.mu.Lock()
		if err == nil {
			g.audience.send(event("finish", "", detail))
			if g.Mode == "ranked" {
				r.server.front.forget()
				r.arena.send(event("tile", "", detail.game))
			}
		} else {
			slog.Warn("result not relayed", "game", g.ID, "error", err)
		}
		g.audience.close()
		r.mu.Unlock()
		time.AfterFunc(afterwards, func() {
			r.mu.Lock()
			defer r.mu.Unlock()
			if r.live[g.ID] == g {
				delete(r.live, g.ID)
			}
		})
	}()
}

// tiles sends the changed tiles of the grid, once a second.
func (r *relay) tiles(ctx context.Context) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		r.mu.Lock()
		for _, g := range r.live {
			if g.changed && !g.over && g.Mode == "ranked" {
				g.changed = false
				r.arena.send(event("tile", "", g.tile()))
			}
		}
		r.mu.Unlock()
	}
}

// tile is a live game in the form of the contract.
func (g *watched) tile() game {
	return game{
		ID: g.ID, Ladder: g.Ladder, Seats: g.Seats, Mode: g.Mode, Status: "live", StartedAt: g.StartedAt, Decision: g.position.decisions,
		Turn: g.position.turn, Band: &band{g.Band, g.Band + 200}, Players: g.position.players,
	}
}

func (g *watched) snapshot() any {
	return struct {
		position
		Game    game            `json:"game"`
		History json.RawMessage `json:"history"`
	}{g.position, g.tile(), g.history}
}

// current returns the live games of the grid with ids below before, newest first.
func (r *relay) current(before int64, seats *int) []game {
	r.mu.Lock()
	defer r.mu.Unlock()
	var all []game
	for _, g := range r.live {
		if g.Mode == "ranked" && !g.over && g.ID < before && (seats == nil || g.Seats == *seats) {
			all = append(all, g.tile())
		}
	}
	slices.SortFunc(all, func(a, b game) int { return int(b.ID - a.ID) })
	return all
}

// watch returns a live game's snapshot, or false.
func (r *relay) watch(id int64) (detail gameDetail, snapshot any, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	g := r.live[id]
	if g == nil {
		return gameDetail{}, nil, false
	}
	rules, err := r.server.ruleset(g.Ruleset)
	if err != nil {
		return gameDetail{}, nil, false
	}
	return gameDetail{game: g.tile(), Ruleset: rules, TimeControl: g.Control, Result: json.RawMessage("null")}, g.snapshot(), true
}

// enter takes a place for a stream, or returns the refusal.
func (r *relay) enter(ctx context.Context, ip string) (leave func(), err error) {
	limits, err := r.server.settings.get(ctx)
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	full := func(which string) error {
		r.refused.WithLabelValues(which).Inc()
		return &problem{Status: http.StatusServiceUnavailable, Code: "stream_capacity", Detail: "No room for another stream. Poll instead.", Retry: 30 * time.Second}
	}
	if r.streams >= limits.StreamsMax {
		return nil, full("total")
	}
	if r.perIP[ip] >= limits.StreamsPerIP {
		return nil, full("address")
	}
	r.streams++
	r.perIP[ip]++
	return func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.streams--
		if r.perIP[ip]--; r.perIP[ip] == 0 {
			delete(r.perIP, ip)
		}
	}, nil
}
