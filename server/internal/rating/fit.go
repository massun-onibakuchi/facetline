package rating

import (
	"math"
)

// fit is the official estimate's objective: the likelihood of the games of a window, with one
// strength per general bot and day it played, tied to the days before and after, and one per house
// policy (PRD appendix B.2). It works in units of Scale around Origin.
type fit struct {
	games []fitGame
	// seats lists unknowns, best place first, game after game. Unknown 0 is the anchor: a constant.
	seats []int32
	n     int // unknowns
	// link[i] is the precision of the prior between unknown i and i-1, 0 where a new bot begins, and
	// rest[i] that of the weak prior around the origin.
	link, rest []float64
	bot        []int32 // of every unknown, counting from 0
	bots       int
	latest     []int32 // the unknowns that become ratings: every bot's last
}

// fitGame is one game: its seats are seats[at:at+n], and a bit of groups marks each seat at which a
// place begins. Seats after it up to the next bit share that place.
type fitGame struct {
	at     int32
	n      uint8
	groups uint8
}

// solver holds the memory of one estimate, to be used for many.
type solver struct {
	*fit
	power                       []float64 // exp of every strength
	gradient, diagonal          []float64
	step, residual, search, out []float64
	scaled                      []float64
	low, pivot                  []float64 // the factors of the preconditioner's fine part
	coarse                      *coarse   // its coarse part, which solvers share
	moved                       []float64 // per bot
}

func newSolver(f *fit) *solver {
	memory := make([]float64, 10*f.n)
	take := func() []float64 { part := memory[:f.n:f.n]; memory = memory[f.n:]; return part }
	return &solver{
		fit: f, power: take(), gradient: take(), diagonal: take(), step: take(), residual: take(), search: take(), out: take(), scaled: take(),
		low: take(), pivot: take(), moved: make([]float64, f.bots),
	}
}

func (s *solver) loadPower(x []float64) {
	for i, v := range x {
		s.power[i] = math.Exp(v)
	}
}

// slope computes, at strengths x, the gradient of the log posterior and the diagonal of its negated
// second derivative. weights count each game that many times; nil is once each.
func (s *solver) slope(x []float64, weights []uint8) {
	s.loadPower(x)
	clear(s.gradient)
	clear(s.diagonal)
	for g := range s.games {
		weight := 1.0
		if weights != nil {
			if weights[g] == 0 {
				continue
			}
			weight = float64(weights[g])
		}
		game := &s.games[g]
		n := int(game.n)
		seats := s.seats[game.at:][:n]
		var power [4]float64
		var below [5]float64 // below[i] is the power of the seats from i on
		for i := n - 1; i >= 0; i-- {
			power[i] = s.power[seats[i]]
			below[i] = below[i+1] + power[i]
		}
		end := n
		for b := n - 1; b >= 0; b-- {
			if game.groups>>b&1 == 0 {
				continue
			}
			if b == n-1 {
				end = b // whoever is left takes the last place for certain
				continue
			}
			share := weight / float64(end-b)
			for i := b; i < end; i++ {
				s.gradient[seats[i]] += share
			}
			end = b
			inverse := 1 / below[b]
			for i := b; i < n; i++ {
				p := power[i] * inverse
				s.gradient[seats[i]] -= weight * p
				s.diagonal[seats[i]] += weight * p * (1 - p)
			}
		}
	}
	for i := 1; i < s.n; i++ {
		s.gradient[i] -= s.rest[i] * x[i]
		if k := s.link[i]; k > 0 {
			pull := k * (x[i-1] - x[i])
			s.gradient[i] += pull
			s.gradient[i-1] -= pull
		}
	}
	s.gradient[0] = 0
}

// curve multiplies v by the negated second derivative at the strengths slope was called with.
func (s *solver) curve(v, out []float64, weights []uint8) {
	clear(out)
	for g := range s.games {
		weight := 1.0
		if weights != nil {
			if weights[g] == 0 {
				continue
			}
			weight = float64(weights[g])
		}
		game := &s.games[g]
		n := int(game.n)
		seats := s.seats[game.at:][:n]
		var power, along [4]float64
		var below, turned [5]float64
		for i := n - 1; i >= 0; i-- {
			power[i], along[i] = s.power[seats[i]], v[seats[i]]
			below[i] = below[i+1] + power[i]
			turned[i] = turned[i+1] + power[i]*along[i]
		}
		for b := range n - 1 {
			if game.groups>>b&1 == 0 {
				continue
			}
			inverse := weight / below[b]
			mean := turned[b] / below[b]
			for i := b; i < n; i++ {
				out[seats[i]] += power[i] * inverse * (along[i] - mean)
			}
		}
	}
	for i := 1; i < s.n; i++ {
		out[i] += s.rest[i] * v[i]
		if k := s.link[i]; k > 0 {
			pull := k * (v[i] - v[i-1])
			out[i] += pull
			out[i-1] -= pull
		}
	}
	out[0] = 0
}

// The preconditioner adds two approximate solutions. The fine one leaves out what joins different
// bots: what remains is tridiagonal. The coarse one keeps that, but moves all days of a bot as one.
// Without it a step takes many rounds: bots meet only their equals, so what is known about the anchor
// travels along long chains of games.

// factor prepares the fine part at the strengths slope was called with.
func (s *solver) factor() {
	s.pivot[0] = 1
	for i := 1; i < s.n; i++ {
		d := s.diagonal[i] + s.rest[i] + s.link[i]
		if i+1 < s.n {
			d += s.link[i+1]
		}
		s.low[i] = 0
		if k := s.link[i]; k > 0 {
			s.low[i] = -k / s.pivot[i-1]
			d += k * s.low[i]
		}
		s.pivot[i] = d
	}
}

