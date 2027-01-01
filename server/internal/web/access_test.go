package web

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestAccess(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	other, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	encode := base64.RawURLEncoding.EncodeToString
	team := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/cdn-cgi/access/certs" {
			t.Errorf("asked for %s", r.URL.Path)
		}
		fmt.Fprintf(w, `{"keys":[{"kid":"one","kty":"RSA","alg":"RS256","n":%q,"e":"AQAB"}]}`, encode(key.N.Bytes()))
	}))
	defer team.Close()
	now := time.Now()
	token := func(change func(head, claims map[string]any), key *rsa.PrivateKey) string {
		head := map[string]any{"alg": "RS256", "kid": "one"}
		claims := map[string]any{"aud": []string{"staff"}, "iss": team.URL, "exp": now.Add(time.Hour).Unix(), "nbf": now.Unix()}
		if change != nil {
			change(head, claims)
		}
		h, _ := json.Marshal(head)
		c, _ := json.Marshal(claims)
		text := encode(h) + "." + encode(c)
		sum := sha256.Sum256([]byte(text))
		signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
		if err != nil {
			t.Fatal(err)
		}
		return text + "." + encode(signature)
	}
	set := func(name string, value any) func(head, claims map[string]any) {
		return func(head, claims map[string]any) {
			if _, ok := head[name]; ok {
				head[name] = value
			} else {
				claims[name] = value
			}
		}
	}
	access := &Access{Team: team.URL, Audience: "staff"}
	if err := access.check(t.Context(), token(nil, key), now); err != nil {
		t.Errorf("a good token: %v", err)
	}
	for name, bad := range map[string]string{
		"nothing":            "",
		"another signature":  token(nil, other),
		"an unknown key":     token(set("kid", "two"), key),
		"no algorithm":       token(set("alg", "none"), key),
		"another audience":   token(set("aud", []string{"public"}), key),
		"another team":       token(set("iss", "https://other.test"), key),
		"an expired session": token(set("exp", now.Add(-time.Hour).Unix()), key),
	} {
		if access.check(t.Context(), bad, now) == nil {
			t.Errorf("%s was let through", name)
		}
	}
}

func TestSignInReplayBudget(t *testing.T) {
	var exchanges atomic.Int32
	github := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		exchanges.Add(1)
		fmt.Fprint(w, `{"error":"bad_verification_code"}`)
	}))
	defer github.Close()
	s := &Server{Config: Config{GitHub: GitHub{SiteURL: github.URL}}, signIns: newLimiter(10 * time.Minute)}
	state := s.seal(signIn{State: "test", Until: time.Now().Add(time.Minute)})
	callback := func(address string) error {
		r := httptest.NewRequest("GET", "/v1/auth/github/callback?state=test&code=used", nil)
		r.RemoteAddr = address
		r.AddCookie(cookie(signInCookie, state, signInLasts))
		return s.finishSignIn(httptest.NewRecorder(), r)
	}
	for range 30 {
		callback("192.0.2.1:1234")
	}
	err := callback("192.0.2.1:5678")
	if p, ok := err.(*problem); !ok || p.Retry <= 0 || exchanges.Load() != 30 {
		t.Fatalf("replayed callback: %v, %d exchanges", err, exchanges.Load())
	}
	callback("192.0.2.2:1234")
	if exchanges.Load() != 31 {
		t.Fatal("another caller was blocked")
	}
}
