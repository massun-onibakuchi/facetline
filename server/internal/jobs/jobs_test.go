package jobs

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	randv2 "math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/klauspost/compress/zstd"
	"github.com/prometheus/client_golang/prometheus"
	"golang.org/x/crypto/nacl/box"

	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/objects"
	"github.com/massun-onibakuchi/facetline/server/internal/pgtest"
)

// shelf is a store in memory.
type shelf struct {
	mu    sync.Mutex
	files map[string][]byte
}

func (s *shelf) Put(_ context.Context, key string, body []byte, _ objects.File) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.files[key] = body
	return nil
}

func (s *shelf) Get(_ context.Context, key string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if body, ok := s.files[key]; ok {
		return body, nil
	}
	return nil, objects.ErrNotFound
}

type office struct {
	t               *testing.T
	owner           *pgxpool.Pool
	worker          *Worker
	public, private *shelf
	rng             *randv2.Rand
	seq             int64
}

func open(t *testing.T) *office {
	db := pgtest.Open(t)
	o := &office{t: t, owner: db.As(""), public: &shelf{files: map[string][]byte{}}, private: &shelf{files: map[string][]byte{}}, rng: randv2.New(randv2.NewPCG(1, 2)), seq: 1}
	o.worker = New(Config{DB: db.As("jobs"), Public: o.public, Private: o.private, DataURL: "https://data.facetline.test", HeavyWorkers: 4, Registry: prometheus.NewRegistry()})
	return o
}

func (o *office) exec(sql string, args ...any) {
	o.t.Helper()
	if _, err := o.owner.Exec(o.t.Context(), sql, args...); err != nil {
		o.t.Fatal(err)
	}
}

func (o *office) one(sql string, args ...any) (n int64) {
	o.t.Helper()
	if err := o.owner.QueryRow(o.t.Context(), sql, args...).Scan(&n); err != nil {
		o.t.Fatal(err)
	}
	return n
}

func (o *office) bot(name, ladder string) int64 {
	o.t.Helper()
	return o.one(`
		WITH owner AS (
			INSERT INTO accounts (github_id, github_id_hmac, login, login_key, github_created_at) VALUES (hashtext($1), $1::bytea, $1, $1, '2020-01-01') RETURNING id)
		INSERT INTO bots (account_id, ladder_id, name, name_key, token_hash, status, validated_at)
		SELECT id, $2, $1, $1, $1::bytea, 'active', now() FROM owner RETURNING id`, name, ladder)
}

func anyMove(rng *randv2.Rand) func([]engine.Move) engine.Move {
	return func(legal []engine.Move) engine.Move { return legal[rng.IntN(len(legal))] }
}

// play stores a finished game as the arena would, except for the quick ratings. winner, if not -1,
// is made to win by the others giving up.
func (o *office) play(mode string, at time.Time, winner int, bots ...int64) (id int64) {
	o.t.Helper()
	move := anyMove(o.rng)
	rules, control := engine.RulesetFor(len(bots)), engine.TimeControl{InitialMS: 120_000, IncrementMS: 3000}
	ref, err := engine.NewReferee(rules, control, engine.Shuffle(len(bots), o.rng), move)
	if err != nil {
		o.t.Fatal(err)
	}
	for !ref.Over() {
		seat, decision, _ := ref.Asked()
		if winner >= 0 && int(seat) != winner {
			ref.Forfeit(seat, engine.Timeout, 0)
			continue
		}
		ref.Start(0)
		ref.Act(seat, decision, move(ref.Legal()), time.Second)
		ref.Hold(0)
	}
	var seq *int64
	if mode != "practice" {
		seq = new(int64)
		*seq = o.seq
		o.seq++
	}
	r := ref.Result()
	id = o.one(`
		INSERT INTO games (ladder_id, ruleset_id, mode, status, seats, initial_ms, increment_ms, started_at, finished_at, termination, decisions, turns, seq)
		VALUES ($1, $2, $3, 'finished', $4, 120000, 3000, $5::timestamptz - interval '1 minute', $5, $6, $7, $8, $9) RETURNING id`,
		strconv.Itoa(len(bots))+"p", rules.ID, mode, len(bots), at, r.Termination.String(), ref.Decisions(), ref.Turns(), seq)
	for seat, bot := range bots {
		order, reason, decision := 0, (*string)(nil), (*uint32)(nil)
		for i, e := range ref.Eliminations() {
			if int(e.Seat) == seat {
				text := e.Reason.String()
				order, reason, decision = i+1, &text, &e.Decision
			}
		}
		o.exec(`
			INSERT INTO game_seats (game_id, seat, bot_id, mode, finished_at, placement, prestige, purchased_cards, elimination_order, elimination_reason,
				elimination_decision, eliminated_at, used_ms)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9::int, $10, $11, CASE WHEN $9::int > 0 THEN $5::timestamptz END, 1000)`,
			id, seat, bot, mode, at, r.Placements[seat], r.Prestige[seat], r.Purchased[seat], order, reason, decision)
	}
	record := ref.Record()
	reports := objects.Compress([]byte(`{"format":"facetline-reports-v1","game_id":` + strconv.FormatInt(id, 10) +
		`,"reports":[{"decision":0,"seat":0,"report":{"note":"rude","nodes":3}},{"decision":1,"seat":1,"report":{"note":"kind"}}]}`))
	o.exec(`INSERT INTO record_spool (game_id, record, arena_facts, reports) VALUES ($1, $2, jsonb_build_object('game_id', $1::bigint), $3)`, id, objects.Compress(record.AppendJSON(nil, nil)), reports)
	o.exec(`INSERT INTO jobs (kind, key) VALUES ('publish', $1)`, strconv.FormatInt(id, 10))
	return id
}

