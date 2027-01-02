// Package web is the process behind the public, the account and the staff API, sign-in, and the
// streams for spectators. It implements api/openapi.yaml. It keeps nothing of its own: what it
// answers comes from the database, from the arena's feed, and from the bucket of private files.
//
// The path alone decides who may call an operation and whether its answer is shared. Handlers of
// public paths never see cookies or Authorization.
package web

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/massun-onibakuchi/facetline/server/internal/feed"
)

// Linker makes links to private files. It is an objects.Bucket.
type Linker interface {
	Link(key string, valid time.Duration, now time.Time) string
}

// Config is what the process needs.
type Config struct {
	DB        *pgxpool.Pool
	FeedURL   string // of the arena
	PublicURL string // of the web app, which is this API's origin too
	DataURL   string // of the published files
	Region    string
	Build     string
	Private   Linker
	Proxied   bool // requests come through Cloudflare, whose headers name the client

	SessionKey  []byte // signs cursors and sign-ins under way
	AccountKey  []byte // hashes GitHub ids; it can never change
	WebhookLock *[32]byte
	GitHub      GitHub
	Access      *Access // the edge's staff sign-in, or nil in development
	Registry    prometheus.Registerer
}

// Server answers requests.
type Server struct {
	Config
	db        *pgxpool.Pool
	relay     *relay
	cursorKey []byte
	mux       *http.ServeMux
	settings  *cached
	front     front

	anonymous, accounts, changes, signIns *limiter
	took                                  *prometheus.HistogramVec
}

// New prepares a server. Run has to be running for live data.
func New(c Config) *Server {
	s := &Server{
		Config: c, db: c.DB, mux: http.NewServeMux(), settings: &cached{db: c.DB},
		anonymous: newLimiter(10 * time.Second), accounts: newLimiter(time.Minute), changes: newLimiter(time.Minute), signIns: newLimiter(10 * time.Minute),
		took: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name: "facetline_request_seconds", Help: "Time to answer a request, streams excepted.", Buckets: prometheus.ExponentialBuckets(0.001, 3, 9),
		}, []string{"operation", "status"}),
	}
	s.cursorKey = derive(c.SessionKey, "cursors")
	s.relay = newRelay(s)
	c.Registry.MustRegister(s.took)
	s.routes()
	return s
}

// Run follows the arena until ctx ends.
func (s *Server) Run(ctx context.Context) {
	go s.relay.tiles(ctx)
	feed.Subscribe(ctx, s.FeedURL, s.relay.connected, s.relay.handle)
}

func derive(key []byte, purpose string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte("facetline " + purpose))
	return h.Sum(nil)
}

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.mux.ServeHTTP(w, r) }

type handler func(w http.ResponseWriter, r *http.Request) error

// handle registers an operation under its name in the contract.
func (s *Server) handle(pattern, operation string, f handler) {
	s.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		answer := &recorder{ResponseWriter: w, status: http.StatusOK}
		defer func() {
			if p := recover(); p != nil {
				slog.Error("panic", "operation", operation, "panic", p)
				if !answer.written {
					writeProblem(answer, refuse(http.StatusInternalServerError, "internal", "Something went wrong here."))
				}
			}
			if !answer.stream {
				s.took.WithLabelValues(operation, strconv.Itoa(answer.status)).Observe(time.Since(started).Seconds())
			}
		}()
		h := answer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		if err := f(answer, r); err != nil && !answer.written {
			writeProblem(answer, asProblem(r, err))
		}
	})
}

// recorder remembers how a request was answered.
type recorder struct {
	http.ResponseWriter
	status          int
	written, stream bool
}

func (r *recorder) WriteHeader(status int) {
	if !r.written {
		r.status, r.written = status, true
		r.ResponseWriter.WriteHeader(status)
	}
}

