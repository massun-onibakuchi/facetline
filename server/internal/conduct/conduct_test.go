package conduct

import (
	"testing"
	"time"
)

func TestPenaltiesGrowAndLapse(t *testing.T) {
	now := time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)
	var r Record
	play := func(games string) (last Penalty) {
		for _, g := range games {
			now = now.Add(10 * time.Minute)
			if g == '.' {
				r.Note(false)
			} else {
				last = r.Drop(now)
			}
		}
		return last
	}
	for i, step := range []struct {
		games string
		kind  Kind
		wait  time.Duration
	}{
		{"x", RequeueDelay, time.Minute},
		{"x", Cooldown, 10 * time.Minute},
		{".x", RequeueDelay, time.Minute},                    // a finished game breaks the row
		{"....x", Revalidate, time.Hour},                     // four of the last twenty
		{"....................x", RequeueDelay, time.Minute}, // twenty finished games later nothing is left
		{"xx", Revalidate, 6 * time.Hour},                    // three in a row, the second time this week
	} {
		if p := play(step.games); p.Kind != step.kind || p.Until.Sub(p.From) != step.wait {
			t.Fatalf("step %d: %s for %v, want %s for %v", i, p.Kind, p.Until.Sub(p.From), step.kind, step.wait)
		}
	}
	r.Validated()
	if p := play("x"); p.Kind != RequeueDelay {
		t.Fatalf("a passed validation leaves %s", p.Kind)
	}
	now = now.Add(8 * 24 * time.Hour)
	if p := play("xx"); p.Kind != Revalidate || p.Until.Sub(p.From) != time.Hour {
		t.Fatalf("a week later: %s for %v", p.Kind, p.Until.Sub(p.From))
	}
}

func TestReadyCheckMisses(t *testing.T) {
	now := time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)
	var r Record
	for i, minutes := range []int{0, 40, 70, 90} { // the first is over an hour old at the third
		_, penal := r.Miss(now.Add(time.Duration(minutes) * time.Minute))
		if penal != (i == 3) {
			t.Fatalf("miss %d: penalty %v", i, penal)
		}
	}
}
