package engine

import "time"

// TimeControl is Fischer time: a bank per seat, and an increment for each turn the seat decides in.
type TimeControl struct {
	InitialMS   uint32 `json:"initial_ms"`
	IncrementMS uint32 `json:"increment_ms"`
}

// Termination says how a game ended.
type Termination uint8

const (
	TargetScore Termination = iota + 1 // a seat reached the target and the round completed
	CapReached                         // the turn cap was reached
	ArenaEnd                           // eliminations left one seat
)

// Elimination records that a seat left play while a decision was pending.
type Elimination struct {
	Seat     uint8  `json:"seat"`
	Reason   Reason `json:"reason"`
	Decision uint32 `json:"decision"`
	// ElapsedMS is what the seat had used on the pending decision, 0 if it was another seat's.
	ElapsedMS uint32 `json:"elapsed_ms"`
}

// Decision is the move that resolved a decision and the time charged for it.
type Decision struct {
	Seat      uint8  `json:"seat"`
	Move      Move   `json:"move"`
	ElapsedMS uint32 `json:"elapsed_ms"`
}

// Result is the outcome of a game, by seat.
type Result struct {
	Termination Termination
	// Placements hold 1 for the best place. Equal seats share a place and the next one is
	// skipped: 1, 2, 2, 4.
	Placements []uint8
	Prestige   []uint8
	Purchased  []uint8
}

// Position is the public state of a game between two steps.
type Position struct {
	Rev         uint32 // steps so far
	Asking      bool   // a decision is open; otherwise the server plays the next step or the game is over
	Decision    uint32 // its number
	Observation Observation
	// RemainingMS are the time banks, with the increment of a turn whose first decision is open and
	// without what its seat has used so far. Running is the seat whose bank counts down, or None.
	RemainingMS [MaxSeats]uint32
	Running     uint8
}

// Step is one public step: a move with its immediate consequences, or an elimination, and the
// position after it.
type Step struct {
	Seat      uint8
	Decided   bool   // the step resolved a decision
	Decision  uint32 // its number
	Standin   bool
	ElapsedMS uint32
	Events    []Event
	Position  Position
}

// Status is the referee's answer to a submitted move.
type Status uint8

const (
	Accepted Status = iota
	Malformed
	IllegalMove
	StaleDecision
	NotYourTurn
	TimedOut
	GameOver
)

// Referee runs one game: it asks, checks and applies, keeps the clocks, eliminates and ranks. All
// times are readings of one monotonic clock of the caller's choosing. A Referee is not safe for
// concurrent use.
//
// The clock of a decision does not start by itself: the caller starts it when the seat has been
// asked, and may hold it while the seat could not be reached through no fault of its own.
type Referee struct {
	rules   Ruleset
	control TimeControl
	setup   Setup
	standin func(legal []Move) Move

	state State
	legal []Move // of the open decision

	decision uint32 // number of the open decision, or of the next one
	asking   bool
	turn     int32 // the turn whose increment was last granted

	bank    [MaxSeats]time.Duration // the open decision's use is not deducted yet
	spent   time.Duration           // on the open decision, before since
	since   time.Duration
	running bool

	opening      Observation
	events       []Event
	steps        []Step
	rev          uint32
	decisions    []Decision
	eliminations []Elimination
	result       *Result
}

// NewReferee starts a game. standin picks the move of an eliminated seat from its legal moves; it
// is called at once whenever such a seat has a decision.
func NewReferee(rules Ruleset, control TimeControl, setup Setup, standin func(legal []Move) Move) (*Referee, error) {
	state, err := NewState(rules, setup)
	if err != nil {
		return nil, err
	}
	r := &Referee{
		rules: rules, control: control, setup: setup, standin: standin, state: state,
		legal: make([]Move, 0, 64), turn: -1, opening: state.Observation,
	}
	for seat := range rules.Seats {
		r.bank[seat] = time.Duration(control.InitialMS) * time.Millisecond
	}
	r.advance()
	r.steps = r.steps[:0]
	return r, nil
}

// Rules, Control and Setup return what the game was started with.
func (r *Referee) Rules() Ruleset       { return r.rules }
func (r *Referee) Control() TimeControl { return r.control }
func (r *Referee) Setup() Setup         { return r.setup }

// Opening is the public opening position.
func (r *Referee) Opening() *Observation { return &r.opening }

// Over reports whether the game has ended.
func (r *Referee) Over() bool { return r.result != nil }

// Result returns the outcome once the game is over, and nil before.
func (r *Referee) Result() *Result { return r.result }

// Asked returns the seat and number of the open decision. ok is false once the game is over: in a
// game that goes on some seat still in play is always being asked.
func (r *Referee) Asked() (seat uint8, decision uint32, ok bool) {
	return r.state.ToMove, r.decision, r.asking
}

