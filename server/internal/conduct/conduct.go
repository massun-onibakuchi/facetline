// Package conduct holds the automatic penalties for bots that do not finish their ranked games
// (PRD 10.1). It decides from what a bot did, never from why.
package conduct

import "time"

// Kind says what a penalty does. The values are those of the penalty_kind type.
type Kind string

const (
	RequeueDelay Kind = "requeue_delay"
	Cooldown     Kind = "cooldown"
	Revalidate   Kind = "revalidate"
	ReadyCheck   Kind = "ready_check"
)

// Penalty keeps a bot out of the ranked queue until a time. After Revalidate it also has to pass a
// validation game.
type Penalty struct {
	Kind  Kind      `json:"kind"`
	From  time.Time `json:"from"`
	Until time.Time `json:"until"`
}

const (
	requeueDelay  = time.Minute
	cooldown      = 10 * time.Minute
	recentGames   = 20
	recentLimit   = 4
	inARowForWait = 2
	inARowForTest = 3
	repeatWindow  = 7 * 24 * time.Hour
	missWindow    = time.Hour
	missLimit     = 3
)

// waits are the cooldowns before the first and further revalidations within repeatWindow.
var waits = [...]time.Duration{time.Hour, 6 * time.Hour, 24 * time.Hour, 72 * time.Hour}

// Record is what counts about a bot: its ranked games since it was last validated, and when it was
// last sent to revalidation.
type Record struct {
	Dropped       []bool      // per game, oldest first: whether the bot was eliminated
	Revalidations []time.Time // oldest first
	misses        []time.Time // unanswered ready checks
}

// Note adds a ranked game that ended for the bot, by its elimination or not.
func (r *Record) Note(dropped bool) {
	r.Dropped = append(r.Dropped, dropped)
	if extra := len(r.Dropped) - recentGames; extra > 0 {
		r.Dropped = append(r.Dropped[:0], r.Dropped[extra:]...)
	}
}

// Drop notes an elimination from a ranked game and returns its penalty.
func (r *Record) Drop(at time.Time) Penalty {
	r.Note(true)
	row, recent := 0, 0
	for i := len(r.Dropped) - 1; i >= 0 && r.Dropped[i]; i-- {
		row++
	}
	for _, dropped := range r.Dropped {
		if dropped {
			recent++
		}
	}
	switch {
	case row >= inARowForTest || recent >= recentLimit:
		repeats := 0
		for _, t := range r.Revalidations {
			if at.Sub(t) < repeatWindow {
				repeats++
			}
		}
		r.Revalidations = append(r.Revalidations, at)
		return Penalty{Revalidate, at, at.Add(waits[min(repeats, len(waits)-1)])}
	case row >= inARowForWait:
		return Penalty{Cooldown, at, at.Add(cooldown)}
	}
	return Penalty{RequeueDelay, at, at.Add(requeueDelay)}
}

// Validated forgets the games that led to a revalidation the bot has now passed.
func (r *Record) Validated() { r.Dropped = nil }

// Miss notes an unanswered ready check and returns a penalty if there were too many.
func (r *Record) Miss(at time.Time) (Penalty, bool) {
	kept := r.misses[:0]
	for _, t := range r.misses {
		if at.Sub(t) < missWindow {
			kept = append(kept, t)
		}
	}
	r.misses = append(kept, at)
	if len(r.misses) < missLimit {
		return Penalty{}, false
	}
	r.misses = nil
	return Penalty{ReadyCheck, at, at.Add(cooldown)}, true
}
