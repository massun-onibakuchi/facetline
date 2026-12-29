package rating

import (
	"cmp"
	"math"
	"math/rand/v2"
	"runtime"
	"slices"
	"sync"
	"time"
)

// Entry is a seat of a game in the log.
type Entry struct {
	Bot   int32 // index into Window.Bots
	Place uint8
}

// Played is one valid ranked or calibration game of a window.
type Played struct {
	Day   uint8 // full days between its end and the estimate
	Seats []Entry
}

// Rated says what the estimate has to know about a bot.
type Rated struct {
	Class Class
	Owner int64
}

// Window is what an official estimate is made from.
type Window struct {
	Bots  []Rated
	Games []Played
}

// Estimate is the official rating of a bot, and what decides whether it is listed. Bots without a
// game in the window have none.
type Estimate struct {
	Rating, Low, High float64
	Error             float64 // standard error over the resamples
	Games, Recent     int     // in the window, and in its last seven days
	House, General    int     // games with a house bot, and with another owner's general bot
	Owners            int     // different other owners met
	HouseZ            *float64
	Credits           [4]float64 // places, a shared one spread over those it covers
	// Resamples holds the ratings of the bootstrap, for the ranges of ranks.
	Resamples []float32
}

// unknowns gives every bot-day and policy its place in the vector of strengths.
type unknowns struct {
	fit  *fit
	last []int32 // per bot: its latest strength, -1 without a game
	at   [][]int32
}

const none = -1

func arrange(w *Window, c *OfficialConstants) *unknowns {
	played := make([]uint64, len(w.Bots)) // days as bits
	for _, g := range w.Games {
		for _, s := range g.Seats {
			played[s.Bot] |= 1 << g.Day
		}
	}
	f := &fit{n: 1, link: []float64{0}, rest: []float64{0}, bot: []int32{0}}
	u := &unknowns{fit: f, last: make([]int32, len(w.Bots)), at: make([][]int32, len(w.Bots))}
	weak := Scale * Scale / (c.Prior * c.Prior)
	daily := Scale * Scale / (c.DailyDrift * c.DailyDrift)
	for b, days := range played {
		u.last[b] = none
		if days == 0 {
			continue
		}
		u.at[b] = make([]int32, c.WindowDays)
		if w.Bots[b].Class == Anchor {
			u.last[b] = 0
			continue
		}
		if w.Bots[b].Class == House {
			for d := range u.at[b] {
				u.at[b][d] = int32(f.n)
			}
			f.link, f.rest, f.bot = append(f.link, 0), append(f.rest, weak), append(f.bot, int32(f.bots))
			u.last[b] = int32(f.n)
			f.n++
			f.bots++
			continue
		}
		before := none
		for d := c.WindowDays - 1; d >= 0; d-- {
			if days>>d&1 == 0 {
				continue
			}
			u.at[b][d] = int32(f.n)
			if before == none {
				f.link, f.rest = append(f.link, 0), append(f.rest, weak)
			} else {
				f.link, f.rest = append(f.link, daily/float64(before-d)), append(f.rest, 0)
			}
			before = d
			u.last[b] = int32(f.n)
			f.bot = append(f.bot, int32(f.bots))
			f.n++
		}
		f.bots++
	}
	for _, i := range u.last {
		if i > 0 {
			f.latest = append(f.latest, i)
		}
	}
	seats := 0
	for _, g := range w.Games {
		seats += len(g.Seats)
	}
	f.games, f.seats = make([]fitGame, len(w.Games)), make([]int32, 0, seats)
	var order [4]Entry
	for i, g := range w.Games {
		sorted := order[:copy(order[:], g.Seats)]
		slices.SortFunc(sorted, func(a, b Entry) int { return cmp.Compare(a.Place, b.Place) })
		game := fitGame{at: int32(len(f.seats)), n: uint8(len(sorted))}
		for k, s := range sorted {
			if k == 0 || s.Place != sorted[k-1].Place {
				game.groups |= 1 << k
			}
			f.seats = append(f.seats, u.at[s.Bot][g.Day])
		}
		f.games[i] = game
	}
	return u
}