// work does every waiting job of the given kinds until none is left.
func (o *office) work(kinds ...string) {
	o.t.Helper()
	light, heavy := o.worker.kinds()
	for {
		j, err := o.worker.claim(o.t.Context(), kinds)
		if err != nil {
			o.t.Fatal(err)
		}
		if j == nil {
			break
		}
		f := light[j.kind]
		if f == nil {
			f = heavy[j.kind]
		}
		o.worker.do(o.t.Context(), j, f)
	}
	var failure string
	err := o.owner.QueryRow(o.t.Context(), `SELECT kind || ': ' || last_error FROM jobs WHERE last_error IS NOT NULL LIMIT 1`).Scan(&failure)
	if !errors.Is(err, pgx.ErrNoRows) {
		o.t.Fatal(failure, err)
	}
}

func TestPublish(t *testing.T) {
	o := open(t)
	a, b, c := o.bot("ann", "3p"), o.bot("bob", "3p"), o.bot("cat", "3p")
	id := o.play("ranked", time.Now(), -1, a, b, c)
	secret := o.play("practice", time.Now(), -1, a, b, c)
	o.work("publish")

	text, err := objects.Decompress(o.public.files[objects.RecordKey(id)])
	if err != nil {
		t.Fatal(err)
	}
	if _, err := engine.ParseRecord(text); err != nil {
		t.Error(err)
	}
	if _, ok := o.public.files[objects.RecordKey(secret)]; ok {
		t.Error("a practice game was published")
	}
	if len(o.private.files) != 3 || o.one(`SELECT count(*) FROM record_spool`) != 0 {
		t.Errorf("%d private files, %d records left", len(o.private.files), o.one(`SELECT count(*) FROM record_spool`))
	}
	// The facts add up to the result.
	if n := o.one(`
		SELECT count(*) FROM games g JOIN game_seats s ON s.game_id = g.id JOIN game_seat_facts f ON f.game_id = s.game_id AND f.seat = s.seat
		WHERE g.id = $1 AND g.published_at IS NOT NULL AND f.card_prestige + f.noble_prestige = s.prestige
			AND f.purchases_tier1 + f.purchases_tier2 + f.purchases_tier3 = s.purchased_cards AND f.buys_market + f.buys_reserved = s.purchased_cards
			AND f.own_turns = f.takes_distinct + f.takes_double + f.buys_market + f.buys_reserved + f.reserves_visible + f.reserves_blind + f.forced_passes`, id); n != 3 {
		t.Errorf("the facts of %d seats add up", n)
	}

	o.exec(`INSERT INTO jobs (kind, key, payload) VALUES ('redact', 'x', jsonb_build_object('game_id', $1::bigint, 'seat', 0))`, id)
	o.work("redact")
	text, _ = objects.Decompress(o.public.files[objects.ReportsKey(id)])
	if bytes.Contains(text, []byte("rude")) || !bytes.Contains(text, []byte("kind")) || !bytes.Contains(text, []byte(`"nodes":3`)) {
		t.Errorf("after the redaction: %s", text)
	}
}

