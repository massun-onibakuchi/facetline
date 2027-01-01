package web

import (
	"context"
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/massun-onibakuchi/facetline/server/internal/names"
)

const (
	sessionCookie = "__Host-gg_session"
	signInCookie  = "__Host-gg_signin"
	sessionLasts  = 30 * 24 * time.Hour
	signInLasts   = 10 * time.Minute
)

// visitor is who makes a request under /v1/me or /v1/admin.
type visitor struct {
	id      int64
	role    string
	session bool // not an API token
	write   bool // an API token that may change things
}

type permission uint8

const (
	accountRead permission = iota + 1
	accountWrite
	browserSession
	staffSession
	adminSession
)

func (v *visitor) allows(required permission) bool {
	switch required {
	case accountRead:
		return true
	case accountWrite:
		return v.session || v.write
	case browserSession:
		return v.session
	case staffSession:
		return v.session && (v.role == "staff" || v.role == "admin")
	case adminSession:
		return v.session && v.role == "admin"
	}
	return false
}

var (
	errSignIn    = refuse(http.StatusUnauthorized, "signed_out", "Sign in first.")
	errForbidden = refuse(http.StatusForbidden, "forbidden", "This is not for you.")
)

func random() string {
	var b [32]byte
	rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}

func hashed(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// identify finds out who makes a request, by API token or by session.
func (s *Server) identify(r *http.Request) (*visitor, error) {
	v := &visitor{}
	if token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
		err := s.db.QueryRow(r.Context(), `
			UPDATE api_tokens t SET last_used_at = now() FROM accounts a
			WHERE t.token_hash = $1 AND t.revoked_at IS NULL AND t.expires_at > now() AND a.id = t.account_id AND a.deleted_at IS NULL
			RETURNING a.id, a.role::text, t.access = 'write'`, hashed(token)).Scan(&v.id, &v.role, &v.write)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, refuse(http.StatusUnauthorized, "bad_token", "The API token is unknown, revoked or expired.")
		}
		return v, err
	}
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return nil, errSignIn
	}
	v.session = true
	err = s.db.QueryRow(r.Context(), `
		SELECT a.id, a.role::text FROM web_sessions w JOIN accounts a ON a.id = w.account_id
		WHERE w.token_hash = $1 AND w.expires_at > now() AND a.deleted_at IS NULL`, hashed(cookie.Value)).Scan(&v.id, &v.role)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errSignIn
	}
	if err != nil {
		return nil, err
	}
	if changes(r) && (r.Header.Get("X-Facetline-CSRF") != "1" || r.Header.Get("Origin") != s.PublicURL) {
		return nil, refuse(http.StatusForbidden, "cross_site", "The request did not come from Facetline's own pages.")
	}
	return v, nil
}

func changes(r *http.Request) bool { return r.Method != http.MethodGet && r.Method != http.MethodHead }

// personal registers an operation that acts for an account. Its answer belongs to nobody else.
func (s *Server) personal(pattern, operation string, required permission, f func(r *http.Request, q *query, v *visitor) (any, error)) {
	s.handle(pattern, operation, func(w http.ResponseWriter, r *http.Request) error {
		w.Header().Set("Cache-Control", "private, no-store")
		ctx, cancel := context.WithTimeout(r.Context(), requestPatience)
		defer cancel()
		r = r.WithContext(ctx)
		// Whoever tries out tokens is slowed down like anybody else.
		if left, reset := s.anonymous.take(s.caller(r), anonymousMost, time.Now()); left < 0 {
			return refusal(reset)
		}
		v, err := s.identify(r)
		if err != nil {
			return err
		}
		if !v.allows(required) {
			return errForbidden
		}
		limiter, most := s.accounts, 120
		if changes(r) {
			limiter, most = s.changes, 30
		}
		left, reset := limiter.take(fmt.Sprint(v.id), most, time.Now())
		tell(w, most, left, reset)
		if left < 0 {
			return refusal(reset)
		}
		if s.Access != nil && (required == staffSession || required == adminSession) {
			if err := s.Access.check(r.Context(), r.Header.Get("Cf-Access-Jwt-Assertion"), time.Now()); err != nil {
				return err
			}
		}
		value, err := f(r, s.query(r), v)
		if err != nil {
			return err
		}
		switch a := value.(type) {
		case redirect:
			w.Header().Set("Location", string(a))
			w.WriteHeader(http.StatusFound)
			return nil
		case answer:
			return writeJSON(w, a.status, a.value)
		case nil:
			return writeJSON(w, http.StatusNoContent, nil)
		}
		return writeJSON(w, http.StatusOK, value)
	})
}

