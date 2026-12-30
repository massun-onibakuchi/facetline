package engine

import (
	"bufio"
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// oracleView is an observation as tools/oracle_games.py prints it: the protocol's form, except that
// the oracle counts purchased cards where the protocol lists them with the nobles.
type oracleView struct {
	Viewer     *uint8        `json:"viewer"`
	Turn       uint16        `json:"turn"`
	TurnCap    uint16        `json:"turn_cap"`
	ToMove     *uint8        `json:"to_move"`
	Pending    *string       `json:"pending"`
	FinalRound bool          `json:"final_round"`
	Bank       [Colors]int   `json:"bank"`
	Nobles     []int         `json:"nobles"`
	Market     [Slots]*uint8 `json:"market"`
	Decks      [Tiers]int    `json:"decks"`
	Players    []struct {
		Tokens    [Colors]int `json:"tokens"`
		Bonuses   [Gems]int   `json:"bonuses"`
		Prestige  int         `json:"prestige"`
		Purchased int         `json:"purchased"`
		Reserved  []struct {
			Tier uint8  `json:"tier"`
			Card *uint8 `json:"card"`
		} `json:"reserved"`
	} `json:"players"`
}

func viewOf(o *Observation) oracleView {
	var v oracleView
	if err := json.Unmarshal(o.AppendJSON(nil), &v); err != nil {
		panic(err)
	}
	for i := range v.Players {
		v.Players[i].Purchased = o.Players[i].Purchased()
	}
	return v
}

func text(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// TestOracle replays games played by splendor-game, the independent C++ engine. `mise run
// check:engine` writes them to the file the environment names.
func TestOracle(t *testing.T) {
	path := os.Getenv("FACETLINE_ORACLE_GAMES")
	if path == "" {
		t.Skip("FACETLINE_ORACLE_GAMES is not set; run `mise run check:engine`")
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	lines := bufio.NewScanner(file)
	lines.Buffer(nil, 64<<20)
	games, decisions, moves, targets, cleanups := 0, 0, 0, 0, 0
	for lines.Scan() {
		var game struct {
			Seats     int   `json:"seats"`
			Seed      int   `json:"seed"`
			Setup     Setup `json:"setup"`
			Decisions []struct {
				Seat        uint8      `json:"seat"`
				Observation oracleView `json:"observation"`
				Legal       []Move     `json:"legal"`
				Move        Move       `json:"move"`
			} `json:"decisions"`
			Final   oracleView `json:"final"`
			Target  bool       `json:"target"`
			Winners []int      `json:"winners"`
		}
		if err := json.Unmarshal(lines.Bytes(), &game); err != nil {
			t.Fatal(err)
		}
		s, err := NewState(RulesetFor(game.Seats), game.Setup)
		if err != nil {
			t.Fatal(err)
		}
		for i, d := range game.Decisions {
			var own Observation
			s.Observe(d.Seat, &own)
			if got, want := text(viewOf(&own)), text(d.Observation); got != want {
				t.Fatalf("%d seats, seed %d, decision %d: observation\n%s\noracle\n%s", game.Seats, game.Seed, i, got, want)
			}
			legal := s.Legal(nil)
			slices.SortFunc(d.Legal, func(a, b Move) int { return slices.Compare(a.AppendBinary(nil), b.AppendBinary(nil)) })
			if !slices.Equal(legal, d.Legal) {
				t.Fatalf("%d seats, seed %d, decision %d: legal\n%s\noracle\n%s", game.Seats, game.Seed, i, text(legal), text(d.Legal))
			}
			if s.Pending == PhaseCleanup {
				cleanups++
			}
			decisions++
			moves += len(legal)
			s.Apply(d.Move)
			for legal := s.Legal(nil); len(legal) == 1; legal = s.Legal(nil) {
				s.Apply(legal[0])
			}
		}
		// The oracle leaves the market slot that the last move of a game emptied unfilled.
		var public Observation
		s.Observe(None, &public)
		got := viewOf(&public)
		for slot, card := range game.Final.Market {
			if card == nil && got.Market[slot] != nil {
				got.Decks[slot/Columns]++
				got.Market[slot] = nil
			}
		}
		if got, want := text(got), text(game.Final); got != want {
			t.Fatalf("%d seats, seed %d: final position\n%s\noracle\n%s", game.Seats, game.Seed, got, want)
		}
		if target := s.FinalRound && int(s.Turn)%game.Seats == 0; target != game.Target {
			t.Fatalf("%d seats, seed %d: target finish %v, oracle %v", game.Seats, game.Seed, target, game.Target)
		}
		if game.Target {
			targets++
			r := &Referee{rules: RulesetFor(game.Seats), state: s}
			r.finish(TargetScore)
			var first []int
			for seat, place := range r.result.Placements {
				if place == 1 {
					first = append(first, seat)
				}
			}
			if !slices.Equal(first, game.Winners) {
				t.Fatalf("%d seats, seed %d: winners %v, oracle %v", game.Seats, game.Seed, first, game.Winners)
			}
		}
		games++
	}
	if err := lines.Err(); err != nil || games == 0 {
		t.Fatalf("%d games read: %v", games, err)
	}
	t.Logf("%d games (%d to the target), %d decisions (%d cleanups), %d legal moves agree", games, targets, decisions, cleanups, moves)
}
