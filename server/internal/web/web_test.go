package web_test

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/arena"
	"github.com/massun-onibakuchi/facetline/server/internal/botclient"
	"github.com/massun-onibakuchi/facetline/server/internal/house"
	"github.com/massun-onibakuchi/facetline/server/internal/jobs"
	"github.com/massun-onibakuchi/facetline/server/internal/objects"
	"github.com/massun-onibakuchi/facetline/server/internal/pgtest"
	"github.com/massun-onibakuchi/facetline/server/internal/web"
	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

// town is the whole arena in one process: every role with its own database user, as in production.
type town struct {
	t        *testing.T
	contract *contract
	owner    *pgxpool.Pool
	web      *httptest.Server
	bots     *httptest.Server
	github   *gitHub
	files    *files
	origin   string
}

// gitHub signs in whoever it is told to be.
type gitHub struct {
	*httptest.Server
	mu      sync.Mutex
	id      int64
	login   string
	created time.Time
}

func newGitHub() *gitHub {
	g := &gitHub{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /login/oauth/authorize", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, r.FormValue("redirect_uri")+"?"+url.Values{
			"code": {"c"}, "state": {r.FormValue("state")}, "iss": {"http://" + r.Host + "/login/oauth"},
		}.Encode(), http.StatusFound)
	})
	mux.HandleFunc("POST /login/oauth/access_token", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("code") != "c" || r.FormValue("code_verifier") == "" {
			w.WriteHeader(http.StatusBadRequest)
		}
		fmt.Fprint(w, `{"access_token":"t"}`)
	})
	mux.HandleFunc("GET /user", func(w http.ResponseWriter, r *http.Request) {
		g.mu.Lock()
		defer g.mu.Unlock()
		json.NewEncoder(w).Encode(map[string]any{"id": g.id, "login": g.login, "avatar_url": "https://avatars.test/1", "created_at": g.created})
	})
	g.Server = httptest.NewServer(mux)
	return g
}

type files struct {
	mu   sync.Mutex
	kept map[string][]byte
}

func (f *files) Put(_ context.Context, key string, body []byte, _ objects.File) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.kept[key] = body
	return nil
}

func (f *files) Get(_ context.Context, key string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if body, ok := f.kept[key]; ok {
		return body, nil
	}
	return nil, objects.ErrNotFound
}

func build(t *testing.T) *town {
	db := pgtest.Open(t)
	town := &town{t: t, contract: readContract(t), owner: db.As(""), github: newGitHub(), files: &files{kept: map[string][]byte{}}}
	for key, value := range map[string]string{
		"match_house_after_s": "0", "calibration_per_day": "0", "rating_official": `{"bootstrap": 20}`,
		"rating_listing": `{"games": 1, "recent_games": 1, "house_games": 1, "general_games": 0, "general_owners": 0, "house_z": -100}`,
	} {
		town.exec(`INSERT INTO settings_changes (key, value, announced_at, effective_at) VALUES ($1, $2, now() - interval '1 hour', now() - interval '1 hour')`, key, json.RawMessage(value))
	}
	// The pools close last, when nothing needs them any more.
	arenaDB, webDB, jobsDB := db.As("arena"), db.As("web"), db.As("jobs")
	ctx, stop := context.WithCancel(context.Background())
	var all sync.WaitGroup
	t.Cleanup(func() { stop(); all.Wait(); town.github.Close() })

	// The web server's address is part of its configuration.
	var server *web.Server
	town.web = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { server.ServeHTTP(w, r) }))
	town.origin = town.web.URL
	t.Cleanup(town.web.Close)

	a, err := arena.New(ctx, arena.Config{DB: arenaDB, JournalDir: t.TempDir(), PublicURL: town.origin, DataURL: "https://data.facetline.test", Registry: prometheus.NewRegistry()})
	if err != nil {
		t.Fatal(err)
	}
	all.Go(a.Run)
	town.bots = httptest.NewServer(a.Handler(arena.Entrance{}))
	t.Cleanup(town.bots.Close)
	inside := httptest.NewServer(a.Handler(arena.Entrance{House: true}))
	t.Cleanup(inside.Close)
	all.Go(func() { house.Run(ctx, "ws"+strings.TrimPrefix(inside.URL, "http")+wire.Path, pgtest.HouseKey, 4) })
	events := httptest.NewServer(a.Feed())
	t.Cleanup(func() { events.CloseClientConnections(); events.Close() })

	server = web.New(web.Config{
		DB: webDB, FeedURL: events.URL, PublicURL: town.origin, DataURL: "https://data.facetline.test", Region: "ap-northeast-1", Build: "test", Proxied: true,
		Private:    &objects.Bucket{Endpoint: "https://private.test", Name: "private", Region: "auto", KeyID: "k", SecretKey: "s"},
		SessionKey: []byte("session"), AccountKey: []byte("account"), WebhookLock: &[32]byte{9},
		GitHub: web.GitHub{ClientID: "id", ClientSecret: "secret", SiteURL: town.github.URL, APIURL: town.github.URL}, Registry: prometheus.NewRegistry(),
	})
	all.Go(func() { server.Run(ctx) })
	worker := jobs.New(jobs.Config{DB: jobsDB, Public: town.files, Private: town.files, DataURL: "https://data.facetline.test", WebhookKey: &[32]byte{1}, HeavyWorkers: 2, Registry: prometheus.NewRegistry()})
	all.Go(func() {
		if err := worker.Run(ctx); err != nil {
			t.Error(err)
		}
	})
	return town
}

