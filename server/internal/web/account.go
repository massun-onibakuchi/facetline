package web

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/nacl/box"

	"github.com/massun-onibakuchi/facetline/server/internal/names"
	"github.com/massun-onibakuchi/facetline/server/internal/objects"
)

// TermsVersion is the version of the terms that have to be accepted before a bot can be registered.
const TermsVersion = "2027-01.1"

func (s *Server) accountRoutes() {
	read := func(*visitor) bool { return true }
	write := func(v *visitor) bool { return v.session || v.write }
	session := func(v *visitor) bool { return v.session }

	s.handle("GET /v1/auth/github", "startSignIn", s.startSignIn)
	s.handle("GET /v1/auth/github/callback", "finishSignIn", s.finishSignIn)
	s.personal("DELETE /v1/auth/session", "signOut", session, s.signOut)
	s.personal("GET /v1/me", "getMe", read, s.getMe)
	s.personal("DELETE /v1/me", "deleteMe", session, s.deleteMe)
	s.personal("PUT /v1/me/terms", "acceptTerms", session, s.acceptTerms)
	s.personal("GET /v1/me/tokens", "listApiTokens", session, s.listAPITokens)
	s.personal("POST /v1/me/tokens", "createApiToken", session, s.createAPIToken)
	s.personal("DELETE /v1/me/tokens/{token_id}", "revokeApiToken", session, s.revokeAPIToken)
	s.personal("GET /v1/me/bots", "listMyBots", read, s.listMyBots)
	s.personal("POST /v1/me/bots", "createBot", write, s.createBot)
	s.personal("PATCH /v1/me/bots/{bot_id}", "updateBot", write, s.updateBot)
	s.personal("POST /v1/me/bots/{bot_id}/token", "rotateBotToken", write, s.rotateBotToken)
	s.personal("PUT /v1/me/bots/{bot_id}/retirement", "retireBot", session, s.retireBot)
	s.personal("GET /v1/me/bots/{bot_id}/conduct", "getBotConduct", read, s.getBotConduct)
	s.personal("GET /v1/me/bots/{bot_id}/practice-games", "listPracticeGames", read, s.listPracticeGames)
	s.personal("GET /v1/me/games/{game_id}", "getMyPracticeGame", read, s.getMyPracticeGame)
	s.personal("GET /v1/me/games/{game_id}/files/{file}", "getMyPracticeGameFile", read, s.getMyPracticeGameFile)
	s.personal("GET /v1/me/notifications", "listNotifications", read, s.listNotifications)
	s.personal("PUT /v1/me/notifications/read", "markNotificationsRead", write, s.markNotificationsRead)
	s.personal("GET /v1/me/webhooks", "listWebhooks", read, s.listWebhooks)
	s.personal("POST /v1/me/webhooks", "createWebhook", write, s.createWebhook)
	s.personal("DELETE /v1/me/webhooks/{webhook_id}", "deleteWebhook", write, s.deleteWebhook)
	s.personal("PUT /v1/me/sanctions/{sanction_id}/appeal", "appealSanction", session, s.appealSanction)
	s.personal("POST /v1/me/reports", "createReport", session, s.createReport)
}

func (s *Server) getMe(r *http.Request, q *query, v *visitor) (any, error) {
	ctx := r.Context()
	if err := q.done(); err != nil {
		return nil, err
	}
	settings, err := s.settings.get(ctx)
	if err != nil {
		return nil, err
	}
	var o owner
	var since time.Time
	var accepted *string
	if err := s.db.QueryRow(ctx, `SELECT id, login, avatar_url, staff_affiliated, github_created_at, terms_version FROM accounts WHERE id = $1`, v.id).
		Scan(&o.ID, &o.Login, &o.AvatarURL, &o.Staff, &since, &accepted); err != nil {
		return nil, err
	}
	type allowance struct {
		Ladder     string `json:"ladder"`
		Bots       int    `json:"bots"`
		BotsMax    int    `json:"bots_max"`
		Created    int    `json:"created_30d"`
		CreatedMax int    `json:"created_30d_max"`
	}
	rows, err := s.db.Query(ctx, `
		SELECT l.id, count(b.id) FILTER (WHERE b.status <> 'retired'), $2::int, count(b.id) FILTER (WHERE b.created_at > now() - interval '30 days'), $3::int
		FROM ladders l LEFT JOIN bots b ON b.ladder_id = l.id AND b.account_id = $1 GROUP BY l.id ORDER BY l.id`,
		v.id, settings.BotsPerLadder, settings.BotsCreatedPer30Days)
	if err != nil {
		return nil, err
	}
	limits, err := pgx.CollectRows(rows, pgx.RowToStructByPos[allowance])
	if err != nil {
		return nil, err
	}
	sanctions, err := s.sanctions(ctx, v.id)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"account": o, "role": v.role, "github_created_at": since, "ranked_eligible_at": since.AddDate(0, 0, settings.AccountAgeDays),
		"terms": map[string]any{"current": TermsVersion, "accepted": accepted}, "limits": append([]allowance{}, limits...), "sanctions": sanctions,
	}, nil
}

