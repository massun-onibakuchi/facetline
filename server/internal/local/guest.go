package local

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/coder/websocket"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/house"
	"github.com/massun-onibakuchi/facetline/server/internal/link"
	"github.com/massun-onibakuchi/facetline/server/internal/objects"
	"github.com/massun-onibakuchi/facetline/server/internal/table"
	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

// guest is a player at the hall. Hall.mu guards what changes.
type guest struct {
	hall  *Hall
	index int
	name  string

	link    table.Link // nil while it is away
	wanted  int        // games it has asked for and not got yet
	options table.Options
	played  int
	checked bool // it has been sent a ready_check
	acked   bool
}

// rounds is how many rounds of n games the guest has taken part in.
func (g *guest) rounds(n int) int { return g.played / n }

// arrive gives the guest a link and greets it.
func (g *guest) arrive(l table.Link) {
	h := g.hall
	hello := wire.Hello{
		Type: "hello", Protocol: wire.Protocol, ServerTime: time.Now().UTC().Truncate(time.Millisecond),
		Bot:         wire.HelloBot{ID: int64(g.index + 1), Name: g.name, Ladder: fmt.Sprintf("%dp", h.config.Seats), Status: "active"},
		Ruleset:     wire.Contracts(engine.RulesetFor(h.config.Seats), "https://data.facetline.dev/"+objects.CatalogKey(engine.CatalogSHA256)),
		Colors:      engine.ColorNames[:],
		TimeControl: h.config.Control,
		Limits: wire.Limits{
			ConcurrentGames: h.config.AtOnce, MessageBytes: wire.MaxMessage, MessagesPerSecond: 20, ReadyCheckMS: 3000,
			DisconnectGraceMS: int(grace.Milliseconds()), Violations: violations, ReportBytes: wire.MaxReport, ReportGameBytes: wire.MaxGameReport,
			RankedGamesPerDay: h.config.Games,
		},
		GameIDs: []int64{},
	}
	type place struct {
		table *table.Table
		seats []uint8
	}
	var places []place
	h.mu.Lock()
	g.link, g.wanted = l, 0
	for number, m := range h.games {
		p := place{table: m.table}
		for seat, player := range m.Players {
			if player == g.index {
				p.seats = append(p.seats, uint8(seat))
			}
		}
		if p.seats != nil {
			places = append(places, p)
			hello.GameIDs = append(hello.GameIDs, number)
		}
	}
	h.mu.Unlock()
	l.Send(wire.JSON, wire.Encode(&hello), nil)
	for _, p := range places {
		p.table.Attach(p.seats, l)
	}
}

// visit handles what arrives on one link of a guest.
type visit struct {
	*guest
	link table.Link
}

// Message implements link.Handler.
func (v visit) Message(m *wire.Incoming, at time.Time) {
	h := v.hall
	switch m.Kind {
	case wire.KindAct:
		h.mu.Lock()
		game := h.games[m.Act.GameID]
		h.mu.Unlock()
		if game != nil {
			game.table.Act(v.link, m.Act, at)
			return
		}
		ack := wire.Ack{GameID: m.Act.GameID, Decision: m.Act.Decision, Status: engine.GameOver}
		v.link.Send(wire.JSON, wire.AppendAck(nil, wire.JSON, &ack), nil)
	case wire.KindReady:
		if _, lines := v.link.(*link.Process); lines && m.Ready.Form == wire.Binary {
			h.fail(fmt.Errorf(`%s asks for "wire": "binary", which lines cannot carry`, v.name))
			return
		}
		h.mu.Lock()
		first := !v.checked
		v.checked = true
		v.wanted = min(m.Ready.Count, h.config.AtOnce)
		v.options = table.Options{Form: m.Ready.Form, Updates: m.Ready.Updates, NoLegal: m.Ready.NoLegal}
		h.changed.Broadcast()
		h.mu.Unlock()
		if first {
			v.check()
		}
	case wire.KindReadyAck:
		h.mu.Lock()
		v.acked = true
		h.mu.Unlock()
	case wire.Unreadable:
		slog.Warn("a message could not be read", "player", v.name)
		h.mu.Lock()
		game := h.games[m.Act.GameID]
		if game == nil {
			game = v.only()
		}
		h.mu.Unlock()
		if game != nil {
			game.table.Unreadable(v.link, at)
		} else {
			v.link.Send(wire.JSON, wire.Encode(&wire.Notice{Type: "notice", Code: "unreadable", Message: "A message could not be read."}), nil)
		}
	}
}