// answer is a value with a status of its own.
type answer struct {
	status int
	value  any
}

// body reads a request's JSON. Members that nobody asked for are refused.
func body(r *http.Request, into any) error {
	d := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 64<<10))
	d.DisallowUnknownFields()
	if err := d.Decode(into); err != nil {
		return refuse(http.StatusBadRequest, "bad_body", "The body is not what this operation takes: "+err.Error())
	}
	if _, err := d.Token(); err != io.EOF {
		return refuse(http.StatusBadRequest, "bad_body", "There is more after the body.")
	}
	return nil
}

// GitHub is where people sign in.
type GitHub struct {
	ClientID, ClientSecret string
	SiteURL                string // https://github.com
	APIURL                 string // https://api.github.com
}

// signIn is a sign-in under way, kept by the browser under our signature.
type signIn struct {
	State    string    `json:"s"`
	Verifier string    `json:"v"`
	ReturnTo string    `json:"r"`
	Until    time.Time `json:"u"`
}

func (s *Server) seal(v signIn) string {
	text, err := json.Marshal(v)
	if err != nil {
		panic(err) // plain data
	}
	h := hmac.New(sha256.New, derive(s.SessionKey, "sign-in"))
	h.Write(text)
	return base64.RawURLEncoding.EncodeToString(append(h.Sum(nil), text...))
}

func (s *Server) unseal(text string) (v signIn, ok bool) {
	data, err := base64.RawURLEncoding.DecodeString(text)
	if err != nil || len(data) < sha256.Size {
		return v, false
	}
	h := hmac.New(sha256.New, derive(s.SessionKey, "sign-in"))
	h.Write(data[sha256.Size:])
	return v, hmac.Equal(h.Sum(nil), data[:sha256.Size]) && json.Unmarshal(data[sha256.Size:], &v) == nil && time.Now().Before(v.Until)
}

func cookie(name, value string, lasts time.Duration) *http.Cookie {
	c := &http.Cookie{Name: name, Value: value, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: int(lasts.Seconds())}
	if value == "" {
		c.MaxAge = -1
	}
	return c
}

// localPath keeps a redirect on this site.
func localPath(path string) string {
	u, err := url.Parse(path)
	if err != nil || u.IsAbs() || u.Host != "" || !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || strings.ContainsAny(path, "\\\r\n") {
		return "/"
	}
	return path
}

func (s *Server) startSignIn(w http.ResponseWriter, r *http.Request) error {
	q := s.query(r)
	to := localPath(q.text("return_to", 500))
	if err := q.done(); err != nil {
		return err
	}
	w.Header().Set("Cache-Control", "private, no-store")
	if left, reset := s.signIns.take(s.caller(r), 30, time.Now()); left < 0 {
		return refusal(reset)
	}
	v := signIn{State: random(), Verifier: random(), ReturnTo: to, Until: time.Now().Add(signInLasts)}
	http.SetCookie(w, cookie(signInCookie, s.seal(v), signInLasts))
	challenge := sha256.Sum256([]byte(v.Verifier))
	http.Redirect(w, r, s.GitHub.SiteURL+"/login/oauth/authorize?"+url.Values{
		"client_id": {s.GitHub.ClientID}, "redirect_uri": {s.PublicURL + "/v1/auth/github/callback"}, "state": {v.State},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(challenge[:])}, "code_challenge_method": {"S256"}, "allow_signup": {"false"},
	}.Encode(), http.StatusFound)
	return nil
}