// lock makes the changes of one account wait for each other: limits hold, and nothing is added to an
// account that has been deleted since the request was let in.
func lock(ctx context.Context, tx pgx.Tx, account int64) error {
	return tx.QueryRow(ctx, `SELECT id FROM accounts WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, account).Scan(&account)
}

// deleteMe takes a person out of the database. Their bots retire under names that say nothing and that
// nobody can register, and their games stay.
func (s *Server) deleteMe(r *http.Request, q *query, v *visitor) (any, error) {
	ctx := r.Context()
	if err := q.done(); err != nil {
		return nil, err
	}
	return nil, pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := lock(ctx, tx, v.id); err != nil {
			return err
		}
		batch := &pgx.Batch{}
		batch.Queue(`INSERT INTO arena_commands (kind, payload, issued_by) SELECT 'drop_bot', jsonb_build_object('bot_id', id), $1 FROM bots WHERE account_id = $1 AND status <> 'retired'`, v.id)
		batch.Queue(`DELETE FROM bot_name_history WHERE bot_id IN (SELECT id FROM bots WHERE account_id = $1)`, v.id)
		batch.Queue(`
			UPDATE bots SET status = 'retired', retired_at = coalesce(retired_at, now()), name = 'Retired #' || id, name_key = 'retired #' || id, description = '', url = NULL,
				token_hash = sha256(gen_random_uuid()::text::bytea) WHERE account_id = $1`, v.id)
		for _, table := range []string{"web_sessions", "api_tokens", "webhooks", "notifications"} {
			batch.Queue(`DELETE FROM `+table+` WHERE account_id = $1`, v.id)
		}
		batch.Queue(`
			UPDATE accounts SET github_id = NULL, login = 'deleted-' || id, login_key = 'deleted-' || id, avatar_url = NULL, terms_version = NULL, terms_accepted_at = NULL,
				deleted_at = now() WHERE id = $1`, v.id)
		return tx.SendBatch(ctx, batch).Close()
	})
}

func (s *Server) acceptTerms(r *http.Request, q *query, v *visitor) (any, error) {
	var terms struct {
		Version string `json:"version"`
	}
	if err := errors.Join(q.done(), body(r, &terms)); err != nil {
		return nil, err
	}
	if terms.Version != TermsVersion {
		return nil, refuse(http.StatusConflict, "terms_changed", "These are not the current terms. Read them again.")
	}
	_, err := s.db.Exec(r.Context(), `UPDATE accounts SET terms_version = $2, terms_accepted_at = now() WHERE id = $1`, v.id, terms.Version)
	return nil, err
}

type apiToken struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Access     string     `json:"access"`
	ExpiresAt  time.Time  `json:"expires_at"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
}

func (s *Server) listAPITokens(r *http.Request, q *query, v *visitor) (any, error) {
	if err := q.done(); err != nil {
		return nil, err
	}
	rows, err := s.db.Query(r.Context(), `
		SELECT id, name, access, expires_at, created_at, last_used_at FROM api_tokens
		WHERE account_id = $1 AND revoked_at IS NULL AND expires_at > now() ORDER BY id`, v.id)
	if err != nil {
		return nil, err
	}
	all, err := pgx.CollectRows(rows, pgx.RowToStructByPos[apiToken])
	return map[string]any{"tokens": append([]apiToken{}, all...)}, err
}

func (s *Server) createAPIToken(r *http.Request, q *query, v *visitor) (any, error) {
	wanted := struct {
		Name   string `json:"name"`
		Access string `json:"access"`
		Days   int    `json:"expires_in_days"`
	}{Days: 90}
	if err := errors.Join(q.done(), body(r, &wanted)); err != nil {
		return nil, err
	}
	if n := utf8.RuneCountInString(wanted.Name); n < 1 || n > 64 || wanted.Access != "read" && wanted.Access != "write" || wanted.Days < 1 || wanted.Days > 365 {
		return nil, refuse(http.StatusBadRequest, "bad_body", "Want a name of up to 64 characters, read or write access, and 1 to 365 days.")
	}
	const most = 10
	secret := "ggp_" + random()
	var t apiToken
	err := pgx.BeginFunc(r.Context(), s.db, func(tx pgx.Tx) error {
		if err := lock(r.Context(), tx, v.id); err != nil {
			return err
		}
		err := tx.QueryRow(r.Context(), `
			INSERT INTO api_tokens (account_id, name, token_hash, access, expires_at)
			SELECT $1, $2, $3, $4, now() + make_interval(days => $5)
			WHERE (SELECT count(*) FROM api_tokens WHERE account_id = $1 AND revoked_at IS NULL AND expires_at > now()) < $6
			RETURNING id, name, access, expires_at, created_at, last_used_at`, v.id, wanted.Name, hashed(secret), wanted.Access, wanted.Days, most).
			Scan(&t.ID, &t.Name, &t.Access, &t.ExpiresAt, &t.CreatedAt, &t.LastUsedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return refuse(http.StatusConflict, "token_limit_reached", "An account has at most 10 tokens. Revoke one first.")
		}
		return err
	})
	return answer{http.StatusCreated, struct {
		apiToken
		Secret string `json:"secret"`
	}{t, secret}}, err
}

// changed turns an update of nothing into not found.
func changed(tag pgconn.CommandTag, err error) error {
	if err == nil && tag.RowsAffected() == 0 {
		return errNotFound
	}
	return err
}

func (s *Server) revokeAPIToken(r *http.Request, q *query, v *visitor) (any, error) {
	id, err := pathID(r, "token_id")
	if err = errors.Join(err, q.done()); err != nil {
		return nil, err
	}
	return nil, changed(s.db.Exec(r.Context(), `UPDATE api_tokens SET revoked_at = now() WHERE id = $1 AND account_id = $2 AND revoked_at IS NULL`, id, v.id))
}

type myBot struct {
	*botProfile
	QueueAfter    *time.Time `json:"queue_after"`
	TokenIssuedAt time.Time  `json:"token_issued_at"`
	RenameAfter   *time.Time `json:"rename_after"`
	ValidatedAt   *time.Time `json:"validated_at"`
}

const renameEvery = 30 * 24 * time.Hour

// mine reads one of the account's bots.
func (s *Server) mine(ctx context.Context, v *visitor, id int64) (*myBot, error) {
	b := &myBot{}
	var renamed *time.Time
	err := s.db.QueryRow(ctx, `
		SELECT (SELECT max(until) FROM bot_penalties WHERE bot_id = b.id AND until > now()), b.token_issued_at, b.renamed_at, b.validated_at
		FROM bots b WHERE b.id = $1 AND b.account_id = $2`, id, v.id).Scan(&b.QueueAfter, &b.TokenIssuedAt, &renamed, &b.ValidatedAt)
	if err != nil {
		return nil, err
	}
	if renamed != nil && time.Since(*renamed) < renameEvery {
		b.RenameAfter = new(renamed.Add(renameEvery))
	}
	b.botProfile, err = s.profile(ctx, id)
	return b, err
}

func (s *Server) listMyBots(r *http.Request, q *query, v *visitor) (any, error) {
	ctx := r.Context()
	if err := q.done(); err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, `SELECT id FROM bots WHERE account_id = $1 ORDER BY status = 'retired', ladder_id, id`, v.id)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, err
	}
	all := []*myBot{}
	for _, id := range ids {
		b, err := s.mine(ctx, v, id)
		if err != nil {
			return nil, err
		}
		all = append(all, b)
	}
	return map[string]any{"bots": all}, nil
}