func TestTamperedRecordIsNotPublished(t *testing.T) {
	o := open(t)
	id := o.play("ranked", time.Now(), -1, o.bot("ann", "2p"), o.bot("bob", "2p"))
	o.exec(`UPDATE game_seats SET placement = 3 - placement WHERE game_id = $1`, id)
	j, _ := o.worker.claim(t.Context(), []string{"publish"})
	if err := o.worker.publish(t.Context(), j); err == nil || len(o.public.files) > 0 {
		t.Errorf("published with error %v", err)
	}
}

// A recomputation gives the ratings the log would have had without the voided game.
func TestRecompute(t *testing.T) {
	o := open(t)
	bots := []int64{o.bot("ann", "2p"), o.bot("bob", "2p"), o.bot("cat", "2p"), o.one(`SELECT anchor_bot_id FROM ladders WHERE id = '2p'`)}
	for i := range 60 {
		a := o.rng.IntN(len(bots))
		o.play("ranked", time.Now().Add(time.Duration(i-60)*time.Hour), o.rng.IntN(2), bots[a], bots[(a+1+o.rng.IntN(len(bots)-1))%len(bots)])
	}
	o.exec(`UPDATE ladders SET next_seq = $1 WHERE id = '2p'`, o.seq)
	again := func(from int64) {
		o.exec(`INSERT INTO rating_recomputations (ladder_id, reason, from_seq, games_changed, games_replayed) VALUES ('2p', 'repair', $1, 0, 0)`, from)
		o.exec(`INSERT INTO jobs (kind, key) VALUES ('recompute', '2p')`)
		o.work("recompute")
	}
	snapshot := func() string {
		var text string
		err := o.owner.QueryRow(t.Context(), `
			SELECT (SELECT jsonb_agg(q ORDER BY bot_id) FROM quick_ratings q)::text || (SELECT jsonb_agg(l ORDER BY seq, seat) FROM quick_rating_log l)::text`).Scan(&text)
		if err != nil {
			t.Fatal(err)
		}
		return text
	}
	again(1)
	before := snapshot()
	if n := o.one(`SELECT count(*) FROM quick_rating_log`); n != 120 {
		t.Fatalf("%d rows for 60 games", n)
	}
	o.exec(`UPDATE games SET void_kind = 'fault', voided_at = now(), quick_excluded = true WHERE seq = 30`)
	again(30)
	partly := snapshot()
	again(1)
	if snapshot() != partly {
		t.Error("starting at the voided game gives other ratings than starting at the first")
	}
	if n := o.one(`SELECT count(*) FROM quick_rating_log WHERE seq = 30`); n != 0 || partly == before {
		t.Error("the voided game still counts")
	}
	o.exec(`UPDATE games SET void_kind = NULL, voided_at = NULL, quick_excluded = false WHERE seq = 30`)
	again(30)
	if snapshot() != before {
		t.Error("taking the void back does not give the old ratings back")
	}
	if n := o.one(`SELECT count(*) FROM rating_recomputations WHERE finished_at IS NOT NULL AND games_replayed > 0`); n != 4 {
		t.Errorf("%d recomputations are on record", n)
	}
}

