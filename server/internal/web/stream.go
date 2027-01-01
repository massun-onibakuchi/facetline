package web

import (
	"bytes"
	"compress/flate"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// frame is one server-sent event as bytes. All the readers of a stream get the same ones. The packed
// form is a run of deflate blocks that refer to nothing before them, so that it fits into any
// reader's gzip stream: an event is compressed once however many watch, and no reader costs memory.
type frame struct {
	plain  []byte
	once   sync.Once
	packed []byte
}

func itoa(n int) string { return strconv.Itoa(n) }

// event makes a frame. data is a value, or JSON already.
func event(name, id string, data any) *frame {
	text, ok := data.(json.RawMessage)
	if !ok {
		var err error
		if text, err = json.Marshal(data); err != nil {
			panic("web: " + err.Error()) // plain data
		}
	}
	b := make([]byte, 0, len(text)+48)
	b = append(append(b, "event: "...), name...)
	if id != "" {
		b = append(append(b, "\nid: "...), id...)
	}
	b = append(append(b, "\ndata: "...), text...)
	return &frame{plain: append(b, "\n\n"...)}
}

var alive = &frame{plain: []byte(":\n\n")}

var packers = sync.Pool{New: func() any { w, _ := flate.NewWriter(nil, flate.DefaultCompression); return w }}

func (f *frame) bytes(zipped bool) []byte {
	if !zipped {
		return f.plain
	}
	f.once.Do(func() {
		var b bytes.Buffer
		w := packers.Get().(*flate.Writer)
		defer packers.Put(w)
		w.Reset(&b)
		w.Write(f.plain)
		w.Flush()
		f.packed = b.Bytes()
	})
	return f.packed
}

// gzipHeader starts a gzip stream. It never ends, so its trailer is never needed.
var gzipHeader = []byte{0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 0, 255}

// audience is who reads a stream. The relay's mutex guards it.
type audience struct {
	readers map[chan *frame]struct{}
	closed  bool
}

const waiting = 64 // frames that a slow reader may fall behind

func newAudience() *audience { return &audience{readers: map[chan *frame]struct{}{}} }

func (a *audience) send(f *frame) {
	for reader := range a.readers {
		select {
		case reader <- f:
		default:
			delete(a.readers, reader) // it reconnects and starts from a snapshot
			close(reader)
		}
	}
}

func (a *audience) close() {
	a.closed = true
	for reader := range a.readers {
		delete(a.readers, reader)
		close(reader)
	}
}

func (a *audience) join() chan *frame {
	reader := make(chan *frame, waiting)
	if a.closed {
		close(reader)
	} else {
		a.readers[reader] = struct{}{}
	}
	return reader
}

func (r *relay) leave(a *audience, reader chan *frame) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := a.readers[reader]; ok {
		delete(a.readers, reader)
		close(reader)
	}
}

func takesGzip(r *http.Request) bool {
	return slices.ContainsFunc(strings.Split(r.Header.Get("Accept-Encoding"), ","), func(e string) bool {
		name, quality, _ := strings.Cut(strings.TrimSpace(e), ";")
		return name == "gzip" && strings.ReplaceAll(quality, " ", "") != "q=0"
	})
}

// stream writes the first frames and then whatever comes, until either side leaves.
func stream(w http.ResponseWriter, r *http.Request, first []*frame, reader <-chan *frame) error {
	w.(*recorder).stream = true
	control := http.NewResponseController(w)
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store, no-transform")
	h.Set("X-Accel-Buffering", "no")
	zipped := takesGzip(r)
	var lead []byte
	if zipped {
		h.Set("Content-Encoding", "gzip")
		lead = gzipHeader
	}
	send := func(b []byte) bool {
		control.SetWriteDeadline(time.Now().Add(10 * time.Second))
		_, err := w.Write(b)
		return err == nil
	}
	if !send(lead) {
		return nil
	}
	for _, f := range first {
		if !send(f.bytes(zipped)) {
			return nil
		}
	}
	if control.Flush() != nil {
		return nil
	}
	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-r.Context().Done():
			return nil
		case f, open := <-reader:
			if !open || !send(f.bytes(zipped)) {
				return nil
			}
		case <-tick.C:
			if !send(alive.bytes(zipped)) {
				return nil
			}
		}
		if control.Flush() != nil {
			return nil
		}
	}
}

func (s *Server) streamGame(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	id, err := pathID(r, "game_id")
	if err != nil {
		return err
	}
	if err := s.query(r).done(); err != nil {
		return err
	}
	leave, err := s.relay.enter(r.Context(), s.caller(r))
	if err != nil {
		return err
	}
	defer leave()
	last, err := strconv.Atoi(r.Header.Get("Last-Event-ID"))
	if err != nil {
		last = -1
	}

	s.relay.mu.Lock()
	g := s.relay.live[id]
	if g == nil || g.over {
		s.relay.mu.Unlock()
		return errNotFound
	}
	var first []*frame
	// A stream that comes back goes on where it stopped, if that is not too long ago.
	if last >= 0 && last <= g.position.Rev && (last == g.position.Rev || len(g.recent) > 0 && g.recent[0].rev <= last+1) {
		for _, step := range g.recent {
			if step.rev > last {
				first = append(first, step.frame)
			}
		}
	} else {
		first = append(first, event("snapshot", itoa(g.position.Rev), g.snapshot()))
	}
	audience := g.audience
	reader := audience.join()
	s.relay.mu.Unlock()
	defer s.relay.leave(audience, reader)
	return stream(w, r, first, reader)
}

func (s *Server) streamArena(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	if err := s.query(r).done(); err != nil {
		return err
	}
	leave, err := s.relay.enter(r.Context(), s.caller(r))
	if err != nil {
		return err
	}
	defer leave()
	s.relay.mu.Lock()
	audience := s.relay.arena
	reader := audience.join()
	s.relay.mu.Unlock()
	defer s.relay.leave(audience, reader)
	// Read after joining: whatever changes from now on comes as an event.
	first, err := s.front.get(r.Context(), s)
	if err != nil {
		return err
	}
	return stream(w, r, []*frame{first}, reader)
}