func checkDescription(text string) error {
	if !utf8.ValidString(text) || utf8.RuneCountInString(text) > 140 || strings.ContainsFunc(text, func(r rune) bool { return r < ' ' }) {
		return refuse(http.StatusBadRequest, "bad_description", "A description is one line of up to 140 characters.")
	}
	return nil
}

func checkURL(text string) error {
	u, err := url.Parse(text)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || len(text) > 500 {
		return refuse(http.StatusBadRequest, "bad_url", "Want an https address.")
	}
	return nil
}

// reserved names pretend to speak for the arena.
var reservedNames = []string{"facetline", "admin", "moderator", "official", "staff"}

func checkName(text string) (name, key string, err error) {
	name, key, err = names.Bot(text)
	if err != nil {
		return "", "", refuse(http.StatusBadRequest, "bad_name", err.Error())
	}
	if slices.ContainsFunc(reservedNames, func(word string) bool { return strings.Contains(key, word) }) {
		return "", "", refuse(http.StatusBadRequest, "name_reserved", "This name could be taken for the arena's own.")
	}
	return name, key, nil
}

// taken turns a violated uniqueness into the refusal for it.
func taken(err error) error {
	var refused *pgconn.PgError
	if errors.As(err, &refused) && refused.ConstraintName == "bots_name_key_key" {
		return refuse(http.StatusConflict, "name_taken", "Another bot has this name.")
	}
	return err
}