// Whatever holds a recomputation up, the ladder is not locked for long: games go on finishing.
func TestRecomputeLetsGoOfTheLadder(t *testing.T) {
	o := open(t)
	ann, bob, idle := o.bot("ann", "2p"), o.bot("bob", "2p"), o.bot("cat", "2p")
	for i := range 3 {
		o.play("ranked", time.Now().Add(time.Duration(i-9)*time.Hour), 0, idle, bob)
	}
	for i := range 3 {
		o.play("ranked", time.Now().Add(time.Duration(i-3)*time.Hour), 0, ann, bob)
	}
	o.exec(`UPDATE ladders SET next_seq = $1 WHERE id = '2p'`, o.seq)
	recompute := func(from int) {
		o.exec(`INSERT INTO rating_recomputations (ladder_id, reason, from_seq, games_changed, games_replayed) VALUES ('2p', 'fault', $1, 1, 0)`, from)
		o.exec(`INSERT INTO jobs (kind, key) VALUES ('recompute', '2p')`)
		o.work("recompute")
	}
	recompute(1)
	const version = `SELECT xmin::text::bigint FROM quick_ratings WHERE bot_id = $1`
	before, untouched := o.one(`SELECT mu::bigint FROM quick_ratings WHERE bot_id = $1`, ann), o.one(version, idle)
	o.exec(`UPDATE games SET void_kind = 'fault', voided_at = now(), quick_excluded = true WHERE seq = 5`)

	blocker, err := o.owner.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer blocker.Rollback(context.Background())
	if _, err := blocker.Exec(t.Context(), `SELECT FROM quick_ratings WHERE bot_id = $1 FOR UPDATE`, ann); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { defer close(done); recompute(5) }()
	for deadline := time.Now().Add(5 * time.Second); o.one(`SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'`) == 0; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the recomputation never met the lock")
		}
	}
	finish, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if _, err := o.owner.Exec(finish, `UPDATE ladders SET next_seq = next_seq WHERE id = '2p'`); err != nil {
		t.Errorf("no game can finish while the recomputation waits: %v", err)
	}
	if err := blocker.Rollback(t.Context()); err != nil {
		t.Fatal(err)
	}
	<-done
	if o.one(`SELECT count(*) FROM rating_recomputations WHERE finished_at IS NULL`) != 0 || o.one(`SELECT mu::bigint FROM quick_ratings WHERE bot_id = $1`, ann) == before {
		t.Error("the recomputation did not come to its end")
	}
	if n := o.one(`SELECT games_replayed FROM rating_recomputations ORDER BY id DESC LIMIT 1`); n != 2 {
		t.Errorf("%d games are on record as replayed, want 2", n)
	}
	if o.one(version, idle) != untouched {
		t.Error("a rating that did not change was written again")
	}
}

// Every game is rated by the constants of its day, a bot's first one included.
func TestRecomputeAcrossAChange(t *testing.T) {
	o := open(t)
	old, young := o.bot("ann", "2p"), o.bot("bob", "2p")
	anchor := o.one(`SELECT anchor_bot_id FROM ladders WHERE id = '2p'`)
	o.play("ranked", time.Now().Add(-48*time.Hour), 0, old, anchor)
	o.play("ranked", time.Now().Add(-time.Hour), 0, young, anchor)
	o.exec(`UPDATE ladders SET next_seq = $1 WHERE id = '2p'`, o.seq)
	o.exec(`INSERT INTO settings_changes (key, value, announced_at, effective_at) VALUES ('rating_quick', '{"sigma_0": 200}', now() - interval '30 days', now() - interval '1 day')`)
	o.exec(`INSERT INTO rating_recomputations (ladder_id, reason, from_seq, games_changed, games_replayed) VALUES ('2p', 'repair', 1, 0, 0)`)
	o.exec(`INSERT INTO jobs (kind, key) VALUES ('recompute', '2p')`)
	o.work("recompute")
	first := `SELECT sigma_before::bigint FROM quick_rating_log WHERE bot_id = $1`
	if a, b := o.one(first, old), o.one(first, young); a != 350 || b != 200 {
		t.Errorf("the bots began with uncertainties of %d and %d", a, b)
	}
}

