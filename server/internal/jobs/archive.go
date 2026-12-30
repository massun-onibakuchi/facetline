package jobs

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/klauspost/compress/zstd"

	"github.com/massun-onibakuchi/facetline/server/internal/objects"
)

const (
	archivesAtOnce = 3  // days caught up in one job
	readers        = 16 // records fetched side by side
)

// archive packs the finished days of a ladder that have no archive yet: every record, and one line of
// facts per game. A day waits until all of its games and those of the days before are published, so that
// the archives have no holes, and until no game that began on it is left whose result may come late. They hold ids only. A name in it would outlive the account it belongs to.
func (w *Worker) archive(ctx context.Context, j *job) error {
	rows, err := w.db.Query(ctx, `
		SELECT day FROM (
			SELECT (finished_at AT TIME ZONE 'UTC')::date AS day,
				bool_and(bool_and(published_at IS NOT NULL)) OVER (ORDER BY (finished_at AT TIME ZONE 'UTC')::date) AS published
			FROM games WHERE ladder_id = $1 AND seq IS NOT NULL
				AND finished_at < date_trunc('day', least(now(), (SELECT min(started_at) FROM games WHERE ladder_id = $1 AND status = 'live' AND mode <> 'practice')), 'UTC')
				AND finished_at >= coalesce((SELECT (max(day) + 1)::timestamp AT TIME ZONE 'UTC' FROM archives WHERE ladder_id = $1), '-infinity')
			GROUP BY 1) days
		WHERE published ORDER BY day LIMIT $2`, j.key, archivesAtOnce)
	if err != nil {
		return err
	}
	days, err := pgx.CollectRows(rows, pgx.RowTo[time.Time])
	if err != nil {
		return err
	}
	for _, day := range days {
		if err := w.archiveDay(ctx, j.key, day); err != nil {
			return fmt.Errorf("%s: %w", day.Format(time.DateOnly), err)
		}
	}
	return nil
}

func (w *Worker) archiveDay(ctx context.Context, ladder string, day time.Time) error {
	rows, err := w.db.Query(ctx, `
		SELECT g.id, jsonb_build_object('game_id', g.id, 'seq', g.seq, 'mode', g.mode, 'started_at', g.started_at, 'finished_at', g.finished_at,
			'termination', g.termination, 'decisions', g.decisions, 'turns', g.turns, 'record_sha256', encode(g.record_sha256, 'hex'),
			'seats', jsonb_agg(jsonb_build_object('bot', s.bot_id, 'placement', s.placement, 'prestige', s.prestige, 'purchased_cards', s.purchased_cards,
				'elimination', s.elimination_reason) ORDER BY s.seat))
		FROM games g JOIN game_seats s ON s.game_id = g.id
		WHERE g.ladder_id = $1 AND g.seq IS NOT NULL AND g.finished_at >= $2 AND g.finished_at < $2::timestamptz + interval '1 day'
		GROUP BY g.id ORDER BY g.seq`, ladder, day)
	if err != nil {
		return err
	}
	var ids []int64
	var facts bytes.Buffer
	var id int64
	var line json.RawMessage
	if _, err = pgx.ForEachRow(rows, []any{&id, &line}, func() error {
		ids = append(ids, id)
		facts.Write(line)
		facts.WriteByte('\n')
		return nil
	}); err != nil {
		return err
	}
	var packed bytes.Buffer
	squeezer, err := zstd.NewWriter(&packed, zstd.WithEncoderLevel(zstd.SpeedBetterCompression), zstd.WithEncoderConcurrency(1))
	if err != nil {
		return err
	}
	files := tar.NewWriter(squeezer)
	add := func(name string, text []byte) error {
		// Fixed headers: the same games always give the same archive.
		err := files.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(text)), ModTime: day, Format: tar.FormatPAX})
		if err == nil {
			_, err = files.Write(text)
		}
		return err
	}
	if err := add("games.jsonl", facts.Bytes()); err != nil {
		return err
	}
	for len(ids) > 0 {
		part := ids[:min(len(ids), 16*readers)]
		ids = ids[len(part):]
		texts, err := w.records(ctx, part)
		if err != nil {
			return err
		}
		for i, id := range part {
			if err := add(objects.RecordKey(id), texts[i]); err != nil {
				return err
			}
		}
	}
	if err := files.Close(); err != nil {
		return err
	}
	if err := squeezer.Close(); err != nil {
		return err
	}
	key := fmt.Sprintf("archives/%s/%s.tar.zst", ladder, day.Format(time.DateOnly))
	if err := w.Public.Put(ctx, key, packed.Bytes(), objects.File{Type: "application/zstd", Cache: forever.Cache}); err != nil {
		return err
	}
	sum := sha256.Sum256(packed.Bytes())
	_, err = w.db.Exec(ctx, `
		INSERT INTO archives (ladder_id, day, object_key, sha256, bytes, games)
		SELECT $1, ($2::timestamptz AT TIME ZONE 'UTC')::date, $3, $4, $5, count(*) FROM games
		WHERE ladder_id = $1 AND seq IS NOT NULL AND finished_at >= $2 AND finished_at < $2::timestamptz + interval '1 day'
		ON CONFLICT DO NOTHING`, ladder, day, key, sum[:], packed.Len())
	return err
}

// records reads published records, a few at a time.
func (w *Worker) records(ctx context.Context, ids []int64) ([][]byte, error) {
	texts, errs := make([][]byte, len(ids)), make([]error, len(ids))
	next := make(chan int)
	var all sync.WaitGroup
	for range readers {
		all.Go(func() {
			for i := range next {
				data, err := w.Public.Get(ctx, objects.RecordKey(ids[i]))
				if err == nil {
					texts[i], err = unzip(data)
				}
				errs[i] = err
			}
		})
	}
	for i := range ids {
		next <- i
	}
	close(next)
	all.Wait()
	for i, err := range errs {
		if err != nil {
			return nil, fmt.Errorf("record of game %d: %w", ids[i], err)
		}
	}
	return texts, nil
}