// Phase returns what the open decision is about.
func (r *Referee) Phase() Phase { return r.state.Pending }

// Legal returns the legal moves of the open decision. The slice is valid until the next change.
func (r *Referee) Legal() []Move { return r.legal }

// Eliminated reports whether a seat has left play.
func (r *Referee) Eliminated(seat uint8) bool { return r.state.Players[seat].Eliminated }

// Eliminations lists who left play, in order.
func (r *Referee) Eliminations() []Elimination { return r.eliminations }

// Turns returns the number of completed turns.
func (r *Referee) Turns() int { return int(r.state.Turn) }

// Decisions returns the number of resolved decisions.
func (r *Referee) Decisions() int { return len(r.decisions) }

// Observe writes the current position as viewer knows it.
func (r *Referee) Observe(viewer uint8, o *Observation) { r.state.Observe(viewer, o) }

// Events returns every event so far, blind reservations named. Mask them with Event.For before
// showing them to anyone.
func (r *Referee) Events() []Event { return r.events }

// Steps returns the steps made by the last call that changed the game, valid until the next one.
func (r *Referee) Steps() []Step { return r.steps }

// used is the time spent on the open decision.
func (r *Referee) used(now time.Duration) time.Duration {
	if r.running && now > r.since {
		return r.spent + now - r.since
	}
	return r.spent
}

// Start runs the clock of the open decision from now.
func (r *Referee) Start(now time.Duration) {
	if r.asking && !r.running {
		r.since, r.running = now, true
	}
}

// Hold stops the clock. Passing a time before the present gives back what was charged after it.
func (r *Referee) Hold(now time.Duration) {
	if r.running {
		r.spent, r.running = r.used(now), false
	}
}

// Running reports whether the clock of the open decision runs.
func (r *Referee) Running() bool { return r.running }

// SpentMS returns the whole milliseconds used on the open decision.
func (r *Referee) SpentMS(now time.Duration) uint32 { return millis(r.used(now)) }

// Spend sets what the open decision has used, for a game restored in the middle of it.
func (r *Referee) Spend(ms uint32) {
	if r.asking && !r.running {
		r.spent = time.Duration(ms) * time.Millisecond
	}
}

// Left returns the time the asked seat has left for the open decision.
func (r *Referee) Left(now time.Duration) time.Duration {
	if !r.asking {
		return 0
	}
	return max(0, r.bank[r.state.ToMove]-r.used(now))
}

// Remaining returns every seat's time bank in milliseconds, as Position describes them.
func (r *Referee) Remaining(now time.Duration) [MaxSeats]uint32 {
	var left [MaxSeats]uint32
	for seat := range r.rules.Seats {
		left[seat] = millis(r.bank[seat])
	}
	if r.asking {
		left[r.state.ToMove] = millis(r.Left(now))
	}
	return left
}

func millis(d time.Duration) uint32 { return uint32(d / time.Millisecond) }

// Act submits a move for a decision. A refusal changes nothing; on TimedOut the caller still has to
// call Expire. elapsed is the time charged for an accepted move.
func (r *Referee) Act(seat uint8, decision uint32, m Move, now time.Duration) (status Status, elapsed uint32) {
	switch {
	case r.result != nil:
		return GameOver, 0
	case decision != r.decision:
		return StaleDecision, 0
	case seat != r.state.ToMove:
		return NotYourTurn, 0
	case r.Left(now) == 0:
		return TimedOut, 0
	case !r.state.Check(m):
		return IllegalMove, 0
	}
	elapsed = r.SpentMS(now)
	r.steps = r.steps[:0]
	r.resolve(m, elapsed, 0)
	r.advance()
	return Accepted, elapsed
}

// Expire eliminates the asked seat if its time has run out.
func (r *Referee) Expire(now time.Duration) bool {
	if !r.asking || r.Left(now) > 0 {
		return false
	}
	return r.Forfeit(r.state.ToMove, Timeout, now)
}

// Forfeit eliminates a seat. The game ends when one seat is left; otherwise the stand-in decides for
// the eliminated seat from here on.
func (r *Referee) Forfeit(seat uint8, reason Reason, now time.Duration) bool {
	if r.result != nil || int(seat) >= r.rules.Seats || r.state.Players[seat].Eliminated {
		return false
	}
	r.steps = r.steps[:0]
	e := Elimination{Seat: seat, Reason: reason, Decision: r.decision}
	asked := seat == r.state.ToMove
	if asked {
		e.ElapsedMS = min(r.SpentMS(now), millis(r.bank[seat]))
		r.bank[seat] = r.Left(now)
		r.spent, r.running = 0, false
	}
	r.state.Players[seat].Eliminated = true
	r.eliminations = append(r.eliminations, e)
	from := len(r.events)
	r.events = append(r.events, Event{
		Type: EventEliminated, Seat: seat, Slot: None, Card: None, Noble: None, Detail: uint8(reason), Turn: r.state.Turn,
	})
	r.steps = append(r.steps, Step{Seat: seat, Events: r.events[from:len(r.events):len(r.events)]})
	if len(r.eliminations) >= r.rules.Seats-1 {
		r.asking = false
		r.state.stop()
		r.finish(ArenaEnd)
		r.seal(now)
		return true
	}
	r.seal(now)
	if asked {
		r.advance()
	}
	return true
}

