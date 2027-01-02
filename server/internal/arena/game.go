package arena

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/feed"
	"github.com/massun-onibakuchi/facetline/server/internal/objects"
	"github.com/massun-onibakuchi/facetline/server/internal/replay"
	"github.com/massun-onibakuchi/facetline/server/internal/standin"
	"github.com/massun-onibakuchi/facetline/server/internal/table"
)

// game is a table and what the arena keeps about it. As the table's host it is used by the table's
// goroutine alone, except for the fields it never changes.
type game struct {
	arena   *Arena
	ladder  *ladder
	opening *opening
	table   *table.Table

	journal   *journal
	broken    bool      // the journal could not be written
	changed   time.Time // when the last change happened
	costs     []penalty // of the change that is being made
	penalties []penalty
	reports   []replay.Report[json.RawMessage]
	refused   []int
	dropped   map[uint8]time.Time
}

func (g *game) seatsOf(bot int64) []uint8 {
	var seats []uint8
	for i, s := range g.opening.Seats {
		if s.Bot == bot {
			seats = append(seats, uint8(i))
		}
	}
	return seats
}

// launch opens a game for bots whose places have been taken from the queue. On failure they get them
// back.
func (a *Arena) launch(l *ladder, mode string, bots []*bot) {
	a.later(func(ctx context.Context) {
		rng := secret()
		rng.Shuffle(len(bots), func(i, j int) { bots[i], bots[j] = bots[j], bots[i] })
		o := &opening{
			Ladder: l.id, Mode: mode, Ruleset: l.rules.ID, Control: l.control, StartedAt: time.Now().UTC().Truncate(time.Microsecond),
		}
		setup := engine.Shuffle(l.rules.Seats, rng)
		o.Setup = setup.AppendJSON(nil)
		a.mu.Lock()
		mean := 0.0
		for _, b := range bots {
			o.Seats = append(o.Seats, sitter{Bot: b.id, Name: b.name, Owner: b.owner, House: b.house, Options: b.chosen})
			mean += b.rating.Mu / float64(len(bots))
		}
		a.mu.Unlock()
		o.Band = int(math.Floor(mean/200)) * 200
		g := &game{arena: a, ladder: l, opening: o, refused: make([]int, len(bots)), dropped: map[uint8]time.Time{}}
		ref, err := engine.NewReferee(l.rules, l.control, setup, standin.Player(rng))
		if err == nil {
			opened, cancel := context.WithTimeout(ctx, 5*time.Second)
			err = a.store.openGame(opened, o)
			cancel()
		}
		if err == nil {
			// Without a journal the game would be lost by a restart, and its row given up.
			g.journal, err = createJournal(a.config.JournalDir, o)
		}
		if err != nil {
			slog.Error("game not opened", "ladder", l.id, "mode", mode, "error", err)
			a.giveBack(mode, bots)
			return
		}
		g.table = table.New(g.config(a), ref, g)
		links := a.seat(g, bots, true)
		g.announce(ref)
		go g.table.Run(links, a.holding())
	})
}

func (a *Arena) holding() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.outage.holding
}

func (g *game) config(a *Arena) table.Config {
	a.mu.Lock()
	defer a.mu.Unlock()
	c := table.Config{GameID: g.opening.GameID, Mode: g.opening.Mode, Grace: a.settings.DisconnectGrace(), Violations: a.settings.Violations}
	for _, s := range g.opening.Seats {
		c.Options = append(c.Options, s.Options)
		if g.opening.Mode != ranked {
			c.Opponents = append(c.Opponents, s.Name)
		}
	}
	return c
}

