// Command load fills an arena with bots and spectators and measures what they get, for the budgets of
// PRD.md. It registers its bots straight in the database and lifts the limits per address, so it is
// for a server of one's own.
//
//	go run ./server/cmd/load -database postgres://owner@localhost/facetline -bots 400 -streams 1000
package main

import (
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/botclient"
	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

func main() {
	database := flag.String("database", "", "the owner's address of the arena's database")
	play := flag.String("play", "ws://localhost:7000/v1/bot", "the bot endpoint")
	api := flag.String("api", "http://localhost:8080", "the API")
	metrics := flag.String("metrics", "arena=http://localhost:9101/metrics,web=http://localhost:9103/metrics,jobs=http://localhost:9102/metrics", "processes to watch")
	bots := flag.Int("bots", 400, "bots, spread over the ladders")
	streams := flag.Int("streams", 1000, "spectators' streams, spread over the live games")
	think := flag.Duration("think", 2*time.Second, "mean time a bot takes for a move")
	warm := flag.Duration("warm", 40*time.Second, "time before measuring")
	length := flag.Duration("for", time.Minute, "time to measure")
	flag.Parse()
	slog.SetLogLoggerLevel(slog.LevelError)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, *database, *play, *api, *metrics, *bots, *streams, *think, *warm, *length); err != nil {
		fmt.Fprintln(os.Stderr, "load:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, database, play, api, metrics string, bots, streams int, think, warm, length time.Duration) error {
	tokens, err := register(ctx, database, bots)
	if err != nil {
		return err
	}
	var measuring atomic.Bool
	var moves atomic.Int64
	var acks, delays samples
	playing, stop := context.WithCancel(ctx)
	defer stop()
	for i, token := range tokens {
		go botclient.Run(playing, botclient.Config{
			URL: play, Token: token, Agent: "facetline-load",
			Decide: func(ctx context.Context, p *wire.Position) engine.Move {
				moves.Add(1)
				select {
				case <-ctx.Done():
				case <-time.After(time.Duration(min(rand.ExpFloat64(), 5) * float64(think))):
				}
				return p.Legal[rand.IntN(len(p.Legal))]
			},
			Acked: func(took time.Duration) {
				if measuring.Load() {
					acks.add(took)
				}
			},
		})
		if i%50 == 49 {
			time.Sleep(200 * time.Millisecond)
		}
	}
	var board atomic.Pointer[[]int64]
	board.Store(&[]int64{})
	go func() {
		for playing.Err() == nil {
			if games, err := live(playing, api); err == nil && len(games) > 0 {
				board.Store(&games)
			}
			time.Sleep(2 * time.Second)
		}
	}()
	watching := &http.Client{Transport: &http.Transport{MaxConnsPerHost: 0, DisableCompression: true}}
	var open, events atomic.Int64
	for i := range streams {
		go func() {
			time.Sleep(time.Duration(i) * warm / time.Duration(streams) / 2)
			for playing.Err() == nil {
				games := *board.Load()
				if len(games) == 0 {
					time.Sleep(time.Second)
					continue
				}
				open.Add(1)
				follow(playing, watching, fmt.Sprintf("%s/v1/games/%d/live", api, games[rand.IntN(len(games))]), func(at time.Time) {
					events.Add(1)
					if measuring.Load() {
						delays.add(time.Since(at))
					}
				})
				open.Add(-1)
			}
		}()
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(warm):
	}
	before := readings(metrics)
	firstMoves, firstEvents := moves.Load(), events.Load()
	measuring.Store(true)
	select {
	case <-ctx.Done():
	case <-time.After(length):
	}
	measuring.Store(false)
	after := readings(metrics)
	seconds := length.Seconds()
	fmt.Printf("%d bots, %.0f games in progress, %d streams\n", bots, after["arena"]["facetline_games"], open.Load())
	fmt.Printf("%.1f moves/s, %.0f events/s to spectators\n", float64(moves.Load()-firstMoves)/seconds, float64(events.Load()-firstEvents)/seconds)
	fmt.Printf("move to acknowledgement, as the bot sees it: %s\n", acks.String())
	fmt.Printf("event to spectator:                          %s\n", delays.String())
	var buckets []string
	count := after["arena"]["facetline_answer_seconds_count"] - before["arena"]["facetline_answer_seconds_count"]
	for _, limit := range []string{"0.0005", "0.001", "0.005", "0.02"} {
		name := `facetline_answer_seconds_bucket{le="` + limit + `"}`
		buckets = append(buckets, fmt.Sprintf("%.2f%% within %s s", 100*(after["arena"][name]-before["arena"][name])/count, limit))
	}
	fmt.Printf("move read to next request written:           %s\n", strings.Join(buckets, ", "))
	if n := after["arena"]["facetline_finish_seconds_count"] - before["arena"]["facetline_finish_seconds_count"]; n > 0 {
		fmt.Printf("results stored:                              %.0f, %.1f ms on average\n", n, 1000*(after["arena"]["facetline_finish_seconds_sum"]-before["arena"]["facetline_finish_seconds_sum"])/n)
	}
	for name := range after {
		cpu := after[name]["process_cpu_seconds_total"] - before[name]["process_cpu_seconds_total"]
		fmt.Printf("%-6s %.1f%% of a core, %.0f MB resident\n", name, 100*cpu/seconds, after[name]["process_resident_memory_bytes"]/(1<<20))
	}
	return nil
}

// register makes bots that may play ranked games at once.
func register(ctx context.Context, database string, bots int) (tokens []string, err error) {
	db, err := pgx.Connect(ctx, database)
	if err != nil {
		return nil, err
	}
	defer db.Close(ctx)
	batch := &pgx.Batch{}
	for _, key := range []string{"connections_per_ip", "streams_per_ip", "ranked_per_day", "games_max", "match_pair_cap_per_day"} {
		batch.Queue(`INSERT INTO settings_changes (key, value, announced_at, effective_at) VALUES ($1, '100000', now() - interval '1 second', now() - interval '1 second')`, key)
	}
	batch.Queue(`INSERT INTO arena_commands (kind) VALUES ('reload_settings')`)
	for i := range bots {
		name, ladder := fmt.Sprintf("load-%d", i), []string{"2p", "3p", "4p"}[i%3]
		token := "ggb_load_" + name
		hash := sha256.Sum256([]byte(token))
		batch.Queue(`
			INSERT INTO accounts (github_id, github_id_hmac, login, login_key, github_created_at)
			VALUES ($1, $2, $3, $3, now() - interval '1 year') ON CONFLICT DO NOTHING`, 1<<40+int64(i), hash[:], name)
		batch.Queue(`
			INSERT INTO bots (account_id, ladder_id, name, name_key, token_hash, status, validated_at)
			SELECT id, $2, $1, $1, $3, 'active', now() FROM accounts WHERE login = $1 ON CONFLICT DO NOTHING`, name, ladder, hash[:])
		tokens = append(tokens, token)
	}
	return tokens, db.SendBatch(ctx, batch).Close()
}

func live(ctx context.Context, api string) (ids []int64, err error) {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, api+"/v1/arena?status=live&limit=99", nil)
	if err != nil {
		return nil, err
	}
	r.Header.Set("CF-Connecting-IP", fmt.Sprintf("10.%d.%d.%d", rand.IntN(250), rand.IntN(250), rand.IntN(250)))
	answer, err := http.DefaultClient.Do(r)
	if err != nil {
		return nil, err
	}
	defer answer.Body.Close()
	var page struct{ Tiles []struct{ ID int64 } }
	err = json.NewDecoder(answer.Body).Decode(&page)
	for _, t := range page.Tiles {
		ids = append(ids, t.ID)
	}
	return ids, err
}

// follow reads a stream to its end and tells when each step was made.
func follow(ctx context.Context, client *http.Client, url string, step func(at time.Time)) {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return
	}
	r.Header.Set("Accept-Encoding", "gzip")
	r.Header.Set("CF-Connecting-IP", fmt.Sprintf("10.%d.%d.%d", rand.IntN(250), rand.IntN(250), rand.IntN(250)))
	answer, err := client.Do(r)
	if err != nil {
		return
	}
	defer answer.Body.Close()
	if answer.StatusCode != http.StatusOK {
		time.Sleep(time.Second)
		return
	}
	text, err := gzip.NewReader(answer.Body)
	if err != nil {
		return
	}
	name := ""
	for lines := bufio.NewReader(text); ; {
		line, err := lines.ReadString('\n')
		if err != nil {
			return
		}
		if value, ok := strings.CutPrefix(line, "event: "); ok {
			name = strings.TrimSpace(value)
		}
		if text, ok := strings.CutPrefix(line, "data: "); ok && name == "step" {
			if _, rest, ok := strings.Cut(text, `"as_of":"`); ok {
				if at, err := time.Parse(time.RFC3339Nano, rest[:strings.IndexByte(rest, '"')]); err == nil {
					step(at)
				}
			}
		}
	}
}

