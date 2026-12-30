package link

import (
	"bytes"
	"context"
	"errors"
	"io"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

// Timing of the protocol's liveness check.
const (
	pingEvery  = 10 * time.Second
	pingMisses = 2
	writeLimit = 10 * time.Second
)

// Limits bounds what a peer may send. An answer to a request does not count as a message: however fast
// a bot thinks, its game sets the pace.
type Limits struct {
	FrameBytes        int64
	MessagesPerSecond int
}

// WebSocket is a link over one connection.
type WebSocket struct {
	ws     *websocket.Conn
	out    outbox
	limits Limits
	cancel context.CancelFunc
	ctx    context.Context
	seen   atomic.Int64 // unix nanoseconds of the last sign of life
	closed atomic.Pointer[websocket.CloseError]
	told   chan struct{} // closed when the peer has been told why, or could not be
	asked  atomic.Int64  // requests sent since the reader last looked
}

// NewWebSocket wraps a connection. Serve has to be called for anything to happen.
func NewWebSocket(ws *websocket.Conn, limits Limits) *WebSocket {
	ws.SetReadLimit(limits.FrameBytes)
	c := &WebSocket{ws: ws, out: newOutbox(false), limits: limits, told: make(chan struct{})}
	c.ctx, c.cancel = context.WithCancel(context.Background())
	c.seen.Store(time.Now().UnixNano())
	return c
}

// Send queues a message in its form. sent goes with a request, and is called once that has been written.
func (c *WebSocket) Send(form wire.Form, message []byte, sent func(time.Time)) {
	if sent != nil {
		c.asked.Add(1)
	}
	if c.out.push(form, message, sent) != nil {
		c.Close(wire.CloseLimit, "not reading")
	}
}

// LastSeen returns when the peer last sent anything, an answer to a ping included.
func (c *WebSocket) LastSeen() time.Time { return time.Unix(0, c.seen.Load()) }

// Close ends the link with a close code. What is still queued is dropped.
func (c *WebSocket) Close(code int, reason string) {
	if c.closed.CompareAndSwap(nil, &websocket.CloseError{Code: websocket.StatusCode(code), Reason: reason}) {
		go func() {
			c.ws.Close(websocket.StatusCode(code), reason)
			c.cancel()
			close(c.told)
		}()
	}
}

// Finish ends the link once the peer has got everything.
func (c *WebSocket) Finish() { c.out.finish() }

// CloseCode returns the code this side closed the link with, or 0 if it did not.
func (c *WebSocket) CloseCode() int {
	if e := c.closed.Load(); e != nil {
		return int(e.Code)
	}
	return 0
}

// Serve reads until the connection ends, whoever ends it.
func (c *WebSocket) Serve(h Handler) {
	go c.write()
	go c.ping()
	c.read(h)
	if c.closed.Load() != nil {
		<-c.told
	}
	c.cancel()
	c.out.close()
	c.ws.CloseNow()
	h.Closed(time.Now())
}

func (c *WebSocket) read(h Handler) {
	var buffer bytes.Buffer
	budget := float64(2 * c.limits.MessagesPerSecond)
	last := time.Now()
	for {
		kind, r, err := c.ws.Reader(c.ctx)
		if err != nil {
			return
		}
		buffer.Reset()
		if _, err := buffer.ReadFrom(r); err != nil && !errors.Is(err, io.EOF) {
			var tooBig websocket.CloseError
			if errors.As(err, &tooBig) || errors.Is(err, websocket.ErrMessageTooBig) {
				c.Close(wire.CloseLimit, "message too large")
			}
			return
		}
		now := time.Now()
		c.seen.Store(now.UnixNano())
		budget = min(float64(2*c.limits.MessagesPerSecond), budget+now.Sub(last).Seconds()*float64(c.limits.MessagesPerSecond)) + float64(c.asked.Swap(0))
		last = now
		form := wire.JSON
		if kind == websocket.MessageBinary {
			form = wire.Binary
		}
		f := wire.ReadFrame(form, buffer.Bytes())
		for m := (wire.Incoming{}); c.closed.Load() == nil && f.Next(&m); {
			if budget--; budget < 0 {
				c.Close(wire.CloseLimit, "too many messages")
				return
			}
			h.Message(&m, now)
		}
	}
}

func (c *WebSocket) write() {
	for {
		f, ok := c.out.take()
		if !ok {
			if c.out.finished() {
				c.Close(int(websocket.StatusNormalClosure), "over")
				return
			}
			select {
			case <-c.out.wake:
				continue
			case <-c.ctx.Done():
				return
			}
		}
		kind := websocket.MessageText
		if f.form == wire.Binary {
			kind = websocket.MessageBinary
		}
		ctx, cancel := context.WithTimeout(c.ctx, writeLimit)
		err := c.ws.Write(ctx, kind, f.payload())
		cancel()
		if err != nil {
			c.cancel()
			return
		}
		c.out.done(f, time.Now())
	}
}

func (c *WebSocket) ping() {
	tick := time.NewTicker(pingEvery)
	defer tick.Stop()
	misses := 0
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-tick.C:
		}
		ctx, cancel := context.WithTimeout(c.ctx, pingEvery)
		err := c.ws.Ping(ctx)
		cancel()
		if err == nil {
			misses = 0
			c.seen.Store(time.Now().UnixNano())
		} else if misses++; misses >= pingMisses {
			c.cancel()
			return
		}
	}
}