func (town *town) exec(sql string, args ...any) {
	town.t.Helper()
	if _, err := town.owner.Exec(context.Background(), sql, args...); err != nil {
		town.t.Fatal(err)
	}
}

func (town *town) one(sql string, args ...any) (n int64) {
	town.t.Helper()
	if err := town.owner.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		town.t.Fatal(err)
	}
	return n
}

func (town *town) eventually(want int64, sql string, args ...any) {
	town.t.Helper()
	for deadline := time.Now().Add(25 * time.Second); town.one(sql, args...) < want; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			town.t.Fatalf("%s: still %d", sql, town.one(sql, args...))
		}
	}
}

// person is somebody with a browser.
type person struct {
	town    *town
	session *http.Cookie
}

func (town *town) signIn(id int64, login string) *person {
	town.t.Helper()
	town.github.mu.Lock()
	town.github.id, town.github.login, town.github.created = id, login, time.Now().AddDate(-1, 0, 0)
	town.github.mu.Unlock()
	browser := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	get := func(url string, cookies []*http.Cookie, want int) *http.Response {
		r, _ := http.NewRequest(http.MethodGet, url, nil)
		for _, c := range cookies {
			r.AddCookie(c)
		}
		answer, err := browser.Do(r)
		if err != nil {
			town.t.Fatal(err)
		}
		answer.Body.Close()
		if answer.StatusCode != want {
			town.t.Fatalf("%s answered %s", url, answer.Status)
		}
		return answer
	}
	first := get(town.origin+"/v1/auth/github?return_to=/me", nil, http.StatusFound)
	second := get(first.Header.Get("Location"), nil, http.StatusFound)
	back := second.Header.Get("Location")
	get(strings.Replace(back, url.QueryEscape(town.github.URL), url.QueryEscape("https://elsewhere.test"), 1), first.Cookies(), http.StatusBadRequest)
	third := get(back, first.Cookies(), http.StatusFound)
	if to := third.Header.Get("Location"); to != "/me" {
		town.t.Errorf("signing in leads to %q", to)
	}
	for _, c := range third.Cookies() {
		if c.Name == "__Host-gg_session" && c.Secure && c.HttpOnly && c.SameSite == http.SameSiteLaxMode {
			return &person{town, c}
		}
	}
	town.t.Fatal("no session")
	return nil
}

