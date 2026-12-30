package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/house"
	"github.com/massun-onibakuchi/facetline/server/internal/local"
	"github.com/massun-onibakuchi/facetline/server/internal/replay"
	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

const localUsage = `Usage: facetline local [flags]

Plays a series of games between bots, with the arena's rules, clocks and protocol. A round of as
many games as there are seats uses the same cards, with every player in every seat.

  facetline local -bot 'mine=python bot.py' -policy greedy-v1 -games 200
  facetline local -bot 'new=./bot' -bot 'old="./my bots/old" --depth 4' -at-once 8
  facetline local -remote mine -policy uniform-v1       then connect with the token "mine"

Flags:
`

func runLocal(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("local", flag.ContinueOnError)
	config := local.Config{}
	f.IntVar(&config.Seats, "seats", 2, "number of seats: 2, 3 or 4")
	f.IntVar(&config.Games, "games", 20, "games to play")
	f.IntVar(&config.AtOnce, "at-once", 1, "games to play at once; a bot has to ask for that many")
	f.Uint64Var(&config.Seed, "seed", 1, "the same seed deals the same cards")
	control := f.String("time", "120+3", "seconds per seat, and seconds added per turn")
	listen := f.String("listen", "127.0.0.1:7000", "address for players given by -remote")
	out := f.String("out", "", "directory to write the records and replay bundles to")
	add := func(p local.Player) error {
		for _, q := range config.Players {
			if q.Name == p.Name {
				return fmt.Errorf("two players are called %q", p.Name)
			}
		}
		config.Players = append(config.Players, p)
		return nil
	}
	f.Func("bot", "a player: `name=command` runs a program that reads and writes lines", func(value string) error {
		name, command, ok := strings.Cut(value, "=")
		parts, err := words(command)
		if err != nil {
			return err
		}
		if !ok || len(parts) == 0 {
			return errors.New("want name=command")
		}
		return add(local.Player{Name: name, Command: parts})
	})
	f.Func("remote", "a player that connects by itself, with its `name` as the token", func(name string) error {
		return add(local.Player{Name: name})
	})
	f.Func("policy", "a player of our own, by the `id` of its policy", func(id string) error {
		for _, s := range house.Staircase(2) {
			if s.ID == id {
				return add(local.Player{Name: id, Policy: &s.Policy})
			}
		}
		return errors.New("there is no such policy")
	})
	f.Usage = func() {
		fmt.Fprint(os.Stderr, localUsage)
		f.PrintDefaults()
		fmt.Fprintln(os.Stderr, "\nPolicies, weakest first:")
		for _, s := range house.Staircase(2) {
			fmt.Fprintf(os.Stderr, "  %-18s %s\n", s.ID, s.About)
		}
	}
	if err := parse(f, args); err != nil {
		return err
	}
	initial, increment, ok := strings.Cut(*control, "+")
	first, err1 := strconv.ParseFloat(initial, 64)
	then, err2 := strconv.ParseFloat(increment, 64)
	if !ok || err1 != nil || err2 != nil || first <= 0 || then < 0 || first > 1e6 || then > 1e6 {
		return fmt.Errorf("time %q: want seconds+seconds", *control)
	}
	config.Control = engine.TimeControl{InitialMS: uint32(first * 1000), IncrementMS: uint32(then * 1000)}
	config.AtOnce = max(1, config.AtOnce)

	table := newScores(config)
	var failed error
	config.Finished = func(g *local.Game) {
		table.add(g)
		if *out != "" && failed == nil {
			failed = save(*out, g)
		}
	}
	hall, err := local.New(ctx, config)
	if err != nil {
		return err
	}
	for _, p := range config.Players {
		if p.Command == nil && p.Policy == nil {
			l, err := net.Listen("tcp", *listen)
			if err != nil {
				return err
			}
			defer l.Close()
			go http.Serve(l, hall.Handler())
			fmt.Fprintf(os.Stderr, "waiting at ws://%s%s\n", l.Addr(), wire.Path)
			break
		}
	}
	err = hall.Run()
	table.print()
	return errors.Join(err, failed)
}

