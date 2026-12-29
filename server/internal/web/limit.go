package web

import (
	"net/http"
	"strconv"
	"sync"
	"time"
)

// limiter counts what everybody has asked for in the current window. Windows are fixed: the count
// starts over for all at once.
type limiter struct {
	window time.Duration
	mu     sync.Mutex
	until  time.Time
	counts map[string]int
}

func newLimiter(window time.Duration) *limiter {
	return &limiter{window: window, counts: map[string]int{}}
}

// take counts one request and returns how many are left of most, -1 for one too many, and when the
// window ends.
func (l *limiter) take(who string, most int, now time.Time) (left int, reset time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !now.Before(l.until) {
		clear(l.counts)
		l.until = now.Add(l.window)
	}
	if l.counts[who] < most {
		l.counts[who]++
		return most - l.counts[who], l.until.Sub(now)
	}
	return -1, l.until.Sub(now)
}

var errTooMany = refuse(http.StatusTooManyRequests, "rate_limited", "Too many requests.")

// refusal is the answer to a request over a limit.
func refusal(reset time.Duration) error {
	p := *errTooMany
	p.Retry = reset + time.Second
	return &p
}

// tell writes how much of a limit is left. Only answers to one account carry it: a shared one would
// tell everybody what somebody else has left.
func tell(w http.ResponseWriter, most, left int, reset time.Duration) {
	h := w.Header()
	h.Set("RateLimit-Limit", strconv.Itoa(most))
	h.Set("RateLimit-Remaining", strconv.Itoa(max(left, 0)))
	h.Set("RateLimit-Reset", strconv.Itoa(int(reset.Seconds())+1))
}