func (s *solver) precondition(r, out []float64) {
	out[0] = 0
	for i := 1; i < s.n; i++ {
		out[i] = r[i] - s.low[i]*out[i-1]
	}
	for i := s.n - 1; i > 0; i-- {
		out[i] /= s.pivot[i]
		if i+1 < s.n && s.link[i+1] > 0 {
			out[i] -= s.low[i+1] * out[i+1]
		}
	}
	clear(s.moved)
	for i := 1; i < s.n; i++ {
		s.moved[s.bot[i]] += r[i]
	}
	s.coarse.solve(s.moved)
	for i := 1; i < s.n; i++ {
		out[i] += s.moved[s.bot[i]]
	}
	out[0] = 0
}

// coarse is the negated second derivative with respect to moving whole bots, factored into L D L^T.
// Rows of the lower triangle follow each other, D on the diagonal.
type coarse struct {
	n int
	l []float64
}

func (c *coarse) row(i int) []float64 { return c.l[i*(i+1)/2:][:i+1] }

// newCoarse computes and factors the matrix at strengths x.
func (s *solver) newCoarse(x []float64) *coarse {
	f := s.fit
	s.loadPower(x)
	c := &coarse{n: f.bots, l: make([]float64, f.bots*(f.bots+1)/2)}
	add := func(a, b int32, v float64) {
		if a >= b {
			c.l[int(a)*(int(a)+1)/2+int(b)] += v
		}
	}
	for g := range f.games {
		game := &f.games[g]
		n := int(game.n)
		seats := f.seats[game.at:][:n]
		var power [4]float64
		var below [5]float64
		for i := n - 1; i >= 0; i-- {
			power[i] = s.power[seats[i]]
			below[i] = below[i+1] + power[i]
		}
		for b := range n - 1 {
			if game.groups>>b&1 == 0 {
				continue
			}
			for i := b; i < n; i++ {
				if seats[i] == 0 {
					continue
				}
				p, me := power[i]/below[b], f.bot[seats[i]]
				add(me, me, p)
				for j := b; j < n; j++ {
					if seats[j] != 0 {
						add(me, f.bot[seats[j]], -p*power[j]/below[b])
					}
				}
			}
		}
	}
	for i := 1; i < f.n; i++ {
		add(f.bot[i], f.bot[i], f.rest[i])
	}
	scaled := s.moved
	for i := range c.n {
		row := c.row(i)
		for j := range i {
			row[j] -= dot(scaled[:j], c.row(j)[:j])
			scaled[j] = row[j]
		}
		for j := range i {
			row[j] /= c.row(j)[j]
			row[i] -= scaled[j] * row[j]
		}
	}
	return c
}

// solve replaces r by the solution for it.
func (c *coarse) solve(r []float64) {
	for i := range c.n {
		r[i] -= dot(c.row(i)[:i], r[:i])
	}
	for i := c.n - 1; i >= 0; i-- {
		row := c.row(i)
		r[i] /= row[i]
	}
	for i := c.n - 1; i >= 0; i-- {
		row, v := c.row(i)[:i], r[i]
		for j, l := range row {
			r[j] -= l * v
		}
	}
}

func dot(a, b []float64) float64 {
	b = b[:len(a)]
	var s0, s1, s2, s3 float64
	i := 0
	for ; i+4 <= len(a); i += 4 {
		s0 += a[i] * b[i]
		s1 += a[i+1] * b[i+1]
		s2 += a[i+2] * b[i+2]
		s3 += a[i+3] * b[i+3]
	}
	for ; i < len(a); i++ {
		s0 += a[i] * b[i]
	}
	return s0 + s1 + s2 + s3
}

// maximize moves x to the maximum of the log posterior by Newton's method, until every bot's latest
// strength is within about tolerance points of it. The objective is concave, and steps are cut where
// a strength would move further than the quadratic picture holds. Near the maximum a step of d leaves
// an error of about d squared over two, and what solve leaves of it.
func (s *solver) maximize(x []float64, weights []uint8, tolerance float64) (steps int) {
	const most = 2.0 // in units of Scale
	tolerance /= Scale
	loose := 0.01
	for steps = 1; steps <= 50; steps++ {
		s.slope(x, weights)
		s.factor()
		s.solve(weights, loose)
		cut := 1.0
		for _, d := range s.step {
			cut = min(cut, most/max(most, math.Abs(d)))
		}
		for i, d := range s.step {
			x[i] += cut * d
		}
		far := 0.0
		for _, i := range s.latest {
			far = max(far, math.Abs(s.step[i]))
		}
		left := far*far/2 + loose*far
		if left < tolerance {
			break
		}
		loose = min(max(tolerance/(4*left), 1e-3), 0.1)
	}
	return steps
}

// solve finds the Newton step by conjugate gradients, up to a part of loose of it.
func (s *solver) solve(weights []uint8, loose float64) {
	clear(s.step)
	copy(s.residual, s.gradient)
	s.precondition(s.residual, s.scaled)
	copy(s.search, s.scaled)
	energy := dot(s.residual, s.scaled)
	enough := energy * loose * loose
	for range 200 {
		if energy <= enough || energy < 1e-14 {
			return
		}
		s.curve(s.search, s.out, weights)
		along := energy / dot(s.search, s.out)
		for i := range s.step {
			s.step[i] += along * s.search[i]
			s.residual[i] -= along * s.out[i]
		}
		s.precondition(s.residual, s.scaled)
		next := dot(s.residual, s.scaled)
		turn := next / energy
		energy = next
		for i := range s.search {
			s.search[i] = s.scaled[i] + turn*s.search[i]
		}
	}
}
