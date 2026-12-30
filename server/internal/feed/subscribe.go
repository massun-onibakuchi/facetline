package feed

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// Subscribe follows the stream at url and hands every message to handle, starting over whenever the
// stream breaks: each new stream begins with a Sync. connected is told when a stream is up or lost.
// It returns when ctx ends.
func Subscribe(ctx context.Context, url string, connected func(bool), handle func(*Message) error) {
	for wait := 100 * time.Millisecond; ctx.Err() == nil; {
		started := time.Now()
		read(ctx, url, connected, handle)
		connected(false)
		if time.Since(started) > 10*time.Second {
			wait = 100 * time.Millisecond
		}
		select {
		case <-ctx.Done():
		case <-time.After(wait):
		}
		wait = min(2*wait, 2*time.Second)
	}
}

func read(ctx context.Context, url string, connected func(bool), handle func(*Message) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	quiet := time.AfterFunc(3*heartbeat, cancel)
	defer quiet.Stop()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("feed: status %d", response.StatusCode)
	}
	lines := bufio.NewReaderSize(response.Body, 64<<10)
	var long []byte
	for {
		part, err := lines.ReadSlice('\n')
		if errors.Is(err, bufio.ErrBufferFull) {
			long = append(long, part...)
			continue
		}
		if err != nil {
			return err
		}
		quiet.Reset(3 * heartbeat)
		line := part
		if len(long) > 0 {
			line = append(long, part...)
			long = nil
		}
		if line = bytes.TrimSpace(line); len(line) == 0 {
			continue
		}
		var m Message
		if err := json.Unmarshal(line, &m); err != nil {
			return err
		}
		if m.Sync != nil {
			connected(true)
		}
		if err := handle(&m); err != nil {
			return err
		}
	}
}