// call makes a request and checks the answer against the contract. p may be nil: nobody.
func (p *person) call(town *town, method, template, path string, body any, want int) map[string]any {
	town.t.Helper()
	var sent io.Reader
	if body != nil {
		text, _ := json.Marshal(body)
		sent = bytes.NewReader(text)
	}
	r, _ := http.NewRequest(method, town.origin+path, sent)
	r.Header.Set("CF-Connecting-IP", fmt.Sprintf("192.0.2.%d", rand.IntN(250))) // nobody asks too often
	if p != nil {
		r.AddCookie(p.session)
		r.Header.Set("X-Facetline-CSRF", "1")
		r.Header.Set("Origin", town.origin)
	}
	answer, err := http.DefaultTransport.RoundTrip(r)
	if err != nil {
		town.t.Fatal(err)
	}
	defer answer.Body.Close()
	text, err := io.ReadAll(answer.Body)
	if err != nil {
		town.t.Fatal(err)
	}
	if answer.StatusCode != want {
		town.t.Fatalf("%s %s: %s, want %d: %.400s", method, path, answer.Status, want, text)
	}
	town.contract.answer(town.t, method, template, answer.StatusCode, text)
	cache := answer.Header.Get("Cache-Control")
	private := strings.HasPrefix(path, "/v1/me") || strings.HasPrefix(path, "/v1/admin") || strings.HasPrefix(path, "/v1/auth")
	if answer.StatusCode < 400 && private != strings.Contains(cache, "no-store") {
		town.t.Errorf("%s %s has Cache-Control %q", method, path, cache)
	}
	var value map[string]any
	json.Unmarshal(text, &value)
	return value
}

func (town *town) get(template, path string) map[string]any {
	town.t.Helper()
	var nobody *person
	return nobody.call(town, http.MethodGet, template, path, nil, http.StatusOK)
}

func anyMove(_ context.Context, p *wire.Position) engine.Move {
	return p.Legal[rand.IntN(len(p.Legal))]
}

func (town *town) play(token string, practice bool, games int, decide func(context.Context, *wire.Position) engine.Move) {
	town.t.Helper()
	err := botclient.Run(town.t.Context(), botclient.Config{
		URL: "ws" + strings.TrimPrefix(town.bots.URL, "http") + wire.Path, Token: token, Practice: practice, Games: games, Decide: decide,
	})
	if err != nil {
		town.t.Fatal(err)
	}
}

func id(v any) int64 { return int64(v.(float64)) }