// Official estimates all bots of a window at once. seed names the resamples: the same input and seed
// give the same result, whatever the number of workers.
func Official(w *Window, c *OfficialConstants, listing *ListingConditions, seed uint64, workers int) []Estimate {
	u := arrange(w, c)
	center := make([]float64, u.fit.n)
	first := newSolver(u.fit)
	first.coarse = newCoarse(u.fit, center)
	first.maximize(center, nil, 0.01)
	near := newCoarse(u.fit, center)

	estimates := make([]Estimate, len(w.Bots))
	resamples := make([]float32, len(w.Bots)*c.Bootstrap)
	for b := range estimates {
		if u.last[b] != none {
			estimates[b].Rating = Origin + Scale*center[u.last[b]]
			estimates[b].Resamples = resamples[b*c.Bootstrap:][:c.Bootstrap]
		}
	}
	if workers <= 0 {
		workers = runtime.GOMAXPROCS(0)
	}
	rounds := make(chan int)
	var all sync.WaitGroup
	for range workers {
		all.Go(func() {
			s := newSolver(u.fit)
			s.coarse = near
			x := make([]float64, u.fit.n)
			weights := make([]uint8, len(w.Games))
			for round := range rounds {
				resample(weights, rand.New(rand.NewPCG(seed, uint64(round)+1)))
				copy(x, center)
				s.maximize(x, weights, 0.5)
				for b := range estimates {
					if u.last[b] != none {
						estimates[b].Resamples[round] = float32(Origin + Scale*x[u.last[b]])
					}
				}
			}
		})
	}
	for round := range c.Bootstrap {
		rounds <- round
	}
	close(rounds)
	all.Wait()

	count(w, u, center, listing, estimates)
	for b := range estimates {
		e := &estimates[b]
		if e.Resamples == nil {
			continue
		}
		e.Low, e.High = percentiles(e.Resamples)
		sum, squares := 0.0, 0.0
		for _, r := range e.Resamples {
			d := float64(r) - e.Rating
			sum += d
			squares += d * d
		}
		n := float64(len(e.Resamples))
		e.Error = math.Sqrt(max(0, squares/n-sum*sum/n/n))
	}
	return estimates
}

// resample draws as many games as there are, with replacement: how often each one counts.
func resample(weights []uint8, rng *rand.Rand) {
	clear(weights)
	n := uint64(len(weights))
	for range n {
		weights[rng.Uint64N(n)]++
	}
}

func percentiles(values []float32) (low, high float64) {
	sorted := slices.Clone(values)
	slices.Sort(sorted)
	at := func(p float64) float64 {
		position := p * float64(len(sorted)-1)
		i := int(position)
		if i+1 == len(sorted) {
			return float64(sorted[i])
		}
		part := position - float64(i)
		return float64(sorted[i])*(1-part) + float64(sorted[i+1])*part
	}
	return at(0.025), at(0.975)
}