func (r *recorder) Write(b []byte) (int, error) {
	r.written = true
	return r.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach the connection.
func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// anonymousMost is how many requests of an address may get past the CDN in ten seconds.
const anonymousMost = 50

// public registers an operation that anybody may call and whose answer is shared. The answer is what
// f returns; it is kept for as long as keep says, or for the time f puts into the request.
func (s *Server) public(pattern, operation string, keep time.Duration, f func(r *http.Request, q *query) (any, error)) {
	s.handle(pattern, operation, func(w http.ResponseWriter, r *http.Request) error {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		if left, reset := s.anonymous.take(s.caller(r), anonymousMost, time.Now()); left < 0 {
			return refusal(reset)
		}
		ctx, cancel := context.WithTimeout(r.Context(), requestPatience)
		defer cancel()
		value, err := f(r.WithContext(ctx), s.query(r))
		if err != nil {
			return err
		}
		switch v := value.(type) {
		case redirect:
			w.Header().Set("Cache-Control", "public, max-age=300")
			w.Header().Set("Location", string(v))
			w.WriteHeader(http.StatusFound)
			return nil
		case kept:
			return share(w, r, v.keep, v.value)
		}
		return share(w, r, keep, value)
	})
}

// requestPatience is a little more than the database gives a query of this process.
const requestPatience = 6 * time.Second

// redirect is an answer that points somewhere else.
type redirect string

// kept is an answer with its own time to be shared.
type kept struct {
	keep  time.Duration
	value any
}

// caller names who a request counts against. One household has a whole /64 of IPv6 addresses.
func (s *Server) caller(r *http.Request) string {
	address := s.client(r)
	if ip := net.ParseIP(address); ip != nil && ip.To4() == nil {
		return ip.Mask(net.CIDRMask(64, 128)).String()
	}
	return address
}

// client returns the address a request comes from.
func (s *Server) client(r *http.Request) string {
	if s.Proxied {
		if ip := net.ParseIP(r.Header.Get("CF-Connecting-IP")); ip != nil {
			return ip.String()
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return "0.0.0.0"
	}
	return host
}

func (s *Server) routes() {
	s.public("GET /v1/status", "getStatus", 5*time.Second, s.getStatus)
	s.public("GET /v1/ladders", "listLadders", 10*time.Second, s.listLadders)
	s.public("GET /v1/ladders/{ladder}/standings", "getStandings", time.Minute, s.getStandings)
	s.public("GET /v1/ladders/{ladder}/standings/provisional", "getProvisionalStandings", time.Minute, s.getProvisionalStandings)
	s.public("GET /v1/ladders/{ladder}/standings/house", "getHouseStandings", time.Minute, s.getHouseStandings)
	s.public("GET /v1/ladders/{ladder}/rating-history", "getRatingHistory", 5*time.Minute, s.getRatingHistory)
	s.public("GET /v1/ladders/{ladder}/quick-rating-history", "getQuickRatingHistory", time.Minute, s.getQuickRatingHistory)
	s.public("GET /v1/ladders/{ladder}/head-to-head", "getHeadToHead", 5*time.Minute, s.getHeadToHead)
	s.public("GET /v1/ladders/{ladder}/rating-health", "getRatingHealth", 5*time.Minute, s.getRatingHealth)
	s.public("GET /v1/ladders/{ladder}/recomputations", "listRecomputations", time.Minute, s.listRecomputations)
	s.public("GET /v1/arena", "getArena", 3*time.Second, s.getArena)
	s.public("GET /v1/games", "listGames", 10*time.Second, s.listGames)
	s.public("GET /v1/games/{game_id}", "getGame", 10*time.Second, s.getGame)
	s.public("GET /v1/games/{game_id}/record", "getGameRecord", 0, s.gameFile("record"))
	s.public("GET /v1/games/{game_id}/replay", "getGameReplay", 0, s.gameFile("replay"))
	s.public("GET /v1/games/{game_id}/reports", "getGameReports", 0, s.gameFile("reports"))
	s.public("GET /v1/games/{game_id}/snapshot", "getGameSnapshot", time.Second, s.getGameSnapshot)
	s.public("GET /v1/bots/{bot_id}", "getBot", 30*time.Second, s.getBot)
	s.public("GET /v1/bots/{bot_id}/games", "listBotGames", 30*time.Second, s.listBotGames)
	s.public("GET /v1/bots/{bot_id}/ratings", "getBotRatings", time.Minute, s.getBotRatings)
	s.public("GET /v1/bots/{bot_id}/activity", "getBotActivity", time.Minute, s.getBotActivity)
	s.public("GET /v1/bots/{bot_id}/stats", "getBotStats", time.Minute, s.getBotStats)
	s.public("GET /v1/bots/{bot_id}/style", "getBotStyle", 5*time.Minute, s.getBotStyle)
	s.public("GET /v1/owners/{account_id}", "getOwner", time.Minute, s.getOwner)
	s.public("GET /v1/search", "search", time.Minute, s.search)
	s.public("GET /v1/archives", "listArchives", 5*time.Minute, s.listArchives)
	s.public("GET /v1/announcements", "listAnnouncements", time.Minute, s.listAnnouncements)
	s.public("GET /v1/settings", "listSettings", time.Minute, s.listSettings)
	s.public("GET /v1/oembed", "getOEmbed", time.Hour, s.getOEmbed)
	s.handle("GET /v1/arena/live", "streamArena", s.streamArena)
	s.handle("GET /v1/games/{game_id}/live", "streamGame", s.streamGame)
	s.accountRoutes()
	s.adminRoutes()
	s.handle("/", "none", func(http.ResponseWriter, *http.Request) error { return errNotFound })
}

// like makes a pattern for LIKE that finds text anywhere.
func like(text string) string {
	return "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(text) + "%"
}