// The life of a bot, through the API alone: sign in, register, validate, play, be listed.
func TestLifeOfABot(t *testing.T) {
	town := build(t)
	ann := town.signIn(1, "Ann")
	ann.call(town, "GET", "/v1/me", "/v1/me", nil, 200)
	bot := map[string]any{"ladder": "3p", "name": "Rubellite", "description": "Likes red.", "url": "https://example.com/"}
	created := ann.call(town, "POST", "/v1/me/bots", "/v1/me/bots", bot, 201)
	ann.call(town, "POST", "/v1/me/bots", "/v1/me/bots", bot, 409) // the name is taken
	token, botID := created["token"].(string), id(created["bot"].(map[string]any)["bot"].(map[string]any)["id"])
	mine := fmt.Sprintf("/v1/me/bots/%d", botID)

	town.play(token, true, 1, anyMove)
	town.eventually(1, `SELECT count(*) FROM notifications WHERE kind = 'bot_validated'`)
	town.eventually(1, `SELECT count(*) FROM games WHERE mode = 'practice' AND published_at IS NOT NULL`)
	practice := ann.call(town, "GET", "/v1/me/bots/{bot_id}/practice-games", mine+"/practice-games", nil, 200)["games"].([]any)[0].(map[string]any)
	secret := fmt.Sprint(id(practice["id"]))
	ann.call(town, "GET", "/v1/me/games/{game_id}", "/v1/me/games/"+secret, nil, 200)
	ann.call(town, "GET", "/v1/me/games/{game_id}/files/{file}", "/v1/me/games/"+secret+"/files/replay", nil, 302)
	var nobody *person
	nobody.call(town, "GET", "/v1/games/{game_id}", "/v1/games/"+secret, nil, 404)
	bob := town.signIn(2, "bob")
	bob.call(town, "GET", "/v1/me/games/{game_id}", "/v1/me/games/"+secret, nil, 404)
	ann.call(town, "GET", "/v1/me/bots/{bot_id}", mine, nil, 200)
	bob.call(town, "GET", "/v1/me/bots/{bot_id}", mine, nil, 404)
	bob.call(town, "GET", "/v1/me/games/{game_id}/files/{file}", "/v1/me/games/"+secret+"/files/replay", nil, 404)
	nobody.call(town, "GET", "/v1/games/{game_id}/files/{file}", "/v1/games/"+secret+"/files/replay", nil, 404)
	bob.call(town, "PATCH", "/v1/me/bots/{bot_id}", mine, map[string]any{"paused": true}, 404)

	// A ranked game, watched live.
	watched := make(chan struct{})
	town.eventually(1, `SELECT count(*) FROM bots WHERE id = $1 AND status = 'active'`, botID)
	go func() {
		defer close(watched)
		town.eventually(1, `SELECT count(*) FROM games WHERE mode = 'ranked' AND status = 'live'`)
		town.watch(town.one(`SELECT max(id) FROM games WHERE mode = 'ranked'`))
	}()
	town.play(token, false, 3, func(ctx context.Context, p *wire.Position) engine.Move {
		select { // slow enough to be watched
		case <-watched:
		case <-time.After(40 * time.Millisecond):
		}
		return anyMove(ctx, p)
	})
	<-watched
	town.eventually(3, `SELECT count(*) FROM games WHERE mode = 'ranked' AND published_at IS NOT NULL`)
	town.exec(`INSERT INTO jobs (kind, key) VALUES ('official', '3p') ON CONFLICT (kind, key) DO UPDATE SET requested_at = now()`)
	town.eventually(1, `SELECT count(*) FROM official_ratings o JOIN ladders l ON l.current_run_id = o.run_id WHERE o.rank IS NOT NULL`)

	standings := town.get("/v1/ladders/{ladder}/standings", "/v1/ladders/3p/standings?q=RUBEL")
	if rows := standings["rows"].([]any); len(rows) != 1 || standings["ranked"] != 1.0 {
		t.Errorf("the standings are %v", standings)
	}
	if none := town.get("/v1/ladders/{ladder}/standings", "/v1/ladders/3p/standings?q=nobody"); none["ranked"] != 1.0 || none["total"] != 0.0 {
		t.Errorf("a search without a match says %v", none)
	}
	// House bots join the ranking and the history only when asked to, and after every ranked bot.
	kinds := func(list any) (kinds []string) {
		for _, item := range list.([]any) {
			kinds = append(kinds, item.(map[string]any)["bot"].(map[string]any)["kind"].(string))
		}
		return kinds
	}
	filled := func(kinds []string) bool {
		return len(kinds) > 2 && kinds[0] == "user" && !slices.Contains(kinds[1:], "user")
	}
	const history, ranking = "/v1/ladders/{ladder}/rating-history", "/v1/ladders/{ladder}/standings"
	if drawn := kinds(town.get(history, "/v1/ladders/3p/rating-history")["series"]); !slices.Equal(drawn, []string{"user"}) {
		t.Errorf("the history draws %v", drawn)
	}
	if drawn := kinds(town.get(history, "/v1/ladders/3p/rating-history?fill=house")["series"]); !filled(drawn) {
		t.Errorf("the filled history draws %v", drawn)
	}
	// The quick ratings are of every bot, with the official rank of a listed one.
	const quick, quickList = "/v1/ladders/{ladder}/rating-history/quick", "/v1/ladders/{ladder}/standings/quick"
	if rows := town.get(quickList, "/v1/ladders/3p/standings/quick")["rows"].([]any); len(rows) != 1 || rows[0].(map[string]any)["rank"] != 1.0 {
		t.Errorf("the quick ratings are %v", rows)
	}
	latest := town.get("/v1/bots/{bot_id}", fmt.Sprintf("/v1/bots/%d", botID))["quick"].(map[string]any)["rating"].(float64)
	line := town.get(quick, "/v1/ladders/3p/rating-history/quick")["series"].([]any)[0].(map[string]any)["points"].([]any)
	if last := line[len(line)-1].(map[string]any)["rating"].(float64); math.Abs(last-latest) > 0.001 {
		t.Errorf("the line ends at %v, the quick rating is %v", last, latest)
	}
	// All house bots have one owner, whose others the filter would drop if they were ranked.
	full := town.get(ranking, "/v1/ladders/3p/standings?fill=house&top_per_owner=true")
	if rows := full["rows"].([]any); !filled(kinds(rows)) || full["ranked"] != 1.0 || full["total"] != float64(len(rows)) {
		t.Errorf("the filled ranking is %v", full)
	}
	var paged []any
	for path := "/v1/ladders/3p/standings?fill=house&top_per_owner=true&limit=1"; ; {
		page := town.get(ranking, path)
		paged = append(paged, page["rows"].([]any)...)
		if page["next"] == nil || len(paged) > len(full["rows"].([]any)) {
			break
		}
		path = "/v1/ladders/3p/standings?fill=house&top_per_owner=true&limit=1&cursor=" + page["next"].(string)
	}
	if !reflect.DeepEqual(paged, full["rows"]) {
		t.Errorf("page by page the filled ranking is %v, at once %v", paged, full["rows"])
	}
	// In Santiago the clocks go forward at midnight: that day begins at one o'clock.
	days := town.get("/v1/bots/{bot_id}/activity", fmt.Sprintf("/v1/bots/%d/activity?period=1y&tz=America/Santiago", botID))
	if n := len(days["buckets"].([]any)); days["total_games"] != 3.0 || n < 53 || n > 54 {
		t.Errorf("a year in Santiago has %d weeks and %v games", n, days["total_games"])
	}
	profile := town.get("/v1/bots/{bot_id}", fmt.Sprintf("/v1/bots/%d", botID))
	if profile["career"].(map[string]any)["games"] != 3.0 || len(profile["unmet"].([]any)) != 0 {
		t.Errorf("the profile is %v", profile)
	}
	game := town.one(`SELECT max(id) FROM games WHERE mode = 'ranked'`)
	for template, paths := range map[string][]string{
		"/v1/status": {"/v1/status"}, "/v1/ladders": {"/v1/ladders"},
		"/v1/ladders/{ladder}/standings":            {"/v1/ladders/2p/standings", "/v1/ladders/3p/standings?top_per_owner=true&limit=1"},
		"/v1/ladders/{ladder}/standings/quick":      {"/v1/ladders/2p/standings/quick?q=x"},
		"/v1/ladders/{ladder}/rating-history/quick": {fmt.Sprintf("/v1/ladders/3p/rating-history/quick?bot=%d&period=1y", botID)},
		"/v1/ladders/{ladder}/standings/house":      {"/v1/ladders/3p/standings/house", "/v1/ladders/4p/standings/house"},
		"/v1/ladders/{ladder}/rating-history":       {"/v1/ladders/3p/rating-history?period=7d", fmt.Sprintf("/v1/ladders/3p/rating-history?bot=%d&bot=1", botID)},
		"/v1/ladders/{ladder}/head-to-head":         {"/v1/ladders/3p/head-to-head", fmt.Sprintf("/v1/ladders/3p/head-to-head?bot=%d&bot=10", botID)},
		"/v1/ladders/{ladder}/rating-health":        {"/v1/ladders/3p/rating-health", "/v1/ladders/2p/rating-health"},
		"/v1/ladders/{ladder}/recomputations":       {"/v1/ladders/3p/recomputations"},
		"/v1/arena":                                 {"/v1/arena", "/v1/arena?status=live&seats=3", "/v1/arena?status=finished&q=ann&limit=1"},
		"/v1/games":                                 {"/v1/games", "/v1/games?limit=1", fmt.Sprintf("/v1/games?bot=%d&placement=1&ladder=3p", botID), "/v1/games?q=rubel&highlight=upset", "/v1/games?mode=calibration&void=only", "/v1/games?termination=target_score&from=2020-01-01T00:00:00Z"},
		"/v1/games/{game_id}":                       {fmt.Sprintf("/v1/games/%d", game)},
		"/v1/bots/{bot_id}/games": {fmt.Sprintf("/v1/bots/%d/games?limit=2", botID), "/v1/bots/1/games", fmt.Sprintf("/v1/bots/%d/games?sort=quick_delta&order=asc&opponent_class=house&credited_place=1&eliminated=false", botID),
			fmt.Sprintf("/v1/bots/%d/games?opponent=1&opponent_owner=1&seat=0", botID)},
		"/v1/bots/{bot_id}/ratings":  {fmt.Sprintf("/v1/bots/%d/ratings", botID)},
		"/v1/bots/{bot_id}/activity": {fmt.Sprintf("/v1/bots/%d/activity?tz=Asia/Tokyo&period=7d", botID), fmt.Sprintf("/v1/bots/%d/activity?tz=America/New_York&period=1y", botID)},
		"/v1/bots/{bot_id}/stats":    {fmt.Sprintf("/v1/bots/%d/stats", botID), fmt.Sprintf("/v1/bots/%d/stats?seat=1&opponent_class=general&opponent=1", botID)},
		"/v1/owners/{account_id}":    {"/v1/owners/1"}, "/v1/search": {"/v1/search?q=ru", "/v1/search?q=an&ladder=3p"},
		"/v1/archives": {"/v1/archives"}, "/v1/announcements": {"/v1/announcements"}, "/v1/settings": {"/v1/settings"},
		"/v1/oembed": {"/v1/oembed?url=" + town.origin + fmt.Sprintf("/games/%d", game)},
	} {
		for _, path := range paths {
			town.get(template, path)
		}
	}
	for _, file := range []string{"record", "replay", "reports"} {
		want := http.StatusFound
		if file == "reports" {
			want = http.StatusNotFound // the bot made none
		}
		nobody.call(town, "GET", "/v1/games/{game_id}/files/{file}", fmt.Sprintf("/v1/games/%d/files/%s", game, file), nil, want)
	}
	town.exec(`
		INSERT INTO bot_style_profiles (bot_id, run_id, games, turns, features, neighbours)
		SELECT $1, current_run_id, 30, 900, '[{"key": "tier1_share", "value": 0.5, "ladder_percentile": 40}]', '{1, 2}' FROM ladders WHERE id = '3p'`, botID)
	town.get("/v1/bots/{bot_id}/style", fmt.Sprintf("/v1/bots/%d/style", botID))
	// Pages follow each other without a gap.
	first := town.get("/v1/games", "/v1/games?limit=2")
	second := town.get("/v1/games", "/v1/games?limit=2&cursor="+first["next"].(string))
	if n := len(first["games"].([]any)) + len(second["games"].([]any)); n != 3 || second["next"] != nil {
		t.Errorf("%d games on two pages", n)
	}
	nobody.call(town, "GET", "/v1/games", "/v1/games?limit=2&ladder=3p&cursor="+first["next"].(string), nil, 400) // of another list
	nobody.call(town, "GET", "/v1/games", "/v1/games?utm_source=x", nil, 400)
	nobody.call(town, "GET", "/v1/arena", "/v1/arena?status=live&q=ann", nil, 400)
	nobody.call(town, "GET", "/v1/me", "/v1/me", nil, 401)

	// Pausing takes the bot off the standings at once.
	ann.call(town, "PATCH", "/v1/me/bots/{bot_id}", mine, map[string]any{"paused": true, "name": "Rubellite II", "url": nil}, 200)
	if n := len(town.get("/v1/ladders/{ladder}/standings", "/v1/ladders/3p/standings?limit=99")["rows"].([]any)); n != 0 {
		t.Errorf("%d rows after the only bot was paused", n)
	}
	ann.call(town, "PATCH", "/v1/me/bots/{bot_id}", mine, map[string]any{"name": "Rubellite III"}, 409)
	ann.call(town, "GET", "/v1/me/bots", "/v1/me/bots", nil, 200)
	ann.call(town, "GET", "/v1/me/bots/{bot_id}/conduct", mine+"/conduct", nil, 200)
	ann.call(town, "GET", "/v1/me/notifications", "/v1/me/notifications", nil, 200)
	ann.call(town, "PUT", "/v1/me/notifications/read", "/v1/me/notifications/read", map[string]any{"up_to": 1 << 40}, 204)
	for _, address := range []string{"https://10.0.0.1/", "https://example.com:8443/"} {
		ann.call(town, "POST", "/v1/me/webhooks", "/v1/me/webhooks", map[string]any{"url": address, "kinds": []string{"bot_listed"}}, 400)
	}
	hook := ann.call(town, "POST", "/v1/me/webhooks", "/v1/me/webhooks", map[string]any{"url": "https://example.com/hook", "kinds": []string{"bot_listed"}}, 201)
	ann.call(town, "GET", "/v1/me/webhooks", "/v1/me/webhooks", nil, 200)
	ann.call(town, "DELETE", "/v1/me/webhooks/{webhook_id}", fmt.Sprintf("/v1/me/webhooks/%d", id(hook["id"])), nil, 204)
	ann.call(town, "POST", "/v1/me/reports", "/v1/me/reports", map[string]any{"target": map[string]any{"kind": "game", "id": game}, "category": "collusion", "body": "Odd."}, 202)
	fresh := ann.call(town, "POST", "/v1/me/bots/{bot_id}/token", mine+"/token", nil, 200)["token"]
	if fresh == token {
		t.Error("the token is the old one")
	}
	ann.call(town, "PUT", "/v1/me/bots/{bot_id}/retirement", mine+"/retirement", nil, 204)

	api := ann.call(town, "POST", "/v1/me/tokens", "/v1/me/tokens", map[string]any{"name": "ci", "access": "read"}, 201)
	ann.call(town, "GET", "/v1/me/tokens", "/v1/me/tokens", nil, 200)
	for path, want := range map[string]int{"GET /v1/me": 200, "GET /v1/me/tokens": 403, "POST /v1/me/bots": 403, "DELETE /v1/me": 403} {
		method, path, _ := strings.Cut(path, " ")
		r, _ := http.NewRequest(method, town.origin+path, strings.NewReader("{}"))
		r.Header.Set("Authorization", "Bearer "+api["secret"].(string))
		answer, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		answer.Body.Close()
		if answer.StatusCode != want {
			t.Errorf("with a token that may read, %s %s answers %s", method, path, answer.Status)
		}
	}
	ann.call(town, "DELETE", "/v1/me/tokens/{token_id}", fmt.Sprintf("/v1/me/tokens/%d", id(api["id"])), nil, 204)

	other := town.signIn(1, "Ann")
	other.call(town, "DELETE", "/v1/auth/session", "/v1/auth/session", nil, 204)
	other.call(town, "GET", "/v1/me", "/v1/me", nil, 401)

	// Without the header or from elsewhere a session changes nothing.
	r, _ := http.NewRequest("DELETE", town.origin+"/v1/me", nil)
	r.AddCookie(ann.session)
	r.Header.Set("Origin", "https://evil.test")
	r.Header.Set("X-Facetline-CSRF", "1")
	if answer, err := http.DefaultClient.Do(r); err != nil || answer.StatusCode != 403 {
		t.Errorf("a foreign page deleted the account: %v", answer)
	}
	ann.call(town, "DELETE", "/v1/me", "/v1/me", nil, 204)
	ann.call(town, "GET", "/v1/me", "/v1/me", nil, 401)
	if n := town.one(`SELECT count(*) FROM bots b JOIN accounts a ON a.id = b.account_id WHERE b.name ILIKE '%rubel%' OR a.login = 'Ann' OR a.github_id = 1`); n != 0 {
		t.Error("the deleted account can still be recognised")
	}
	town.checkFiles()
}