// seat registers a game and returns the links of its seats.
func (a *Arena) seat(g *game, bots []*bot, fresh bool) []table.Link {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.games[g.opening.GameID] = g
	if fresh {
		a.formed(g.opening.Mode, bots)
	}
	if g.opening.Mode == ranked {
		g.ladder.meet(g.opening.Seats, g.opening.StartedAt)
	}
	links := make([]table.Link, len(bots))
	for i, b := range bots {
		if g.table.Referee().Eliminated(uint8(i)) {
			if g.opening.Mode == ranked && !b.house {
				b.record.Note(true) // the database hears of it when the game ends
			}
			continue
		}
		b.games[g.opening.GameID] = g
		if !fresh {
			b.busy++
		}
		if b.link != nil {
			links[i] = b.link
		}
		if g.opening.Mode == ranked && !b.house {
			var mates []mate
			for j, s := range g.opening.Seats {
				if j != i {
					mates = append(mates, mate{s.Bot, s.Owner, s.House})
				}
			}
			b.meetings = append(b.meetings, mates)
			if extra := len(b.meetings) - maxMeetings; extra > 0 {
				b.meetings = slices.Delete(b.meetings, 0, extra)
			}
		}
	}
	return links
}

// formed ends what practice, match and calibrate have begun: the table has become a game, or has failed.
func (a *Arena) formed(mode string, bots []*bot) {
	a.forming--
	for _, b := range bots {
		if mode == practice && !b.house {
			if a.rehearsals[b.owner]--; a.rehearsals[b.owner] == 0 {
				delete(a.rehearsals, b.owner)
			}
		}
	}
}

// giveBack returns bots to the queue after their table failed to open.
func (a *Arena) giveBack(mode string, bots []*bot) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.formed(mode, bots)
	for _, b := range bots {
		b.giveSeatBack()
		if b.wait != nil && !b.house {
			b.wait.practice = mode == practice
		}
	}
}

// takeUp puts a game from its journal back in place. Its table starts when the arena does, so that
// nobody's time runs before the bots can come back. The error is errLost if it never can.
func (a *Arena) takeUp(ctx context.Context, s *saved) error {
	l := a.ladder(s.opening.Ladder)
	if l == nil {
		return fmt.Errorf("%w: there is no ladder %s", errLost, s.opening.Ladder)
	}
	ref, err := engine.Restore(s.record, standin.Player(secret()), nil)
	if err != nil {
		return fmt.Errorf("%w: %w", errLost, err)
	}
	ref.Spend(s.spentMS)
	g := &game{
		arena: a, ladder: l, opening: &s.opening, journal: s.journal, changed: s.lastAt, penalties: s.penalties, reports: s.reports,
		refused: s.violations, dropped: s.dropped,
	}
	g.table = table.New(g.config(a), ref, g)
	g.table.Restore(s.violations, s.reportBytes)
	bots := make([]*bot, len(s.opening.Seats))
	for i, seat := range s.opening.Seats {
		if bots[i], err = a.known(ctx, seat.Bot); errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%w: there is no bot %d", errLost, seat.Bot)
		} else if err != nil {
			return err
		}
	}
	a.seat(g, bots, false)
	g.announce(ref)
	return nil
}

var errLost = errors.New("the game cannot be taken up")

// known returns a bot by id. The first time it reads the bot's past from the database; from then on
// the arena itself keeps it up to date.
func (a *Arena) known(ctx context.Context, id int64) (*bot, error) {
	a.mu.Lock()
	b, quick := a.bots[id], a.settings.Quick
	a.mu.Unlock()
	if b != nil {
		return b, nil
	}
	p, err := a.store.byID(ctx, &quick, id)
	if err != nil {
		return nil, err
	}
	record, meetings, err := a.past(ctx, p)
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.bots[id] == nil {
		a.bots[id] = &bot{profile: p, games: map[int64]*game{}, record: record, meetings: meetings}
	}
	return a.bots[id], nil
}

// announce puts the game on the public feed. Practice stays private.
func (g *game) announce(ref *engine.Referee) {
	if g.opening.Mode == practice {
		return
	}
	p := ref.Position(0)
	g.arena.feed.Start(feed.State{
		Game: feed.Game{
			ID: g.opening.GameID, Ladder: g.opening.Ladder, Seats: len(g.opening.Seats), Mode: g.opening.Mode, Ruleset: g.opening.Ruleset,
			Control: g.opening.Control, Band: g.opening.Band, StartedAt: g.opening.StartedAt,
		},
		Position: replay.AppendPosition(nil, &p, time.Now()),
		History:  replay.AppendEvents(nil, ref.Events(), engine.None),
	})
}