func (s *Server) createBot(r *http.Request, q *query, v *visitor) (any, error) {
	ctx := r.Context()
	var wanted struct {
		Ladder      string  `json:"ladder"`
		Name        string  `json:"name"`
		Description string  `json:"description"`
		URL         *string `json:"url"`
	}
	if err := errors.Join(q.done(), body(r, &wanted)); err != nil {
		return nil, err
	}
	name, key, err := checkName(wanted.Name)
	if err != nil {
		return nil, err
	}
	if err := checkDescription(wanted.Description); err != nil {
		return nil, err
	}
	if wanted.URL != nil {
		if err := checkURL(*wanted.URL); err != nil {
			return nil, err
		}
	}
	settings, err := s.settings.get(ctx)
	if err != nil {
		return nil, err
	}
	token := "ggb_" + random()
	var id int64
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := lock(ctx, tx, v.id); err != nil {
			return err
		}
		var terms *string
		if err := tx.QueryRow(ctx, `SELECT terms_version FROM accounts WHERE id = $1`, v.id).Scan(&terms); err != nil {
			return err
		}
		if terms == nil || *terms != TermsVersion {
			return refuse(http.StatusConflict, "terms_required", "Accept the current terms first.")
		}
		var bots, created int
		var known, banned bool
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FILTER (WHERE status <> 'retired'), count(*) FILTER (WHERE created_at > now() - interval '30 days'), EXISTS (SELECT FROM ladders WHERE id = $2),
				EXISTS (SELECT FROM sanctions WHERE account_id = $1 AND level = 'permanent_ban' AND revoked_at IS NULL)
			FROM bots WHERE account_id = $1 AND ladder_id = $2`, v.id, wanted.Ladder).Scan(&bots, &created, &known, &banned); err != nil {
			return err
		}
		switch {
		case !known:
			return refuse(http.StatusBadRequest, "no_such_ladder", "There is no such ladder.")
		case banned:
			return refuse(http.StatusForbidden, "banned", "This account is banned for good.")
		case bots >= settings.BotsPerLadder:
			return refuse(http.StatusConflict, "bot_limit_reached", fmt.Sprintf("An account has at most %d bots on a ladder. Retire one first.", settings.BotsPerLadder))
		case created >= settings.BotsCreatedPer30Days:
			return refuse(http.StatusConflict, "creation_limit_reached", fmt.Sprintf("An account registers at most %d bots on a ladder in 30 days.", settings.BotsCreatedPer30Days))
		}
		return taken(tx.QueryRow(ctx, `
			INSERT INTO bots (account_id, ladder_id, name, name_key, description, url, token_hash) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
			v.id, wanted.Ladder, name, key, wanted.Description, wanted.URL, hashed(token)).Scan(&id))
	})
	if err != nil {
		return nil, err
	}
	b, err := s.mine(ctx, v, id)
	return answer{http.StatusCreated, map[string]any{"bot": b, "token": token}}, err
}

// enqueue asks for a job, or for another run of one that is waiting or running.
func enqueue(batch *pgx.Batch, kind, key string) {
	batch.Queue(`INSERT INTO jobs (kind, key) VALUES ($1, $2) ON CONFLICT (kind, key) DO UPDATE SET requested_at = now()`, kind, key)
}

// order asks the arena for something about a bot.
func order(batch *pgx.Batch, kind string, bot, by int64) {
	batch.Queue(`INSERT INTO arena_commands (kind, payload, issued_by) VALUES ($1, jsonb_build_object('bot_id', $2::bigint), $3)`, kind, bot, by)
}