// checkFiles checks what the jobs have written against the contract.
func (town *town) checkFiles() {
	town.t.Helper()
	town.files.mu.Lock()
	defer town.files.mu.Unlock()
	kinds := map[string]int{}
	for key, body := range town.files.kept {
		plain, err := gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			town.t.Fatal(err)
		}
		text, err := io.ReadAll(plain)
		if err != nil {
			town.t.Fatal(err)
		}
		folder := strings.TrimPrefix(key[:strings.LastIndexByte(key, '/')], "practice/")
		template := map[string]string{"records": "/records/{game_id}.json", "replays/v1": "/replays/v1/{game_id}.json", "reports/v1": "/reports/v1/{game_id}.json", "catalogs": "/catalogs/{sha256}.json"}[folder]
		town.contract.answer(town.t, "GET", template, http.StatusOK, text)
		kinds[folder]++
	}
	if kinds["records"] != 4 || kinds["replays/v1"] != 4 {
		town.t.Errorf("the files are %v", kinds)
	}
}

// follow reads a stream and checks every event against its schema, until see says that it is enough.
func (town *town) follow(path, encoding, last string, schemas map[string]string, see func(name string, value map[string]any, text string) bool) {
	r, _ := http.NewRequest(http.MethodGet, town.origin+path, nil)
	r.Header.Set("Accept-Encoding", encoding)
	if last != "" {
		r.Header.Set("Last-Event-ID", last)
	}
	answer, err := http.DefaultTransport.RoundTrip(r)
	if err != nil || answer.StatusCode != http.StatusOK {
		town.t.Errorf("%s: no stream: %v %v", path, answer, err)
		return
	}
	defer answer.Body.Close()
	var text io.Reader = answer.Body
	if encoding == "gzip" {
		if text, err = gzip.NewReader(answer.Body); err != nil {
			town.t.Error(err)
			return
		}
	}
	name := ""
	for lines := bufio.NewReader(text); ; {
		line, err := lines.ReadString('\n')
		if err != nil {
			town.t.Errorf("%s ended with %v", path, err)
			return
		}
		if value, ok := strings.CutPrefix(line, "event: "); ok {
			name = strings.TrimSpace(value)
		}
		if text, ok := strings.CutPrefix(line, "data: "); ok {
			if schemas[name] == "" {
				town.t.Errorf("%s: an event %q", path, name)
				return
			}
			town.contract.check(town.t, "/components/schemas/"+schemas[name], []byte(text))
			var value map[string]any
			json.Unmarshal([]byte(text), &value)
			if see(name, value, text) {
				return
			}
		}
	}
}