func TestOfficial(t *testing.T) {
	o := open(t)
	o.exec(`INSERT INTO settings_changes (key, value, announced_at, effective_at) VALUES
		('rating_official', '{"bootstrap": 100}', now() - interval '1 day', now() - interval '1 day'),
		('rating_listing', '{"games": 20, "recent_games": 5, "house_games": 5, "general_games": 5, "general_owners": 1}', now() - interval '1 day', now() - interval '1 day')`)
	strong, weak, faker, rare := o.bot("strong", "2p"), o.bot("weak", "2p"), o.bot("faker", "2p"), o.bot("rare", "2p")
	anchor := o.one(`SELECT anchor_bot_id FROM ladders WHERE id = '2p'`)
	at := func(i int) time.Time { return time.Now().Add(-time.Duration(i) * time.Hour) }
	for i := range 40 {
		o.play("ranked", at(i), min(1, i%4), strong, weak) // 1 in 4 for the first seat, so weak wins more
		o.play("ranked", at(i), i%2, strong, anchor)
		o.play("ranked", at(i), min(1, i%4), weak, anchor)
		o.play("ranked", at(i), 0, faker, strong) // it beats its friends
		o.play("ranked", at(i), 1, faker, anchor) // and loses to everybody else
	}
	o.play("ranked", at(1), 0, rare, anchor)
	o.exec(`INSERT INTO jobs (kind, key) VALUES ('official', '2p')`)
	o.work("official", "detect", "style")

	unmet := map[int64][]string{}
	rows, err := o.owner.Query(t.Context(), `
		SELECT o.bot_id, o.unmet FROM official_ratings o JOIN ladders l ON l.current_run_id = o.run_id
		WHERE o.ci_low <= o.rating AND o.rating <= o.ci_high AND (o.rank IS NOT NULL) = (o.unmet = '{}' AND o.bot_id <> $1)`, anchor)
	if err != nil {
		t.Fatal(err)
	}
	var id int64
	var why []string
	if _, err := pgx.ForEachRow(rows, []any{&id, &why}, func() error { unmet[id], why = why, nil; return nil }); err != nil {
		t.Fatal(err)
	}
	want := map[int64][]string{strong: {}, weak: {}, faker: {"review"}, rare: {"games", "recent_games", "house_games", "general_games"}, anchor: {}}
	if !reflect.DeepEqual(unmet, want) {
		t.Errorf("unmet conditions are %v, want %v", unmet, want)
	}
	if o.one(`SELECT count(*) FROM listing_reviews WHERE bot_id = $1 AND outcome IS NULL`, faker) != 1 {
		t.Error("nobody was asked to look at the contradiction")
	}
	if o.one(`SELECT count(*) FROM head_to_head x JOIN head_to_head y ON y.bot_id = x.opponent_id AND y.opponent_id = x.bot_id
		WHERE x.games <> y.games OR x.ahead + y.ahead + x.tied <> x.games`) != 0 || o.one(`SELECT count(*) FROM head_to_head`) == 0 {
		t.Error("the pairwise results do not add up")
	}
	again := func() {
		time.Sleep(1100 * time.Millisecond) // one run a second
		o.exec(`INSERT INTO jobs (kind, key) VALUES ('official', '2p')`)
		o.work("official")
	}
	const isRanked = `SELECT count(*) FROM official_ratings o JOIN ladders l ON l.current_run_id = o.run_id WHERE o.bot_id = $1 AND o.rank IS NOT NULL`
	// Staff clear it: the next run lists it.
	o.exec(`UPDATE listing_reviews SET outcome = 'cleared', decided_at = now(), decided_by = (SELECT id FROM accounts WHERE role = 'system')`)
	again()
	if o.one(isRanked, faker) != 1 {
		t.Error("a cleared bot is not listed")
	}
	if o.one(`SELECT count(*) FROM jobs WHERE kind = 'notify' AND payload->>'kind' = 'bot_listed'`) != 1 {
		t.Error("its owner was not told")
	}
	// Staff uphold it: the bot goes off, even when its results no longer stand out.
	o.exec(`UPDATE listing_reviews SET outcome = 'upheld', decided_at = now(), decided_by = (SELECT id FROM accounts WHERE role = 'system')`)
	o.exec(`INSERT INTO settings_changes (key, value, announced_at, effective_at) VALUES
		('rating_listing', '{"games": 20, "recent_games": 5, "house_games": 5, "general_games": 5, "general_owners": 1, "house_z": -100}', now(), now())`)
	again()
	if o.one(isRanked, faker) != 0 {
		t.Error("a bot is ranked against the decision of staff")
	}
}

func TestDetect(t *testing.T) {
	o := open(t)
	giver, taker, honest := o.bot("giver", "3p"), o.bot("taker", "3p"), o.bot("honest", "3p")
	for i := range 60 {
		at := time.Now().Add(-time.Duration(i) * time.Hour)
		o.play("ranked", at, 1, giver, taker, honest)
	}
	o.exec(`UPDATE ladders SET next_seq = $1 WHERE id = '3p'`, o.seq)
	// Everybody has been equal so far, says the log.
	o.exec(`INSERT INTO quick_rating_log SELECT '3p', g.seq, s.seat, s.bot_id, 1500, 50, 1500, 50, 1, 0 FROM games g JOIN game_seats s ON s.game_id = g.id`)
	o.exec(`INSERT INTO settings_changes (key, value, announced_at, effective_at) VALUES ('rating_official', '{"bootstrap": 10}', now() - interval '1 day', now() - interval '1 day')`)
	o.exec(`INSERT INTO jobs (kind, key) VALUES ('official', '3p')`)
	o.work("official", "detect")
	if o.one(`SELECT count(*) FROM flags WHERE kind = 'pair_residual' AND bot_id = $1 AND other_bot_id = $2`, giver, taker) != 1 {
		t.Error("the thrown games were not noticed")
	}
	before := o.one(`SELECT count(*) FROM flags`)
	o.exec(`INSERT INTO jobs (kind, key) VALUES ('detect', '3p')`)
	o.work("detect")
	if o.one(`SELECT count(*) FROM flags`) != before {
		t.Error("staff are asked about the same thing twice")
	}
}

