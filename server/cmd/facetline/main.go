// Command facetline is the arena and everything around it: the processes of a server, the operators'
// commands, and the tools for people who write bots.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type command struct {
	name, about string
	run         func(ctx context.Context, args []string) error
}

var commands = []command{
	{"local", "play bots against each other on this machine, by the arena's rules and clocks", runLocal},
	{"connect", "let a program that reads and writes lines play at the arena", runConnect},
	{"replay", "check a record and show its result, or turn it into a replay bundle", runReplay},
	{"vectors", "write test vectors for implementations of the rules and the protocol", runVectors},
	{"catalog", "write the card catalog", runCatalog},
	{"", "", nil},
	{"arena", "server: seat bots and referee their games", runArena},
	{"web", "server: answer the API and stream live games", runWeb},
	{"jobs", "server: publish games, compute ratings and everything else that can wait", runJobs},
	{"housebots", "server: play the operators' own bots", runHousebots},
	{"admin", "server: migrate the database, create ladders and house bots, make keys, recover", runAdmin},
}

// version is set when a release is built.
var version = ""

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	name := ""
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	if name == "version" {
		fmt.Println(buildVersion())
		return
	}
	for _, c := range commands {
		if c.name == name && c.run != nil {
			err := c.run(ctx, os.Args[2:])
			switch {
			case errors.Is(err, flag.ErrHelp):
				os.Exit(2)
			case err != nil && !errors.Is(err, context.Canceled):
				fmt.Fprintf(os.Stderr, "facetline %s: %v\n", name, err)
				os.Exit(1)
			}
			return
		}
	}
	fmt.Fprintf(os.Stderr, "Usage: facetline <command> [flags]\n\n")
	for _, c := range commands {
		fmt.Fprintf(os.Stderr, "  %-10s %s\n", c.name, c.about)
	}
	os.Exit(2)
}

func buildVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		return info.Main.Version
	}
	return "unknown"
}

// serverFlags registers the endpoints shared by the database-backed processes.
// Only processes that send links to people or bots need the app's public URL.
func serverFlags(f *flag.FlagSet, publicURL *string) (metricsListen, dataURL *string) {
	if publicURL != nil {
		f.StringVar(publicURL, "public-url", "http://localhost:5173", "where the web app and the API are")
	}
	return f.String("metrics-listen", ":9100", "address of the metrics"),
		f.String("data-url", "http://localhost:7070/facetline-public", "where the published files are")
}

// parse reads a command's flags. Secrets are not flags: they come from the environment.
func parse(f *flag.FlagSet, args []string) error {
	f.SetOutput(os.Stderr)
	if err := f.Parse(args); err != nil {
		return flag.ErrHelp
	}
	return nil
}

// required reads variables that have to be set.
func required(names ...string) (map[string]string, error) {
	values := map[string]string{}
	var missing []string
	for _, name := range names {
		if values[name] = os.Getenv(name); values[name] == "" {
			missing = append(missing, name)
		}
	}
	if missing != nil {
		return nil, fmt.Errorf("the environment has no %s", strings.Join(missing, ", "))
	}
	return values, nil
}

// logJSON makes the log of a server process readable by machines.
func logJSON() { slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil))) }

func newRegistry() *prometheus.Registry {
	r := prometheus.NewRegistry()
	r.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	return r
}

func metricsHandler(r *prometheus.Registry) http.Handler {
	return promhttp.HandlerFor(r, promhttp.HandlerOpts{})
}

// serve listens at every address until ctx ends or one of them fails. Addresses that are empty are
// left out.
func serve(ctx context.Context, listeners map[string]http.Handler) error {
	failed := make(chan error, len(listeners))
	var servers []*http.Server
	for address, handler := range listeners {
		if address == "" {
			continue
		}
		s := &http.Server{Addr: address, Handler: handler, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 32 << 10}
		servers = append(servers, s)
		go func() { failed <- s.ListenAndServe() }()
	}
	var err error
	select {
	case <-ctx.Done():
	case err = <-failed:
	}
	closing, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, s := range servers {
		if s.Shutdown(closing) != nil {
			s.Close()
		}
	}
	return err
}
