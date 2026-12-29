// Package objects keeps files in a bucket of an S3-compatible service.
package objects

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Bucket is one bucket, seen with one key.
type Bucket struct {
	Endpoint  string // https://host
	Name      string
	Region    string // "auto" where the service has none
	KeyID     string
	SecretKey string
}

// ErrNotFound is returned for a file that does not exist.
var ErrNotFound = errors.New("objects: no such file")

// File is what goes with a file's bytes.
type File struct {
	Type     string // Content-Type
	Encoding string // Content-Encoding, if the bytes are compressed
	Cache    string // Cache-Control
}

var client = &http.Client{Timeout: 5 * time.Minute, Transport: &http.Transport{
	MaxIdleConnsPerHost: 32, IdleConnTimeout: 90 * time.Second, TLSHandshakeTimeout: 10 * time.Second, ResponseHeaderTimeout: time.Minute,
	DisableCompression: true, // the bytes are wanted as they are kept
}}

// Put writes a file, replacing one that exists.
func (b *Bucket) Put(ctx context.Context, key string, body []byte, f File) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodPut, b.url(key), bytes.NewReader(body))
	if err != nil {
		return err
	}
	sum := sha256.Sum256(body)
	for name, value := range map[string]string{"Content-Type": f.Type, "Content-Encoding": f.Encoding, "Cache-Control": f.Cache} {
		if value != "" {
			request.Header.Set(name, value)
		}
	}
	response, err := b.do(request, hex.EncodeToString(sum[:]))
	if err != nil {
		return err
	}
	return response.Body.Close()
}

// Get reads a whole file, as it is kept.
func (b *Bucket) Get(ctx context.Context, key string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, b.url(key), nil)
	if err != nil {
		return nil, err
	}
	response, err := b.do(request, emptySum)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	return io.ReadAll(response.Body)
}

// Link returns a URL that lets anybody read a file for a while.
func (b *Bucket) Link(key string, valid time.Duration, now time.Time) string {
	u, _ := url.Parse(b.url(key))
	date := now.UTC().Format(stamp)
	query := url.Values{
		"X-Amz-Algorithm": {algorithm}, "X-Amz-Credential": {b.KeyID + "/" + b.scope(date)}, "X-Amz-Date": {date},
		"X-Amz-Expires": {strconv.Itoa(int(valid.Seconds()))}, "X-Amz-SignedHeaders": {"host"},
	}
	canonical := strings.Join([]string{http.MethodGet, u.EscapedPath(), encode(query), "host:" + u.Host + "\n", "host", "UNSIGNED-PAYLOAD"}, "\n")
	return u.String() + "?" + encode(query) + "&X-Amz-Signature=" + b.sign(canonical, date)
}

func (b *Bucket) url(key string) string {
	parts := strings.Split(key, "/")
	for i, p := range parts {
		parts[i] = escape(p)
	}
	return strings.TrimSuffix(b.Endpoint, "/") + "/" + b.Name + "/" + strings.Join(parts, "/")
}

// AWS Signature Version 4.
const (
	algorithm = "AWS4-HMAC-SHA256"
	stamp     = "20060102T150405Z"
	emptySum  = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
)

func (b *Bucket) do(request *http.Request, sum string) (*http.Response, error) {
	date := time.Now().UTC().Format(stamp)
	request.Header.Set("X-Amz-Date", date)
	request.Header.Set("X-Amz-Content-Sha256", sum)
	names := []string{"host"}
	for name := range request.Header {
		names = append(names, strings.ToLower(name))
	}
	slices.Sort(names)
	var headers strings.Builder
	for _, name := range names {
		value := request.Header.Get(name)
		if name == "host" {
			value = request.URL.Host
		}
		headers.WriteString(name + ":" + strings.TrimSpace(value) + "\n")
	}
	signed := strings.Join(names, ";")
	canonical := strings.Join([]string{request.Method, request.URL.EscapedPath(), "", headers.String(), signed, sum}, "\n")
	request.Header.Set("Authorization", fmt.Sprintf("%s Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		algorithm, b.KeyID, b.scope(date), signed, b.sign(canonical, date)))
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode < 300 {
		return response, nil
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	text, _ := io.ReadAll(io.LimitReader(response.Body, 512))
	return nil, fmt.Errorf("objects: %s %s: %s: %s", request.Method, request.URL.Path, response.Status, text)
}

func (b *Bucket) scope(date string) string { return date[:8] + "/" + b.Region + "/s3/aws4_request" }

func (b *Bucket) sign(canonical, date string) string {
	sum := sha256.Sum256([]byte(canonical))
	key := []byte("AWS4" + b.SecretKey)
	for _, part := range []string{date[:8], b.Region, "s3", "aws4_request"} {
		key = mac(key, part)
	}
	return hex.EncodeToString(mac(key, strings.Join([]string{algorithm, date, b.scope(date), hex.EncodeToString(sum[:])}, "\n")))
}

func mac(key []byte, text string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(text))
	return h.Sum(nil)
}

// encode writes a query as the signature wants it: sorted, with %20 for a space.
func encode(query url.Values) string { return strings.ReplaceAll(query.Encode(), "+", "%20") }

// escape percent-encodes everything but the characters that the signature leaves alone.
func escape(s string) string {
	var b strings.Builder
	for i := range len(s) {
		switch c := s[i]; {
		case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9', c == '-', c == '_', c == '.', c == '~':
			b.WriteByte(c)
		default:
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}