func (s *Server) updateBot(r *http.Request, q *query, v *visitor) (any, error) {
	ctx := r.Context()
	id, err := pathID(r, "bot_id")
	var wanted struct {
		Name        *string         `json:"name"`
		Description *string         `json:"description"`
		URL         json.RawMessage `json:"url"`
		Paused      *bool           `json:"paused"`
	}
	if err = errors.Join(err, q.done(), body(r, &wanted)); err != nil {
		return nil, err
	}
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var ladder, name, status string
		var renamed *time.Time
		var proven bool
		if err := tx.QueryRow(ctx, `
			SELECT ladder_id, name, status::text, renamed_at, validated_at IS NOT NULL AND NOT EXISTS (
				SELECT FROM bot_penalties p WHERE p.bot_id = b.id AND p.kind = 'revalidate' AND p.created_at > b.validated_at)
			FROM bots b WHERE id = $1 AND account_id = $2 FOR UPDATE`, id, v.id).Scan(&ladder, &name, &status, &renamed, &proven); err != nil {
			return err
		}
		if status == "retired" {
			return refuse(http.StatusConflict, "retired", "A retired bot stays as it is.")
		}
		batch := &pgx.Batch{}
		if wanted.Name != nil && *wanted.Name != name {
			fresh, key, err := checkName(*wanted.Name)
			if err != nil {
				return err
			}
			if renamed != nil && time.Since(*renamed) < renameEvery {
				return refuse(http.StatusConflict, "renamed_lately", "A bot changes its name at most once in 30 days.")
			}
			if _, err := tx.Exec(ctx, `UPDATE bots SET name = $2, name_key = $3, renamed_at = now() WHERE id = $1`, id, fresh, key); err != nil {
				return taken(err)
			}
			batch.Queue(`INSERT INTO bot_name_history (bot_id, name) VALUES ($1, $2)`, id, name)
		}
		if wanted.Description != nil {
			if err := checkDescription(*wanted.Description); err != nil {
				return err
			}
			batch.Queue(`UPDATE bots SET description = $2 WHERE id = $1`, id, *wanted.Description)
		}
		if wanted.URL != nil {
			var address *string
			if json.Unmarshal(wanted.URL, &address) != nil {
				return refuse(http.StatusBadRequest, "bad_url", "Want an https address or null.")
			}
			if address != nil {
				if err := checkURL(*address); err != nil {
					return err
				}
			}
			batch.Queue(`UPDATE bots SET url = $2 WHERE id = $1`, id, address)
		}
		if wanted.Paused != nil && *wanted.Paused != (status == "paused") {
			next := "paused"
			switch {
			case !*wanted.Paused && proven:
				next = "active"
			case !*wanted.Paused:
				next = "revalidate"
			case status != "active":
				return refuse(http.StatusConflict, "not_active", "Only an active bot can be paused.")
			}
			batch.Queue(`UPDATE bots SET status = $2::bot_status WHERE id = $1`, id, next)
			enqueue(batch, "official", ladder)
		}
		order(batch, "refresh_bot", id, v.id)
		return tx.SendBatch(ctx, batch).Close()
	})
	if err != nil {
		return nil, err
	}
	return s.mine(ctx, v, id)
}

func (s *Server) rotateBotToken(r *http.Request, q *query, v *visitor) (any, error) {
	ctx := r.Context()
	id, err := pathID(r, "bot_id")
	if err = errors.Join(err, q.done()); err != nil {
		return nil, err
	}
	token := "ggb_" + random()
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := changed(tx.Exec(ctx, `UPDATE bots SET token_hash = $3, token_issued_at = now() WHERE id = $1 AND account_id = $2 AND status <> 'retired'`,
			id, v.id, hashed(token))); err != nil {
			return err
		}
		batch := &pgx.Batch{}
		order(batch, "drop_bot", id, v.id)
		return tx.SendBatch(ctx, batch).Close()
	})
	return map[string]any{"token": token}, err
}

func (s *Server) retireBot(r *http.Request, q *query, v *visitor) (any, error) {
	ctx := r.Context()
	id, err := pathID(r, "bot_id")
	if err = errors.Join(err, q.done()); err != nil {
		return nil, err
	}
	return nil, pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var ladder string
		err := tx.QueryRow(ctx, `
			UPDATE bots SET status = 'retired', retired_at = now(), token_hash = $3 WHERE id = $1 AND account_id = $2 AND status <> 'retired' RETURNING ladder_id`,
			id, v.id, hashed(random())).Scan(&ladder)
		if err != nil {
			return err
		}
		batch := &pgx.Batch{}
		order(batch, "refresh_bot", id, v.id) // a game in progress goes on to its end
		enqueue(batch, "official", ladder)
		return tx.SendBatch(ctx, batch).Close()
	})
}