// Eliminated implements table.Host.
func (g *game) Eliminated(_ *table.Table, e engine.Elimination, at time.Time) *time.Time {
	a, s := g.arena, g.opening.Seats[e.Seat]
	at = at.UTC().Truncate(time.Microsecond)
	g.dropped[e.Seat] = at
	a.metrics.eliminations.WithLabelValues(g.opening.Mode, e.Reason.String()).Inc()
	a.mu.Lock()
	defer a.mu.Unlock()
	b := a.bots[s.Bot]
	b.busy--
	if len(g.stillIn(s.Bot)) == 0 {
		delete(b.games, g.opening.GameID)
	}
	if g.opening.Mode != ranked || s.House || e.Reason == engine.Disqualified {
		return nil // staff decide about those they remove
	}
	p := b.record.Drop(at)
	g.costs = append(g.costs, penalty{s.Bot, p})
	a.punish(b, p)
	return &p.Until
}

// stillIn returns the seats of a bot that have not been eliminated.
func (g *game) stillIn(bot int64) []uint8 {
	return slices.DeleteFunc(g.seatsOf(bot), func(i uint8) bool { _, gone := g.dropped[i]; return gone })
}

// Changed implements table.Host: the journal first, then the spectators.
func (g *game) Changed(_ *table.Table, c *table.Change) {
	costs := g.costs
	e := entry{Decisions: c.Decisions, Eliminations: c.Eliminations, Penalties: costs, At: c.At}
	g.penalties, g.costs, g.changed = append(g.penalties, costs...), nil, c.At
	for _, r := range c.Reports {
		e.Reports = append(e.Reports, replay.Report[json.RawMessage]{Decision: r.Decision, Seat: r.Seat, Report: r.JSON})
	}
	g.reports = append(g.reports, e.Reports...)
	if c.Violation >= 0 {
		g.refused[c.Violation]++
		e.Violation = &c.Violation
	}
	if g.broken {
		// A line after a gap would make the lines before it worthless.
	} else if err := g.journal.write(&e); err != nil {
		// The game goes on. Only a restart would take it back to here.
		g.broken = true
		g.arena.metrics.journalErrors.Inc()
		slog.Error("journal not written", "game", g.opening.GameID, "error", err)
	}
	for _, p := range costs {
		g.arena.savePenalty(p.Bot, p.Penalty)
	}
	if g.opening.Mode == practice {
		return
	}
	for i := range c.Steps {
		s := &c.Steps[i]
		g.arena.feed.Step(g.opening.GameID, replay.AppendStep(nil, s, c.At), replay.AppendPosition(nil, &s.Position, c.At),
			replay.AppendEvents(nil, s.Events, engine.None))
	}
}

// Clocks implements table.Host.
func (g *game) Clocks(_ *table.Table, p *engine.Position, at time.Time) {
	if g.opening.Mode != practice {
		g.arena.feed.Clocks(g.opening.GameID, replay.AppendClocks(nil, p, at), replay.AppendPosition(nil, p, at))
	}
}

// Answered implements table.Host.
func (g *game) Answered(delay time.Duration) { g.arena.metrics.answered.Observe(delay.Seconds()) }

// Stopped implements table.Host.
func (g *game) Stopped(_ *table.Table, spentMS uint32) {
	if !g.broken {
		if err := g.journal.write(&entry{SpentMS: &spentMS, At: time.Now()}); err != nil {
			slog.Error("journal not written", "game", g.opening.GameID, "error", err)
		}
	}
	if err := g.journal.sync(); err != nil {
		slog.Error("journal not on disk", "game", g.opening.GameID, "error", err)
	}
}

