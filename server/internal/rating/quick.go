// Package rating turns results into strengths: the quick rating after every game, the official
// simultaneous estimate with its intervals, and the conditions for being listed. Everything here is a
// pure function of the results and the constants. The model and its constants are the PRD's chapter 8
// and appendix B.
//
// Strengths are points on a scale whose origin is the anchor policy at 1500. The chance of a set of
// placements is Plackett and Luce's: places are filled from the first, each by one of the seats left
// with probability proportional to exp(strength / Scale). Seats that share a place each count as
// having won it, and the product of their factors is taken to the power of one over their number
// (Weng and Lin 2011, eq. 72).
package rating

import (
	"math"
	"time"
)

// Origin is the strength of every ladder's anchor policy, and Scale the points by which the odds of
// finishing ahead grow by a factor of e: 400 points are odds of ten to one.
const (
	Origin = 1500.0
	Scale  = 400 / math.Ln10
)

// QuickConstants are the constants of the quick rating.
type QuickConstants struct {
	Sigma0      float64 `json:"sigma_0"`     // initial and greatest uncertainty
	Provisional float64 `json:"provisional"` // uncertainty above which a rating is provisional
	Tau         float64 `json:"tau"`         // added before every game, in quadrature
	Nu          float64 `json:"nu"`          // added per idle day after IdleDays, in quadrature
	IdleDays    float64 `json:"idle_days"`
	HouseFloor  float64 `json:"house_floor"` // least uncertainty of a house policy
	Kappa       float64 `json:"kappa"`       // least factor by which one game shrinks a variance
}

// DefaultQuick holds the initial constants. In simulations a new bot stops being provisional after 33,
// 21 and 17 games on the ladders of 2, 3 and 4 seats, 60 points off on average; and with Tau at 3, one
// that has become 200 points stronger is within 100 of its new strength after 45, 35 and 32.
var DefaultQuick = QuickConstants{Sigma0: 350, Provisional: 100, Tau: 3, Nu: 19, IdleDays: 30, HouseFloor: 10, Kappa: 1e-4}

// Class tells how a seat's strength is treated.
type Class uint8

const (
	General Class = iota // changes over time
	House                // a fixed policy, estimated like the others
	Anchor               // the fixed policy that defines the origin
)

// ClassOf gives the ladder's anchor priority over its membership in the house.
func ClassOf(house, anchor bool) Class {
	if anchor {
		return Anchor
	}
	if house {
		return House
	}
	return General
}

// Quick is a quick rating after its last game.
type Quick struct {
	Mu, Sigma float64
	LastGame  time.Time // zero before the first
}

// Start returns the rating a bot of a class begins with.
func (c *QuickConstants) Start(class Class) Quick {
	if class == Anchor {
		return Quick{Mu: Origin}
	}
	return Quick{Mu: Origin, Sigma: c.Sigma0}
}

// Idle returns the uncertainty at a later time: rest beyond IdleDays brings it back towards Sigma0. A
// fixed policy does not change while it rests.
func (c *QuickConstants) Idle(class Class, q Quick, at time.Time) float64 {
	if class != General || q.LastGame.IsZero() {
		return q.Sigma
	}
	rest := at.Sub(q.LastGame).Hours()/24 - c.IdleDays
	if rest <= 0 {
		return q.Sigma
	}
	return min(c.Sigma0, math.Sqrt(q.Sigma*q.Sigma+c.Nu*c.Nu*rest))
}

// Seat is one participant of a rated game.
type Seat struct {
	ID     int64 // the bot; a house policy may hold several seats
	Class  Class
	Before Quick
}

// After returns every seat's rating after a game that ended at the given time (Weng and Lin's
// Algorithm 4). Seats of the same bot get the same rating: the sum of their changes in strength and
// the product of the factors by which their variances shrink.
func (c *QuickConstants) After(seats []Seat, placements []uint8, at time.Time) []Quick {
	n := len(seats)
	variance, power := make([]float64, n), make([]float64, n)
	total := Scale * Scale // the sum over seats of beta squared, beta being Scale over root n
	for i, s := range seats {
		if s.Class == General {
			sigma := c.Idle(s.Class, s.Before, at)
			variance[i] = min(c.Sigma0*c.Sigma0, sigma*sigma+c.Tau*c.Tau)
		} else {
			variance[i] = s.Before.Sigma * s.Before.Sigma
		}
		total += variance[i]
	}
	spread := math.Sqrt(total)
	for i, s := range seats {
		power[i] = math.Exp((s.Before.Mu - Origin) / spread)
	}
	gain, shrink := make([]float64, n), make([]float64, n)
	for q := range n {
		rest, tied := 0.0, 0.0
		for s := range n {
			if placements[s] >= placements[q] {
				rest += power[s]
			}
			if placements[s] == placements[q] {
				tied++
			}
		}
		for i := range n {
			if placements[i] < placements[q] {
				continue
			}
			p := power[i] / rest
			gain[i] -= p / tied
			if i == q {
				gain[i] += 1 / tied
			}
			shrink[i] += p * (1 - p) / tied
		}
	}
	after := make([]Quick, n)
	for i, s := range seats {
		if s.Class == Anchor {
			after[i] = Quick{Mu: Origin, LastGame: at}
			continue
		}
		mu, factor := s.Before.Mu, 1.0
		for j, other := range seats {
			if other.ID == s.ID {
				mu += variance[j] / spread * gain[j]
				gamma := math.Sqrt(variance[j]) / spread
				factor *= max(c.Kappa, 1-gamma*variance[j]/total*shrink[j])
			}
		}
		sigma := math.Sqrt(variance[i] * factor)
		if s.Class == House {
			sigma = max(sigma, c.HouseFloor)
		}
		after[i] = Quick{Mu: mu, Sigma: sigma, LastGame: at}
	}
	return after
}

// WinnersChance is the pre-game probability of the winning seat finishing first.
// A shared first place has no single winner and therefore no upset probability.
func WinnersChance(seats []Seat, placements []uint8) *float64 {
	winner := -1
	for i, place := range placements {
		if place == 1 {
			if winner >= 0 {
				return nil
			}
			winner = i
		}
	}
	var won, total float64
	for i, seat := range seats {
		power := math.Exp((seat.Before.Mu - Origin) / Scale)
		total += power
		if i == winner {
			won = power
		}
	}
	return new(won / total)
}

// Ahead returns the chance that a strength finishes ahead of another at the same table.
func Ahead(strength, other float64) float64 { return 1 / (1 + math.Exp((other-strength)/Scale)) }
