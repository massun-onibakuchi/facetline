package main

import (
	"context"
	"flag"
	"net/http"
	"runtime"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/massun-onibakuchi/facetline/server/internal/arena"
	"github.com/massun-onibakuchi/facetline/server/internal/house"
)

func openPool(ctx context.Context, connections int32) (*pgxpool.Pool, error) {
	env, err := required("DATABASE_URL")
	if err != nil {
		return nil, err
	}
	config, err := pgxpool.ParseConfig(env["DATABASE_URL"])
	if err != nil {
		return nil, err
	}
	config.MaxConns = connections
	return pgxpool.NewWithConfig(ctx, config)
}

func runArena(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("arena", flag.ContinueOnError)
	listen := f.String("listen", ":7000", "address for bots, behind the TLS proxy")
	houseListen := f.String("house-listen", ":7002", "address for house bots, which the internet must not reach")
	liveListen := f.String("live-listen", ":7001", "address of the public events for the web processes")
	metricsListen := f.String("metrics-listen", ":9100", "address of the metrics")
	journal := f.String("journal", "journal", "directory of the games in progress")
	proxied := f.Bool("proxied", false, "the client's address is the last one in X-Forwarded-For")
	publicURL := f.String("public-url", "http://localhost:5173", "where the web app and the API are")
	dataURL := f.String("data-url", "http://localhost:7070/facetline-public", "where the published files are")
	if err := parse(f, args); err != nil {
		return err
	}
	logJSON()
	db, err := openPool(ctx, 16)
	if err != nil {
		return err
	}
	defer db.Close()
	registry := newRegistry()
	a, err := arena.New(ctx, arena.Config{DB: db, JournalDir: *journal, PublicURL: *publicURL, DataURL: *dataURL, Registry: registry})
	if err != nil {
		return err
	}
	serving, stop := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() {
		served <- serve(serving, map[string]http.Handler{
			*listen: a.Handler(arena.Entrance{Proxied: *proxied}), *houseListen: a.Handler(arena.Entrance{House: true}),
			*liveListen: a.Feed(), *metricsListen: metricsHandler(registry),
		})
	}()
	stopped := make(chan struct{})
	go func() { a.Run(); close(stopped) }()
	select {
	case err := <-served: // an address is taken: there is nothing to put down yet
		stop()
		return err
	case <-stopped:
	}
	stop()
	return <-served
}

func runHousebots(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("housebots", flag.ContinueOnError)
	url := f.String("url", "ws://localhost:7002/v1/bot", "the arena's address for house bots")
	workers := f.Int("workers", runtime.GOMAXPROCS(0), "moves to think about at once")
	if err := parse(f, args); err != nil {
		return err
	}
	logJSON()
	keys, err := secrets("HOUSEBOTS_KEY")
	if err != nil {
		return err
	}
	house.Run(ctx, *url, keys["HOUSEBOTS_KEY"], *workers)
	return nil
}
