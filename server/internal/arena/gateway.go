package arena

import (
	"context"
	"crypto/sha256"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/link"
	"github.com/massun-onibakuchi/facetline/server/internal/objects"
	"github.com/massun-onibakuchi/facetline/server/internal/table"
	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

// Entrance is one way into the arena. House bots have their own, which the internet cannot reach:
// a stolen house token is worth nothing outside.
type Entrance struct {
	House bool
	// Proxied says that every request comes through our own proxy, whose X-Forwarded-For names the
	// client.
	Proxied bool
}

const messagesPerSecond = 20 // per game

// Handler accepts bots at an entrance.
func (a *Arena) Handler(e Entrance) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+wire.Path, func(w http.ResponseWriter, r *http.Request) { a.admit(e, w, r) })
	return mux
}

func (a *Arena) admit(e Entrance, w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r, e.Proxied)
	now := time.Now()
	if !e.House && a.badKeys.tooMany(ip, now) {
		w.Header().Set("Retry-After", "60")
		http.Error(w, "too many attempts with an invalid token", http.StatusTooManyRequests)
		return
	}
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	hash := sha256.Sum256([]byte(token))
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	a.mu.Lock()
	quick := a.settings.Quick
	a.mu.Unlock()
	p, err := a.store.byToken(ctx, &quick, hash[:])
	if errors.Is(err, pgx.ErrNoRows) || err == nil && (p.gone || p.house != e.House) {
		a.badKeys.note(ip, now)
		w.Header().Set("WWW-Authenticate", `Bearer realm="facetline"`)
		http.Error(w, "unknown or revoked bot token", http.StatusUnauthorized)
		return
	}
	if err != nil {
		slog.Warn("bot not looked up", "error", err)
		w.Header().Set("Retry-After", "5")
		http.Error(w, "try again", http.StatusServiceUnavailable)
		return
	}
	b, err := a.known(ctx, p.id)
	if err != nil {
		w.Header().Set("Retry-After", "5")
		http.Error(w, "try again", http.StatusServiceUnavailable)
		return
	}
	if !e.House {
		// Every connection is logged, so a bot that reconnects in a loop would fill the database.
		name := strconv.FormatInt(p.id, 10)
		if !a.connects.note(name, now) {
			a.metrics.refused.WithLabelValues("reconnects").Inc()
			w.Header().Set("Retry-After", "60")
			http.Error(w, "this bot connects too often", http.StatusTooManyRequests)
			return
		}
	}
	if reason := a.reserve(ip, e.House); reason != "" {
		w.Header().Set("Retry-After", "30")
		http.Error(w, reason, http.StatusServiceUnavailable)
		return
	}
	defer a.release(ip)
	a.background.Add(1) // so that a stopping arena logs the end of the connection
	defer a.background.Done()

	options := &websocket.AcceptOptions{InsecureSkipVerify: true} // no cookies are read, so any origin may try
	if !e.House {
		// Worth it from about a kilobyte: 13 us of CPU saves two thirds of a request with its moves.
		options.CompressionMode, options.CompressionThreshold = websocket.CompressionNoContextTakeover, 1024
	}
	ws, err := websocket.Accept(w, r, options)
	if err != nil {
		return
	}
	games := int64(max(1, p.concurrent))
	l := link.NewWebSocket(ws, link.Limits{FrameBytes: wire.MaxMessage * min(games, 64), MessagesPerSecond: messagesPerSecond * int(games)})
	a.connect(b, p, l, hash[:])
	s := &session{arena: a, bot: b, link: l, log: make(chan int64, 1)}
	agent := r.UserAgent()
	a.later(func(ctx context.Context) {
		id, err := a.store.connected(ctx, p.id, ip, agent, now)
		if err != nil {
			slog.Warn("connection not logged", "bot", p.id, "error", err)
		}
		s.log <- id
		// The token may have been revoked since it was looked up, by an order that found no link to close.
		if now, err := a.store.byToken(ctx, &quick, hash[:]); errors.Is(err, pgx.ErrNoRows) || err == nil && now.gone {
			l.Close(wire.CloseRevoked, "token revoked, bot retired or account banned")
		}
	})
	l.Serve(s)
}