// count fills in what the listing conditions look at.
func count(w *Window, u *unknowns, x []float64, c *ListingConditions, estimates []Estimate) {
	owners := make([]map[int64]bool, len(w.Bots))
	observed, expected, variance := make([]float64, len(w.Bots)), make([]float64, len(w.Bots)), make([]float64, len(w.Bots))
	for _, g := range w.Games {
		for i, s := range g.Seats {
			first := true
			for _, before := range g.Seats[:i] {
				first = first && before.Bot != s.Bot
			}
			e, me := &estimates[s.Bot], w.Bots[s.Bot]
			tied := 0
			house, general := false, false
			for _, other := range g.Seats {
				if other.Place == s.Place {
					tied++
				}
				if other.Bot == s.Bot {
					continue
				}
				switch they := w.Bots[other.Bot]; {
				case they.Class != General:
					house = true
					if me.Class != General {
						break
					}
					p := min(c.HouseCap, Ahead(Scale*x[u.at[s.Bot][g.Day]], Scale*x[u.at[other.Bot][g.Day]]))
					switch {
					case s.Place < other.Place:
						observed[s.Bot]++
					case s.Place == other.Place:
						observed[s.Bot] += 0.5
					}
					expected[s.Bot] += p
					variance[s.Bot] += p * (1 - p)
				case they.Owner != me.Owner:
					general = true
					if owners[s.Bot] == nil {
						owners[s.Bot] = map[int64]bool{}
					}
					owners[s.Bot][they.Owner] = true
				}
			}
			for k := range tied {
				e.Credits[int(s.Place)-1+k] += 1 / float64(tied)
			}
			if !first {
				continue // the policy sits twice at this table
			}
			e.Games++
			if g.Day < 7 {
				e.Recent++
			}
			if house {
				e.House++
			}
			if general {
				e.General++
			}
		}
	}
	for b := range estimates {
		estimates[b].Owners = len(owners[b])
		if variance[b] > 0 {
			z := (observed[b] - expected[b]) / math.Sqrt(variance[b])
			estimates[b].HouseZ = &z
		}
	}
}

// Volume names the conditions on the number of games that a bot does not meet. rivals is how many
// other owners have a bot on the ladder that meets the first one.
func (c *ListingConditions) Volume(e *Estimate, rivals int) []string {
	unmet := []string{}
	if e.Games < c.Games {
		unmet = append(unmet, "games")
	}
	if e.Recent < c.RecentGames {
		unmet = append(unmet, "recent_games")
	}
	if e.House < c.HouseGames {
		unmet = append(unmet, "house_games")
	}
	if rivals > 0 && (e.General < c.GeneralGames || e.Owners < min(c.GeneralOwners, rivals)) {
		unmet = append(unmet, "general_games")
	}
	return unmet
}

// Rivals returns, per bot, how many other owners have a bot that meets the first condition.
func (c *ListingConditions) Rivals(bots []Rated, estimates []Estimate) []int {
	busy := map[int64]bool{}
	for b, e := range estimates {
		if bots[b].Class == General && e.Games >= c.Games && e.Recent >= c.RecentGames {
			busy[bots[b].Owner] = true
		}
	}
	rivals := make([]int, len(bots))
	for b := range bots {
		rivals[b] = len(busy)
		if busy[bots[b].Owner] {
			rivals[b]--
		}
	}
	return rivals
}

// Rank is a listed bot's place in the standings and the range the resamples give it.
type Rank struct{ Rank, Low, High int }

// Ranks orders the listed bots, given as indexes, by their ratings.
func Ranks(estimates []Estimate, listed []int) []Rank {
	ranks := make([]Rank, len(listed))
	for i, b := range listed {
		ranks[i].Rank = 1
		for _, other := range listed {
			if estimates[other].Rating > estimates[b].Rating {
				ranks[i].Rank++
			}
		}
	}
	if len(listed) == 0 {
		return ranks
	}
	rounds := len(estimates[listed[0]].Resamples)
	places := make([][]float32, len(listed))
	order := make([]int, len(listed))
	for i := range places {
		places[i] = make([]float32, rounds)
		order[i] = i
	}
	for r := range rounds {
		slices.SortFunc(order, func(a, b int) int {
			return cmp.Compare(estimates[listed[b]].Resamples[r], estimates[listed[a]].Resamples[r])
		})
		for place, i := range order {
			places[i][r] = float32(place + 1)
		}
	}
	for i := range ranks {
		low, high := percentiles(places[i])
		ranks[i].Low, ranks[i].High = min(ranks[i].Rank, int(math.Round(low))), max(ranks[i].Rank, int(math.Round(high)))
	}
	return ranks
}

// Seed names the resamples of an estimate made at a time.
func Seed(at time.Time) uint64 { return uint64(at.Unix()) }
