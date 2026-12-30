package house

import (
	"context"
	"crypto/hmac"
	cryptorand "crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/botclient"
	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

// Token is the connection token of a policy's bot on a ladder. It follows from one key, so that
// neither side has to be told a list.
func Token(key []byte, policy, ladder string) string {
	mac := hmac.New(sha256.New, key)
	fmt.Fprintf(mac, "house bot\x00%s\x00%s", policy, ladder)
	return "ggb_" + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// Run plays the staircase of every ladder at an arena until ctx ends. At most workers moves are
// thought about at once; a policy looks at a fixed number of positions, so it plays the same however
// long it has to wait.
func Run(ctx context.Context, url string, key []byte, workers int) {
	turn := make(chan struct{}, workers)
	var all sync.WaitGroup
	for seats := 2; seats <= engine.MaxSeats; seats++ {
		ladder := fmt.Sprintf("%dp", seats)
		for _, s := range Staircase(seats) {
			players := sync.Pool{New: func() any { return NewPlayer(s.Policy, seeded()) }}
			config := botclient.Config{
				URL: url, Token: Token(key, s.ID, ladder), Agent: "facetline-house", AtOnce: s.AtOnce,
				Decide: func(ctx context.Context, p *wire.Position) engine.Move {
					turn <- struct{}{}
					defer func() { <-turn }()
					player := players.Get().(*Player)
					defer players.Put(player)
					return player.Choose(&p.Observation, p.Legal)
				},
			}
			all.Go(func() {
				for ctx.Err() == nil {
					err := botclient.Run(ctx, config)
					if ctx.Err() != nil {
						return
					}
					// The arena may not have been set up yet, or not with this key.
					slog.Error("house bot turned away", "bot", s.Name, "error", err)
					select {
					case <-ctx.Done():
					case <-time.After(30 * time.Second):
					}
				}
			})
		}
	}
	all.Wait()
}

func seeded() *rand.Rand {
	var seed [32]byte
	cryptorand.Read(seed[:])
	return rand.New(rand.NewChaCha8(seed))
}
