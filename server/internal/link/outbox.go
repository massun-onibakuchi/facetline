// Package link carries the bot protocol over the transports it runs on: a WebSocket, or the standard
// input and output of a process.
package link

import (
	"errors"
	"sync"
	"time"

	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

// Handler receives what arrives on a link. Its methods are called from the link's reading goroutine,
// Closed last and once.
type Handler interface {
	// Message handles one message that was read at the given time. It must copy what it keeps.
	Message(m *wire.Incoming, at time.Time)
	Closed(at time.Time)
}

// maxQueued is how much may wait for a peer that does not read.
const maxQueued = 1 << 20

var errSlow = errors.New("link: the peer does not read")

// outbox queues messages for one writer, which sends everything that waits at once: messages that
// were ready together share a frame, and nothing is held back to fill one.
type outbox struct {
	single bool // every message goes alone
	mu     sync.Mutex
	queue  []frame
	spare  []frame // written frames, whose memory the queue uses again
	bytes  int
	closed bool
	last   bool // nothing more will come
	wake   chan struct{}
}

// frame is a run of messages of one form. The data of a text frame starts with the bracket that it
// needs only if it holds more than one message.
type frame struct {
	form     wire.Form
	data     []byte
	messages int
	sent     []func(time.Time)
}

func newOutbox(single bool) outbox { return outbox{single: single, wake: make(chan struct{}, 1)} }

// push queues a message. sent, if not nil, is called when it has been written.
func (o *outbox) push(form wire.Form, message []byte, sent func(time.Time)) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.closed {
		return nil
	}
	if o.bytes += len(message); o.bytes > maxQueued {
		return errSlow
	}
	if n := len(o.queue); n == 0 || o.single || o.queue[n-1].form != form || form == wire.Binary && len(o.queue[n-1].data)+len(message) > maxFrame {
		var f frame
		if k := len(o.spare); k > 0 {
			f, o.spare = o.spare[k-1], o.spare[:k-1]
		}
		f.form, f.data, f.messages, f.sent = form, f.data[:0], 0, f.sent[:0]
		o.queue = append(o.queue, f)
	}
	f := &o.queue[len(o.queue)-1]
	if form == wire.JSON {
		if f.messages == 0 {
			f.data = append(f.data, '[')
		} else {
			f.data = append(f.data, ',')
		}
	}
	f.data = append(f.data, message...)
	f.messages++
	if sent != nil {
		f.sent = append(f.sent, sent)
	}
	select {
	case o.wake <- struct{}{}:
	default:
	}
	return nil
}

// maxFrame bounds a binary frame so that a reader can keep a buffer of fixed size.
const maxFrame = 1 << 16

// take returns the oldest frame.
func (o *outbox) take() (frame, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if len(o.queue) == 0 {
		return frame{}, false
	}
	f := o.queue[0]
	o.queue = append(o.queue[:0], o.queue[1:]...)
	o.bytes -= len(f.data)
	if len(o.queue) == 0 {
		o.bytes = 0
	}
	return f, true
}

// done tells the senders of a written frame and keeps its memory.
func (o *outbox) done(f frame, at time.Time) {
	for _, sent := range f.sent {
		sent(at)
	}
	clear(f.sent)
	o.mu.Lock()
	if len(o.spare) < 4 {
		o.spare = append(o.spare, f)
	}
	o.mu.Unlock()
}

// finish has the writer stop when everything is written.
func (o *outbox) finish() {
	o.mu.Lock()
	o.last = true
	o.mu.Unlock()
	select {
	case o.wake <- struct{}{}:
	default:
	}
}

func (o *outbox) finished() bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.last && len(o.queue) == 0
}

func (o *outbox) close() {
	o.mu.Lock()
	o.closed, o.queue = true, nil
	o.mu.Unlock()
}

// payload returns the bytes to put into a WebSocket frame.
func (f *frame) payload() []byte {
	if f.form == wire.Binary {
		return f.data
	}
	if f.messages == 1 {
		return f.data[1:]
	}
	f.data = append(f.data, ']')
	return f.data
}
