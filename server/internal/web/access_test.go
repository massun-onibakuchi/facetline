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
