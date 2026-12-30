package arena

import (
	"log/slog"
	"time"

	"github.com/massun-onibakuchi/facetline/server/internal/table"
)

// outage notices when most participants lose their connection at once. That is the arena's own doing:
// a line down, a proxy gone, an attack. Until they are back no clock runs and no seat is given up.
//
// It counts owners, not connections, so that one person with many bots cannot stop the clocks. A dead
// line shows as connections closing over some ten seconds, 20 to 30 seconds after it went quiet: the
// window is longer than the one and shorter than the grace a seat has.
type outage struct {
	holding bool
	since   time.Time
	gone    map[int64]loss // owners without a connection who had one a moment ago
	missing int            // how many were gone when the hold began
}

type loss struct {
	at   time.Time
	seen map[int64]time.Time // per bot, when it was last heard of
}

const (
	outageWindow  = 15 * time.Second
	outageBackPct = 80
)

// lost notes that a general bot's connection broke. Arena.mu is held.
func (o *outage) lost(b *bot, at, seen time.Time) {
	if o.gone == nil {
		o.gone = map[int64]loss{}
	}
	l, ok := o.gone[b.owner]
	if !ok {
		l.seen = map[int64]time.Time{}
	}
	l.at = at
	l.seen[b.id] = seen
	o.gone[b.owner] = l
}

// back notes that a bot has connected.
func (o *outage) back(b *bot) {
	if !o.holding {
		delete(o.gone, b.owner)
		return
	}
	if l, ok := o.gone[b.owner]; ok {
		delete(l.seen, b.id)
		if len(l.seen) == 0 {
			delete(o.gone, b.owner)
		}
	}
}

// watchOutage starts and ends the hold.
func (a *Arena) watchOutage(now time.Time) {
	a.mu.Lock()
	o := &a.outage
	online := map[int64]bool{}
	for _, b := range a.bots {
		if b.link != nil && !b.house {
			online[b.owner] = true
		}
	}
	change := false
	if o.holding {
		backed := o.missing - len(o.gone)
		if backed*100 >= o.missing*outageBackPct || now.Sub(o.since) >= a.settings.OutageMax() {
			o.holding, o.gone, change = false, nil, true
		}
	} else {
		for owner, l := range o.gone {
			if now.Sub(l.at) > outageWindow || online[owner] {
				delete(o.gone, owner)
			}
		}
		if n := len(o.gone); n >= a.settings.OutageMinOwners && 2*n >= n+len(online) {
			o.holding, o.since, o.missing, change = true, now, n, true
			a.metrics.holds.Inc()
		}
	}
	holding := o.holding
	type held struct {
		table *table.Table
		lost  map[uint8]time.Time
	}
	var tables []held
	if change {
		slog.Warn("most connections lost at once", "holding", holding, "owners_gone", len(o.gone), "owners_online", len(online))
		for _, g := range a.games {
			lost := map[uint8]time.Time{}
			for i, s := range g.opening.Seats {
				if seen, ok := o.gone[s.Owner].seen[s.Bot]; ok {
					lost[uint8(i)] = seen
				}
			}
			tables = append(tables, held{g.table, lost})
		}
	}
	a.mu.Unlock()
	for _, t := range tables {
		t.table.Hold(holding, t.lost)
	}
}