func (s *Server) finishSignIn(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "private, no-store")
	q := s.query(r)
	code, state, failure, issuer := q.text("code", 200), q.text("state", 200), q.text("error", 200), q.text("iss", 200)
	q.text("error_description", 1000)
	q.text("error_uri", 1000)
	if err := q.done(); err != nil {
		return err
	}
	expired := refuse(http.StatusBadRequest, "sign_in_expired", "This sign-in is no longer valid. Start again.")
	kept, err := r.Cookie(signInCookie)
	if err != nil {
		return expired
	}
	v, ok := s.unseal(kept.Value)
	// GitHub names itself in iss (RFC 9207), though not in every answer.
	if !ok || !hmac.Equal([]byte(v.State), []byte(state)) || issuer != "" && issuer != s.GitHub.SiteURL+"/login/oauth" {
		return expired
	}
	http.SetCookie(w, cookie(signInCookie, "", 0))
	if failure != "" || code == "" {
		http.Redirect(w, r, v.ReturnTo, http.StatusFound) // they changed their mind
		return nil
	}
	// Clearing a browser cookie does not prevent replay of a signed state until it expires.
	if left, reset := s.signIns.take("callback:"+s.caller(r), 30, time.Now()); left < 0 {
		return refusal(reset)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	user, err := s.GitHub.user(ctx, code, v.Verifier, s.PublicURL+"/v1/auth/github/callback")
	if err != nil {
		slog.Warn("sign-in failed", "error", err)
		return refuse(http.StatusBadGateway, "github_failed", "GitHub did not say who you are. Try again.")
	}
	h := hmac.New(sha256.New, s.AccountKey)
	fmt.Fprint(h, user.ID)
	var account int64
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		// On GitHub a login is one person's at a time. Whoever is still down under it here has given it up, and
		// goes by a name that nobody can have there.
		if _, err := tx.Exec(ctx, `
			UPDATE accounts SET login = 'github:' || github_id, login_key = 'github:' || github_id
			WHERE login_key = $1 AND github_id <> $2`, names.Key(user.Login), user.ID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			INSERT INTO accounts (github_id, github_id_hmac, login, login_key, avatar_url, github_created_at) VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (github_id_hmac) DO UPDATE SET github_id = excluded.github_id, login = excluded.login, login_key = excluded.login_key,
				avatar_url = excluded.avatar_url, deleted_at = NULL
			RETURNING id`, user.ID, h.Sum(nil), user.Login, names.Key(user.Login), user.AvatarURL, user.CreatedAt).Scan(&account)
	})
	if err != nil {
		return err
	}
	token := random()
	if _, err := s.db.Exec(ctx, `INSERT INTO web_sessions (token_hash, account_id, expires_at, ip, user_agent) VALUES ($1, $2, $3, $4, left($5, 200))`,
		hashed(token), account, time.Now().Add(sessionLasts), s.client(r), r.UserAgent()); err != nil {
		return err
	}
	http.SetCookie(w, cookie(sessionCookie, token, sessionLasts))
	http.Redirect(w, r, v.ReturnTo, http.StatusFound)
	return nil
}

type gitHubUser struct {
	ID        int64     `json:"id"`
	Login     string    `json:"login"`
	AvatarURL string    `json:"avatar_url"`
	CreatedAt time.Time `json:"created_at"`
}

// user exchanges a code for who gave it. The access token is used once and forgotten.
func (g *GitHub) user(ctx context.Context, code, verifier, callback string) (*gitHubUser, error) {
	form := url.Values{"client_id": {g.ClientID}, "client_secret": {g.ClientSecret}, "code": {code}, "code_verifier": {verifier}, "redirect_uri": {callback}}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, g.SiteURL+"/login/oauth/access_token", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var token struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}
	if err := fetch(request, &token); err != nil {
		return nil, err
	}
	if token.AccessToken == "" {
		return nil, errors.New("web: GitHub gave no token: " + token.Error)
	}
	if request, err = http.NewRequestWithContext(ctx, http.MethodGet, g.APIURL+"/user", nil); err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+token.AccessToken)
	var user gitHubUser
	if err := fetch(request, &user); err != nil {
		return nil, err
	}
	if user.ID == 0 || user.Login == "" || user.CreatedAt.IsZero() {
		return nil, errors.New("web: GitHub's answer names nobody")
	}
	return &user, nil
}

func fetch(request *http.Request, into any) error {
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "Facetline")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return errors.New("web: " + request.URL.Host + " answered " + response.Status)
	}
	return json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(into)
}

func (s *Server) signOut(r *http.Request, q *query, v *visitor) (any, error) {
	if err := q.done(); err != nil {
		return nil, err
	}
	kept, err := r.Cookie(sessionCookie)
	if err != nil {
		return nil, errSignIn
	}
	_, err = s.db.Exec(r.Context(), `DELETE FROM web_sessions WHERE token_hash = $1`, hashed(kept.Value))
	return nil, err
}

// Access checks the token that Cloudflare Access puts on every request it has let through to the
// staff's paths. Without it, a mistake in the edge's configuration would leave only the session
// between the internet and those paths.
type Access struct {
	Team     string // https://team.cloudflareaccess.com
	Audience string

	mu   sync.Mutex
	at   time.Time
	keys map[string]*rsa.PublicKey
}

var errAccess = refuse(http.StatusForbidden, "edge_sign_in", "Sign in at the edge first.")

func (a *Access) check(ctx context.Context, token string, now time.Time) error {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return errAccess
	}
	var head struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	var claims struct {
		Audience json.RawMessage `json:"aud"`
		Issuer   string          `json:"iss"`
		Expires  int64           `json:"exp"`
		Starts   int64           `json:"nbf"`
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || decode(parts[0], &head) != nil || decode(parts[1], &claims) != nil || head.Alg != "RS256" {
		return errAccess
	}
	key, err := a.key(ctx, head.Kid, now)
	if err != nil {
		return err
	}
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if key == nil || rsa.VerifyPKCS1v15(key, crypto.SHA256, sum[:], signature) != nil {
		return errAccess
	}
	var audiences []string
	if json.Unmarshal(claims.Audience, &audiences) != nil {
		var one string
		if json.Unmarshal(claims.Audience, &one) == nil {
			audiences = []string{one}
		}
	}
	const slack = 60
	if !slices.Contains(audiences, a.Audience) || claims.Issuer != a.Team || now.Unix() > claims.Expires+slack || now.Unix() < claims.Starts-slack {
		return errAccess
	}
	return nil
}

func decode(part string, into any) error {
	text, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		return err
	}
	return json.Unmarshal(text, into)
}

// key returns a signing key by id. The keys change every few weeks: an unknown id makes it look again,
// at most once a minute.
func (a *Access) key(ctx context.Context, id string, now time.Time) (*rsa.PublicKey, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if key := a.keys[id]; key != nil && now.Sub(a.at) < 24*time.Hour || now.Sub(a.at) < time.Minute {
		return a.keys[id], nil
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, a.Team+"/cdn-cgi/access/certs", nil)
	if err != nil {
		return nil, err
	}
	var set struct {
		Keys []struct {
			Kid string `json:"kid"`
			Kty string `json:"kty"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}
	if err := fetch(request, &set); err != nil {
		return nil, err
	}
	a.at, a.keys = now, map[string]*rsa.PublicKey{}
	for _, k := range set.Keys {
		n, err1 := base64.RawURLEncoding.DecodeString(k.N)
		e, err2 := base64.RawURLEncoding.DecodeString(k.E)
		if k.Kty == "RSA" && err1 == nil && err2 == nil {
			a.keys[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}
		}
	}
	return a.keys[id], nil
}
