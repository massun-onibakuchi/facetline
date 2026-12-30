package jobs

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/curve25519"
	"golang.org/x/crypto/nacl/box"
)

// tell notifies an account.
func tell(batch *pgx.Batch, account int64, kind string, payload map[string]any) {
	text, err := json.Marshal(payload)
	if err != nil {
		panic(err) // plain data
	}
	batch.Queue(`
		INSERT INTO jobs (kind, key, payload)
		VALUES ('notify', gen_random_uuid()::text, jsonb_build_object('account_id', $1::bigint, 'kind', $2::text, 'payload', $3::jsonb))`, account, kind, text)
}

// notify writes notifications and hands them to the webhooks that want them. Without an account the
// news is for everybody who has a bot.
func (w *Worker) notify(ctx context.Context, j *job) error {
	var news struct {
		Account *int64          `json:"account_id"`
		Kind    string          `json:"kind"`
		Payload json.RawMessage `json:"payload"`
	}
	if err := json.Unmarshal(j.payload, &news); err != nil || news.Kind == "" {
		return errGiveUp
	}
	// The job goes with the same statement: nobody is told twice.
	_, err := w.db.Exec(ctx, `
		WITH done AS (DELETE FROM jobs WHERE id = $4), told AS (
			INSERT INTO notifications (account_id, kind, payload)
			SELECT a.id, $1, $2 FROM accounts a
			WHERE a.role <> 'system' AND a.deleted_at IS NULL
				AND CASE WHEN $3::bigint IS NULL THEN EXISTS (SELECT FROM bots b WHERE b.account_id = a.id AND b.status <> 'retired') ELSE a.id = $3 END
			RETURNING id, account_id)
		INSERT INTO jobs (kind, key)
		SELECT 'webhook', h.id || ':' || t.id FROM told t JOIN webhooks h ON h.account_id = t.account_id
		WHERE h.disabled_at IS NULL AND $1 = ANY(h.kinds)`, news.Kind, []byte(news.Payload), news.Account, j.id)
	return err
}

const (
	webhookAttempts = 6 // over about five minutes
	webhookPatience = 20
	webhooksPerDay  = 1000
)

// webhook delivers one notification to one address.
func (w *Worker) webhook(ctx context.Context, j *job) error {
	var hook, note int64
	if _, err := fmt.Sscanf(j.key, "%d:%d", &hook, &note); err != nil {
		return errGiveUp
	}
	var address, kind string
	var sealed []byte
	var payload json.RawMessage
	var at time.Time
	var today int
	err := w.db.QueryRow(ctx, `
		SELECT h.url, h.secret_ciphertext, n.kind, n.payload, n.created_at,
			(SELECT count(*) FROM notifications m WHERE m.account_id = h.account_id AND m.id <= n.id AND m.created_at > n.created_at - interval '1 day' AND m.kind = ANY(h.kinds))
		FROM webhooks h JOIN notifications n ON n.id = $2 WHERE h.id = $1 AND h.disabled_at IS NULL`, hook, note).
		Scan(&address, &sealed, &kind, &payload, &at, &today)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && today > webhooksPerDay {
		return nil
	}
	if err != nil {
		return err
	}
	lock := new([32]byte)
	curve25519.ScalarBaseMult(lock, w.WebhookKey)
	secret, ok := box.OpenAnonymous(nil, sealed, lock, w.WebhookKey)
	if !ok {
		return fmt.Errorf("%w: the secret of webhook %d does not open with this key", errGiveUp, hook)
	}
	body, err := json.Marshal(map[string]any{"id": note, "kind": kind, "created_at": at.UTC(), "read": false, "payload": payload})
	if err != nil {
		return err
	}
	if err := deliver(ctx, address, body, secret); err != nil {
		if j.attempts < webhookAttempts {
			return err
		}
		if _, err := w.db.Exec(ctx, `
			UPDATE webhooks SET consecutive_failures = consecutive_failures + 1,
				disabled_at = CASE WHEN consecutive_failures + 1 >= $2 THEN now() END WHERE id = $1`, hook, webhookPatience); err != nil {
			return err
		}
		return fmt.Errorf("%w: %w", errGiveUp, err)
	}
	_, err = w.db.Exec(ctx, `UPDATE webhooks SET consecutive_failures = 0 WHERE id = $1 AND consecutive_failures > 0`, hook)
	return err
}

// signature is the value of X-Facetline-Signature: when the message was sent, and the HMAC-SHA256 of that
// time, a dot and the body.
func signature(body, secret []byte, at time.Time) string {
	stamp := strconv.FormatInt(at.Unix(), 10)
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(stamp + "."))
	h.Write(body)
	return "t=" + stamp + ",v1=" + hex.EncodeToString(h.Sum(nil))
}

// hooks sends webhooks. It connects to public addresses only, whatever a name resolves to at that
// moment, and follows no redirects.
var hooks = &http.Client{
	Timeout:       10 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	Transport: &http.Transport{
		DialContext:         (&net.Dialer{Timeout: 5 * time.Second, Control: publicOnly}).DialContext,
		TLSHandshakeTimeout: 5 * time.Second, DisableKeepAlives: true, MaxResponseHeaderBytes: 16 << 10,
	},
}

func publicOnly(_, address string, _ syscall.RawConn) error {
	to, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	if !public(to.Addr()) || to.Port() != 443 {
		return errors.New("jobs: not a public address")
	}
	return nil
}

var reserved = func() (all []netip.Prefix) {
	for _, p := range []string{
		"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24",
		"240.0.0.0/4", "64:ff9b::/96", "64:ff9b:1::/48", "100::/64", "2001::/23", "2001:db8::/32", "2002::/16", "3fff::/20", "5f00::/16",
	} {
		all = append(all, netip.MustParsePrefix(p))
	}
	return all
}()

// public reports whether an address belongs to the public internet.
func public(a netip.Addr) bool {
	a = a.Unmap()
	if !a.IsGlobalUnicast() || a.IsPrivate() {
		return false
	}
	for _, p := range reserved {
		if p.Contains(a) {
			return false
		}
	}
	return true
}

func deliver(ctx context.Context, address string, body, secret []byte) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, address, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("User-Agent", "Facetline-Webhook/1")
	request.Header.Set("X-Facetline-Signature", signature(body, secret, time.Now()))
	response, err := hooks.Do(request)
	if failed := (*url.Error)(nil); errors.As(err, &failed) {
		return failed.Err // without the address, which may hold a secret and would end up in the log
	} else if err != nil {
		return err
	}
	defer response.Body.Close()
	io.Copy(io.Discard, io.LimitReader(response.Body, 16<<10))
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return fmt.Errorf("jobs: the webhook answered %d", response.StatusCode)
	}
	return nil
}