func (s *Server) getBotConduct(r *http.Request, q *query, v *visitor) (any, error) {
	ctx := r.Context()
	id, err := pathID(r, "bot_id")
	if err = errors.Join(err, q.done()); err != nil {
		return nil, err
	}
	b, err := s.mine(ctx, v, id)
	if err != nil {
		return nil, err
	}
	type elimination struct {
		GameID   int64     `json:"game_id"`
		At       time.Time `json:"at"`
		Reason   string    `json:"reason"`
		Decision int       `json:"decision"`
	}
	rows, err := s.db.Query(ctx, `
		SELECT game_id, eliminated_at, elimination_reason::text, elimination_decision FROM game_seats
		WHERE bot_id = $1 AND elimination_order > 0 ORDER BY finished_at DESC, game_id DESC LIMIT 100`, id)
	if err != nil {
		return nil, err
	}
	eliminations, err := pgx.CollectRows(rows, pgx.RowToStructByPos[elimination])
	if err != nil {
		return nil, err
	}
	type penalty struct {
		Kind   string    `json:"kind"`
		At     time.Time `json:"at"`
		Until  time.Time `json:"until"`
		GameID *int64    `json:"game_id"`
	}
	rows, err = s.db.Query(ctx, `SELECT kind::text, created_at, until, game_id FROM bot_penalties WHERE bot_id = $1 ORDER BY created_at DESC LIMIT 100`, id)
	if err != nil {
		return nil, err
	}
	penalties, err := pgx.CollectRows(rows, pgx.RowToStructByPos[penalty])
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"status": b.Status, "queue_after": b.QueueAfter, "eliminations": append([]elimination{}, eliminations...), "penalties": append([]penalty{}, penalties...),
	}, nil
}

func (s *Server) listPracticeGames(r *http.Request, q *query, v *visitor) (any, error) {
	ctx := r.Context()
	id, err := pathID(r, "bot_id")
	before := int64(1) << 62
	q.cursor(&before)
	if err = errors.Join(err, q.done()); err != nil {
		return nil, err
	}
	if err := s.db.QueryRow(ctx, `SELECT id FROM bots WHERE id = $1 AND account_id = $2`, id, v.id).Scan(&id); err != nil {
		return nil, err
	}
	const page = 30
	games, err := s.scanGames(ctx, gameSQL+`WHERE g.id IN (
		SELECT game_id FROM game_seats WHERE bot_id = $1 AND mode = 'practice' AND game_id < $2 ORDER BY game_id DESC LIMIT $3) ORDER BY g.id DESC, s.seat`, id, before, page+1)
	if err != nil {
		return nil, err
	}
	games, next := paged(q, games, page, func(g game) any { return g.ID })
	return map[string]any{"games": games, "next": next}, nil
}

// practice reads a practice game that one of the account's bots sat in.
func (s *Server) practice(r *http.Request, v *visitor) (*gameDetail, error) {
	id, err := pathID(r, "game_id")
	if err != nil {
		return nil, err
	}
	var mine bool
	if err := s.db.QueryRow(r.Context(), `
		SELECT EXISTS (SELECT FROM game_seats s JOIN bots b ON b.id = s.bot_id WHERE s.game_id = $1 AND s.mode = 'practice' AND b.account_id = $2)`, id, v.id).Scan(&mine); err != nil {
		return nil, err
	}
	if !mine {
		return nil, errNotFound
	}
	return s.stored(r.Context(), id, `g.mode = 'practice'`)
}

func (s *Server) getMyPracticeGame(r *http.Request, q *query, v *visitor) (any, error) {
	if err := q.done(); err != nil {
		return nil, err
	}
	return s.practice(r, v)
}

func (s *Server) getMyPracticeGameFile(r *http.Request, q *query, v *visitor) (any, error) {
	if err := q.done(); err != nil {
		return nil, err
	}
	g, err := s.practice(r, v)
	if err != nil {
		return nil, err
	}
	file := r.PathValue("file")
	if map[string]string{"record": g.Files.Record, "replay": g.Files.Replay, "reports": g.Files.Reports}[file] == "" {
		return nil, errNotFound
	}
	return redirect(s.Private.Link(objects.Practice+fileKeys[file](g.ID), 5*time.Minute, time.Now())), nil
}

