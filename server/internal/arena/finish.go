package arena

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/conduct"
	"github.com/massun-onibakuchi/facetline/server/internal/objects"
	"github.com/massun-onibakuchi/facetline/server/internal/rating"
	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

// StandinPolicy names the policy that decides for eliminated seats: any legal move, all as likely.
const StandinPolicy = "standin-uniform-v1"

// outcome is all the database learns about a finished game.
type outcome struct {
	opening    *opening
	finishedAt time.Time
	record     []byte // gzip of the record without its arena facts
	reports    []byte // gzip of the reports file, or nil
	result     *engine.Result
	decisions  int
	turns      int
	seats      []seatOutcome
	penalties  []penalty
}

type seatOutcome struct {
	order    int // of its elimination, 0 if it stayed
	reason   *string
	decision *uint32
	at       *time.Time
	usedMS   int64
	refused  int // malformed and illegal submissions
	reports  int
}

func zip(text []byte) []byte {
	var b bytes.Buffer
	z, _ := gzip.NewWriterLevel(&b, gzip.BestCompression)
	z.Write(text)
	z.Close()
	return b.Bytes()
}

// settled is what the bots of a finished game are told, and what the arena remembers about them.
type settled struct {
	Bot, Owner    int64
	Name, Login   string
	Before, After *float64
}

// finish stores a finished game: its place in the result log, its seats, the quick ratings, the
// penalties it caused and its record, all or nothing. A repeated call finds the game finished and
// changes nothing.
func (s store) finish(ctx context.Context, o *outcome, quick *rating.QuickConstants) ([]settled, error) {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error { return finishTx(ctx, tx, o, quick) })
	if err != nil && !errors.Is(err, errFinished) {
		return nil, err
	}
	rows, err := s.db.Query(ctx, `
		SELECT b.id, b.account_id, b.name, a.login, q.mu_before, q.mu_after
		FROM game_seats s JOIN games g ON g.id = s.game_id JOIN bots b ON b.id = s.bot_id JOIN accounts a ON a.id = b.account_id
		LEFT JOIN quick_rating_log q ON q.ladder_id = g.ladder_id AND q.seq = g.seq AND q.seat = s.seat
		WHERE s.game_id = $1 ORDER BY s.seat`, o.opening.GameID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[settled])
}

var errFinished = errors.New("arena: the game is finished already")