type samples struct {
	mu   sync.Mutex
	kept []time.Duration
}

func (s *samples) add(d time.Duration) {
	s.mu.Lock()
	s.kept = append(s.kept, d)
	s.mu.Unlock()
}

func (s *samples) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.kept) == 0 {
		return "none"
	}
	slices.Sort(s.kept)
	at := func(q float64) time.Duration {
		return s.kept[int(q*float64(len(s.kept)-1))].Round(10 * time.Microsecond)
	}
	return fmt.Sprintf("p50 %v, p95 %v, p99 %v, max %v (n=%d)", at(0.5), at(0.95), at(0.99), at(1), len(s.kept))
}

// readings reads the plain values of every process's metrics.
func readings(sources string) map[string]map[string]float64 {
	all := map[string]map[string]float64{}
	for _, source := range strings.Split(sources, ",") {
		name, url, _ := strings.Cut(source, "=")
		answer, err := http.Get(url)
		if err != nil {
			continue
		}
		values := map[string]float64{}
		for lines := bufio.NewScanner(answer.Body); lines.Scan(); {
			if key, value, ok := strings.Cut(lines.Text(), "} "); ok {
				values[key+"}"], _ = strconv.ParseFloat(value, 64)
			} else if key, value, ok := strings.Cut(lines.Text(), " "); ok {
				values[key], _ = strconv.ParseFloat(value, 64)
			}
		}
		answer.Body.Close()
		all[name] = values
	}
	return all
}