type notification struct {
	ID        int64           `json:"id"`
	Kind      string          `json:"kind"`
	CreatedAt time.Time       `json:"created_at"`
	Read      bool            `json:"read"`
	Payload   json.RawMessage `json:"payload"`
}

func (s *Server) listNotifications(r *http.Request, q *query, v *visitor) (any, error) {
	ctx := r.Context()
	before := int64(1) << 62
	q.cursor(&before)
	if err := q.done(); err != nil {
		return nil, err
	}
	var unread int
	if err := s.db.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE account_id = $1 AND read_at IS NULL`, v.id).Scan(&unread); err != nil {
		return nil, err
	}
	const page = 30
	rows, err := s.db.Query(ctx, `
		SELECT id, kind, created_at, read_at IS NOT NULL, payload FROM notifications WHERE account_id = $1 AND id < $2 ORDER BY id DESC LIMIT $3`, v.id, before, page+1)
	if err != nil {
		return nil, err
	}
	all, err := pgx.CollectRows(rows, pgx.RowToStructByPos[notification])
	if err != nil {
		return nil, err
	}
	all, next := paged(q, all, page, func(n notification) any { return n.ID })
	return map[string]any{"unread": unread, "notifications": all, "next": next}, nil
}

func (s *Server) markNotificationsRead(r *http.Request, q *query, v *visitor) (any, error) {
	var upTo struct {
		ID int64 `json:"up_to"`
	}
	if err := errors.Join(q.done(), body(r, &upTo)); err != nil {
		return nil, err
	}
	_, err := s.db.Exec(r.Context(), `UPDATE notifications SET read_at = now() WHERE account_id = $1 AND id <= $2 AND read_at IS NULL`, v.id, upTo.ID)
	return nil, err
}

type webhook struct {
	ID         int64      `json:"id"`
	URL        string     `json:"url"`
	Kinds      []string   `json:"kinds"`
	CreatedAt  time.Time  `json:"created_at"`
	DisabledAt *time.Time `json:"disabled_at"`
}

var notificationKinds = []string{
	"bot_validated", "bot_revalidate", "bot_cooldown", "bot_listed", "bot_unlisted", "rank_changed", "sanction", "appeal_decided", "games_voided", "rules_change", "maintenance",
}

func (s *Server) listWebhooks(r *http.Request, q *query, v *visitor) (any, error) {
	if err := q.done(); err != nil {
		return nil, err
	}
	rows, err := s.db.Query(r.Context(), `SELECT id, url, kinds, created_at, disabled_at FROM webhooks WHERE account_id = $1 ORDER BY id`, v.id)
	if err != nil {
		return nil, err
	}
	all, err := pgx.CollectRows(rows, pgx.RowToStructByPos[webhook])
	return map[string]any{"webhooks": append([]webhook{}, all...)}, err
}

func (s *Server) createWebhook(r *http.Request, q *query, v *visitor) (any, error) {
	ctx := r.Context()
	var wanted struct {
		URL   string   `json:"url"`
		Kinds []string `json:"kinds"`
	}
	if err := errors.Join(q.done(), body(r, &wanted)); err != nil {
		return nil, err
	}
	if err := checkURL(wanted.URL); err != nil {
		return nil, err
	}
	if len(wanted.Kinds) == 0 || slices.ContainsFunc(wanted.Kinds, func(k string) bool { return !slices.Contains(notificationKinds, k) }) {
		return nil, refuse(http.StatusBadRequest, "bad_kinds", "Name the kinds of notifications to send.")
	}
	secret := random()
	sealed, err := box.SealAnonymous(nil, []byte(secret), s.WebhookLock, rand.Reader)
	if err != nil {
		return nil, err
	}
	const most = 3
	var id int64
	// Without the right to read secrets nothing is returned but the id.
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := lock(ctx, tx, v.id); err != nil {
			return err
		}
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM webhooks WHERE account_id = $1`, v.id).Scan(&count); err != nil {
			return err
		}
		if count >= most {
			return refuse(http.StatusConflict, "webhook_limit_reached", "An account has at most 3 webhooks. Remove one first.")
		}
		return tx.QueryRow(ctx, `INSERT INTO webhooks (account_id, url, secret_ciphertext, kinds) VALUES ($1, $2, $3, $4) RETURNING id`,
			v.id, wanted.URL, sealed, slices.Compact(slices.Sorted(slices.Values(wanted.Kinds)))).Scan(&id)
	})
	if err != nil {
		return nil, err
	}
	w := struct {
		webhook
		Secret string `json:"secret"`
	}{Secret: secret}
	err = s.db.QueryRow(ctx, `SELECT id, url, kinds, created_at, disabled_at FROM webhooks WHERE id = $1`, id).Scan(&w.ID, &w.URL, &w.Kinds, &w.CreatedAt, &w.DisabledAt)
	return answer{http.StatusCreated, w}, err
}