func finishTx(ctx context.Context, tx pgx.Tx, o *outcome, quick *rating.QuickConstants) error {
	g := o.opening
	rated := g.Mode != practice
	var seq *int64
	if rated {
		// The lock on the ladder's row makes this the log's only writer until the commit.
		if err := tx.QueryRow(ctx, `UPDATE ladders SET next_seq = next_seq + 1 WHERE id = $1 RETURNING next_seq - 1`, g.Ladder).Scan(&seq); err != nil {
			return err
		}
	}
	bots := make([]int64, len(g.Seats))
	for i, s := range g.Seats {
		bots[i] = s.Bot
	}
	var upset *float64
	var seats []rating.Seat
	if rated {
		var err error
		if seats, err = lockRatings(ctx, tx, g.Ladder, bots, quick); err != nil {
			return err
		}
		upset = winnersChance(seats, o.result.Placements)
	}
	tag, err := tx.Exec(ctx, `
		UPDATE games SET status = 'finished', finished_at = $2, termination = $3, decisions = $4, turns = $5, seq = $6, upset_p = $7
		WHERE id = $1 AND status = 'live'`,
		g.GameID, o.finishedAt, o.result.Termination.String(), o.decisions, o.turns, seq, upset)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errFinished
	}
	batch := &pgx.Batch{}
	for i, s := range o.seats {
		batch.Queue(`
			INSERT INTO game_seats (game_id, seat, bot_id, mode, finished_at, placement, prestige, purchased_cards, elimination_order,
				elimination_reason, elimination_decision, eliminated_at, used_ms, illegal_submissions, reports)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`,
			g.GameID, i, bots[i], g.Mode, o.finishedAt, o.result.Placements[i], o.result.Prestige[i], o.result.Purchased[i], s.order,
			s.reason, s.decision, s.at, s.usedMS, s.refused, s.reports)
	}
	if rated {
		after := quick.After(seats, o.result.Placements, o.finishedAt)
		done := map[int64]bool{}
		for i, r := range after {
			if !done[bots[i]] {
				done[bots[i]] = true
				eliminated := 0
				if o.seats[i].order > 0 {
					eliminated = 1
				}
				batch.Queue(`
					INSERT INTO quick_ratings AS q (bot_id, mu, sigma, provisional, games, eliminations, last_seq, last_game_at)
					VALUES ($1, $2, $3, $4, 1, $5, $6, $7)
					ON CONFLICT (bot_id) DO UPDATE SET mu = excluded.mu, sigma = excluded.sigma, provisional = excluded.provisional,
						games = q.games + 1, eliminations = q.eliminations + excluded.eliminations,
						last_seq = excluded.last_seq, last_game_at = excluded.last_game_at`,
					bots[i], r.Mu, r.Sigma, r.Sigma > quick.Provisional, eliminated, seq, o.finishedAt)
			}
			batch.Queue(`
				INSERT INTO quick_rating_log (ladder_id, seq, seat, bot_id, mu_before, sigma_before, mu_after, sigma_after, games, eliminations)
				SELECT $1, $2, $3, $4, $5, $6, $7, $8, games, eliminations FROM quick_ratings WHERE bot_id = $4`,
				g.Ladder, seq, i, bots[i], seats[i].Before.Mu, seats[i].Before.Sigma, r.Mu, r.Sigma)
		}
	}
	for _, p := range o.penalties {
		batch.Queue(`
			INSERT INTO bot_penalties (bot_id, kind, game_id, created_at, until) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (bot_id, created_at, kind) DO UPDATE SET game_id = excluded.game_id`,
			p.Bot, string(p.Kind), g.GameID, p.From, p.Until)
		if p.Kind == conduct.Revalidate {
			// Now that the game is over the public status may tell. A bot that has retired, or has passed
			// its validation in the meantime, stays as it is.
			batch.Queue(`
				UPDATE bots SET status = 'revalidate'
				WHERE id = $1 AND status IN ('active', 'paused') AND coalesce(validated_at, '-infinity') < $2`, p.Bot, p.From)
		}
		if p.Kind != conduct.RequeueDelay {
			batch.Queue(`
				INSERT INTO jobs (kind, key, payload)
				SELECT 'notify', $1, jsonb_build_object('account_id', account_id, 'kind', $2::text, 'payload',
					jsonb_build_object('bot_id', id, 'bot', name, 'until', $3::timestamptz, 'game_id', $4::bigint))
				FROM bots WHERE id = $5 ON CONFLICT DO NOTHING`,
				"penalty:"+p.From.Format(time.RFC3339Nano)+":"+string(p.Kind)+":"+itoa(p.Bot), "bot_"+string(p.Kind), p.Until, g.GameID, p.Bot)
		}
	}
	if g.Mode == practice {
		for i, s := range o.seats {
			if s.order > 0 || s.refused > 0 || g.Seats[i].House {
				continue
			}
			// The game validates a bot that has not been, or that has to be again and has waited.
			batch.Queue(`
				WITH passed AS (
					UPDATE bots b SET status = CASE WHEN status = 'paused' THEN status ELSE 'active' END, validated_at = $2
					WHERE id = $1 AND status <> 'retired'
					  AND (status = 'pending' OR status = 'revalidate' OR EXISTS (
					       SELECT FROM bot_penalties p WHERE p.bot_id = b.id AND p.kind = 'revalidate' AND p.created_at > coalesce(b.validated_at, '-infinity')))
					  AND NOT EXISTS (SELECT FROM bot_penalties p WHERE p.bot_id = b.id AND p.kind = 'revalidate' AND p.until > $2)
					RETURNING id, account_id, name)
				INSERT INTO jobs (kind, key, payload)
				SELECT 'notify', 'validated:' || $3::bigint, jsonb_build_object('account_id', account_id, 'kind', 'bot_validated', 'payload',
					jsonb_build_object('bot_id', id, 'bot', name, 'game_id', $3::bigint))
				FROM passed ON CONFLICT DO NOTHING`, bots[i], o.finishedAt, g.GameID)
		}
	}
	batch.Queue(`INSERT INTO record_spool (game_id, record, arena_facts, reports) VALUES ($1, $2, $3, $4)`,
		g.GameID, o.record, o.facts(seq), o.reports)
	batch.Queue(`INSERT INTO jobs (kind, key) VALUES ('publish', $1) ON CONFLICT DO NOTHING`, itoa(g.GameID))
	return tx.SendBatch(ctx, batch).Close()
}

