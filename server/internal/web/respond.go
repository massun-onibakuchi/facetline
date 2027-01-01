package web

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// problem is an answer that is not the wanted one, as RFC 9457 describes it.
type problem struct {
	Status int
	Code   string
	Detail string
	Retry  time.Duration // for Retry-After, if not zero
}

func (p *problem) Error() string { return p.Code + ": " + p.Detail }

func refuse(status int, code, detail string) *problem {
	return &problem{Status: status, Code: code, Detail: detail}
}

var (
	errNotFound = refuse(http.StatusNotFound, "not_found", "There is nothing here.")
	errBusy     = &problem{Status: http.StatusServiceUnavailable, Code: "busy", Detail: "The server has too much to do for this right now.", Retry: 5 * time.Second}
)

// asProblem turns any error into what the client is told.
func asProblem(r *http.Request, err error) *problem {
	var p *problem
	if errors.As(err, &p) {
		return p
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return errNotFound
	}
	var refused *pgconn.PgError
	const canceled = "57014"
	if errors.Is(err, context.DeadlineExceeded) || errors.As(err, &refused) && refused.Code == canceled {
		return errBusy
	}
	if r.Context().Err() == nil {
		slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	}
	return refuse(http.StatusInternalServerError, "internal", "Something went wrong here.")
}

func writeProblem(w http.ResponseWriter, p *problem) {
	h := w.Header()
	h.Del("ETag")
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Type", "application/problem+json")
	if p.Retry > 0 {
		h.Set("Retry-After", strconv.Itoa(int(p.Retry.Seconds()+0.5)))
	}
	w.WriteHeader(p.Status)
	json.NewEncoder(w).Encode(map[string]any{
		"type": "about:blank", "title": http.StatusText(p.Status), "status": p.Status, "code": p.Code, "detail": p.Detail,
	})
}

// writeJSON answers with a value. A nil value is an empty answer.
func writeJSON(w http.ResponseWriter, status int, value any) error {
	if value == nil {
		w.WriteHeader(status)
		return nil
	}
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, err = w.Write(body)
	return err
}

// share answers with a value that the CDN may keep for a while and that a client can ask to be told
// about only when it changes.
func share(w http.ResponseWriter, r *http.Request, keep time.Duration, value any) error {
	body, ok := value.([]byte)
	if !ok {
		var err error
		if body, err = json.Marshal(value); err != nil {
			return err
		}
	}
	sum := sha256.Sum256(body)
	tag := `"` + base64.RawURLEncoding.EncodeToString(sum[:12]) + `"`
	h := w.Header()
	h.Set("ETag", tag)
	h.Set("Cache-Control", fmt.Sprintf("public, max-age=%d", int(keep.Seconds())))
	for _, known := range strings.Split(r.Header.Get("If-None-Match"), ",") {
		if known = strings.TrimSpace(known); known == tag || known == "W/"+tag || known == "*" {
			w.WriteHeader(http.StatusNotModified)
			return nil
		}
	}
	h.Set("Content-Type", "application/json")
	h.Set("Vary", "Accept-Encoding")
	if len(body) < 1024 || !takesGzip(r) {
		_, err := w.Write(body)
		return err
	}
	h.Set("Content-Encoding", "gzip")
	h.Set("ETag", "W/"+tag) // the same value, not the same bytes
	z := gzip.NewWriter(w)
	if _, err := z.Write(body); err != nil {
		return err
	}
	return z.Close()
}

// unmarshalNumbers decodes JSON without turning ids into floating-point numbers.
func unmarshalNumbers(text []byte, into any) error {
	d := json.NewDecoder(bytes.NewReader(text))
	d.UseNumber()
	return d.Decode(into)
}
