// Package feed carries public game events one way, from the arena to the processes that serve
// spectators: a stream of JSON lines over HTTP that starts with everything a reader needs to catch up.
// A reader that falls behind is cut off and starts over. The arena never waits for one.
package feed

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/massun-onibakuchi/facetline/engine"
)

// Game says what is public about a live game: never who sits in it.
type Game struct {
	ID        int64              `json:"id"`
	Ladder    string             `json:"ladder"`
	Seats     int                `json:"seats"`
	Mode      string             `json:"mode"`
	Ruleset   string             `json:"ruleset"`
	Control   engine.TimeControl `json:"time_control"`
	Band      int                `json:"band"` // lower bound of the 200-point band of the table's mean quick rating
	StartedAt time.Time          `json:"started_at"`
}

// State is a live game as far as it has come.
type State struct {
	Game     Game            `json:"game"`
	Position json.RawMessage `json:"position"` // PublicPosition of api/openapi.yaml
	History  json.RawMessage `json:"history"`  // every Event so far, as an array
}

// Counts are a ladder's numbers of waiting bots and live games.
type Counts struct {
	Waiting int `json:"waiting"`
	Live    int `json:"live"`
}

// Status is what the arena is doing.
type Status string

const (
	Open     Status = "open"
	Holding  Status = "holding"  // clocks stand still: most bots lost their connection at once
	Draining Status = "draining" // no new tables
)

// Message is one line of the stream. Exactly one group of fields is set.
type Message struct {
	// The first line: all live games.
	Sync *Sync `json:"sync,omitempty"`

	// A game that started.
	Start *State `json:"start,omitempty"`

	// A change of the game GameID.
	GameID int64           `json:"game_id,omitempty"`
	Step   json.RawMessage `json:"step,omitempty"`   // Step of api/openapi.yaml
	Clocks json.RawMessage `json:"clocks,omitempty"` // Clocks, when they stop or run again without a step
	Finish bool            `json:"finish,omitempty"` // the result is in the database

	Status Status            `json:"status,omitempty"`
	Counts map[string]Counts `json:"counts,omitempty"` // by ladder
}

// Sync is the state a stream starts from.
type Sync struct {
	Status Status            `json:"status"`
	Counts map[string]Counts `json:"counts"`
	Games  []*State          `json:"games"`
}

// backlog is how many lines may wait for a reader: tens of seconds of a full arena.
const backlog = 4096

// Publisher sends messages to all readers. The zero value is not usable.
type Publisher struct {
	mu      sync.Mutex
	status  Status
	counts  map[string]Counts
	games   map[int64]*State
	readers map[chan []byte]struct{}
	dropped func()
}

// NewPublisher returns a publisher without games. dropped is called for every reader cut off.
func NewPublisher(dropped func()) *Publisher {
	return &Publisher{status: Open, counts: map[string]Counts{}, games: map[int64]*State{}, readers: map[chan []byte]struct{}{}, dropped: dropped}
}

// Start announces a game, new or taken up again after a restart.
func (p *Publisher) Start(s State) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.games[s.Game.ID] = &s
	p.send(&Message{Start: &s})
}

// Step announces a step of a game: its JSON, that of the position after it and that of its events.
func (p *Publisher) Step(id int64, step, position, events []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	s := p.games[id]
	if s == nil {
		return
	}
	s.Position = position
	if len(s.History) > 2 {
		s.History = append(append(s.History[:len(s.History)-1], ','), events[1:]...)
	} else {
		s.History = append(s.History[:0], events...)
	}
	p.send(&Message{GameID: id, Step: step})
}

// Clocks announces that a game's clocks stopped or run again.
func (p *Publisher) Clocks(id int64, clocks, position []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if s := p.games[id]; s != nil {
		s.Position = position
		p.send(&Message{GameID: id, Clocks: clocks})
	}
}

// Finish announces that a game's result has been stored, and forgets the game.
func (p *Publisher) Finish(id int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.games[id] != nil {
		delete(p.games, id)
		p.send(&Message{GameID: id, Finish: true})
	}
}

// Report announces the arena's status and counts if they have changed.
func (p *Publisher) Report(status Status, counts map[string]Counts) {
	p.mu.Lock()
	defer p.mu.Unlock()
	same := status == p.status && len(counts) == len(p.counts)
	for ladder, c := range counts {
		same = same && p.counts[ladder] == c
	}
	if !same {
		p.status, p.counts = status, counts
		p.send(&Message{Status: status, Counts: counts})
	}
}

func (p *Publisher) send(m *Message) {
	if len(p.readers) == 0 {
		return
	}
	line := encode(m)
	for reader := range p.readers {
		select {
		case reader <- line:
		default:
			delete(p.readers, reader)
			close(reader)
			p.dropped()
		}
	}
}

func encode(m *Message) []byte {
	line, err := json.Marshal(m)
	if err != nil {
		panic("feed: " + err.Error()) // built from valid JSON
	}
	return append(line, '\n')
}

func (p *Publisher) subscribe() (chan []byte, []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	sync := &Sync{Status: p.status, Counts: p.counts, Games: make([]*State, 0, len(p.games))}
	for _, s := range p.games {
		sync.Games = append(sync.Games, s)
	}
	reader := make(chan []byte, backlog)
	p.readers[reader] = struct{}{}
	return reader, encode(&Message{Sync: sync})
}

func (p *Publisher) unsubscribe(reader chan []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.readers[reader]; ok {
		delete(p.readers, reader)
		close(reader)
	}
}

// heartbeat keeps a quiet stream alive and lets both sides notice a dead one. It is an empty line.
const heartbeat = 5 * time.Second

// ServeHTTP streams to one reader until it leaves or falls behind.
func (p *Publisher) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	reader, first := p.subscribe()
	defer p.unsubscribe(reader)
	control := http.NewResponseController(w)
	w.Header().Set("Content-Type", "application/x-ndjson")
	tick := time.NewTicker(heartbeat)
	defer tick.Stop()
	line, ok := first, true
	for ok {
		control.SetWriteDeadline(time.Now().Add(2 * heartbeat))
		if _, err := w.Write(line); err != nil || control.Flush() != nil {
			return
		}
		select {
		case line, ok = <-reader:
		case <-tick.C:
			line = []byte("\n")
		case <-r.Context().Done():
			return
		}
	}
}