// words splits a command at its spaces, except those within quotes. A backslash is a letter like any
// other: Windows has them in its paths.
func words(command string) (all []string, err error) {
	var word strings.Builder
	var quote rune
	inside := false
	for _, r := range command {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote == 0 && (r == '"' || r == '\''):
			quote, inside = r, true
		case quote == 0 && unicode.IsSpace(r):
			if inside {
				all = append(all, word.String())
				word.Reset()
			}
			inside = false
		default:
			word.WriteRune(r)
			inside = true
		}
	}
	if quote != 0 {
		return nil, fmt.Errorf("the command %q has a quote that does not end", command)
	}
	if inside {
		all = append(all, word.String())
	}
	return all, nil
}

func save(dir string, g *local.Game) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	record := g.Referee.Record()
	facts := fmt.Appendf(nil, `{"game_id":%d,"mode":"practice","started_at":%q,"seats":[`, g.Number, g.StartedAt.UTC().Format(time.RFC3339Nano))
	for i, player := range g.Players {
		if i > 0 {
			facts = append(facts, ',')
		}
		facts = fmt.Appendf(facts, `{"bot":%d}`, player+1)
	}
	facts = append(facts, "]}"...)
	name := filepath.Join(dir, fmt.Sprintf("%06d", g.Number))
	if err := os.WriteFile(name+".record.json", record.AppendJSON(nil, facts), 0o644); err != nil {
		return err
	}
	_, bundle, err := replay.Bundle(record, g.Number, g.StartedAt, nil)
	if err != nil {
		return err
	}
	return os.WriteFile(name+".replay.json", bundle, 0o644)
}

// scores adds up a series.
type scores struct {
	config local.Config
	rows   []score
	games  int
}

type score struct {
	games, eliminated, refused int
	wins                       float64 // shared first places count in part
	places                     int
	used                       time.Duration
	decisions                  int
	longest                    time.Duration
}

func newScores(c local.Config) *scores {
	return &scores{config: c, rows: make([]score, len(c.Players))}
}

func (s *scores) add(g *local.Game) {
	result := g.Referee.Result()
	winners := 0
	for _, place := range result.Placements {
		if place == 1 {
			winners++
		}
	}
	for seat, i := range g.Players {
		row := &s.rows[i]
		row.games++
		row.places += int(result.Placements[seat])
		row.refused += g.Refused[seat]
		if result.Placements[seat] == 1 {
			row.wins += 1 / float64(winners)
		}
	}
	for _, e := range g.Referee.Eliminations() {
		s.rows[g.Players[e.Seat]].eliminated++
	}
	for _, d := range g.Referee.Record().Decisions {
		row, used := &s.rows[g.Players[d.Seat]], time.Duration(d.ElapsedMS)*time.Millisecond
		row.decisions++
		row.used += used
		row.longest = max(row.longest, used)
	}
	if s.games++; s.games%100 == 0 || s.games == s.config.Games {
		fmt.Fprintf(os.Stderr, "%d of %d games\n", s.games, s.config.Games)
	}
}

func (s *scores) print() {
	if s.games == 0 {
		return
	}
	width := len("player")
	for _, p := range s.config.Players {
		width = max(width, len(p.Name))
	}
	fmt.Printf("%-*s  games  first           place  points          out  refused  ms/move  longest\n", width, "player")
	n := float64(s.config.Seats)
	for i, p := range s.config.Players {
		row := s.rows[i]
		if row.games == 0 {
			continue
		}
		share := row.wins / float64(row.games)
		low, high := wilson(share, float64(row.games))
		// The rating difference to a field of equals that gives this share of first places.
		points := func(p float64) float64 { return 400 * math.Log10(p*(n-1)/(1-p)) }
		fmt.Printf("%-*s  %5d  %5.1f%% ±%4.1f  %6.2f  %+5.0f (%+.0f..%+.0f)  %3d  %7d  %7.1f  %5.1f s\n", width, p.Name, row.games,
			100*share, 50*(high-low), float64(row.places)/float64(row.games), points(clamp(share, row.games)), points(low), points(high),
			row.eliminated, row.refused, float64(row.used.Milliseconds())/float64(max(1, row.decisions)), row.longest.Seconds())
	}
}

func clamp(p float64, games int) float64 {
	edge := 0.5 / float64(games)
	return min(max(p, edge), 1-edge)
}

// wilson is the 95% interval of a proportion.
func wilson(p, n float64) (low, high float64) {
	const z = 1.96
	center := (p + z*z/(2*n)) / (1 + z*z/n)
	half := z / (1 + z*z/n) * math.Sqrt(p*(1-p)/n+z*z/(4*n*n))
	return max(1e-9, center-half), min(1-1e-9, center+half)
}
