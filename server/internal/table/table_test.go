package table

import (
	"encoding/json"
	"math/rand/v2"
	"sync/atomic"
	"testing"
	"time"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

// peer is a link whose other side is the test.
type peer struct {
	t   *testing.T
	got chan map[string]any
}

func newPeer(t *testing.T) *peer { return &peer{t: t, got: make(chan map[string]any, 1000)} }

func (p *peer) Send(_ wire.Form, message []byte, sent func(time.Time)) {
	var m map[string]any
	if err := json.Unmarshal(message, &m); err != nil {
		p.t.Errorf("%v in %s", err, message)
	}
	p.got <- m
	if sent != nil {
		go sent(time.Now())
	}
}

func (p *peer) LastSeen() time.Time { return time.Now() }

// next returns the next message of a type and drops what comes before it.
func (p *peer) next(kind string) map[string]any {
	p.t.Helper()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case m := <-p.got:
			if m["type"] == kind {
				return m
			}
		case <-timeout:
			p.t.Fatalf("no %s came", kind)
		}
	}
}

// quiet fails if a message of a type is there.
func (p *peer) quiet(kind string) {
	p.t.Helper()
	time.Sleep(30 * time.Millisecond)
	for {
		select {
		case m := <-p.got:
			if m["type"] == kind {
				p.t.Fatalf("unexpected %v", m)
			}
		default:
			return
		}
	}
}

// keeper is a host that closes the table when the game is over.
type keeper struct {
	eliminations chan engine.Elimination
	stopped      chan uint32
	refused      atomic.Int32
	storing      chan struct{} // if not nil, the result is stored once it is closed
}

func (k *keeper) Eliminated(_ *Table, e engine.Elimination, _ time.Time) *time.Time {
	k.eliminations <- e
	return nil
}
func (k *keeper) Changed(_ *Table, c *Change) {
	if c.Violation >= 0 {
		k.refused.Add(1)
	}
}
func (k *keeper) Clocks(*Table, *engine.Position, time.Time) {}
func (k *keeper) Finished(t *Table) {
	go func() {
		if k.storing != nil {
			<-k.storing
		}
		t.Close([]byte(`{"type":"game_end"}`))
	}()
}
func (k *keeper) Stopped(_ *Table, spent uint32) { k.stopped <- spent }
func (k *keeper) Answered(time.Duration)         {}
func first(moves []engine.Move) engine.Move      { return moves[0] }
func seated(seats int, control engine.TimeControl) *engine.Referee {
	ref, err := engine.NewReferee(engine.RulesetFor(seats), control, engine.Shuffle(seats, rand.New(rand.NewPCG(1, 2))), first)
	if err != nil {
		panic(err)
	}
	return ref
}

type fixture struct {
	*Table
	*keeper
	peers []*peer
}

func start(t *testing.T, seats int, control engine.TimeControl, options Options) *fixture {
	f := &fixture{keeper: &keeper{eliminations: make(chan engine.Elimination, 4), stopped: make(chan uint32, 1)}}
	c := Config{GameID: 7, Mode: "ranked", Grace: 100 * time.Millisecond, Violations: 3}
	var links []Link
	for range seats {
		p := newPeer(t)
		f.peers = append(f.peers, p)
		links = append(links, p)
		c.Options = append(c.Options, options)
	}
	f.Table = New(c, seated(seats, control), f)
	go f.Run(links, false)
	t.Cleanup(func() { f.Stop() })
	return f
}

var hour = engine.TimeControl{InitialMS: 3_600_000}

func act(decision uint32, legal any) wire.Act {
	a := wire.Act{GameID: 7, Decision: decision}
	text, _ := json.Marshal(legal)
	if json.Unmarshal(text, &a.Move) != nil {
		a.Malformed = true
	}
	return a
}

func TestRefusals(t *testing.T) {
	f := start(t, 3, hour, Options{})
	f.peers[0].next("request")
	illegal := act(0, map[string]any{"buy": 0, "pay": []int{1, 0, 0, 0, 0, 0}})
	refused := func(link *peer, a wire.Act, reason string, violations float64) {
		t.Helper()
		f.Act(link, a, time.Now())
		if ack := link.next("ack"); ack["error"] != reason || ack["violations"] != violations {
			t.Errorf("got %v, want %s and %v violations", ack, reason, violations)
		}
	}
	refused(f.peers[0], act(5, nil), "stale_decision", 0)
	refused(f.peers[1], act(0, nil), "not_your_turn", 0)
	refused(f.peers[0], wire.Act{GameID: 7, Malformed: true}, "malformed", 1)
	refused(f.peers[0], illegal, "illegal_move", 2)
	refused(f.peers[0], illegal, "illegal_move", 3)
	if e := <-f.eliminations; e.Seat != 0 || e.Reason != engine.Violation {
		t.Errorf("eliminated: %+v", e)
	}
	if n := f.refused.Load(); n != 3 {
		t.Errorf("the host has heard of %d refused moves", n)
	}
	f.peers[0].next("eliminated")
	// The stand-in has moved, and the others play on.
	request := f.peers[1].next("request")
	if request["decision"] != 1.0 {
		t.Errorf("the next request is %v", request["decision"])
	}
	f.Act(f.peers[1], act(1, request["legal"].([]any)[0]), time.Now())
	if ack := f.peers[1].next("ack"); ack["accepted"] != true {
		t.Errorf("a legal move was answered %v", ack)
	}
	f.peers[2].next("request")
}

func TestTimeout(t *testing.T) {
	f := start(t, 2, engine.TimeControl{InitialMS: 50}, Options{})
	f.peers[0].next("request")
	if e := <-f.eliminations; e.Seat != 0 || e.Reason != engine.Timeout || e.ElapsedMS != 50 {
		t.Errorf("eliminated: %+v", e)
	}
	f.peers[1].next("game_end")
}