// Finished implements table.Host: it stores the result and then lets everybody go.
func (g *game) Finished(t *table.Table) {
	a, ref := g.arena, t.Referee()
	o := g.outcome(ref, replay.ReportsJSON(g.opening.GameID, g.reports))
	a.later(func(ctx context.Context) {
		started := time.Now()
		var seats []settled
		err := retry(ctx, "result of game "+itoa(g.opening.GameID), func(ctx context.Context) (err error) {
			a.mu.Lock()
			quick := a.quick.At(o.finishedAt)
			a.mu.Unlock()
			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()
			seats, err = a.store.finish(ctx, o, quick)
			return err
		})
		if err != nil {
			return // stopping; the journal still has the game
		}
		a.metrics.finishing.Observe(time.Since(started).Seconds())
		a.metrics.finished.WithLabelValues(g.opening.Ladder, g.opening.Mode).Inc()
		g.journal.remove()
		a.feed.Finish(g.opening.GameID)
		// A bot that connects right now either is handed the game before its last message, or never hears
		// of it.
		for _, b := range a.sitters(g) {
			b.serial.Lock()
			defer b.serial.Unlock()
		}
		a.dismiss(g, o, seats)
		t.Close(gameEnd(o, seats, ref.Eliminations(), a.config.PublicURL, a.config.DataURL))
	})
}

// sitters lists the bots of a game once each, in the order in which their serial locks are taken.
func (a *Arena) sitters(g *game) []*bot {
	ids := make([]int64, len(g.opening.Seats))
	for i, s := range g.opening.Seats {
		ids[i] = s.Bot
	}
	slices.Sort(ids)
	a.mu.Lock()
	defer a.mu.Unlock()
	var all []*bot
	for _, id := range slices.Compact(ids) {
		all = append(all, a.bots[id])
	}
	return all
}

// dismiss frees the bots of a stored game and remembers what it changed about them.
func (a *Arena) dismiss(g *game, o *outcome, seats []settled) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.games, g.opening.GameID)
	for _, p := range g.penalties { // stored with the game
		a.bots[p.Bot].saved(p.Penalty)
	}
	for i, s := range g.opening.Seats {
		b := a.bots[s.Bot]
		delete(b.games, g.opening.GameID)
		if o.seats[i].order == 0 {
			b.busy--
		}
		if seats[i].After != nil && !b.anchor {
			b.rating.Mu = *seats[i].After
		}
		if g.opening.Mode == practice && !s.House {
			a.rehearsed[s.Owner] = append(a.rehearsed[s.Owner], o.finishedAt)
		}
		switch {
		case s.House:
		case g.opening.Mode == ranked && o.seats[i].order == 0:
			b.record.Note(false)
		case g.opening.Mode == practice && o.seats[i].order == 0 && o.seats[i].refused == 0 && b.unproven && (b.queueAfter == nil || b.queueAfter.Before(o.finishedAt)):
			b.record.Validated()
			a.later(func(ctx context.Context) { a.refresh(ctx, s.Bot) })
		}
		if b.outdated {
			a.later(func(ctx context.Context) {
				if err := a.catchUp(ctx); err != nil {
					slog.Warn("histories not read again", "error", err)
				}
			})
		}
	}
}

// outcome gathers what the database gets to know about the finished game.
func (g *game) outcome(ref *engine.Referee, reports []byte) *outcome {
	record := ref.Record()
	o := &outcome{
		opening: g.opening, finishedAt: g.changed.UTC().Truncate(time.Microsecond), record: objects.Compress(record.AppendJSON(nil, nil)),
		result: ref.Result(), decisions: ref.Decisions(), turns: ref.Turns(), seats: make([]seatOutcome, len(g.opening.Seats)), penalties: g.penalties,
	}
	if reports != nil {
		o.reports = objects.Compress(reports)
	}
	for _, r := range g.reports {
		o.seats[r.Seat].reports++
	}
	for _, d := range record.Decisions {
		o.seats[d.Seat].usedMS += int64(d.ElapsedMS)
	}
	for i := range o.seats {
		o.seats[i].refused = g.refused[i]
	}
	for order, e := range record.Eliminations {
		s := &o.seats[e.Seat]
		reason, decision, at := e.Reason.String(), e.Decision, g.dropped[e.Seat]
		s.order, s.reason, s.decision, s.at = order+1, &reason, &decision, &at
		s.usedMS += int64(e.ElapsedMS)
	}
	return o
}
