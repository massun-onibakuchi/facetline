package web

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"
	"unicode/utf8"
)

// query reads the parameters of a request. The first thing wrong with them is kept in err. A
// parameter nobody asks for is wrong as well: with it, one answer would have countless addresses, and
// each would miss the CDN.
type query struct {
	r      *http.Request
	values url.Values
	seen   []string
	err    *problem
	signer []byte
}

func (s *Server) query(r *http.Request) *query {
	return &query{r: r, values: r.URL.Query(), signer: s.cursorKey}
}

func (q *query) fail(name, detail string) {
	if q.err == nil {
		q.err = refuse(http.StatusBadRequest, "bad_parameter", name+": "+detail)
	}
}

// done returns what is wrong once every parameter has been read.
func (q *query) done() error {
	for name := range q.values {
		if !slices.Contains(q.seen, name) {
			q.fail(name, "there is no such parameter")
		}
	}
	if q.err != nil {
		return q.err
	}
	return nil
}

func (q *query) all(name string, most int) []string {
	q.seen = append(q.seen, name)
	values := q.values[name]
	if len(values) > most {
		q.fail(name, "at most "+strconv.Itoa(most)+" are taken")
		return nil
	}
	return values
}

func (q *query) text(name string, longest int) string {
	values := q.all(name, 1)
	if len(values) == 0 {
		return ""
	}
	if !utf8.ValidString(values[0]) || utf8.RuneCountInString(values[0]) > longest {
		q.fail(name, "too long")
		return ""
	}
	return values[0]
}

func (q *query) choice(name, otherwise string, choices ...string) string {
	value := q.text(name, 40)
	if value == "" && !q.values.Has(name) {
		return otherwise
	}
	if !slices.Contains(choices, value) {
		q.fail(name, "not one of the choices")
	}
	return value
}

// number returns a number within bounds, or nil without the parameter.
func (q *query) number(name string, least, most int) *int {
	if value := q.text(name, 20); q.values.Has(name) {
		n, err := strconv.Atoi(value)
		if err != nil || n < least || n > most {
			q.fail(name, "want a number from "+strconv.Itoa(least)+" to "+strconv.Itoa(most))
		}
		return &n
	}
	return nil
}

func (q *query) flag(name string) *bool {
	switch q.choice(name, "", "true", "false") {
	case "true":
		return new(true)
	case "false":
		return new(false)
	}
	return nil
}

func (q *query) ids(name string, most int) []int64 {
	var ids []int64
	for _, value := range q.all(name, most) {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil || id < 1 {
			q.fail(name, "want an id")
		}
		ids = append(ids, id)
	}
	return ids
}

func (q *query) time(name string) *time.Time {
	if value := q.text(name, 40); value != "" {
		t, err := time.Parse(time.RFC3339, value)
		if err != nil {
			q.fail(name, "want a time like 2027-01-31T09:00:00Z")
		}
		return &t
	}
	return nil
}

func (q *query) limit() int {
	if n := q.number("limit", 1, 100); n != nil {
		return *n
	}
	return 30
}

// period returns how long ago the period begins.
func (q *query) period(now time.Time) (name string, from time.Time) {
	name = q.choice("period", "30d", "7d", "30d", "90d", "1y")
	switch name {
	case "7d":
		return name, now.AddDate(0, 0, -7)
	case "90d":
		return name, now.AddDate(0, 0, -90)
	case "1y":
		return name, now.AddDate(-1, 0, 0)
	}
	return name, now.AddDate(0, 0, -30)
}

// cursor reads where the last page ended into v and reports whether there was one. It has to be a
// cursor of the same path with the same filters.
func (q *query) cursor(v any) bool {
	text := q.text("cursor", 400)
	if text == "" {
		return false
	}
	data, err := base64.RawURLEncoding.DecodeString(text)
	if err != nil || len(data) < 16 || !hmac.Equal(data[:16], q.sign(data[16:])) || json.Unmarshal(data[16:], v) != nil {
		q.fail("cursor", "not a cursor of this list")
		return false
	}
	return true
}

// next makes the cursor that follows a page ending at v.
func (q *query) next(v any) *string {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err) // cursors are plain data
	}
	text := base64.RawURLEncoding.EncodeToString(append(q.sign(data), data...))
	return &text
}

func (q *query) sign(data []byte) []byte {
	h := hmac.New(sha256.New, q.signer)
	h.Write([]byte(q.r.URL.Path + "\x00"))
	filters := url.Values{}
	for name, values := range q.values {
		if name != "cursor" && name != "limit" {
			filters[name] = values
		}
	}
	h.Write([]byte(filters.Encode() + "\x00"))
	h.Write(data)
	return h.Sum(nil)[:16]
}

// pathID reads an id from the path.
func pathID(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id < 1 {
		return 0, errNotFound
	}
	return id, nil
}