// only returns the game the guest plays, if it is a single one: that is what an unreadable message must
// have been about.
func (g *guest) only() (one *match) {
	for _, m := range g.hall.games {
		if slices.Contains(m.Players, g.index) {
			if one != nil {
				return nil
			}
			one = m
		}
	}
	return one
}

// check tries once whether the bot answers a ready_check. No table waits for the answer here, but in
// ranked play one does.
func (v visit) check() {
	const within = 3 * time.Second
	v.link.Send(wire.JSON, wire.Encode(&wire.ReadyCheck{Type: "ready_check", Check: "c-local", RespondWithinMS: int(within.Milliseconds())}), nil)
	time.AfterFunc(within, func() {
		v.hall.mu.Lock()
		defer v.hall.mu.Unlock()
		if !v.acked && v.guest.link == v.link {
			slog.Warn("no answer to ready_check: in ranked play the bot would lose its place in the queue", "player", v.name)
		}
	})
}

// Closed implements link.Handler.
func (v visit) Closed(at time.Time) {
	v.hall.mu.Lock()
	defer v.hall.mu.Unlock()
	if v.guest.link == v.link {
		v.guest.link, v.wanted = nil, 0
	}
	for _, m := range v.hall.games {
		go m.table.Detach(v.link, at)
	}
}

// program runs a player's program until it ends.
func (g *guest) program(ctx context.Context, command []string) error {
	p, err := link.StartProcess(exec.CommandContext(ctx, command[0], command[1:]...))
	if err != nil {
		return err
	}
	g.arrive(p)
	return p.Serve(visit{g, p})
}

// Handler accepts the players that connect by themselves, at the path of the protocol.
func (h *Hall) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+wire.Path, func(w http.ResponseWriter, r *http.Request) {
		name, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		for i, p := range h.config.Players {
			if p.Name != name || p.Command != nil || p.Policy != nil {
				continue
			}
			ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true}) // it is the developer's own machine
			if err != nil {
				return
			}
			l := link.NewWebSocket(ws, link.Limits{FrameBytes: 1 << 20, MessagesPerSecond: 1 << 20})
			g := h.guests[i]
			h.mu.Lock()
			old, _ := g.link.(*link.WebSocket)
			h.mu.Unlock()
			if old != nil {
				old.Close(wire.CloseReplaced, "replaced by a newer connection")
			}
			go g.arrive(l)
			l.Serve(visit{g, l})
			return
		}
		http.Error(w, "the token has to be the name of a player that connects by itself", http.StatusUnauthorized)
	})
	return mux
}

// sparring is a policy of our own at a table: a link that answers requests itself.
type sparring struct {
	guest   *guest
	players chan *house.Player
}

func newSparring(g *guest, p house.Policy, seed uint64) *sparring {
	s := &sparring{guest: g, players: make(chan *house.Player, g.hall.config.AtOnce)}
	for i := range cap(s.players) {
		s.players <- house.NewPlayer(p, rand.New(rand.NewPCG(seed, uint64(i))))
	}
	return s
}

// LastSeen implements table.Link.
func (s *sparring) LastSeen() time.Time { return time.Now() }

// Send implements table.Link.
func (s *sparring) Send(form wire.Form, message []byte, sent func(time.Time)) {
	if form != wire.Binary {
		return
	}
	message = append([]byte(nil), message...)
	go func() {
		if sent != nil {
			sent(time.Now())
		}
		var m wire.ServerMessage
		var p wire.Position
		if _, err := wire.DecodeServer(message, &m, &p, &wire.Ack{}); err != nil || m.Position == nil || p.Kind == engine.PhaseOver {
			return
		}
		player := <-s.players
		move := player.Choose(&p.Observation, p.Legal)
		s.players <- player
		visit{s.guest, s}.Message(&wire.Incoming{Kind: wire.KindAct, Act: wire.Act{GameID: p.GameID, Decision: p.Decision, Move: move}}, time.Now())
	}()
}
