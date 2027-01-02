package rating

import (
	"math"
	"testing"
	"time"
)

var day = time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9*(1+math.Abs(b)) }

// Two seats reduce to a closed form that can be written down independently.
func TestQuickTwoSeats(t *testing.T) {
	c := DefaultQuick
	c.Tau = 0
	a, b := Quick{Mu: 1600, Sigma: 100, LastGame: day}, Quick{Mu: 1500, Sigma: 200, LastGame: day}
	seats := []Seat{{ID: 1, Before: a}, {ID: 2, Before: b}}
	total := 100.0*100 + 200*200 + Scale*Scale
	p := 1 / (1 + math.Exp((b.Mu-a.Mu)/math.Sqrt(total)))
	for _, r := range []struct {
		placements []uint8
		score      float64
	}{{[]uint8{1, 2}, 1}, {[]uint8{2, 1}, 0}, {[]uint8{1, 1}, 0.5}} {
		after := c.After(seats, r.placements, day.Add(time.Hour))
		for i, s := range []struct {
			before Quick
			score  float64
			p      float64
		}{{a, r.score, p}, {b, 1 - r.score, 1 - p}} {
			v := s.before.Sigma * s.before.Sigma
			mu := s.before.Mu + v/math.Sqrt(total)*(s.score-s.p)
			sigma := math.Sqrt(v * (1 - s.before.Sigma/math.Sqrt(total)*v/total*p*(1-p)))
			if !near(after[i].Mu, mu) || !near(after[i].Sigma, sigma) {
				t.Errorf("placements %v seat %d: %+v, want %v ± %v", r.placements, i, after[i], mu, sigma)
			}
		}
	}
}

func TestWinnersChance(t *testing.T) {
	seats := []Seat{{Before: Quick{Mu: 1500}}, {Before: Quick{Mu: 1900}}, {Before: Quick{Mu: 1500}}}
	if p := WinnersChance(seats, []uint8{2, 1, 2}); p == nil || !near(*p, 10.0/12) {
		t.Error("the 400-point favorite should have ten times the chance of either rival")
	}
	if WinnersChance(seats, []uint8{1, 1, 3}) != nil {
		t.Error("a shared win cannot be an upset")
	}
}

func TestQuickFixedPoliciesAndIdleTime(t *testing.T) {
	c := DefaultQuick
	seats := []Seat{
		{ID: 1, Class: Anchor, Before: c.Start(Anchor)},
		{ID: 2, Class: House, Before: Quick{Mu: 1700, Sigma: 10, LastGame: day}},
		{ID: 2, Class: House, Before: Quick{Mu: 1700, Sigma: 10, LastGame: day}},
		{ID: 3, Before: Quick{Mu: 1550, Sigma: 60, LastGame: day}},
	}
	after := c.After(seats, []uint8{4, 1, 2, 3}, day.Add(24*time.Hour))
	if after[0].Mu != Origin || after[0].Sigma != 0 {
		t.Errorf("the anchor moved to %+v", after[0])
	}
	if after[1] != after[2] || after[1].Sigma != c.HouseFloor {
		t.Errorf("one policy, two ratings: %+v and %+v", after[1], after[2])
	}
	if got := c.Idle(General, Quick{Sigma: 60, LastGame: day}, day.AddDate(0, 0, 30)); got != 60 {
		t.Errorf("a month of rest makes sigma %v", got)
	}
	if got := c.Idle(General, Quick{Sigma: 60, LastGame: day}, day.AddDate(2, 0, 0)); got != c.Sigma0 {
		t.Errorf("two years of rest make sigma %v", got)
	}
	if got := c.Idle(House, Quick{Sigma: 60, LastGame: day}, day.AddDate(2, 0, 0)); got != 60 {
		t.Errorf("rest changes a fixed policy's sigma to %v", got)
	}
}
