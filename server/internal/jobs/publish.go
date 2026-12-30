package jobs

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/objects"
	"github.com/massun-onibakuchi/facetline/server/internal/replay"
)

var (
	// A published file never changes.
	forever = objects.File{Type: "application/json", Encoding: "gzip", Cache: "public, max-age=31536000, immutable"}
	// Reports may lose a note on the order of staff, so nobody keeps them for long.
	forHours = objects.File{Type: "application/json", Encoding: "gzip", Cache: "public, max-age=3600, s-maxage=86400"}
	private  = objects.File{Type: "application/json", Encoding: "gzip", Cache: "private, max-age=300"}
)

func zip(text []byte) []byte {
	var b bytes.Buffer
	z, _ := gzip.NewWriterLevel(&b, gzip.BestCompression)
	z.Write(text)
	z.Close()
	return b.Bytes()
}

func unzip(data []byte) ([]byte, error) {
	z, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return io.ReadAll(z)
}

// publish turns what the arena left of a finished game into its public files. It replays the record
// first: a record that does not lead to the result the arena stored is not published.
func (w *Worker) publish(ctx context.Context, j *job) error {
	id, err := strconv.ParseInt(j.key, 10, 64)
	if err != nil {
		return errGiveUp
	}
	var kept, reports []byte
	var arena json.RawMessage
	var mode string
	var startedAt time.Time
	var places []int16
	err = w.db.QueryRow(ctx, `
		SELECT s.record, s.arena_facts, s.reports, g.mode::text, g.started_at,
			(SELECT array_agg(placement ORDER BY seat) FROM game_seats WHERE game_id = g.id)
		FROM record_spool s JOIN games g ON g.id = s.game_id WHERE s.game_id = $1`, id).
		Scan(&kept, &arena, &reports, &mode, &startedAt, &places)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // published already
	}
	if err != nil {
		return err
	}
	text, err := unzip(kept)
	if err != nil {
		return err
	}
	record, err := engine.ParseRecord(text)
	if err != nil {
		w.mismatch.Inc()
		return err
	}
	counted := newTally(len(places))
	ref, bundle, err := replay.Bundle(record, id, startedAt, counted.watch)
	if err == nil {
		for seat, place := range ref.Result().Placements {
			if int16(place) != places[seat] {
				err = errors.New("the record leads to other placements than the arena stored")
			}
		}
	}
	if err != nil {
		w.mismatch.Inc()
		return fmt.Errorf("game %d: %w", id, err)
	}
	published := record.AppendJSON(nil, arena)
	sum := sha256.Sum256(published)

	store, prefix, kind, kindReports := w.Public, "", forever, forHours
	if mode == "practice" {
		store, prefix, kind, kindReports = w.Private, objects.Practice, private, private
	}
	if err := store.Put(ctx, prefix+objects.RecordKey(id), zip(published), kind); err != nil {
		return err
	}
	if err := store.Put(ctx, prefix+objects.ReplayKey(id), zip(bundle), kind); err != nil {
		return err
	}
	if reports != nil {
		if err := store.Put(ctx, prefix+objects.ReportsKey(id), reports, kindReports); err != nil {
			return err
		}
	}
	var comeback *int
	winners := 0
	for seat, place := range places {
		if place == 1 {
			winners++
			comeback = &counted.seats[seat].MaxDeficit
		}
	}
	if winners > 1 {
		comeback = nil
	}
	return pgx.BeginFunc(ctx, w.db, func(tx pgx.Tx) error {
		batch := &pgx.Batch{}
		batch.Queue(`UPDATE games SET published_at = now(), record_sha256 = $2, has_reports = $3, comeback_deficit = $4 WHERE id = $1`,
			id, sum[:], reports != nil, comeback)
		if mode != "practice" {
			for seat, f := range counted.seats {
				batch.Queue(`
					INSERT INTO game_seat_facts (game_id, seat, facts_version, own_turns, forced_passes, takes_distinct, takes_double,
						buys_market, buys_reserved, reserves_visible, reserves_blind, reserves_visible_bought, reserves_blind_bought,
						purchases_tier1, purchases_tier2, purchases_tier3, gems_taken, gems_returned, gold_received, gold_spent, gold_returned,
						card_prestige, noble_prestige, max_deficit)
					VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24)`,
					id, seat, factsVersion, f.OwnTurns, f.ForcedPasses, f.TakesDistinct, f.TakesDouble, f.BuysMarket, f.BuysReserved,
					f.ReservesVisible, f.ReservesBlind, f.ReservesVisibleBought, f.ReservesBlindBought, f.Purchases[0], f.Purchases[1], f.Purchases[2],
					f.GemsTaken, f.GemsReturned, f.GoldReceived, f.GoldSpent, f.GoldReturned, f.CardPrestige, f.NoblePrestige, f.MaxDeficit)
			}
		}
		batch.Queue(`DELETE FROM record_spool WHERE game_id = $1`, id)
		return tx.SendBatch(ctx, batch).Close()
	})
}

// PublishCatalog writes the card catalog that records refer to.
func (w *Worker) PublishCatalog(ctx context.Context) error {
	return w.Public.Put(ctx, objects.CatalogKey(engine.CatalogSHA256), zip(engine.CatalogJSON()), forever)
}

// redact rewrites a reports file without the notes of one seat, on the order of staff, and removes the
// old copy from the CDN.
func (w *Worker) redact(ctx context.Context, j *job) error {
	var order struct {
		GameID int64 `json:"game_id"`
		Seat   uint8 `json:"seat"`
	}
	if err := json.Unmarshal(j.payload, &order); err != nil {
		return errGiveUp
	}
	data, err := w.Public.Get(ctx, objects.ReportsKey(order.GameID))
	if errors.Is(err, objects.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	text, err := unzip(data)
	if err != nil {
		return err
	}
	var file struct {
		Format  string `json:"format"`
		GameID  int64  `json:"game_id"`
		Reports []struct {
			Decision uint32                     `json:"decision"`
			Seat     uint8                      `json:"seat"`
			Report   map[string]json.RawMessage `json:"report"`
		} `json:"reports"`
	}
	if err := json.Unmarshal(text, &file); err != nil {
		return err
	}
	for _, r := range file.Reports {
		if r.Seat == order.Seat {
			delete(r.Report, "note")
		}
	}
	if text, err = json.Marshal(file); err != nil {
		return err
	}
	if err := w.Public.Put(ctx, objects.ReportsKey(order.GameID), zip(text), forHours); err != nil {
		return err
	}
	if w.Purge != nil {
		return w.Purge(ctx, w.DataURL+"/"+objects.ReportsKey(order.GameID))
	}
	return nil
}
