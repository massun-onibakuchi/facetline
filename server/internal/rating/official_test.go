package rating

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

// simulate plays games among bots of known strengths, near ones mostly, as matchmaking would.
func simulate(rng *rand.Rand, strengths []float64, house, games, seats int) *Window {
	w := &Window{}
	for b := range strengths {
		class := General
		if b == 0 {
			class = Anchor
		} else if b < house {
			class = House
		}
		w.Bots = append(w.Bots, Rated{Class: class, Owner: int64(b)})
	}
	order := make([]int, len(strengths))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return cmp.Compare(strengths[a], strengths[b]) })
	for range games {
		start := rng.IntN(len(order))
		var table []int
		for len(table) < seats {
			b := order[min(max(0, start+rng.IntN(9)-4), len(order)-1)]
			if !slices.Contains(table, b) {
				table = append(table, b)
			} else {
				start = rng.IntN(len(order))
				table = table[:0]
			}
		}
		g := Played{Day: uint8(rng.IntN(14))}
		for place := 1; len(table) > 0; place++ {
			total := 0.0
			for _, b := range table {
				total += math.Exp(strengths[b] / Scale)
			}
			pick, i := rng.Float64()*total, 0
			for ; i < len(table)-1; i++ {
				if pick -= math.Exp(strengths[table[i]] / Scale); pick < 0 {
					break
				}
			}
			g.Seats = append(g.Seats, Entry{int32(table[i]), uint8(place)})
			table = slices.Delete(table, i, i+1)
		}
		w.Games = append(w.Games, g)
	}
	return w
}

// The estimate finds the strengths the games were played with, and its intervals hold them about as
// often as they claim.
func TestOfficialRecoversStrengths(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	strengths := make([]float64, 60)
	for b := range strengths {
		strengths[b] = Origin + 1200*(rng.Float64()-0.3)
	}
	strengths[0] = Origin
	w := simulate(rng, strengths, 6, 20_000, 4)
	c := DefaultOfficial
	c.Bootstrap, c.DailyDrift = 200, 1 // the simulated bots never change
	estimates := Official(w, &c, &DefaultListing, 1, 0)
	inside, off := 0, 0.0
	for b, e := range estimates {
		if e.Low <= strengths[b] && strengths[b] <= e.High {
			inside++
		}
		off = max(off, math.Abs(e.Rating-strengths[b]))
	}
	if off > 90 || inside < 48 {
		t.Errorf("the worst estimate is off by %.0f points; %d of 60 intervals hold the truth", off, inside)
	}
	if estimates[0].Rating != Origin || estimates[0].Low != Origin {
		t.Errorf("the anchor moved: %+v", estimates[0])
	}
	again := Official(w, &c, &DefaultListing, 1, 3)
	for b := range again {
		if again[b].Low != estimates[b].Low || again[b].Rating != estimates[b].Rating {
			t.Fatal("the number of workers changed the result")
		}
	}
}

// The analytic gradient and curvature agree with differences of the objective, ties included.
func TestSlope(t *testing.T) {
	w := &Window{Bots: []Rated{{Class: Anchor}, {Class: House}, {Owner: 1}, {Owner: 2}}, Games: []Played{
		{0, []Entry{{0, 1}, {1, 2}, {2, 3}, {3, 4}}}, {0, []Entry{{2, 1}, {3, 1}, {1, 3}}}, {3, []Entry{{2, 2}, {0, 1}, {1, 2}, {1, 4}}}, {5, []Entry{{2, 1}, {3, 1}}},
	}}
	u := arrange(w, &DefaultOfficial)
	s := newSolver(u.fit)
	x := make([]float64, u.fit.n)
	for i := 1; i < len(x); i++ {
		x[i] = math.Sin(float64(7 * i))
	}
	value := func(x []float64) float64 {
		total := 0.0
		for _, g := range w.Games {
			for _, q := range g.Seats {
				tied, rest := 0.0, 0.0
				for _, r := range g.Seats {
					if r.Place >= q.Place {
						rest += math.Exp(x[u.at[r.Bot][g.Day]])
					}
					if r.Place == q.Place {
						tied++
					}
				}
				total += (x[u.at[q.Bot][g.Day]] - math.Log(rest)) / tied
			}
		}
		for i := 1; i < len(x); i++ {
			total -= u.fit.rest[i] * x[i] * x[i] / 2
			if k := u.fit.link[i]; k > 0 {
				total -= k * (x[i] - x[i-1]) * (x[i] - x[i-1]) / 2
			}
		}
		return total
	}
	s.slope(x, nil)
	const h = 1e-4
	for i := 1; i < len(x); i++ {
		up, down := slices.Clone(x), slices.Clone(x)
		up[i] += h
		down[i] -= h
		if d := (value(up) - value(down)) / (2 * h); math.Abs(d-s.gradient[i]) > 1e-5 {
			t.Errorf("gradient %d is %f, differences say %f", i, s.gradient[i], d)
		}
		unit, out := make([]float64, len(x)), make([]float64, len(x))
		unit[i] = 1
		s.curve(unit, out, nil)
		if d := -(value(up) - 2*value(x) + value(down)) / (h * h); math.Abs(d-out[i]) > 1e-4 {
			t.Errorf("curvature %d is %f, differences say %f", i, out[i], d)
		}
	}
}

func BenchmarkOfficial(b *testing.B) {
	rng := rand.New(rand.NewPCG(3, 4))
	strengths := make([]float64, 700)
	for i := range strengths {
		strengths[i] = Origin + 300*rng.NormFloat64()
	}
	strengths[0] = Origin
	w := simulate(rng, strengths, 8, 280_000, 4)
	c := DefaultOfficial
	c.Bootstrap = 10
	for b.Loop() {
		Official(w, &c, &DefaultListing, 1, 1)
	}
}