func TestArchive(t *testing.T) {
	o := open(t)
	a, b := o.bot("ann", "2p"), o.bot("bob", "2p")
	yesterday := time.Now().UTC().Truncate(24 * time.Hour).Add(-time.Hour)
	for range 5 {
		o.play("ranked", yesterday, -1, a, b)
	}
	o.play("ranked", time.Now(), -1, a, b)
	o.work("publish")
	o.exec(`INSERT INTO jobs (kind, key) VALUES ('archive', '2p')`)
	o.work("archive")
	data := o.public.files["archives/2p/"+yesterday.Format(time.DateOnly)+".tar.zst"]
	z, err := zstd.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	records, lines := 0, 0
	for files := tar.NewReader(z); ; {
		header, err := files.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		text, _ := io.ReadAll(files)
		if header.Name == "games.jsonl" {
			lines = strings.Count(string(text), "\n")
			if strings.Contains(string(text), "ann") {
				t.Error("the archive names a bot")
			}
		} else if _, err := engine.ParseRecord(text); err == nil {
			records++
		}
	}
	if records != 5 || lines != 5 || o.one(`SELECT count(*) FROM archives WHERE games = 5`) != 1 {
		t.Errorf("%d records and %d lines for 5 games", records, lines)
	}
}

// A day whose files are late is archived when they come, and the days after it wait for it.
func TestArchiveWaits(t *testing.T) {
	o := open(t)
	a, b := o.bot("ann", "2p"), o.bot("bob", "2p")
	yesterday := time.Now().UTC().Truncate(24 * time.Hour).Add(-time.Hour)
	late := o.play("ranked", yesterday.AddDate(0, 0, -1), -1, a, b)
	o.play("ranked", yesterday, -1, a, b)
	o.exec(`UPDATE jobs SET run_at = now() + interval '1 hour' WHERE kind = 'publish' AND key = $1`, strconv.FormatInt(late, 10))
	archive := func() int64 {
		o.exec(`INSERT INTO jobs (kind, key) VALUES ('archive', '2p')`)
		o.work("publish", "archive")
		return o.one(`SELECT count(*) FROM archives`)
	}
	if n := archive(); n != 0 {
		t.Errorf("%d days were archived before the first was complete", n)
	}
	o.exec(`UPDATE jobs SET run_at = now()`)
	o.work("publish")
	o.exec(`INSERT INTO games (ladder_id, ruleset_id, mode, seats, initial_ms, increment_ms, started_at) VALUES ('2p', 'facetline-splendor-2p-v1', 'ranked', 2, 1, 1, $1)`, yesterday)
	if n := archive(); n != 1 {
		t.Errorf("%d days were archived while a game that began yesterday goes on", n)
	}
	o.exec(`UPDATE games SET status = 'aborted', void_kind = 'fault', voided_at = now() WHERE status = 'live'`)
	if n := archive(); n != 2 {
		t.Errorf("%d of 2 days were archived", n)
	}
}

