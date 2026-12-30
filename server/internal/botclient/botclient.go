// Package botclient is the bot's side of the protocol for bots written in Go: it stays connected,
// asks for games and answers requests. It speaks the binary form.
package botclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

// Config says who plays and how.
type Config struct {
	URL   string // of the bot endpoint
	Token string
	Agent string // the User-Agent
	// Practice asks for practice games, and AtOnce for how many games at a time.
	Practice bool
	AtOnce   int
	Games    int // after how many games to stop, 0 for never
	// Decide answers a request. It is called from many goroutines at once, and must not keep p.
	Decide func(ctx context.Context, p *wire.Position) engine.Move
	// Ended, if set, is told of every game_end.
	Ended func(*wire.GameEnd)
	// Acked, if set, is told how long the server took to answer a move.
	Acked func(time.Duration)
}

// ErrRefused is returned when the server does not want the bot at all.
var ErrRefused = errors.New("botclient: the token is not accepted")

// Run plays until ctx ends, the wanted number of games is over, or the server turns the bot away for
// good. It reconnects whenever the connection breaks.
func Run(ctx context.Context, config Config) error {
	c := &client{Config: config}
	for wait := time.Second; ; wait = min(2*wait, 30*time.Second) {
		connected, err := c.connection(ctx)
		if ctx.Err() != nil || c.finished() || errors.Is(err, ErrRefused) {
			return errors.Join(ctx.Err(), refusal(err))
		}
		if connected {
			wait = time.Second
		}
		pause := wait/2 + rand.N(wait)
		slog.Info("connection lost", "error", err, "again_in", pause.Round(time.Millisecond).String())
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(pause):
		}
	}
}

func refusal(err error) error {
	if errors.Is(err, ErrRefused) {
		return err
	}
	return nil
}

type client struct {
	Config
	over int // games
}

func (c *client) finished() bool { return c.Games > 0 && c.over >= c.Games }

// control holds the members of the JSON messages that a client acts on.
type control struct {
	Type   string     `json:"type"`
	Check  string     `json:"check"`
	Code   string     `json:"code"`
	Reason string     `json:"reason"`
	Until  *time.Time `json:"until"`
}

const readLimit = 4 << 20

func (c *client) connection(parent context.Context) (connected bool, err error) {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	header := http.Header{"Authorization": {"Bearer " + c.Token}, "User-Agent": {c.Agent}}
	dial, stop := context.WithTimeout(ctx, 10*time.Second)
	ws, answer, err := websocket.Dial(dial, c.URL, &websocket.DialOptions{HTTPHeader: header})
	stop()
	if err != nil {
		if answer != nil && (answer.StatusCode == http.StatusUnauthorized || answer.StatusCode == http.StatusForbidden) {
			return false, fmt.Errorf("%w: %s", ErrRefused, answer.Status)
		}
		return false, err
	}
	defer ws.CloseNow()
	ws.SetReadLimit(readLimit)
	s := &session{client: c, ws: ws, ctx: ctx}
	for {
		kind, data, err := ws.Read(ctx)
		if err != nil {
			switch websocket.CloseStatus(err) {
			case wire.CloseReplaced, wire.CloseRevoked:
				return true, fmt.Errorf("%w: %w", ErrRefused, err)
			}
			return true, err
		}
		if kind == websocket.MessageBinary {
			err = s.binary(data)
		} else {
			err = s.text(data)
		}
		if err != nil {
			return true, err
		}
		if c.finished() {
			ws.Close(websocket.StatusNormalClosure, "")
			return true, nil
		}
	}
}

// session is one connection.
type session struct {
	*client
	ws   *websocket.Conn
	ctx  context.Context
	sent sync.Map // game and decision to when the act went out, if somebody asks
}

type question struct {
	game     int64
	decision uint32
}

func (s *session) send(kind websocket.MessageType, message []byte) error {
	ctx, cancel := context.WithTimeout(s.ctx, 10*time.Second)
	defer cancel()
	return s.ws.Write(ctx, kind, message)
}

func (s *session) ready() error {
	mode := "ranked"
	if s.Practice {
		mode = "practice"
	}
	return s.send(websocket.MessageText, fmt.Appendf(nil, `{"type":"ready","mode":%q,"count":%d,"wire":"binary"}`, mode, max(1, s.AtOnce)))
}

func (s *session) text(data []byte) error {
	var messages []json.RawMessage
	if len(data) > 0 && data[0] == '[' {
		if err := json.Unmarshal(data, &messages); err != nil {
			return err
		}
	} else {
		messages = []json.RawMessage{data}
	}
	for _, text := range messages {
		var m control
		if err := json.Unmarshal(text, &m); err != nil {
			return err
		}
		var err error
		switch m.Type {
		case "hello":
			err = s.ready()
		case "ready_check":
			err = s.send(websocket.MessageText, fmt.Appendf(nil, `{"type":"ready_ack","check":%q}`, m.Check))
		case "eliminated":
			err = s.done()
		case "game_end":
			var end wire.GameEnd
			if err = json.Unmarshal(text, &end); err == nil {
				if s.Ended != nil {
					s.Ended(&end)
				}
				err = s.done()
			}
		case "notice":
			s.notice(&m)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *session) notice(m *control) {
	if m.Code != "queue_refused" {
		return
	}
	pause := 30 * time.Second
	if m.Until != nil {
		pause = time.Until(*m.Until) + time.Second
	}
	slog.Info("not queued", "reason", m.Reason, "again_in", pause.Round(time.Second).String())
	time.AfterFunc(max(pause, time.Second), func() {
		if s.ctx.Err() == nil {
			s.ready()
		}
	})
}

func (s *session) binary(data []byte) error {
	for len(data) > 0 {
		var m wire.ServerMessage
		position, ack := &wire.Position{}, &wire.Ack{}
		rest, err := wire.DecodeServer(data, &m, position, ack)
		if err != nil {
			return err
		}
		data = rest
		switch {
		case m.Position != nil && m.Position.Kind != engine.PhaseOver:
			s.decide(m.Position)
		case m.Ack != nil && s.Acked != nil:
			if at, ok := s.sent.LoadAndDelete(question{ack.GameID, ack.Decision}); ok {
				s.Acked(time.Since(at.(time.Time)))
			}
		}
	}
	return nil
}

func (s *session) decide(p *wire.Position) {
	go func() {
		move := s.Decide(s.ctx, p)
		if s.ctx.Err() != nil {
			return
		}
		if s.Acked != nil {
			s.sent.Store(question{p.GameID, p.Decision}, time.Now())
		}
		// A failure ends the connection, and the request comes again on the next one.
		_ = s.send(websocket.MessageBinary, wire.AppendAct(nil, wire.Binary, p.GameID, p.Decision, move))
	}()
}

// done counts a game that is over for the bot and asks for the next one.
func (s *session) done() error {
	if s.over++; s.finished() {
		return nil
	}
	return s.ready()
}