// watch follows a live game from its page and from the arena's, in both encodings.
func (town *town) watch(game int64) {
	var all sync.WaitGroup
	path := fmt.Sprintf("/v1/games/%d/live", game)
	schemas := map[string]string{"snapshot": "LiveSnapshot", "step": "Step", "finish": "GameDetail", "clocks": "Clocks"}
	for _, encoding := range []string{"identity", "gzip"} {
		all.Go(func() {
			seen, rev := map[string]int{}, -1.0
			see := func(name string, value map[string]any, text string) bool {
				seen[name]++
				if name == "snapshot" || name == "step" {
					if at := value["rev"].(float64); name == "step" && at != rev+1 {
						town.t.Errorf("step %v follows step %v", at, rev)
					}
					rev = value["rev"].(float64)
				}
				if name != "finish" && strings.Contains(text, "Rubellite") {
					town.t.Error("the stream of a live game names a bot")
				}
				return name == "finish" || rev == 12 && seen["snapshot"] == 1 && len(seen) == 2
			}
			town.follow(path, encoding, "", schemas, see)
			if seen["finish"] == 0 {
				// The connection was lost: another one goes on with the next step.
				town.follow(path, encoding, "12", schemas, see)
			}
			if seen["snapshot"] != 1 || seen["finish"] != 1 {
				town.t.Errorf("%s: seen %v", encoding, seen)
			}
		})
	}
	all.Go(func() {
		tiles := 0
		town.follow("/v1/arena/live", "gzip", "", map[string]string{"sync": "Arena", "tile": "Game", "activity": "Arena/properties/activity"},
			func(name string, value map[string]any, text string) bool {
				if name != "tile" || value["id"] != float64(game) {
					return false
				}
				tiles++
				if live := value["status"] == "live"; live == strings.Contains(text, "Rubellite") {
					town.t.Errorf("names are shown after a game, not during it: %s", text)
				}
				return value["status"] == "finished"
			})
		if tiles < 2 {
			town.t.Errorf("%d tiles", tiles)
		}
	})
	town.get("/v1/games/{game_id}/snapshot", fmt.Sprintf("/v1/games/%d/snapshot", game))
	town.get("/v1/games/{game_id}", fmt.Sprintf("/v1/games/%d", game))
	town.get("/v1/arena", "/v1/arena?status=live")
	all.Wait()
}