// resolve plays a move for the seat to move and records it if it answers a decision.
func (r *Referee) resolve(m Move, elapsed uint32, flags uint8) {
	seat := r.state.ToMove
	step := Step{Seat: seat, Standin: flags&FlagStandin != 0, ElapsedMS: elapsed}
	if r.asking {
		r.bank[seat] -= time.Duration(elapsed) * time.Millisecond
		r.decisions = append(r.decisions, Decision{Seat: seat, Move: m, ElapsedMS: elapsed})
		step.Decided, step.Decision = true, r.decision
		r.decision++
		r.asking, r.running, r.spent = false, false, 0
	}
	from := len(r.events)
	r.state.apply(m, &r.events)
	step.Events = r.events[from:len(r.events):len(r.events)]
	for i := range step.Events {
		e := &step.Events[i]
		if i == 0 {
			e.ElapsedMS = elapsed
			e.Flags |= flags & FlagAuto
		}
		if e.Seat != None {
			e.Flags |= flags & FlagStandin
			if step.Decided && e.Flags&FlagAuto == 0 {
				e.Flags |= FlagDecision
				e.Decision = step.Decision
			}
		}
	}
	r.steps = append(r.steps, step)
}

// advance plays every step nobody is asked for and stops at the next decision of a seat still in
// play, or at the end.
func (r *Referee) advance() {
	for {
		if r.state.Pending == PhaseOver {
			end := CapReached
			if r.state.FinalRound && int(r.state.Turn)%r.rules.Seats == 0 {
				end = TargetScore
			}
			r.finish(end)
			r.seal(0)
			return
		}
		seat := r.state.ToMove
		if !r.asking {
			r.legal = r.state.Legal(r.legal[:0])
			if len(r.legal) == 1 {
				r.seal(0)
				r.resolve(r.legal[0], 0, FlagAuto)
				continue
			}
			r.asking = true
			if r.turn != int32(r.state.Turn) {
				r.turn = int32(r.state.Turn)
				if !r.state.Players[seat].Eliminated {
					r.bank[seat] += time.Duration(r.control.IncrementMS) * time.Millisecond
				}
			}
		}
		r.seal(0)
		if !r.state.Players[seat].Eliminated {
			return
		}
		r.resolve(r.standin(r.legal), 0, FlagStandin)
	}
}

// seal completes the last step with the position it led to, which is known only once the next
// decision has been opened or found not to exist.
func (r *Referee) seal(now time.Duration) {
	if len(r.steps) == 0 {
		return
	}
	last := &r.steps[len(r.steps)-1]
	if last.Position.Rev != 0 {
		return
	}
	r.rev++
	last.Position = r.Position(now)
}

// Position returns the public position. Its clocks are as of now.
func (r *Referee) Position(now time.Duration) Position {
	p := Position{
		Rev: r.rev, Asking: r.asking, Decision: r.decision, Observation: r.state.Observation,
		RemainingMS: r.Remaining(now), Running: None,
	}
	if r.asking && !r.state.Players[r.state.ToMove].Eliminated {
		p.Running = r.state.ToMove
	}
	return p
}

// finish ranks the seats: those still in play first, by prestige and then fewer cards if the target
// ended the game and level otherwise, then the eliminated ones, the last to go first.
func (r *Referee) finish(end Termination) {
	r.legal = r.legal[:0]
	n := r.rules.Seats
	result := &Result{Termination: end, Placements: make([]uint8, n), Prestige: make([]uint8, n), Purchased: make([]uint8, n)}
	var merit [MaxSeats]int
	for seat := range n {
		p := &r.state.Players[seat]
		result.Prestige[seat] = p.Prestige
		result.Purchased[seat] = uint8(p.Purchased())
		merit[seat] = 1 << 8 // more than there are cards, so that no seat in play falls below an eliminated one
		if end == TargetScore {
			merit[seat] += int(p.Prestige)<<8 - p.Purchased()
		}
	}
	for order, e := range r.eliminations {
		merit[e.Seat] = order - MaxSeats
	}
	for seat := range n {
		result.Placements[seat] = 1
		for other := range n {
			if merit[other] > merit[seat] {
				result.Placements[seat]++
			}
		}
	}
	r.result = result
}
