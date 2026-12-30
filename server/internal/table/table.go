// Package table runs one game between participants who answer over links. It asks them, times them,
// refuses what is wrong, removes who does not answer, and tells its host what happened. It knows
// neither who the participants are nor where games are kept.
package table

import (
	"slices"
	"time"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

// Link is one participant's connection. A participant in several seats uses the same one for all.
type Link interface {
	Send(form wire.Form, message []byte, sent func(at time.Time))
	// LastSeen returns when the other side last gave a sign of life.
	LastSeen() time.Time
}

// Options are what a participant chose for its seat.
type Options struct {
	Form    wire.Form `json:"form,omitempty"`
	Updates bool      `json:"updates,omitempty"`
	NoLegal bool      `json:"no_legal,omitempty"`
}

// Config describes a game to run.
type Config struct {
	GameID     int64
	Mode       string
	Options    []Options     // by seat
	Opponents  []string      // names by seat, or nil if they stay secret
	Grace      time.Duration // how long a seat may be away while it is asked
	Violations int           // malformed or illegal submissions that eliminate a seat
}

// Change is what one event did to a game: some decisions, or an elimination, or both.
type Change struct {
	Decisions    []engine.Decision
	Eliminations []engine.Elimination
	Reports      []Report
	Violation    int // the seat a refused submission was counted against, or -1
	Refusal      engine.Status
	Steps        []engine.Step
	At           time.Time
}

// Report is a bot's checked analysis of one decision.
type Report struct {
	Decision uint32
	Seat     uint8
	JSON     []byte
}

// Host runs tables. Its methods are called from the table's goroutine: they must not wait for
// anything slower than the local disk.
type Host interface {
	// Eliminated decides what an elimination costs the participant. It returns when they may queue
	// again, or nil if it costs nothing.
	Eliminated(t *Table, e engine.Elimination, at time.Time) *time.Time
	// Changed is called after every change and before anyone at the table learns of it.
	Changed(t *Table, c *Change)
	// Clocks is called when the clocks stop or run again without a change.
	Clocks(t *Table, p *engine.Position, at time.Time)
	// Finished is called once when the game is over. The host answers with Close.
	Finished(t *Table)
	// Stopped is called instead when Stop ended the table; spent is what the pending decision used.
	Stopped(t *Table, spentMS uint32)
	// Answered measures the time from reading a move to having written the next request. Unlike the
	// others it is called from any goroutine.
	Answered(delay time.Duration)
}

type seat struct {
	Options
	link        Link
	told        int // events the participant has been sent
	violations  int
	reportBytes int
	lostAt      time.Time // when the link went away
}

// Table is a game in progress. Its methods may be called from any goroutine; all but the accessors
// take effect in the order of the calls.
type Table struct {
	config Config
	host   Host
	ref    *engine.Referee
	seats  []seat

	inbox chan func()
	done  chan struct{}
	timer *time.Timer
	epoch time.Time // origin of the referee's clock

	asked  askState
	held   bool // the clocks stand still
	ended  bool
	buffer []byte
}

// askState follows the request for the open decision.
type askState struct {
	at      time.Time // when the decision opened
	waiting bool      // the request is on its way out; the clock starts when it has been written
	after   time.Time // when the move that led to it was read, zero if none
}

// New prepares a table for a game that starts or, if ref has seen decisions, goes on. Run starts it.
func New(config Config, ref *engine.Referee, host Host) *Table {
	t := &Table{
		config: config, host: host, ref: ref, seats: make([]seat, ref.Rules().Seats),
		inbox: make(chan func(), 32), done: make(chan struct{}), timer: time.NewTimer(time.Hour), epoch: time.Now(),
	}
	for i := range t.seats {
		t.seats[i].Options = config.Options[i]
	}
	return t
}

// ID returns the game's id.
func (t *Table) ID() int64 { return t.config.GameID }

// Referee returns the game's referee. Only the host may use it, during its callbacks or after Done.
func (t *Table) Referee() *engine.Referee { return t.ref }

// Done is closed when the table has ended.
func (t *Table) Done() <-chan struct{} { return t.done }

func (t *Table) post(f func()) {
	select {
	case t.inbox <- f:
	case <-t.done:
	}
}

// Run plays the game. links are the participants' links by seat, or nil for a game that is taken up
// again and whose participants have yet to come back.
func (t *Table) Run(links []Link, held bool) {
	defer close(t.done)
	defer t.timer.Stop()
	t.held = held
	for i, link := range links {
		if t.seats[i].link = link; link != nil {
			t.greet(uint8(i), false)
		}
	}
	if t.ref.Over() {
		t.host.Finished(t)
	} else {
		t.ask(time.Now(), time.Time{})
		t.update()
	}
	for !t.ended {
		t.arm()
		select {
		case f := <-t.inbox:
			f()
		case <-t.timer.C:
			// What was read in time counts, however late this goroutine gets to look at it.
			for more := true; more && !t.ended; {
				select {
				case f := <-t.inbox:
					f()
				default:
					more = false
				}
			}
			if !t.ended {
				t.expire(time.Now())
			}
		}
	}
}

// slack is how long after a deadline a seat is given up: a move read just in time needs a moment to
// get here. It is judged by when it was read, so this gives nobody more time to think.
const slack = 5 * time.Millisecond

func (t *Table) reading(at time.Time) time.Duration { return at.Sub(t.epoch) }

// arm sets the timer to when the asked seat is out of time or has been away too long.
func (t *Table) arm() {
	wait := time.Hour
	if asked, _, ok := t.ref.Asked(); ok && !t.held {
		now := time.Now()
		if t.ref.Running() {
			wait = t.ref.Left(t.reading(now)) + slack
		}
		if t.seats[asked].link == nil {
			wait = min(wait, t.awayUntil(asked).Sub(now))
		}
	}
	t.timer.Reset(max(0, wait))
}

func (t *Table) awayUntil(asked uint8) time.Time {
	from := t.asked.at
	if lost := t.seats[asked].lostAt; lost.After(from) {
		from = lost
	}
	return from.Add(t.config.Grace)
}

func (t *Table) expire(now time.Time) {
	asked, _, ok := t.ref.Asked()
	if !ok || t.held {
		return
	}
	before := t.mark()
	reading := t.reading(now)
	if !t.ref.Expire(reading) {
		if t.seats[asked].link != nil || now.Before(t.awayUntil(asked)) {
			return
		}
		t.ref.Forfeit(asked, engine.Disconnect, reading)
	}
	t.changed(before, change{at: now})
}

// mark remembers how far the game has come, so that changed can tell what is new.
type mark struct{ decisions, eliminations int }

func (t *Table) mark() mark { return mark{t.ref.Decisions(), len(t.ref.Eliminations())} }

// change is what the table knows about an event besides what the referee made of it.
type change struct {
	at      time.Time
	read    time.Time // when the move behind it was read, zero if there is none
	reports []Report
	ack     func()        // sends the submitter's ack
	refusal engine.Status // why the submission that led to it was refused, if it was,
	refused uint8         // and whose it was
}

// changed tells the host and then the seats what an event did.
func (t *Table) changed(before mark, c change) {
	record := t.ref.Record()
	now := c.at
	change := Change{
		Decisions: record.Decisions[before.decisions:], Eliminations: record.Eliminations[before.eliminations:],
		Reports: c.reports, Violation: -1, Steps: t.ref.Steps(), At: now,
	}
	if c.refusal != engine.Accepted {
		change.Violation, change.Refusal = int(c.refused), c.refusal
	}
	if t.held {
		for i := range change.Steps {
			change.Steps[i].Position.Running = engine.None
		}
	}
	penalties := make([]*time.Time, len(change.Eliminations))
	for i, e := range change.Eliminations {
		penalties[i] = t.host.Eliminated(t, e, now)
	}
	t.host.Changed(t, &change)
	if c.ack != nil {
		c.ack()
	}
	for i, e := range change.Eliminations {
		if link := t.seats[e.Seat].link; link != nil {
			link.Send(wire.JSON, wire.Encode(&wire.Eliminated{
				Type: "eliminated", GameID: t.config.GameID, Seat: e.Seat, Reason: e.Reason, Decision: e.Decision, QueueAfter: penalties[i],
			}), nil)
			t.seats[e.Seat].link = nil
		}
	}
	if t.ref.Over() {
		t.host.Finished(t)
		return
	}
	// An elimination of a seat that was not asked leaves the open decision as it is.
	if len(change.Decisions) > 0 {
		t.ask(now, c.read)
	}
	t.update()
}

// greet sends game_start.
func (t *Table) greet(i uint8, resumed bool) {
	opening := *t.ref.Opening()
	opening.Viewer = i
	t.seats[i].told = 0
	t.seats[i].link.Send(wire.JSON, wire.Encode(&wire.GameStart{
		Type: "game_start", GameID: t.config.GameID, Mode: t.config.Mode, Seat: i, Seats: len(t.seats), Ruleset: t.ref.Rules().ID,
		TimeControl: t.ref.Control(), Resumed: resumed, Observation: &opening, Opponents: t.config.Opponents,
	}), nil)
}

// ask opens the pending decision to its seat.
func (t *Table) ask(now, read time.Time) {
	t.asked = askState{at: now, after: read}
	t.request(now)
}

// request sends the open decision to its seat, if it is there. The clock starts once the request has
// been written, or at once if there is nobody to write to.
func (t *Table) request(now time.Time) {
	asked, decision, _ := t.ref.Asked()
	link := t.seats[asked].link
	if link == nil {
		t.start(now)
		return
	}
	t.asked.waiting = !t.ref.Running() && !t.held
	read := t.asked.after
	t.position(asked, true, now, func(at time.Time) {
		if !read.IsZero() {
			t.host.Answered(at.Sub(read))
		}
		t.post(func() {
			if _, open, ok := t.ref.Asked(); ok && open == decision && t.asked.waiting {
				t.start(at)
			}
		})
	})
}

func (t *Table) start(at time.Time) {
	t.asked.waiting = false
	if !t.held {
		t.ref.Start(t.reading(at))
	}
}

// update tells the seats that follow the game, and are not asked, what has happened.
func (t *Table) update() {
	asked, _, _ := t.ref.Asked()
	now := time.Now()
	for i := range t.seats {
		if s := &t.seats[i]; s.Updates && s.link != nil && uint8(i) != asked {
			t.position(uint8(i), false, now, nil)
		}
	}
}

// position sends a request or an update to a seat.
func (t *Table) position(i uint8, request bool, now time.Time, sent func(time.Time)) {
	s := &t.seats[i]
	reading := t.reading(now)
	_, decision, _ := t.ref.Asked()
	p := wire.Position{GameID: t.config.GameID, Decision: decision, Events: t.ref.Events()[s.told:], ClocksMS: t.ref.Remaining(reading)}
	t.ref.Observe(i, &p.Observation)
	if request {
		p.Kind = t.ref.Phase()
		p.TimeLeftMS = uint32(t.ref.Left(reading).Milliseconds())
		if !s.NoLegal {
			p.Legal = t.ref.Legal()
		}
	}
	s.told = len(t.ref.Events())
	t.buffer = wire.AppendPosition(t.buffer[:0], s.Form, &p)
	s.link.Send(s.Form, t.buffer, sent)
}

// Act takes a participant's submission, read at the given time.
func (t *Table) Act(link Link, act wire.Act, at time.Time) {
	if act.Report != nil {
		act.Report = append([]byte(nil), act.Report...)
	}
	t.post(func() { t.act(link, act, at) })
}

// Unreadable counts a message that could not be read as a submission for the open decision.
func (t *Table) Unreadable(link Link, at time.Time) {
	t.post(func() {
		_, decision, _ := t.ref.Asked()
		t.act(link, wire.Act{Decision: decision, Malformed: true}, at)
	})
}

func (t *Table) act(link Link, act wire.Act, at time.Time) {
	asked, decision, ok := t.ref.Asked()
	who := -1
	for i := range t.seats {
		// The decision's number names the seat of a participant who sits in several.
		if t.seats[i].link == link && (who < 0 || ok && uint8(i) == asked) {
			who = i
		}
	}
	if who < 0 {
		return // the seat has been eliminated or taken over by a newer link
	}
	s := &t.seats[who]
	reading := t.reading(at)
	move := act.Move
	if act.Malformed {
		move = engine.Pass // never legal where somebody is asked, so nothing changes
	}
	before := t.mark()
	status, elapsed := t.ref.Act(uint8(who), act.Decision, move, reading)
	if act.Malformed && status == engine.IllegalMove {
		status = engine.Malformed
	}
	ack := wire.Ack{GameID: t.config.GameID, Decision: act.Decision, Status: status, ElapsedMS: elapsed}
	var reports []Report
	switch status {
	case engine.Accepted:
		if act.Report != nil {
			kept := wire.CheckReport(act.Report, len(t.seats))
			if kept != nil && s.reportBytes+len(kept) <= wire.MaxGameReport {
				s.reportBytes += len(kept)
				reports = []Report{{Decision: decision, Seat: uint8(who), JSON: kept}}
			} else {
				ack.ReportDropped = true
			}
		}
	case engine.Malformed, engine.IllegalMove:
		s.violations++
	}
	ack.Violations = uint8(min(s.violations, 255))
	ack.TimeLeftMS = t.ref.Remaining(reading)[who]
	answer := func() {
		t.buffer = wire.AppendAck(t.buffer[:0], s.Form, &ack)
		link.Send(s.Form, t.buffer, nil)
	}
	switch {
	case status == engine.Accepted:
		t.changed(before, change{at: time.Now(), read: at, reports: reports, ack: answer})
	case s.violations >= t.config.Violations && (status == engine.Malformed || status == engine.IllegalMove):
		t.ref.Forfeit(uint8(who), engine.Violation, reading)
		t.changed(before, change{at: time.Now(), ack: answer, refusal: status, refused: uint8(who)})
	case status == engine.Malformed || status == engine.IllegalMove:
		t.host.Changed(t, &Change{Violation: who, Refusal: status, At: at})
		answer()
	case status == engine.TimedOut:
		answer()
		t.expire(at)
	default:
		answer()
	}
}

// Attach gives a seat's participant a new link. The game is told from the start.
func (t *Table) Attach(seats []uint8, link Link) {
	t.post(func() {
		now := time.Now()
		if !slices.ContainsFunc(seats, func(i uint8) bool { return !t.ref.Eliminated(i) }) {
			// The last of them was given up while the link was on its way here.
			for _, e := range t.ref.Eliminations() {
				if e.Seat == seats[0] {
					link.Send(wire.JSON, wire.Encode(&wire.Eliminated{
						Type: "eliminated", GameID: t.config.GameID, Seat: e.Seat, Reason: e.Reason, Decision: e.Decision,
					}), nil)
				}
			}
			return
		}
		for _, i := range seats {
			if t.ref.Eliminated(i) {
				continue
			}
			t.seats[i].link = link
			t.greet(i, true)
			// The result of a game that is over may take a while to be stored; game_end comes after that.
			if asked, _, ok := t.ref.Asked(); ok && asked == i {
				t.request(now)
			} else {
				t.position(i, false, now, nil)
			}
		}
	})
}

// Detach removes a link that has ended from its seats.
func (t *Table) Detach(link Link, at time.Time) {
	t.post(func() {
		for i := range t.seats {
			if t.seats[i].link != link {
				continue
			}
			t.seats[i].link, t.seats[i].lostAt = nil, at
			if asked, _, ok := t.ref.Asked(); ok && int(asked) == i && t.asked.waiting {
				t.start(t.asked.at) // the request never went out, and that is not the arena's delay
			}
		}
	})
}

// Hold stops the clocks while the arena is at fault for people being away, and lets them run again.
// lost gives, per seat, when a participant who has gone was last heard of: what the open decision
// used after that is given back.
func (t *Table) Hold(hold bool, lost map[uint8]time.Time) {
	t.post(func() {
		asked, _, ok := t.ref.Asked()
		if t.held == hold || !ok {
			t.held = hold
			return
		}
		now := time.Now()
		t.held = hold
		if hold {
			at := now
			if seen, gone := lost[asked]; gone && t.seats[asked].link == nil {
				at = seen
			}
			t.ref.Hold(t.reading(at))
		} else {
			for i := range t.seats {
				t.seats[i].lostAt = now
			}
			t.start(now)
		}
		p := t.ref.Position(t.reading(now))
		if hold {
			p.Running = engine.None
		}
		t.host.Clocks(t, &p, now)
	})
}

// Forfeit removes a seat by the arena's decision.
func (t *Table) Forfeit(i uint8, reason engine.Reason) {
	t.post(func() {
		now := time.Now()
		before := t.mark()
		if t.ref.Forfeit(i, reason, t.reading(now)) {
			t.changed(before, change{at: now})
		}
	})
}

// Stop ends the table without ending the game, which can be taken up again later.
func (t *Table) Stop() {
	t.post(func() {
		if t.ref.Over() {
			return // Finished has been called: the result is on its way
		}
		reading := t.reading(time.Now())
		t.ref.Hold(reading)
		t.ended = true
		t.host.Stopped(t, t.ref.SpentMS(reading))
	})
}

// Close ends the table of a finished game with a last message to whoever is still there.
func (t *Table) Close(message []byte) {
	t.post(func() {
		told := map[Link]bool{}
		for i := range t.seats {
			if link := t.seats[i].link; link != nil && !told[link] && message != nil {
				told[link] = true
				link.Send(wire.JSON, message, nil)
			}
		}
		t.ended = true
	})
}

// Restore sets what a table that takes up a game knows beyond the referee's record.
func (t *Table) Restore(violations, reportBytes []int) {
	for i := range t.seats {
		t.seats[i].violations, t.seats[i].reportBytes = violations[i], reportBytes[i]
	}
}
