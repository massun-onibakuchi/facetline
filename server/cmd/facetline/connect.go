package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/coder/websocket"

	"github.com/massun-onibakuchi/facetline/server/internal/link"
	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

const connectUsage = `Usage: facetline connect [flags] -- <program> [arguments]

Connects a program to the arena. The program gets every message of the protocol as one line on its
standard input and answers with one line per message; it asks for games itself with "ready". This
command keeps the connection up, answers pings, and starts the program again if it ends. The bot's
token is taken from FACETLINE_TOKEN.

Flags:
`

func runConnect(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("connect", flag.ContinueOnError)
	url := f.String("url", "wss://play.facetline.example"+wire.Path, "the arena")
	f.Usage = func() {
		fmt.Fprint(os.Stderr, connectUsage)
		f.PrintDefaults()
	}
	if err := parse(f, args); err != nil {
		return err
	}
	if f.NArg() == 0 {
		f.Usage()
		return flag.ErrHelp
	}
	env, err := required("FACETLINE_TOKEN")
	if err != nil {
		return err
	}
	for wait := time.Second; ; wait = min(2*wait, 30*time.Second) {
		started := time.Now()
		err := bridge(ctx, *url, env["FACETLINE_TOKEN"], f.Args())
		if ctx.Err() != nil || errors.Is(err, errTurnedAway) {
			return err
		}
		if time.Since(started) > time.Minute {
			wait = time.Second
		}
		pause := wait/2 + rand.N(wait)
		slog.Warn("starting over", "reason", err, "in", pause.Round(time.Millisecond))
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(pause):
		}
	}
}

var errTurnedAway = errors.New("the arena does not accept this bot")

// bridge carries lines between the arena and one run of the program, until either side ends. Both
// start over together: the arena then tells the program about its games from the start.
func bridge(ctx context.Context, url, token string, command []string) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	header := http.Header{"Authorization": {"Bearer " + token}, "User-Agent": {"facetline-connect/" + buildVersion()}}
	dial, stop := context.WithTimeout(ctx, 10*time.Second)
	ws, answer, err := websocket.Dial(dial, url, &websocket.DialOptions{HTTPHeader: header, CompressionMode: websocket.CompressionNoContextTakeover})
	stop()
	if err != nil {
		if answer != nil && answer.StatusCode == http.StatusUnauthorized {
			return fmt.Errorf("%w: unknown or revoked token", errTurnedAway)
		}
		return err
	}
	defer ws.CloseNow()
	ws.SetReadLimit(4 << 20)
	p, err := link.StartProcess(exec.CommandContext(ctx, command[0], command[1:]...))
	if err != nil {
		return fmt.Errorf("%w: %w", errTurnedAway, err)
	}
	ended := make(chan error, 1)
	go func() {
		err := p.Lines(func(line []byte, _ time.Time) {
			if line = bytes.TrimSpace(line); len(line) == 0 {
				return
			}
			if err := ws.Write(ctx, websocket.MessageText, line); err != nil {
				cancel()
			}
		})
		ended <- fmt.Errorf("%s ended: %w", strings.Join(command, " "), errors.Join(err, errors.New("it stopped")))
		cancel()
	}()
	for {
		kind, data, err := ws.Read(ctx)
		if err != nil {
			select {
			case failure := <-ended:
				return failure
			default:
			}
			cancel()
			<-ended
			switch code := websocket.CloseStatus(err); code {
			case wire.CloseReplaced:
				return fmt.Errorf("%w: another connection with the same token took over", errTurnedAway)
			case wire.CloseRevoked:
				return fmt.Errorf("%w: %w", errTurnedAway, err)
			}
			return err
		}
		if kind == websocket.MessageBinary {
			return fmt.Errorf(`%w: lines cannot carry the binary form; the program must not ask for "wire": "binary"`, errTurnedAway)
		}
		if data[0] != '[' {
			p.Send(wire.JSON, data, nil)
			continue
		}
		var messages []json.RawMessage
		if err := json.Unmarshal(data, &messages); err != nil {
			return err
		}
		for _, m := range messages {
			p.Send(wire.JSON, m, nil)
		}
	}
}
