package link

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

// asker sends a request for every move it gets.
type asker struct {
	link *WebSocket
	left int
}

func (a *asker) Message(*wire.Incoming, time.Time) {
	if a.left--; a.left >= 0 {
		a.link.Send(wire.JSON, []byte(`{"type":"request"}`), func(time.Time) {})
	}
}

func (a *asker) Closed(time.Time) {}

// A bot may answer as fast as it is asked. What it sends unasked is limited, and it is told so.
func TestLimit(t *testing.T) {
	const asked = 500
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		l := NewWebSocket(ws, Limits{FrameBytes: 1 << 10, MessagesPerSecond: 20})
		l.Serve(&asker{l, asked})
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()
	act := []byte(`{"type":"act","game_id":1,"decision":0,"move":{}}`)
	for i := range asked {
		if err := ws.Write(ctx, websocket.MessageText, act); err != nil {
			t.Fatalf("after %d answers: %v", i, err)
		}
		if _, _, err := ws.Read(ctx); err != nil {
			t.Fatalf("after %d answers: %v", i, err)
		}
	}
	for range 100 {
		ws.Write(ctx, websocket.MessageText, act)
	}
	if _, _, err := ws.Read(ctx); websocket.CloseStatus(err) != wire.CloseLimit {
		t.Errorf("the flood ended with %v", err)
	}
}
