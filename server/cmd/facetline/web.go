package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/massun-onibakuchi/facetline/server/internal/jobs"
	"github.com/massun-onibakuchi/facetline/server/internal/objects"
	"github.com/massun-onibakuchi/facetline/server/internal/web"
)

func runWeb(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("web", flag.ContinueOnError)
	listen := f.String("listen", ":8080", "address for requests, behind Cloudflare")
	metricsListen := f.String("metrics-listen", ":9100", "address of the metrics")
	proxied := f.Bool("proxied", false, "the client's address is in CF-Connecting-IP")
	feedURL := f.String("arena-live-url", "http://localhost:7001", "the arena's address for the public events")
	publicURL := f.String("public-url", "http://localhost:5173", "where the web app and the API are")
	dataURL := f.String("data-url", "http://localhost:7070/facetline-public", "where the published files are")
	region := f.String("region", "local", "where the arena runs, for people who host bots")
	open := f.Bool("no-edge-sign-in", false, "let staff in without a token of Cloudflare Access; for development")
	gitHubURL := f.String("github-url", "https://github.com", "where people sign in")
	gitHubAPIURL := f.String("github-api-url", "https://api.github.com", "the API that says who they are")
	if err := parse(f, args); err != nil {
		return err
	}
	logJSON()
	names := []string{"GITHUB_CLIENT_ID", "GITHUB_CLIENT_SECRET", "WEBHOOK_PUBLIC_KEY", "OBJECTS_PRIVATE_BUCKET"}
	if !*open {
		names = append(names, "ACCESS_TEAM_DOMAIN", "ACCESS_AUDIENCE")
	}
	env, err := required(names...)
	if err != nil {
		return err
	}
	keys, err := secrets("SESSION_KEY", "ACCOUNT_HMAC_KEY")
	if err != nil {
		return err
	}
	lock, err := curveKey(env["WEBHOOK_PUBLIC_KEY"])
	if err != nil {
		return fmt.Errorf("WEBHOOK_PUBLIC_KEY: %w", err)
	}
	private, err := bucket(env["OBJECTS_PRIVATE_BUCKET"])
	if err != nil {
		return err
	}
	var access *web.Access
	if !*open {
		access = &web.Access{Team: "https://" + env["ACCESS_TEAM_DOMAIN"], Audience: env["ACCESS_AUDIENCE"]}
	}
	db, err := openPool(ctx, 20)
	if err != nil {
		return err
	}
	defer db.Close()
	registry := newRegistry()
	s := web.New(web.Config{
		DB: db, FeedURL: *feedURL, PublicURL: *publicURL, DataURL: *dataURL, Region: *region, Build: buildVersion(),
		Private: private, Proxied: *proxied, SessionKey: keys["SESSION_KEY"], AccountKey: keys["ACCOUNT_HMAC_KEY"], WebhookLock: lock, Access: access,
		GitHub:   web.GitHub{ClientID: env["GITHUB_CLIENT_ID"], ClientSecret: env["GITHUB_CLIENT_SECRET"], SiteURL: *gitHubURL, APIURL: *gitHubAPIURL},
		Registry: registry,
	})
	go s.Run(ctx)
	return serve(ctx, map[string]http.Handler{*listen: s, *metricsListen: metricsHandler(registry)})
}

func runJobs(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("jobs", flag.ContinueOnError)
	metricsListen := f.String("metrics-listen", ":9100", "address of the metrics")
	dataURL := f.String("data-url", "http://localhost:7070/facetline-public", "where the published files are")
	workers := f.Int("workers", 2, "cores that rating runs may use")
	if err := parse(f, args); err != nil {
		return err
	}
	logJSON()
	env, err := required("WEBHOOK_PRIVATE_KEY", "OBJECTS_PUBLIC_BUCKET", "OBJECTS_PRIVATE_BUCKET")
	if err != nil {
		return err
	}
	key, err := curveKey(env["WEBHOOK_PRIVATE_KEY"])
	if err != nil {
		return fmt.Errorf("WEBHOOK_PRIVATE_KEY: %w", err)
	}
	public, err := bucket(env["OBJECTS_PUBLIC_BUCKET"])
	if err != nil {
		return err
	}
	private, err := bucket(env["OBJECTS_PRIVATE_BUCKET"])
	if err != nil {
		return err
	}
	db, err := openPool(ctx, 16)
	if err != nil {
		return err
	}
	defer db.Close()
	registry := newRegistry()
	config := jobs.Config{DB: db, Public: public, Private: private, DataURL: *dataURL, WebhookKey: key, HeavyWorkers: *workers, Registry: registry}
	if cdn, err := required("CDN_ZONE_ID", "CDN_PURGE_TOKEN"); err == nil {
		config.Purge = purger(cdn["CDN_ZONE_ID"], cdn["CDN_PURGE_TOKEN"])
	}
	w := jobs.New(config)
	if err := w.PublishCatalog(ctx); err != nil {
		return err
	}
	working, stop := context.WithCancel(ctx)
	defer stop()
	served := make(chan error, 1)
	go func() {
		served <- serve(working, map[string]http.Handler{*metricsListen: metricsHandler(registry)})
		stop()
	}()
	err = w.Run(working)
	stop()
	return errors.Join(err, <-served)
}

// secrets reads keys that must be hard to guess. `facetline admin keys` makes them.
func secrets(names ...string) (map[string][]byte, error) {
	env, err := required(names...)
	if err != nil {
		return nil, err
	}
	keys := map[string][]byte{}
	for name, value := range env {
		if len(value) < 32 {
			return nil, fmt.Errorf("%s is too short to be a key; facetline admin keys makes one", name)
		}
		keys[name] = []byte(value)
	}
	return keys, nil
}

func curveKey(text string) (*[32]byte, error) {
	key, err := base64.RawURLEncoding.DecodeString(text)
	if err != nil || len(key) != 32 {
		return nil, errors.New("not a key made by facetline admin keys")
	}
	return (*[32]byte)(key), nil
}

func bucket(name string) (*objects.Bucket, error) {
	env, err := required("OBJECTS_ENDPOINT", "OBJECTS_REGION", "OBJECTS_ACCESS_KEY_ID", "OBJECTS_SECRET_ACCESS_KEY")
	if err != nil {
		return nil, err
	}
	return &objects.Bucket{
		Endpoint: strings.TrimSuffix(env["OBJECTS_ENDPOINT"], "/"), Name: name, Region: env["OBJECTS_REGION"],
		KeyID: env["OBJECTS_ACCESS_KEY_ID"], SecretKey: env["OBJECTS_SECRET_ACCESS_KEY"],
	}, nil
}

// purger returns a function that has Cloudflare forget a file.
func purger(zone, token string) func(ctx context.Context, url string) error {
	client := &http.Client{Timeout: 20 * time.Second}
	return func(ctx context.Context, url string) error {
		order, err := json.Marshal(map[string][]string{"files": {url}})
		if err != nil {
			return err
		}
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.cloudflare.com/client/v4/zones/"+zone+"/purge_cache", bytes.NewReader(order))
		if err != nil {
			return err
		}
		request.Header.Set("Authorization", "Bearer "+token)
		request.Header.Set("Content-Type", "application/json")
		answer, err := client.Do(request)
		if err != nil {
			return err
		}
		defer answer.Body.Close()
		if answer.StatusCode != http.StatusOK {
			text, _ := io.ReadAll(io.LimitReader(answer.Body, 500))
			return fmt.Errorf("the CDN answered %s: %s", answer.Status, text)
		}
		return nil
	}
}