func TestWebhooks(t *testing.T) {
	o := open(t)
	bot := o.bot("ann", "2p")
	public, key, err := box.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	o.worker.WebhookKey = key
	secret := []byte("signing secret")
	sealed, err := box.SealAnonymous(nil, secret, public, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	fail := false
	receiver := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		stamp, _, _ := strings.Cut(strings.TrimPrefix(r.Header.Get("X-Facetline-Signature"), "t="), ",")
		at, _ := strconv.ParseInt(stamp, 10, 64)
		if signature(body, secret, time.Unix(at, 0)) != r.Header.Get("X-Facetline-Signature") {
			t.Error("the signature does not fit")
		}
		got = append(got, string(body))
		if fail {
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer receiver.Close()
	guarded := hooks
	defer func() { hooks = guarded }()
	hooks = receiver.Client()
	o.exec(`INSERT INTO webhooks (account_id, url, secret_ciphertext, kinds) SELECT account_id, $2, $3, '{bot_listed}' FROM bots WHERE id = $1`, bot, receiver.URL, sealed)
	news := func(kind string) {
		o.exec(`INSERT INTO jobs (kind, key, payload) SELECT 'notify', gen_random_uuid()::text, jsonb_build_object('account_id', account_id, 'kind', $2::text, 'payload', '{"rank":1}'::jsonb) FROM bots WHERE id = $1`, bot, kind)
	}
	news("bot_listed")
	news("rank_changed") // which the webhook does not want
	o.work("notify", "webhook")
	var note struct {
		Kind    string
		Payload map[string]int
	}
	if len(got) != 1 || json.Unmarshal([]byte(got[0]), &note) != nil || note.Kind != "bot_listed" || note.Payload["rank"] != 1 {
		t.Fatalf("delivered %q", got)
	}
	if n := o.one(`SELECT count(*) FROM notifications`); n != 2 {
		t.Errorf("%d notifications", n)
	}
	fail = true
	o.exec(`UPDATE webhooks SET consecutive_failures = $1`, webhookPatience-1)
	news("bot_listed")
	o.work("notify")
	j, _ := o.worker.claim(t.Context(), []string{"webhook"})
	j.attempts = webhookAttempts
	o.worker.do(t.Context(), j, o.worker.webhook)
	if o.one(`SELECT count(*) FROM webhooks WHERE disabled_at IS NOT NULL`) != 1 || o.one(`SELECT count(*) FROM jobs WHERE kind = 'webhook'`) != 0 {
		t.Error("a dead webhook goes on for ever")
	}
	hooks = guarded
	if err := deliver(t.Context(), receiver.URL+"/a-secret", nil, nil); err == nil {
		t.Error("a webhook reached this machine")
	} else if strings.Contains(err.Error(), "a-secret") {
		t.Errorf("the log would hold %q", err)
	}
}

func TestPublicAddresses(t *testing.T) {
	for address, want := range map[string]bool{
		"8.8.8.8": true, "2606:4700::1111": true, "127.0.0.1": false, "10.1.2.3": false, "169.254.169.254": false, "100.64.0.1": false, "::1": false,
		"fd00:ec2::254": false, "::ffff:192.168.0.1": false, "64:ff9b::a00:1": false, "0.0.0.0": false, "224.0.0.1": false, "2002:7f00:1::": false,
	} {
		if got := public(netip.MustParseAddr(address)); got != want {
			t.Errorf("%s: %t", address, got)
		}
	}
}

func TestExpire(t *testing.T) {
	o := open(t)
	a, b := o.bot("ann", "2p"), o.bot("bob", "2p")
	old := time.Now().AddDate(0, 0, -31)
	o.play("practice", old, -1, a, b)
	kept := o.play("ranked", old, -1, a, b)
	for _, hours := range []int{0, 1, 2, 24, 25} {
		o.exec(`INSERT INTO rating_runs (ladder_id, as_of, window_start, max_seq, games, constants, status) VALUES ('2p', $1, $1, 0, 0, '{}', 'published')`,
			old.Truncate(24*time.Hour).AddDate(0, 0, -3).Add(time.Duration(hours)*time.Hour))
	}
	o.exec(`INSERT INTO jobs (kind, key) VALUES ('expire', '')`)
	o.work("expire")
	if o.one(`SELECT id FROM games`) != kept {
		t.Error("the wrong game went")
	}
	if n := o.one(`SELECT count(*) FROM rating_runs`); n != 2 {
		t.Errorf("%d runs left of two days", n)
	}
}

// Work that is asked for while it is being done is done once more.
func TestAskedAgain(t *testing.T) {
	o := open(t)
	o.exec(`INSERT INTO jobs (kind, key) VALUES ('style', '2p')`)
	j, _ := o.worker.claim(t.Context(), []string{"style"})
	o.exec(`INSERT INTO jobs (kind, key) VALUES ('style', '2p') ON CONFLICT (kind, key) DO UPDATE SET requested_at = now()`)
	o.worker.do(t.Context(), j, o.worker.style)
	if o.one(`SELECT count(*) FROM jobs WHERE started_at IS NULL`) != 1 {
		t.Error("the second request got lost")
	}
}
