package main

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/replay"
	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

func runVectors(_ context.Context, args []string) error {
	f := flag.NewFlagSet("vectors", flag.ContinueOnError)
	seats := f.Int("seats", 2, "number of seats: 2, 3 or 4")
	games := f.Int("games", 3, "games to play")
	seed := f.Uint64("seed", 1, "the same seed gives the same vectors")
	if err := parse(f, args); err != nil {
		return err
	}
	if *seats < 2 || *seats > engine.MaxSeats {
		return errors.New("there are games for 2, 3 and 4 seats")
	}
	return wire.WriteVectors(os.Stdout, *seats, *games, *seed)
}

func runCatalog(_ context.Context, args []string) error {
	if err := parse(flag.NewFlagSet("catalog", flag.ContinueOnError), args); err != nil {
		return err
	}
	_, err := os.Stdout.Write(engine.CatalogJSON())
	return err
}

func runReplay(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("replay", flag.ContinueOnError)
	bundle := f.Bool("bundle", false, "write the replay bundle to standard output")
	seat := f.Int("seat", -1, "write what the seat was told, a message per line; the first seat is 0")
	f.Usage = func() {
		fmt.Fprint(os.Stderr, `Usage: facetline replay [-bundle | -seat n] <file, URL, or - for standard input>

Checks a record and prints its result. With -seat a bot can go through a game again as if it were
played: FACETLINE_LINES=1 python bot.py < messages.jsonl prints the moves it would make now.

`)
		f.PrintDefaults()
	}
	if err := parse(f, args); err != nil {
		return err
	}
	if f.NArg() != 1 {
		f.Usage()
		return flag.ErrHelp
	}
	text, err := fetch(ctx, f.Arg(0))
	if err != nil {
		return err
	}
	record, err := engine.ParseRecord(text)
	if err != nil {
		return err
	}
	var facts struct {
		Arena struct {
			replay.Facts
			StartedAt time.Time `json:"started_at"`
		} `json:"arena"`
	}
	if err := json.Unmarshal(text, &facts); err != nil {
		return err
	}
	if *seat >= 0 {
		if rules, ok := engine.LookupRuleset(record.Ruleset); ok && *seat >= rules.Seats {
			return fmt.Errorf("the game had no seat %d", *seat)
		}
		messages, err := replay.Messages(record, facts.Arena.Facts, uint8(*seat))
		if err == nil {
			_, err = os.Stdout.Write(messages)
		}
		return err
	}
	ref, steps, err := replay.Bundle(record, facts.Arena.GameID, facts.Arena.StartedAt, nil)
	if err != nil {
		return err
	}
	if *bundle {
		_, err := os.Stdout.Write(steps)
		return err
	}
	result := ref.Result()
	fmt.Printf("%s: %d decisions, %d turns, ended by %s\n", record.Ruleset, ref.Decisions(), ref.Turns(), result.Termination)
	for seat, place := range result.Placements {
		fmt.Printf("seat %d: place %d, %d points, %d cards\n", seat, place, result.Prestige[seat], result.Purchased[seat])
	}
	for _, e := range ref.Eliminations() {
		fmt.Printf("seat %d left at decision %d: %s\n", e.Seat, e.Decision, e.Reason)
	}
	return nil
}

// fetch reads a file, a URL or standard input, compressed or not.
func fetch(ctx context.Context, from string) ([]byte, error) {
	var source io.Reader = os.Stdin
	switch {
	case strings.HasPrefix(from, "https://"), strings.HasPrefix(from, "http://"):
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, from, nil)
		if err != nil {
			return nil, err
		}
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			return nil, err
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return nil, errors.New(response.Status)
		}
		source = response.Body
	case from != "-":
		file, err := os.Open(from)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		source = file
	}
	const limit = 64 << 20
	text, err := io.ReadAll(io.LimitReader(source, limit))
	if err != nil || len(text) < 2 || text[0] != 0x1f || text[1] != 0x8b {
		return text, err
	}
	z, err := gzip.NewReader(strings.NewReader(string(text)))
	if err != nil {
		return nil, err
	}
	return io.ReadAll(io.LimitReader(z, limit))
}
