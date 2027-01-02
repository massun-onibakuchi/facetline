package arena

import (
	"context"
	"log/slog"
	"maps"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/massun-onibakuchi/facetline/server/internal/conduct"
	"github.com/massun-onibakuchi/facetline/server/internal/link"
	"github.com/massun-onibakuchi/facetline/server/internal/table"
	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

// notify sends a notice.
func notify(l *link.WebSocket, n wire.Notice) {
	n.Type = "notice"
	l.Send(wire.JSON, wire.Encode(&n), nil)
}

// ready asks for games. Whether the bot may have them is looked up without holding up its reader.
func (a *Arena) ready(b *bot, l *link.WebSocket, r wire.Ready) {
	a.mu.Lock()
	b.asks++
	ask, id := b.asks, b.id
	s := a.settings
	a.mu.Unlock()
	a.later(func(ctx context.Context) {
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		p, err := a.store.byID(ctx, &s.Quick, id)
		var rankedGames, practiceGames quota
		if err == nil && !p.house {
			rankedGames, practiceGames, err = a.store.quotas(ctx, p, s.RankedPerDay, s.PracticePerHour)
		}
		if err != nil {
			slog.Warn("ready not looked up", "bot", id, "error", err)
			notify(l, wire.Notice{Code: "queue_refused", Reason: "capacity", Message: "The arena cannot look you up right now. Send ready again."})
			return
		}
		a.mu.Lock()
		if b.link != l || b.asks != ask {
			a.mu.Unlock()
			return
		}
		b.adopt(p)
		if refusal := a.refusal(b, r, rankedGames, practiceGames); refusal != nil {
			b.wait = nil
			a.mu.Unlock()
			a.metrics.refused.WithLabelValues(refusal.Reason).Inc()
			notify(l, *refusal)
			return
		}
		w := &waiting{
			practice: r.Practice, left: min(r.Count, b.concurrent-b.busy), since: time.Now(),
			options: table.Options{Form: r.Form, Updates: r.Updates, NoLegal: r.NoLegal},
		}
		if b.wait != nil && b.wait.practice == w.practice {
			w.since = b.wait.since // asking again does not cost the place in the queue
		}
		b.wait = w
		a.mu.Unlock()
		if r.Practice && !p.house {
			a.practice(time.Now())
		}
	})
}

// refusal says why a bot may not queue, or returns nil.
func (a *Arena) refusal(b *bot, r wire.Ready, rankedGames, practiceGames quota) *wire.Notice {
	refuse := func(reason, message string, until *time.Time) *wire.Notice {
		return &wire.Notice{Code: "queue_refused", Reason: reason, Message: message, Until: until}
	}
	if b.gone {
		return refuse("suspended", "This bot can no longer play.", nil)
	}
	if b.busy >= b.concurrent {
		return refuse("game_limit", "The bot already plays as many games as it may at once.", nil)
	}
	if b.house {
		return nil
	}
	live, hour := 0, 0
	for _, g := range a.games {
		for _, s := range g.opening.Seats {
			if g.opening.Mode == practice && s.Owner == b.owner {
				hour++
			}
			if g.opening.Mode == ranked && s.Bot == b.id {
				live++
			}
		}
	}
	if r.Practice {
		if practiceGames.used+hour >= a.settings.PracticePerHour {
			return refuse("practice_quota", "The account's practice games of the last hour are used up.", practiceGames.again)
		}
		return nil
	}
	now := time.Now()
	oldEnough := b.githubSince.AddDate(0, 0, a.settings.AccountAgeDays)
	switch {
	case b.bannedUntil != nil:
		return refuse("suspended", "The account is banned from ranked play until the given time.", b.bannedUntil)
	case b.queueAfter != nil && b.queueAfter.After(now):
		return refuse("cooldown", "Ranked play resumes at the given time.", b.queueAfter)
	case b.unproven:
		return refuse("unvalidated", "Finish a practice game without an elimination or a refused move first.", nil)
	case b.status == "paused":
		return refuse("paused", "The bot is paused. Resume it on its page.", nil)
	case oldEnough.After(now):
		return refuse("account_age", "Ranked play opens 30 days after the GitHub account was created.", &oldEnough)
	case rankedGames.used+live >= a.settings.RankedPerDay:
		return refuse("ranked_quota", "The bot's ranked games of the last 24 hours are used up.", rankedGames.again)
	}
	return nil
}

// refresh reads a bot again after the web tier has changed it, and takes it out of the queue if it
// may no longer wait there.
func (a *Arena) refresh(ctx context.Context, id int64) error {
	a.mu.Lock()
	b := a.bots[id]
	s := a.settings
	a.mu.Unlock()
	if b == nil {
		return nil
	}
	p, err := a.store.byID(ctx, &s.Quick, id)
	if err != nil {
		return err
	}
	a.mu.Lock()
	before := b.shownStatus()
	b.adopt(p)
	if b.wait != nil && !b.wait.practice && a.refusal(b, wire.Ready{}, quota{}, quota{}) != nil {
		b.wait = nil
	}
	l, status := b.link, b.shownStatus()
	a.mu.Unlock()
	if l != nil && status != before {
		notify(l, wire.Notice{Code: "status_changed", Status: status, Message: "The bot is now " + status + "."})
	}
	return nil
}

// room returns how many more tables may form.
func (a *Arena) room() int { return a.settings.GamesMax - len(a.games) - a.forming }

// closed says why no table forms at all right now, or returns "".
func (a *Arena) closed() string {
	switch {
	case a.stopping, a.draining:
		return "draining"
	case a.outage.holding:
		return "outage"
	case a.room() <= 0:
		return "capacity"
	}
	return ""
}

// match forms tables from every ladder's queue: ranked games first, then the practice games that had
// to wait, then house bots among themselves.
func (a *Arena) match(now time.Time) {
	a.mu.Lock()
	var notices []func()
	if reason := a.closed(); reason != "" {
		for _, b := range a.bots {
			if b.wait != nil && !b.wait.held && !b.house {
				b.wait.held = true
				l := b.link
				notices = append(notices, func() {
					notify(l, wire.Notice{Code: "queue_held", Reason: reason, Message: "No table forms for now. You keep your place."})
				})
			}
		}
		a.mu.Unlock()
		for _, send := range notices {
			send()
		}
		return
	}
	var checks []*check
	for _, l := range a.ladders {
		var queue []entrant
		for _, b := range a.bots {
			if b.ladder != l.id || b.house || b.wait == nil || b.wait.practice || b.check != nil || b.queueAfter != nil && b.queueAfter.After(now) {
				continue
			}
			b.wait.held = false
			queue = append(queue, a.entrant(b))
		}
		if len(queue) == 0 {
			continue
		}
		met := func(x, y int64) int { return len(l.met[pair(x, y)]) }
		for _, p := range form(now, l.rules.Seats, queue, a.policies(l), met, &a.settings) {
			if a.room() <= 0 {
				break
			}
			c := &check{id: "c-" + itoa(rand.Int64N(1<<40)), ladder: l, acked: map[int64]bool{}}
			for _, id := range p.general {
				a.bots[id].check = c
				c.members = append(c.members, a.bots[id])
			}
			for _, id := range p.house {
				a.bots[id].takeSeat()
				c.house = append(c.house, a.bots[id])
			}
			a.forming++
			checks = append(checks, c)
		}
	}
	within := a.settings.ReadyCheck()
	for _, c := range checks {
		c.timer = time.AfterFunc(within, func() { a.conclude(c) })
		message := wire.Encode(&wire.ReadyCheck{Type: "ready_check", Check: c.id, RespondWithinMS: int(within.Milliseconds())})
		for _, b := range c.members {
			if b.link != nil {
				b.link.Send(wire.JSON, message, nil)
			}
		}
	}
	a.mu.Unlock()
	a.practice(now)
	a.calibrate(now)
}

func (a *Arena) entrant(b *bot) entrant {
	e := entrant{bot: b.id, owner: b.owner, mu: b.rating.Mu, provisional: b.provisional, since: b.wait.since}
	recent := b.meetings[max(0, len(b.meetings)-a.settings.MatchAssurance):]
	house, peer := false, false
	for i, table := range recent {
		for _, m := range table {
			house = house || m.house
			peer = peer || !m.house && m.owner != b.owner
			if i == len(recent)-1 {
				e.lastMates = append(e.lastMates, m.bot)
			}
		}
	}
	full := len(recent) >= a.settings.MatchAssurance
	e.needsHouse, e.needsPeer = full && !house, full && !peer
	return e
}

// policies lists a ladder's house bots that have room for more games.
func (a *Arena) policies(l *ladder) []policy {
	var all []policy
	for _, b := range a.bots {
		if b.house && b.ladder == l.id && b.link != nil && b.wait != nil && b.wait.left > 0 {
			all = append(all, policy{b.id, b.rating.Mu, b.wait.left})
		}
	}
	slices.SortFunc(all, func(x, y policy) int { return int(x.bot - y.bot) })
	return all
}

// acknowledge takes a bot's answer to a ready_check.
func (a *Arena) acknowledge(b *bot, l *link.WebSocket, id string) {
	a.mu.Lock()
	c := b.check
	if c == nil || c.id != id || b.link != l {
		a.mu.Unlock()
		return
	}
	c.acked[b.id] = true
	all := len(c.acked) == len(c.members)
	a.mu.Unlock()
	if all && c.timer.Stop() {
		a.conclude(c)
	}
}

// conclude forms the table if every general bot has answered. Otherwise those who have go back to
// the queue with the time they have waited, and the others leave it.
func (a *Arena) conclude(c *check) {
	now := time.Now()
	a.mu.Lock()
	complete := a.closed() == "" || a.closed() == "capacity" // its place is reserved
	for _, b := range c.members {
		if b.check != c {
			complete = false // its connection has ended since, and whatever it waits for now it asked for later
			continue
		}
		b.check = nil
		if c.acked[b.id] && b.wait != nil {
			continue
		}
		complete = false
		if b.wait == nil {
			continue // its last ready was refused
		}
		b.wait = nil
		a.metrics.missedChecks.Inc()
		if p, penal := b.record.Miss(now); penal {
			a.punish(b, p)
			a.savePenalty(b.id, p)
		}
		if l := b.link; l != nil {
			missed := wire.Notice{Code: "queue_refused", Reason: "ready_timeout", Message: "The ready_check went unanswered. Send ready again."}
			if b.queueAfter != nil && b.queueAfter.After(now) {
				missed.Until = b.queueAfter
			}
			defer notify(l, missed)
		}
	}
	if !complete {
		for _, h := range c.house {
			h.giveSeatBack()
		}
		a.forming--
		a.mu.Unlock()
		return
	}
	for _, b := range c.members {
		a.metrics.waited.WithLabelValues(c.ladder.id).Observe(now.Sub(b.wait.since).Seconds())
		b.takeSeat()
	}
	a.mu.Unlock()
	a.launch(c.ladder, ranked, append(c.members, c.house...))
}

// takeSeat uses up one of the games a bot asked for, and remembers how it wants to be talked to beyond
// the ready that said so.
func (b *bot) takeSeat() {
	b.busy++
	b.chosen = b.wait.options
	if b.wait.left--; b.wait.left <= 0 && !b.house {
		b.wait = nil
	}
}

// giveSeatBack undoes takeSeat for a table that did not come about.
func (b *bot) giveSeatBack() {
	b.busy--
	if b.link == nil {
		return
	}
	if b.wait == nil {
		b.wait = &waiting{options: b.chosen, since: time.Now()}
	}
	b.wait.left++
}

// punish applies a penalty, which savePenalty then has to store. Arena.mu is held.
func (a *Arena) punish(b *bot, p conduct.Penalty) {
	a.metrics.penalties.WithLabelValues(string(p.Kind)).Inc()
	b.unsaved = append(b.unsaved, p)
	b.adopt(b.profile)
}

// savePenalty stores a penalty in the background, unless the result of its game does it first.
func (a *Arena) savePenalty(bot int64, p conduct.Penalty) {
	a.later(func(ctx context.Context) {
		retry(ctx, "penalty", func(ctx context.Context) error {
			a.mu.Lock()
			due := slices.Contains(a.bots[bot].unsaved, p)
			a.mu.Unlock()
			if !due {
				return nil
			}
			if err := a.store.penalize(ctx, bot, p); err != nil {
				return err
			}
			a.mu.Lock()
			defer a.mu.Unlock()
			a.bots[bot].saved(p)
			return nil
		})
	})
}

// saved notes that the database knows a penalty.
func (b *bot) saved(p conduct.Penalty) {
	b.unsaved = slices.DeleteFunc(b.unsaved, func(u conduct.Penalty) bool { return u == p })
}

// practice seats every bot that waits for a practice game, as far as there is room.
func (a *Arena) practice(now time.Time) {
	type start struct {
		ladder *ladder
		bots   []*bot
	}
	var starts []start
	var held []*link.WebSocket
	a.mu.Lock()
	running, perOwner := a.practiceGames()
	for _, b := range a.bots {
		if b.house || b.wait == nil || !b.wait.practice {
			continue
		}
		l := a.ladder(b.ladder)
		for b.wait != nil && a.closed() == "" && running < a.settings.PracticeMax && perOwner[b.owner] < a.settings.PracticePerAccount {
			house := a.policies(l)
			filled := fill(house, l.rules.Seats-1, b.rating.Mu)
			if filled == nil {
				break
			}
			table := []*bot{b}
			for _, i := range filled {
				table = append(table, a.bots[house[i].bot])
			}
			for _, t := range table {
				t.takeSeat()
			}
			running++
			perOwner[b.owner]++
			a.forming++
			a.rehearsals[b.owner]++
			starts = append(starts, start{l, table})
		}
		if b.wait != nil && !b.wait.held {
			b.wait.held = true
			held = append(held, b.link)
		}
	}
	a.mu.Unlock()
	for _, l := range held {
		notify(l, wire.Notice{Code: "queue_held", Reason: "capacity", Message: "No practice table is free. You keep your place."})
	}
	for _, s := range starts {
		a.launch(s.ladder, practice, s.bots)
	}
}

func (a *Arena) practiceGames() (running int, perOwner map[int64]int) {
	perOwner = maps.Clone(a.rehearsals)
	for _, n := range perOwner {
		running += n
	}
	for _, g := range a.games {
		if g.opening.Mode == practice {
			running++
			for _, s := range g.opening.Seats {
				if !s.House {
					perOwner[s.Owner]++
				}
			}
		}
	}
	return running, perOwner
}

// calibrate lets house bots play each other at a steady rate, neighbours in strength mostly: these
// games fix the distances between the policies, whoever else is around.
func (a *Arena) calibrate(now time.Time) {
	type start struct {
		ladder *ladder
		bots   []*bot
	}
	var starts []start
	a.mu.Lock()
	for _, l := range a.ladders {
		if a.settings.CalibrationPerDay <= 0 || now.Before(l.calibrate) || a.closed() != "" {
			continue
		}
		// General games come first: only a quarter-empty arena calibrates.
		if a.room() < a.settings.GamesMax/4 {
			continue
		}
		house := a.policies(l)
		if len(house) < 2 {
			continue
		}
		filled := fill(house, l.rules.Seats, house[rand.IntN(len(house))].mu)
		if filled == nil {
			continue
		}
		every := 24 * time.Hour / time.Duration(a.settings.CalibrationPerDay)
		l.calibrate = now.Add(every/2 + rand.N(every))
		var table []*bot
		for _, i := range filled {
			b := a.bots[house[i].bot]
			b.takeSeat()
			table = append(table, b)
		}
		a.forming++
		starts = append(starts, start{l, table})
	}
	a.mu.Unlock()
	for _, s := range starts {
		a.launch(s.ladder, calibration, s.bots)
	}
}