func clientIP(r *http.Request, proxied bool) string {
	if proxied {
		// The last entry is the one our proxy added.
		entries := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		if ip := net.ParseIP(strings.TrimSpace(entries[len(entries)-1])); ip != nil {
			return ip.String()
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return "0.0.0.0"
	}
	return host
}

func (a *Arena) reserve(ip string, house bool) (refusal string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	switch {
	case a.stopping:
		return "the arena is restarting"
	case !house && a.links >= a.settings.ConnectionsMax:
		a.metrics.refused.WithLabelValues("connections").Inc()
		return "the arena is full"
	case !house && a.perIP[ip] >= a.settings.ConnectionsPerIP:
		a.metrics.refused.WithLabelValues("connections_ip").Inc()
		return "too many connections from this address"
	}
	a.links++
	a.perIP[ip]++
	return ""
}

func (a *Arena) release(ip string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.links--
	if a.perIP[ip]--; a.perIP[ip] == 0 {
		delete(a.perIP, ip)
	}
}

// connect makes l the bot's link. It greets the bot and hands it the games it is seated in.
func (a *Arena) connect(b *bot, p *profile, l *link.WebSocket, key []byte) {
	b.serial.Lock()
	defer b.serial.Unlock()
	a.mu.Lock()
	old := b.link
	b.adopt(p)
	b.link, b.key, b.wait, b.check = l, key, nil, nil
	hello := a.hello(b)
	type place struct {
		table *table.Table
		seats []uint8
	}
	var places []place
	for _, g := range b.games {
		places = append(places, place{g.table, g.seatsOf(b.id)})
		hello.GameIDs = append(hello.GameIDs, g.opening.GameID)
	}
	a.outage.back(b)
	a.mu.Unlock()

	if old != nil {
		old.Close(wire.CloseReplaced, "replaced by a newer connection")
	}
	l.Send(wire.JSON, wire.Encode(hello), nil)
	for _, p := range places {
		p.table.Attach(p.seats, l)
	}
}

func (a *Arena) hello(b *bot) *wire.Hello {
	l := a.ladder(b.ladder)
	return &wire.Hello{
		Type: "hello", Protocol: wire.Protocol, ServerTime: time.Now().UTC().Truncate(time.Millisecond),
		Bot:         wire.HelloBot{ID: b.id, Name: b.name, Ladder: b.ladder, Status: b.shownStatus(), QueueAfter: b.queueAfter},
		Ruleset:     wire.Contracts(l.rules.Seats, a.config.DataURL+"/"+objects.CatalogKey(engine.CatalogSHA256)),
		Colors:      engine.ColorNames[:],
		TimeControl: l.control,
		Limits: wire.Limits{
			ConcurrentGames: b.concurrent, MessageBytes: wire.MaxMessage, MessagesPerSecond: messagesPerSecond,
			ReadyCheckMS: a.settings.ReadyCheckMS, DisconnectGraceMS: a.settings.DisconnectGraceMS, Violations: a.settings.Violations,
			ReportBytes: wire.MaxReport, ReportGameBytes: wire.MaxGameReport, RankedGamesPerDay: a.settings.RankedPerDay,
		},
		GameIDs: []int64{},
	}
}

// session handles what arrives on one connection of a bot.
type session struct {
	arena *Arena
	bot   *bot
	link  *link.WebSocket
	log   chan int64 // the connection's row in connection_log, once it has one
}

func (s *session) Message(m *wire.Incoming, at time.Time) {
	a, b := s.arena, s.bot
	switch m.Kind {
	case wire.KindAct:
		if t := a.tableOf(b, m.Act.GameID); t != nil {
			t.Act(s.link, m.Act, at)
			return
		}
		// Over, or no longer this bot's.
		ack := wire.Ack{GameID: m.Act.GameID, Decision: m.Act.Decision, Status: engine.GameOver}
		s.link.Send(wire.JSON, wire.AppendAck(nil, wire.JSON, &ack), nil)
	case wire.KindReady:
		a.ready(b, s.link, m.Ready)
	case wire.KindReadyAck:
		a.acknowledge(b, s.link, m.Check)
	case wire.Unreadable:
		t := a.tableOf(b, m.Act.GameID)
		if t == nil {
			t = a.onlyTable(b)
		}
		if t != nil {
			t.Unreadable(s.link, at)
		} else {
			s.link.Send(wire.JSON, wire.Encode(&wire.Notice{Type: "notice", Code: "unreadable", Message: "A message could not be read."}), nil)
		}
	}
}

func (a *Arena) tableOf(b *bot, game int64) *table.Table {
	a.mu.Lock()
	defer a.mu.Unlock()
	if g := b.games[game]; g != nil {
		return g.table
	}
	return nil
}

func (a *Arena) onlyTable(b *bot) *table.Table {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(b.games) == 1 {
		for _, g := range b.games {
			return g.table
		}
	}
	return nil
}

func (s *session) Closed(at time.Time) {
	a, b := s.arena, s.bot
	a.mu.Lock()
	var tables []*table.Table
	if b.link == s.link {
		b.link, b.wait, b.check = nil, nil, nil
		if code := s.link.CloseCode(); code == 0 && !b.house && !a.stopping {
			a.outage.lost(b, at, s.link.LastSeen())
		}
	}
	for _, g := range b.games {
		tables = append(tables, g.table)
	}
	id := b.id
	a.mu.Unlock()
	for _, t := range tables {
		t.Detach(s.link, at)
	}
	a.later(func(ctx context.Context) {
		if row := <-s.log; row != 0 {
			if err := a.store.disconnected(ctx, row, s.link.CloseCode(), at); err != nil {
				slog.Warn("disconnection not logged", "bot", id, "error", err)
			}
		}
	})
}

// perMinute counts what an address or a bot has done in the last minute.
type perMinute struct {
	most  int
	mu    sync.Mutex
	tries map[string][]time.Time
}

const (
	maxBadKeys  = 10 // invalid tokens of an address: this slows down guessing
	maxConnects = 30 // connections of a bot
)

func newPerMinute(most int) *perMinute {
	return &perMinute{most: most, tries: map[string][]time.Time{}}
}

func (k *perMinute) recent(who string, now time.Time) int {
	times := k.tries[who]
	for len(times) > 0 && now.Sub(times[0]) > time.Minute {
		times = times[1:]
	}
	if len(times) == 0 {
		delete(k.tries, who)
	} else {
		k.tries[who] = times
	}
	return len(times)
}

func (k *perMinute) tooMany(who string, now time.Time) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.recent(who, now) >= k.most
}

// note checks and consumes a slot together, including for simultaneous reconnects.
func (k *perMinute) note(who string, now time.Time) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.recent(who, now) >= k.most {
		return false
	}
	k.tries[who] = append(k.tries[who], now)
	return true
}

func (k *perMinute) forget(now time.Time) {
	k.mu.Lock()
	defer k.mu.Unlock()
	for who := range k.tries {
		k.recent(who, now)
	}
}