// A bot that comes back within the grace period finds the open decision and the whole history.
func TestReconnect(t *testing.T) {
	f := start(t, 2, hour, Options{})
	request := f.peers[0].next("request")
	f.Act(f.peers[0], act(0, request["legal"].([]any)[0]), time.Now())
	f.peers[1].next("request")
	f.Detach(f.peers[1], time.Now())
	time.Sleep(50 * time.Millisecond)
	back := newPeer(t)
	f.Attach([]uint8{1}, back)
	if m := back.next("game_start"); m["resumed"] != true {
		t.Errorf("game_start is %v", m)
	}
	request = back.next("request")
	if request["decision"] != 1.0 || len(request["events"].([]any)) == 0 {
		t.Errorf("the request is %v with events %v", request["decision"], request["events"])
	}
	// The old connection no longer has a say.
	f.Act(f.peers[1], act(1, request["legal"].([]any)[0]), time.Now())
	f.peers[1].quiet("ack")
	f.Detach(back, time.Now())
	if e := <-f.eliminations; e.Seat != 1 || e.Reason != engine.Disconnect {
		t.Errorf("eliminated: %+v", e)
	}
}

// Storing a result may take a while. A bot that comes back in the meantime still learns how the game ended.
func TestReconnectAfterTheEnd(t *testing.T) {
	f := &fixture{keeper: &keeper{eliminations: make(chan engine.Elimination, 4), storing: make(chan struct{})}}
	f.Table = New(Config{GameID: 7, Mode: "ranked", Grace: time.Hour, Violations: 3, Options: make([]Options, 2)}, seated(2, hour), f)
	first := newPeer(t)
	go f.Run([]Link{first, newPeer(t)}, false)
	f.Forfeit(1, engine.Disqualified)
	<-f.eliminations
	f.Detach(first, time.Now())
	back := newPeer(t)
	f.Attach([]uint8{0}, back)
	back.next("game_start")
	close(f.storing)
	back.next("game_end")
}

// A move that was read in time counts, even if the table gets to it after the deadline.
func TestMoveJustInTime(t *testing.T) {
	f := start(t, 2, engine.TimeControl{InitialMS: 60}, Options{})
	request := f.peers[0].next("request")
	read := time.Now()
	busy := make(chan struct{})
	f.post(func() { <-busy })
	f.Act(f.peers[0], act(0, request["legal"].([]any)[0]), read)
	time.Sleep(100 * time.Millisecond)
	close(busy)
	if ack := f.peers[0].next("ack"); ack["accepted"] != true {
		t.Errorf("the ack is %v", ack)
	}
}

// A table that was told to stop gives nobody up any more, even if a deadline passed before it got to that.
func TestStopAtTheDeadline(t *testing.T) {
	f := start(t, 2, engine.TimeControl{InitialMS: 60}, Options{})
	f.peers[0].next("request")
	busy := make(chan struct{})
	f.post(func() { <-busy })
	f.Stop()
	time.Sleep(100 * time.Millisecond)
	close(busy)
	<-f.Done()
	if len(f.eliminations) > 0 {
		t.Error("a seat was given up after the stop")
	}
}

// A bot whose seat was given up while it was connecting is told so.
func TestReconnectAfterElimination(t *testing.T) {
	f := start(t, 3, hour, Options{})
	f.Forfeit(1, engine.Disqualified)
	<-f.eliminations
	back := newPeer(t)
	f.Attach([]uint8{1}, back)
	if m := back.next("eliminated"); m["reason"] != "disqualified" {
		t.Errorf("got %v", m)
	}
}

// While the arena is at fault nobody is eliminated for being away and no time passes; what the open
// decision used since the bot was last heard of is given back.
func TestHold(t *testing.T) {
	f := start(t, 2, engine.TimeControl{InitialMS: 300}, Options{})
	f.peers[0].next("request")
	seen := time.Now()
	time.Sleep(60 * time.Millisecond)
	f.Detach(f.peers[0], time.Now())
	f.Hold(true, map[uint8]time.Time{0: seen})
	time.Sleep(500 * time.Millisecond)
	select {
	case e := <-f.eliminations:
		t.Fatalf("eliminated: %+v", e)
	default:
	}
	back := newPeer(t)
	f.Attach([]uint8{0}, back)
	request := back.next("request")
	if left := request["time_left_ms"].(float64); left < 250 {
		t.Errorf("%v ms left of 300", left)
	}
	f.Hold(false, nil)
	if e := <-f.eliminations; e.Reason != engine.Timeout {
		t.Errorf("eliminated: %+v", e)
	}
}

func TestUpdates(t *testing.T) {
	f := start(t, 2, hour, Options{Updates: true, NoLegal: true})
	request := f.peers[0].next("request")
	if request["legal"] != nil {
		t.Error("a list of moves for a bot that does not want one")
	}
	f.peers[1].next("update")
	f.Act(f.peers[0], act(0, map[string]any{"take": []int{1, 1, 1, 0, 0, 0}}), time.Now())
	f.peers[0].next("ack")
	update := f.peers[0].next("update")
	if update["decision"] != 1.0 || update["clocks_ms"] == nil {
		t.Errorf("the update is %v", update)
	}
}

func TestStop(t *testing.T) {
	f := start(t, 2, hour, Options{})
	f.peers[0].next("request")
	time.Sleep(50 * time.Millisecond)
	f.Stop()
	if spent := <-f.stopped; spent < 40 || spent > 5000 {
		t.Errorf("stopped after %d ms", spent)
	}
	<-f.Done()
}