// facts returns the arena's part of the published record.
func (o *outcome) facts(seq *int64) json.RawMessage {
	facts := arenaFacts{GameID: o.opening.GameID, Ladder: o.opening.Ladder, Mode: o.opening.Mode, Seq: seq, StartedAt: o.opening.StartedAt.UTC(), FinishedAt: o.finishedAt.UTC()}
	for i, s := range o.opening.Seats {
		facts.Seats = append(facts.Seats, factsSeat{s.Bot})
		if o.seats[i].order > 0 {
			policy := StandinPolicy
			facts.StandinPolicy = &policy
		}
	}
	text, err := json.Marshal(facts)
	if err != nil {
		panic("arena: " + err.Error()) // plain data
	}
	return text
}

// lockRatings reads the seats' quick ratings for an update.
func lockRatings(ctx context.Context, tx pgx.Tx, ladder string, bots []int64, quick *rating.QuickConstants) ([]rating.Seat, error) {
	rows, err := tx.Query(ctx, `
		SELECT b.id, b.kind = 'house', l.anchor_bot_id IS NOT DISTINCT FROM b.id, q.mu, q.sigma, q.last_game_at
		FROM bots b JOIN ladders l ON l.id = b.ladder_id LEFT JOIN quick_ratings q ON q.bot_id = b.id
		WHERE b.id = ANY($1) AND l.id = $2`, bots, ladder)
	if err != nil {
		return nil, err
	}
	known := map[int64]rating.Seat{}
	var p profile
	var mu, sigma *float64
	var last *time.Time
	_, err = pgx.ForEachRow(rows, []any{&p.id, &p.house, &p.anchor, &mu, &sigma, &last}, func() error {
		seat := rating.Seat{ID: p.id, Class: p.class(), Before: quick.Start(p.class())}
		if mu != nil && seat.Class != rating.Anchor {
			seat.Before = rating.Quick{Mu: *mu, Sigma: *sigma}
		}
		if last != nil {
			seat.Before.LastGame = *last
		}
		known[p.id] = seat
		return nil
	})
	if err != nil {
		return nil, err
	}
	seats := make([]rating.Seat, len(bots))
	for i, id := range bots {
		seat, ok := known[id]
		if !ok {
			return nil, errors.New("arena: a seat's bot is not on the ladder")
		}
		seats[i] = seat
	}
	return seats, nil
}

// winnersChance is the chance the ratings gave the winner, or nil if several seats share first place.
func winnersChance(seats []rating.Seat, placements []uint8) *float64 {
	winner := -1
	strengths := make([]float64, len(seats))
	for i, s := range seats {
		strengths[i] = s.Before.Mu
		if placements[i] == 1 {
			if winner >= 0 {
				return nil
			}
			winner = i
		}
	}
	return &rating.FirstPlace(strengths)[winner]
}

// gameEnd is the message that ends a game for the bots still at the table.
func gameEnd(o *outcome, seats []settled, eliminations []engine.Elimination, public, data string) []byte {
	id := itoa(o.opening.GameID)
	end := wire.GameEnd{
		Type: "game_end", GameID: o.opening.GameID, Result: engine.AppendResultJSON(nil, o.result, eliminations),
		URLs: wire.EndURLs{Game: public + "/games/" + id, Record: data + "/" + objects.RecordKey(o.opening.GameID)},
	}
	if o.opening.Mode == practice {
		end.URLs = wire.EndURLs{Game: public + "/me/games/" + id, Record: public + "/v1/me/games/" + id + "/files/record"}
	}
	for i, s := range seats {
		seat := wire.EndSeat{Seat: i, Bot: wire.EndBot{ID: s.Bot, Name: s.Name}, Owner: wire.EndOwner{ID: s.Owner, Login: s.Login}}
		if s.Before != nil {
			seat.Quick = &wire.EndQuick{Before: *s.Before, After: *s.After}
		}
		end.Seats = append(end.Seats, seat)
	}
	return wire.Encode(&end)
}