func (s *Server) deleteWebhook(r *http.Request, q *query, v *visitor) (any, error) {
	id, err := pathID(r, "webhook_id")
	if err = errors.Join(err, q.done()); err != nil {
		return nil, err
	}
	return nil, changed(s.db.Exec(r.Context(), `DELETE FROM webhooks WHERE id = $1 AND account_id = $2`, id, v.id))
}

func (s *Server) appealSanction(r *http.Request, q *query, v *visitor) (any, error) {
	ctx := r.Context()
	id, err := pathID(r, "sanction_id")
	var appeal struct {
		Body string `json:"body"`
	}
	if err = errors.Join(err, q.done(), body(r, &appeal)); err != nil {
		return nil, err
	}
	if n := utf8.RuneCountInString(appeal.Body); n == 0 || n > 4000 {
		return nil, refuse(http.StatusBadRequest, "bad_body", "Say in up to 4000 characters what is wrong with the decision.")
	}
	var starts time.Time
	var revoked, appealed bool
	if err := s.db.QueryRow(ctx, `
		SELECT starts_at, revoked_at IS NOT NULL, EXISTS (SELECT FROM appeals WHERE sanction_id = s.id) FROM sanctions s WHERE id = $1 AND account_id = $2`, id, v.id).
		Scan(&starts, &revoked, &appealed); err != nil {
		return nil, err
	}
	switch {
	case revoked:
		return nil, refuse(http.StatusConflict, "revoked", "The sanction has been revoked.")
	case appealed:
		return nil, refuse(http.StatusConflict, "appealed", "There is an appeal already.")
	case time.Since(starts) > 14*24*time.Hour:
		return nil, refuse(http.StatusConflict, "too_late", "An appeal is possible within 14 days.")
	}
	_, err = s.db.Exec(ctx, `INSERT INTO appeals (sanction_id, body) VALUES ($1, $2) ON CONFLICT DO NOTHING`, id, appeal.Body)
	return nil, err
}

func (s *Server) createReport(r *http.Request, q *query, v *visitor) (any, error) {
	ctx := r.Context()
	var report struct {
		Target struct {
			Kind string `json:"kind"`
			ID   int64  `json:"id"`
		} `json:"target"`
		Category string `json:"category"`
		Body     string `json:"body"`
	}
	if err := errors.Join(q.done(), body(r, &report)); err != nil {
		return nil, err
	}
	// A practice game is its owner's secret, so that there is one is not given away either.
	target, ok := map[string]string{"bot": "bots WHERE", "game": "games WHERE mode <> 'practice' AND", "account": "accounts WHERE"}[report.Target.Kind]
	if n := utf8.RuneCountInString(report.Body); !ok || n == 0 || n > 2000 ||
		!slices.Contains([]string{"thrown_games", "multi_account", "collusion", "content", "other"}, report.Category) {
		return nil, refuse(http.StatusBadRequest, "bad_body", "Say whom or what the report is about, why, and what happened.")
	}
	const mostPerDay = 20
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := lock(ctx, tx, v.id); err != nil {
			return err
		}
		return changed(tx.Exec(ctx, `
		INSERT INTO user_reports (reporter_account_id, target_kind, target_id, category, body)
		SELECT $1, $2, $3, $4, $5 WHERE EXISTS (SELECT FROM `+target+` id = $3)
			AND (SELECT count(*) FROM user_reports WHERE reporter_account_id = $1 AND created_at > now() - interval '1 day') < $6`,
			v.id, report.Target.Kind, report.Target.ID, report.Category, report.Body, mostPerDay))
	})
	if err != nil {
		return nil, err
	}
	return answer{status: http.StatusAccepted}, nil
}
