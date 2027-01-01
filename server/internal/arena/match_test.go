package arena

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/massun-onibakuchi/facetline/server/internal/settings"
)

// Each case is a queue in which ids stand for bots; an owner is a bot's id unless given.
func TestForm(t *testing.T) {
	now := time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)
	s := settings.Default()
	wait := func(id int64, mu float64, seconds int, change ...func(*entrant)) entrant {
		e := entrant{bot: id, owner: id, mu: mu, since: now.Add(-time.Duration(seconds) * time.Second)}
		for _, c := range change {
			c(&e)
		}
		return e
	}
	owner := func(id int64) func(*entrant) { return func(e *entrant) { e.owner = id } }
	provisional := func(e *entrant) { e.provisional = true }
	needsHouse := func(e *entrant) { e.needsHouse = true }
	needsPeer := func(e *entrant) { e.needsPeer = true }
	met := func(ids ...int64) func(*entrant) { return func(e *entrant) { e.lastMates = ids } }
	house := []policy{{100, 1200, 9}, {101, 1500, 9}, {102, 1800, 1}}

	for _, c := range []struct {
		name  string
		size  int
		queue []entrant
		house []policy
		pairs map[[2]int64]int
		want  string
	}{
		{"near bots meet at once", 2, []entrant{wait(1, 1500, 0), wait(2, 1590, 0)}, house, nil, "1+2"},
		{"far bots wait", 2, []entrant{wait(1, 1500, 9), wait(2, 1610, 0)}, house, nil, ""},
		{"the band opens after ten seconds", 2, []entrant{wait(1, 1500, 10), wait(2, 1690, 0)}, house, nil, "1+2"},
		{"the nearest is taken", 2, []entrant{wait(1, 1500, 0), wait(2, 1580, 0), wait(3, 1450, 0)}, house, nil, "1+3"},
		{"among equals the longest wait", 2, []entrant{wait(1, 1500, 5), wait(2, 1550, 1), wait(3, 1550, 4)}, house, nil, "1+3"},
		{"the longest wait goes first", 2, []entrant{wait(1, 1500, 1), wait(2, 1520, 0), wait(3, 1510, 5)}, house, nil, "3+1"},
		{"a provisional bot opens the band", 2, []entrant{wait(1, 1500, 0), wait(2, 1850, 0, provisional)}, house, nil, "1+2"},
		{"house bots only after twenty seconds", 2, []entrant{wait(1, 1500, 19)}, house, nil, ""},
		{"the nearest policy fills in", 2, []entrant{wait(1, 1720, 20)}, house, nil, "1+h102"},
		{"policies differ before one repeats", 4, []entrant{wait(1, 1790, 20)}, house, nil, "1+h102+h101+h100"},
		{"a full policy cannot repeat", 4, []entrant{wait(1, 1790, 20)}, house[2:], nil, ""},
		{"four seats need four or patience", 4, []entrant{wait(1, 1500, 5), wait(2, 1500, 0), wait(3, 1500, 0)}, house, nil, ""},
		{"four seats", 4, []entrant{wait(1, 1500, 5), wait(2, 1500, 0), wait(3, 1500, 0), wait(4, 1500, 1)}, house, nil, "1+4+2+3"},
		{"an owner's bots wait for somebody else's", 2, []entrant{wait(1, 1500, 19), wait(2, 1500, 0, owner(1))}, house, nil, ""},
		{"and then meet before a house bot", 2, []entrant{wait(1, 1500, 20), wait(2, 1850, 0, owner(1))}, house, nil, "1+2"},
		{"somebody else's comes first", 2, []entrant{wait(1, 1500, 20), wait(2, 1500, 0, owner(1)), wait(3, 1580, 0)}, house, nil, "1+3"},
		{"only house bots join an owner's bots", 4, []entrant{wait(1, 1500, 20), wait(2, 1500, 0, owner(1))}, house, nil, "1+2+h101+h100"},
		{"they never share a table with others", 4, []entrant{wait(1, 1500, 20), wait(2, 1500, 1, owner(1)), wait(3, 1580, 0)}, house, nil, "1+3+h101+h100"},
		{"nor does another owner bring two", 3, []entrant{wait(1, 1500, 20), wait(2, 1500, 4), wait(3, 1500, 0, owner(2))}, house, nil, "1+2+h101"},
		{"an owner's bots are capped too", 2, []entrant{wait(1, 1500, 20), wait(2, 1500, 0, owner(1))}, house, map[[2]int64]int{{1, 1}: 30}, "1+h101"},
		{"pairs are capped", 2, []entrant{wait(1, 1500, 5), wait(2, 1500, 0), wait(3, 1580, 0)}, house, map[[2]int64]int{{1, 2}: 30}, "1+3"},
		{"not the same opponent again", 2, []entrant{wait(1, 1500, 5, met(2)), wait(2, 1500, 0), wait(3, 1580, 0)}, house, nil, "1+3"},
		{"unless there is no other", 2, []entrant{wait(1, 1500, 5, met(2)), wait(2, 1500, 0)}, house, nil, "1+2"},
		{"a house bot is due", 2, []entrant{wait(1, 1500, 0, needsHouse), wait(2, 1500, 0)}, house, nil, "1+h101"},
		{"due among three", 3, []entrant{wait(1, 1500, 1, needsHouse), wait(2, 1500, 0), wait(3, 1500, 0)}, house, nil, "1+2+h101"},
		{"another's due house bot takes a seat", 3, []entrant{wait(1, 1500, 1), wait(2, 1500, 0, needsHouse), wait(3, 1501, 0)}, house, nil, "1+2+h101"},
		{"but not the last one", 2, []entrant{wait(1, 1500, 1), wait(2, 1500, 0, needsHouse), wait(3, 1501, 0)}, house, nil, "1+3 2+h101"},
		{"without house bots nothing is due", 2, []entrant{wait(1, 1500, 0, needsHouse), wait(2, 1500, 0)}, nil, nil, "1+2"},
		{"a general bot is due, however far", 2, []entrant{wait(1, 2600, 0, needsPeer), wait(2, 1500, 0)}, house, nil, "1+2"},
		{"beyond the staircase a far bot beats a farther policy", 2, []entrant{wait(1, 2600, 20), wait(2, 2100, 0)}, house, nil, "1+2"},
		{"within its reach the policy is taken", 2, []entrant{wait(1, 2100, 20), wait(2, 1650, 0)}, house, nil, "1+h102"},
	} {
		got := ""
		for _, p := range form(now, c.size, c.queue, c.house, func(a, b int64) int { return c.pairs[pair(a, b)] }, &s) {
			if got != "" {
				got += " "
			}
			for i, id := range p.general {
				if i > 0 {
					got += "+"
				}
				got += fmt.Sprint(id)
			}
			for _, id := range p.house {
				got += fmt.Sprintf("+h%d", id)
			}
			if len(p.general)+len(p.house) != c.size {
				t.Errorf("%s: a table of %d", c.name, len(p.general)+len(p.house))
			}
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
	if !slices.IsSortedFunc(s.MatchBands, func(a, b settings.Band) int { return a.AfterS - b.AfterS }) {
		t.Error("bands must be in order")
	}
}
