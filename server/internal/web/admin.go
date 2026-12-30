package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/massun-onibakuchi/facetline/server/internal/settings"
)

func (s *Server) adminRoutes() {
	staff := func(v *visitor) bool { return v.role == "staff" || v.role == "admin" }
	admin := func(v *visitor) bool { return v.role == "admin" }

	s.staff("PUT /v1/admin/cases/{case_id}/closure", "closeCase", staff, s.closeCase)
	s.staff("GET /v1/admin/cases", "listCases", staff, s.listCases)
	s.staff("POST /v1/admin/cases", "openCase", staff, s.openCase)
	s.staff("POST /v1/admin/voids", "voidGames", staff, s.voidGames)
	s.staff("POST /v1/admin/voids/reversals", "reverseVoids", staff, s.reverseVoids)
	s.staff("POST /v1/admin/sanctions", "issueSanction", staff, s.issueSanction)
	s.staff("POST /v1/admin/permanent-bans", "banForGood", admin, s.banForGood)
	s.staff("DELETE /v1/admin/sanctions/{sanction_id}", "revokeSanction", staff, s.revokeSanction)
	s.staff("GET /v1/admin/queue", "getModerationQueue", staff, s.getModerationQueue)
	s.staff("PUT /v1/admin/queue/{kind}/{item_id}", "resolveQueueItem", staff, s.resolveQueueItem)
	s.staff("PUT /v1/admin/bots/{bot_id}/name", "forceRenameBot", staff, s.forceRenameBot)
	s.staff("POST /v1/admin/redactions", "redactContent", staff, s.redactContent)
	s.staff("PUT /v1/admin/arena/state", "setArenaState", admin, s.setArenaState)
	s.staff("POST /v1/admin/arena/commands", "commandArena", staff, s.commandArena)
	s.staff("PUT /v1/admin/settings/{key}", "changeSetting", admin, s.changeSetting)
	s.staff("POST /v1/admin/announcements", "publishAnnouncement", staff, s.publishAnnouncement)
	s.staff("GET /v1/admin/audit-log", "listAuditLog", staff, s.listAuditLog)
}

// decision is a staff action under way: everything it does, its entry in the audit log included,
// happens in one transaction.
type decision struct {
	pgx.Tx
	server *Server
	r      *http.Request
	by     *visitor
	batch  pgx.Batch
	logged bool
}

// staff registers an operation for people with a role, who have also passed the edge's sign-in.
func (s *Server) staff(pattern, operation string, allowed func(*visitor) bool, f func(ctx context.Context, d *decision, q *query) (any, error)) {
	s.personal(pattern, operation, func(v *visitor) bool { return v.session && allowed(v) }, func(r *http.Request, q *query, v *visitor) (any, error) {
		if s.Access != nil {
			if err := s.Access.check(r.Context(), r.Header.Get("Cf-Access-Jwt-Assertion"), time.Now()); err != nil {
				return nil, err
			}
		}
		var value any
		err := pgx.BeginFunc(r.Context(), s.db, func(tx pgx.Tx) (err error) {
			d := &decision{Tx: tx, server: s, r: r, by: v}
			if value, err = f(r.Context(), d, q); err != nil {
				return err
			}
			if changes(r) && !d.logged {
				return errors.New("web: a staff action without an audit entry: " + operation)
			}
			if d.batch.Len() == 0 {
				return nil
			}
			return tx.SendBatch(r.Context(), &d.batch).Close()
		})
		return value, err
	})
}

// audit writes down who did what to whom.
func (d *decision) audit(action, targetKind string, target any, detail map[string]any) {
	if detail == nil {
		detail = map[string]any{}
	}
	text, err := json.Marshal(detail)
	if err != nil {
		panic(err) // plain data
	}
	d.logged = true
	d.batch.Queue(`INSERT INTO audit_log (actor_account_id, action, target_kind, target_id, detail, ip) VALUES ($1, $2, $3, $4, $5, $6)`,
		d.by.id, action, targetKind, fmt.Sprint(target), text, d.server.client(d.r))
}

// notify tells an account, or with 0 everybody who has a bot.
func (d *decision) notify(account int64, kind string, payload map[string]any) {
	news := map[string]any{"kind": kind, "payload": payload}
	if account != 0 {
		news["account_id"] = account
	}
	text, err := json.Marshal(news)
	if err != nil {
		panic(err) // plain data
	}
	d.batch.Queue(`INSERT INTO jobs (kind, key, payload) VALUES ('notify', gen_random_uuid()::text, $1)`, text)
}

// disinterested refuses a decision that touches the decider's own account.
func (d *decision) disinterested(accounts ...int64) error {
	if slices.Contains(accounts, d.by.id) {
		return refuse(http.StatusForbidden, "own_matter", "Nobody decides a matter of their own.")
	}
	return nil
}

// openCaseFor checks that a decision refers to a case that is open.
func (d *decision) openCaseFor(ctx context.Context, id int64) error {
	var open bool
	err := d.QueryRow(ctx, `SELECT closed_at IS NULL FROM cases WHERE id = $1`, id).Scan(&open)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && !open {
		return refuse(http.StatusConflict, "no_open_case", "Decisions refer to an open case.")
	}
	return err
}

func (s *Server) closeCase(ctx context.Context, d *decision, q *query) (any, error) {
	id, err := pathID(d.r, "case_id")
	if err = errors.Join(err, q.done()); err != nil {
		return nil, err
	}
	d.audit("close_case", "case", id, nil)
	return nil, changed(d.Exec(ctx, `UPDATE cases SET closed_at = now() WHERE id = $1 AND closed_at IS NULL`, id))
}

func (s *Server) listCases(ctx context.Context, d *decision, q *query) (any, error) {
	open := q.flag("open")
	before := int64(1) << 62
	q.cursor(&before)
	if err := q.done(); err != nil {
		return nil, err
	}
	type entry struct {
		ID       int64      `json:"id"`
		Category string     `json:"category"`
		Summary  string     `json:"summary"`
		OpenedBy owner      `json:"opened_by"`
		OpenedAt time.Time  `json:"opened_at"`
		ClosedAt *time.Time `json:"closed_at"`
	}
	const page = 30
	rows, err := d.Query(ctx, `
		SELECT c.id, c.category, c.summary, a.id, a.login, a.avatar_url, a.staff_affiliated, c.opened_at, c.closed_at
		FROM cases c JOIN accounts a ON a.id = c.opened_by WHERE c.id < $1 AND (c.closed_at IS NULL) = $2 ORDER BY c.id DESC LIMIT $3`,
		before, open == nil || *open, page+1)
	if err != nil {
		return nil, err
	}
	var all []entry
	var e entry
	if _, err := pgx.ForEachRow(rows, []any{&e.ID, &e.Category, &e.Summary, &e.OpenedBy.ID, &e.OpenedBy.Login, &e.OpenedBy.AvatarURL, &e.OpenedBy.Staff, &e.OpenedAt, &e.ClosedAt},
		func() error { all = append(all, e); return nil }); err != nil {
		return nil, err
	}
	list, next := paged(q, all, page, func(e entry) any { return e.ID })
	return map[string]any{"cases": list, "next": next}, nil
}

func (s *Server) openCase(ctx context.Context, d *decision, q *query) (any, error) {
	var wanted struct {
		Category string `json:"category"`
		Summary  string `json:"summary"`
	}
	if err := errors.Join(q.done(), body(d.r, &wanted)); err != nil {
		return nil, err
	}
	if !slices.Contains([]string{"thrown_games", "multi_account", "collusion", "content", "attack", "other"}, wanted.Category) || wanted.Summary == "" {
		return nil, refuse(http.StatusBadRequest, "bad_body", "Give a category and a summary.")
	}
	var id int64
	err := d.QueryRow(ctx, `INSERT INTO cases (category, summary, opened_by) VALUES ($1, $2, $3) RETURNING id`, wanted.Category, wanted.Summary, d.by.id).Scan(&id)
	d.audit("open_case", "case", id, map[string]any{"category": wanted.Category})
	return answer{http.StatusCreated, map[string]any{"id": id}}, err
}

// affected is a game that a void or its reversal is about.
type affected struct {
	id, seq int64
	ladder  string
	final   bool // its result counts in the quick ratings for good
	owners  []int64
}

const affectedSQL = `
	SELECT g.id, coalesce(g.seq, 0), g.ladder_id, g.finished_at <= now() - make_interval(days => $1),
		(SELECT array_agg(DISTINCT b.account_id) FROM game_seats s JOIN bots b ON b.id = s.bot_id WHERE s.game_id = g.id AND b.kind = 'user')
	FROM games g WHERE g.status = 'finished' AND g.mode <> 'practice' AND `

func (d *decision) affected(ctx context.Context, where string, args ...any) ([]affected, error) {
	current, err := d.server.settings.get(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := d.Query(ctx, affectedSQL+where+` ORDER BY g.id FOR UPDATE OF g`, append([]any{current.QuickFinalityDays}, args...)...)
	if err != nil {
		return nil, err
	}
	all, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (a affected, err error) {
		return a, row.Scan(&a.id, &a.seq, &a.ladder, &a.final, &a.owners)
	})
	if err != nil {
		return nil, err
	}
	for _, g := range all {
		if err := d.disinterested(g.owners...); err != nil {
			return nil, err
		}
	}
	return all, nil
}

// recompute has the quick ratings of the ladders calculated again from the earliest of the games
// whose results are not final yet, and everything else that depends on which games are valid.
func (d *decision) recompute(ctx context.Context, reason string, games []affected) (ids []int64, err error) {
	ids = []int64{}
	first, count := map[string]int64{}, map[string]int{}
	for _, g := range games {
		enqueue(&d.batch, "official", g.ladder)
		if g.final {
			continue
		}
		if count[g.ladder]++; first[g.ladder] == 0 || g.seq < first[g.ladder] {
			first[g.ladder] = g.seq
		}
	}
	for ladder, seq := range first {
		var id int64
		if err := d.QueryRow(ctx, `
			INSERT INTO rating_recomputations (ladder_id, reason, from_seq, games_changed, games_replayed) VALUES ($1, $2, $3, $4, 0) RETURNING id`,
			ladder, reason, seq, count[ladder]).Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
		enqueue(&d.batch, "recompute", ladder)
	}
	d.batch.Queue(`INSERT INTO arena_commands (kind, issued_by) VALUES ('refresh_histories', $1)`, d.by.id)
	return ids, nil
}

func idsOf(games []affected) (all, open []int64, owners []int64) {
	for _, g := range games {
		all = append(all, g.id)
		if !g.final {
			open = append(open, g.id)
		}
		owners = append(owners, g.owners...)
	}
	slices.Sort(owners)
	return all, open, slices.Compact(owners)
}

func (s *Server) voidGames(ctx context.Context, d *decision, q *query) (any, error) {
	var wanted struct {
		CaseID   int64   `json:"case_id"`
		Kind     string  `json:"kind"`
		GameIDs  []int64 `json:"game_ids"`
		Together *struct {
			Accounts []int64   `json:"accounts"`
			Ladder   string    `json:"ladder"`
			From     time.Time `json:"from"`
			To       time.Time `json:"to"`
		} `json:"together"`
	}
	if err := errors.Join(q.done(), body(d.r, &wanted)); err != nil {
		return nil, err
	}
	if wanted.Kind != "violation" && wanted.Kind != "fault" || (len(wanted.GameIDs) > 0) == (wanted.Together != nil) || wanted.Together != nil && len(wanted.Together.Accounts) == 0 {
		return nil, refuse(http.StatusBadRequest, "bad_body", "Give a kind, and either game_ids or together.")
	}
	if err := d.openCaseFor(ctx, wanted.CaseID); err != nil {
		return nil, err
	}
	var games []affected
	var err error
	if t := wanted.Together; t == nil {
		games, err = d.affected(ctx, `g.void_kind IS NULL AND g.id = ANY($2)`, wanted.GameIDs)
	} else {
		games, err = d.affected(ctx, `g.void_kind IS NULL AND ($2 = '' OR g.ladder_id = $2) AND g.finished_at >= $3 AND g.finished_at < $4 AND NOT EXISTS (
			SELECT FROM unnest($5::bigint[]) wanted WHERE NOT EXISTS (
				SELECT FROM game_seats s JOIN bots b ON b.id = s.bot_id WHERE s.game_id = g.id AND b.account_id = wanted))`, t.Ladder, t.From, t.To, t.Accounts)
	}
	if err != nil {
		return nil, err
	}
	if len(games) == 0 {
		return nil, refuse(http.StatusConflict, "nothing_to_void", "No valid finished game is meant.")
	}
	all, open, owners := idsOf(games)
	d.batch.Queue(`UPDATE games SET void_kind = $2::void_kind, voided_at = now(), void_case_id = $3, quick_excluded = quick_excluded OR id = ANY($4) WHERE id = ANY($1)`,
		all, wanted.Kind, wanted.CaseID, append([]int64{}, open...))
	if wanted.Kind == "fault" {
		// Nobody pays for a fault of ours: its penalties go for good, and a bot that only they sent back
		// to validation is active again.
		d.batch.Queue(`
			WITH waived AS (DELETE FROM bot_penalties WHERE game_id = ANY($1) RETURNING bot_id, kind), freed AS (
				UPDATE bots b SET status = 'active' WHERE b.status = 'revalidate' AND b.validated_at IS NOT NULL
					AND b.id IN (SELECT bot_id FROM waived WHERE kind = 'revalidate')
					AND NOT EXISTS (SELECT FROM bot_penalties p WHERE p.bot_id = b.id AND p.kind = 'revalidate' AND p.created_at > b.validated_at
						AND (p.game_id IS NULL OR p.game_id <> ALL($1))))
			INSERT INTO arena_commands (kind, payload, issued_by)
			SELECT DISTINCT 'refresh_bot', jsonb_build_object('bot_id', bot_id), $2::bigint FROM waived`, all, d.by.id)
	}
	ids, err := d.recompute(ctx, wanted.Kind, games)
	if err != nil {
		return nil, err
	}
	for _, account := range owners {
		theirs := []int64{}
		for _, g := range games {
			if slices.Contains(g.owners, account) {
				theirs = append(theirs, g.id)
			}
		}
		d.notify(account, "games_voided", map[string]any{"games": len(theirs), "kind": wanted.Kind, "game_ids": theirs[:min(len(theirs), gamesTold)]})
	}
	d.audit("void_games", "case", wanted.CaseID, map[string]any{"kind": wanted.Kind, "games": all})
	return answer{http.StatusAccepted, map[string]any{"games_voided": len(all), "games_final": len(all) - len(open), "recomputations": ids}}, nil
}

func (s *Server) reverseVoids(ctx context.Context, d *decision, q *query) (any, error) {
	var wanted struct {
		CaseID  int64   `json:"case_id"`
		GameIDs []int64 `json:"game_ids"`
	}
	if err := errors.Join(q.done(), body(d.r, &wanted)); err != nil {
		return nil, err
	}
	if err := d.openCaseFor(ctx, wanted.CaseID); err != nil {
		return nil, err
	}
	games, err := d.affected(ctx, `g.void_kind IS NOT NULL AND g.id = ANY($2)`, wanted.GameIDs)
	if err != nil {
		return nil, err
	}
	if len(games) == 0 {
		return nil, refuse(http.StatusConflict, "nothing_to_reverse", "None of these games is void.")
	}
	all, open, _ := idsOf(games)
	d.batch.Queue(`UPDATE games SET void_kind = NULL, voided_at = NULL, void_case_id = NULL, quick_excluded = quick_excluded AND NOT id = ANY($2) WHERE id = ANY($1)`,
		all, append([]int64{}, open...))
	ids, err := d.recompute(ctx, "reversal", games)
	if err != nil {
		return nil, err
	}
	d.audit("reverse_voids", "case", wanted.CaseID, map[string]any{"games": all})
	return answer{http.StatusAccepted, map[string]any{"recomputations": ids}}, nil
}

// relist has the standings of an account's ladders made again.
func (d *decision) relist(account int64) {
	d.batch.Queue(`
		INSERT INTO jobs (kind, key) SELECT DISTINCT 'official', ladder_id FROM bots WHERE account_id = $1 AND status <> 'retired'
		ON CONFLICT (kind, key) DO UPDATE SET requested_at = now()`, account)
}

// gamesTold is how many games a notification names.
const gamesTold = 100

// sanction issues one and tells the account, with the games of its bots that the case has voided.
func (d *decision) sanction(ctx context.Context, account, caseID int64, level string, days int, note string) (any, error) {
	if err := d.disinterested(account); err != nil {
		return nil, err
	}
	if err := d.openCaseFor(ctx, caseID); err != nil {
		return nil, err
	}
	var ends *time.Time
	if level == "ranked_ban" {
		ends = new(time.Now().AddDate(0, 0, days))
	}
	var id int64
	err := d.QueryRow(ctx, `
		INSERT INTO sanctions (account_id, case_id, level, ends_at, public_note, issued_by)
		SELECT id, $2, $3::sanction_level, $4, $5, $6 FROM accounts WHERE id = $1 AND role <> 'system' RETURNING id`, account, caseID, level, ends, note, d.by.id).Scan(&id)
	if err != nil {
		return nil, err
	}
	kind := "refresh_bot"
	if level == "permanent_ban" {
		kind = "drop_bot"
	}
	if level != "warning" {
		d.batch.Queue(`
			INSERT INTO arena_commands (kind, payload, issued_by)
			SELECT $2, jsonb_build_object('bot_id', id), $3::bigint FROM bots WHERE account_id = $1 AND status <> 'retired'`, account, kind, d.by.id)
		d.relist(account)
	}
	var x sanction
	if err := d.QueryRow(ctx, sanctionSQL+`WHERE s.id = $1`, id).Scan(&x.ID, &x.Level, &x.Category, &x.StartsAt, &x.EndsAt, &x.InForce, &x.PublicNote); err != nil {
		return nil, err
	}
	rows, err := d.Query(ctx, `
		SELECT g.id FROM games g WHERE g.void_kind IS NOT NULL AND g.void_case_id = $1
			AND EXISTS (SELECT FROM game_seats t JOIN bots b ON b.id = t.bot_id WHERE t.game_id = g.id AND b.account_id = $2) ORDER BY g.id DESC LIMIT $3`, caseID, account, gamesTold)
	if err != nil {
		return nil, err
	}
	games, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, err
	}
	d.notify(account, "sanction", map[string]any{"sanction_id": id, "level": level, "category": x.Category, "ends_at": ends, "note": note, "game_ids": append([]int64{}, games...)})
	d.audit("sanction", "account", account, map[string]any{"sanction": id, "level": level, "case": caseID, "ends_at": ends})
	return answer{http.StatusCreated, x}, nil
}

func (s *Server) issueSanction(ctx context.Context, d *decision, q *query) (any, error) {
	var wanted struct {
		AccountID  int64  `json:"account_id"`
		CaseID     int64  `json:"case_id"`
		Level      string `json:"level"`
		Days       int    `json:"days"`
		PublicNote string `json:"public_note"`
	}
	if err := errors.Join(q.done(), body(d.r, &wanted)); err != nil {
		return nil, err
	}
	if wanted.Level != "warning" && (wanted.Level != "ranked_ban" || wanted.Days < 1 || wanted.Days > 3650) {
		return nil, refuse(http.StatusBadRequest, "bad_body", "Give a level, and a ban's length in days.")
	}
	return d.sanction(ctx, wanted.AccountID, wanted.CaseID, wanted.Level, wanted.Days, wanted.PublicNote)
}

func (s *Server) banForGood(ctx context.Context, d *decision, q *query) (any, error) {
	var wanted struct {
		AccountID  int64  `json:"account_id"`
		CaseID     int64  `json:"case_id"`
		PublicNote string `json:"public_note"`
	}
	if err := errors.Join(q.done(), body(d.r, &wanted)); err != nil {
		return nil, err
	}
	return d.sanction(ctx, wanted.AccountID, wanted.CaseID, "permanent_ban", 0, wanted.PublicNote)
}

func (d *decision) revoke(ctx context.Context, id int64) (account int64, err error) {
	err = d.QueryRow(ctx, `SELECT account_id FROM sanctions WHERE id = $1 AND revoked_at IS NULL FOR UPDATE`, id).Scan(&account)
	if err != nil {
		return 0, err
	}
	if err := d.disinterested(account); err != nil {
		return 0, err
	}
	d.batch.Queue(`UPDATE sanctions SET revoked_at = now(), revoked_by = $2 WHERE id = $1`, id, d.by.id)
	d.batch.Queue(`
		INSERT INTO arena_commands (kind, payload, issued_by)
		SELECT 'refresh_bot', jsonb_build_object('bot_id', id), $2::bigint FROM bots WHERE account_id = $1 AND status <> 'retired'`, account, d.by.id)
	d.relist(account)
	return account, nil
}

func (s *Server) revokeSanction(ctx context.Context, d *decision, q *query) (any, error) {
	id, err := pathID(d.r, "sanction_id")
	if err = errors.Join(err, q.done()); err != nil {
		return nil, err
	}
	account, err := d.revoke(ctx, id)
	if err != nil {
		return nil, err
	}
	d.audit("revoke_sanction", "account", account, map[string]any{"sanction": id})
	return nil, nil
}

func (s *Server) getModerationQueue(ctx context.Context, d *decision, q *query) (any, error) {
	if err := q.done(); err != nil {
		return nil, err
	}
	// The database composes the lists; names are filled in below.
	lists := map[string]string{
		"flags": `SELECT jsonb_strip_nulls(jsonb_build_object('id', id, 'kind', kind, 'ladder', ladder_id, 'bot', bot_id, 'other_bot', other_bot_id, 'account', account_id, 'score', score,
				'evidence', evidence, 'created_at', created_at)) FROM flags WHERE resolved_at IS NULL ORDER BY created_at DESC LIMIT 200`,
		"reports": `SELECT jsonb_build_object('id', id, 'reporter', reporter_account_id, 'target', jsonb_build_object('kind', target_kind, 'id', target_id), 'category', category, 'body', body,
				'created_at', created_at) FROM user_reports WHERE resolved_at IS NULL ORDER BY created_at DESC LIMIT 200`,
		"listing_reviews": `SELECT jsonb_build_object('id', id, 'bot', bot_id, 'house_z', house_z, 'opened_at', opened_at) FROM listing_reviews WHERE outcome IS NULL ORDER BY opened_at DESC LIMIT 200`,
		"appeals": `SELECT jsonb_build_object('id', p.id, 'account', s.account_id, 'body', p.body, 'submitted_at', p.submitted_at, 'sanction', jsonb_build_object('id', s.id, 'level', s.level,
				'category', c.category, 'starts_at', s.starts_at, 'ends_at', s.ends_at, 'public_note', s.public_note,
				'in_force', s.level <> 'warning' AND s.revoked_at IS NULL AND s.starts_at <= now() AND (s.ends_at IS NULL OR s.ends_at > now())))
				FROM appeals p JOIN sanctions s ON s.id = p.sanction_id JOIN cases c ON c.id = s.case_id WHERE p.outcome IS NULL ORDER BY p.submitted_at LIMIT 200`,
	}
	result := map[string][]map[string]any{}
	var bots, accounts []int64
	number := func(v any) (int64, bool) {
		n, ok := v.(json.Number)
		id, err := n.Int64()
		return id, ok && err == nil
	}
	for name, sql := range lists {
		rows, err := d.Query(ctx, sql)
		if err != nil {
			return nil, err
		}
		items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (item map[string]any, err error) {
			var text json.RawMessage
			if err := row.Scan(&text); err != nil {
				return nil, err
			}
			return item, unmarshalNumbers(text, &item)
		})
		if err != nil {
			return nil, err
		}
		result[name] = append([]map[string]any{}, items...)
		for _, item := range items {
			for _, key := range []string{"bot", "other_bot"} {
				if id, ok := number(item[key]); ok {
					bots = append(bots, id)
				}
			}
			for _, key := range []string{"account", "reporter"} {
				if id, ok := number(item[key]); ok {
					accounts = append(accounts, id)
				}
			}
		}
	}
	refs, err := s.refs(ctx, bots)
	if err != nil {
		return nil, err
	}
	rows, err := d.Query(ctx, `SELECT id, login, avatar_url, staff_affiliated FROM accounts WHERE id = ANY($1)`, accounts)
	if err != nil {
		return nil, err
	}
	people := map[int64]owner{}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[owner])
	if err != nil {
		return nil, err
	}
	for _, o := range found {
		people[o.ID] = o
	}
	for _, items := range result {
		for _, item := range items {
			for _, key := range []string{"bot", "other_bot"} {
				if id, ok := number(item[key]); ok {
					item[key] = refs[id]
				}
			}
			for _, key := range []string{"account", "reporter"} {
				if id, ok := number(item[key]); ok {
					item[key] = people[id]
				}
			}
		}
	}
	return result, nil
}

func (s *Server) resolveQueueItem(ctx context.Context, d *decision, q *query) (any, error) {
	id, err := pathID(d.r, "item_id")
	var wanted struct {
		Outcome string     `json:"outcome"`
		CaseID  *int64     `json:"case_id"`
		EndsAt  *time.Time `json:"ends_at"`
		Note    string     `json:"note"`
	}
	if err = errors.Join(err, q.done(), body(d.r, &wanted)); err != nil {
		return nil, err
	}
	kind := d.r.PathValue("kind")
	outcomes := map[string][]string{
		"flag": {"dismissed", "escalated"}, "report": {"dismissed", "escalated"}, "listing-review": {"cleared", "upheld"}, "appeal": {"upheld", "reduced", "revoked"},
	}[kind]
	if outcomes == nil {
		return nil, errNotFound
	}
	if !slices.Contains(outcomes, wanted.Outcome) || (wanted.Outcome == "escalated") != (wanted.CaseID != nil) || (wanted.Outcome == "reduced") != (wanted.EndsAt != nil) {
		return nil, refuse(http.StatusBadRequest, "bad_body", "The outcome does not fit this kind of item.")
	}
	if wanted.CaseID != nil {
		if err := d.openCaseFor(ctx, *wanted.CaseID); err != nil {
			return nil, err
		}
	}
	d.audit("resolve_"+kind, kind, id, map[string]any{"outcome": wanted.Outcome, "case": wanted.CaseID, "ends_at": wanted.EndsAt, "note": wanted.Note})
	switch kind {
	case "flag":
		var owners []int64
		if err := d.QueryRow(ctx, `
			SELECT array_remove(ARRAY[f.account_id, x.account_id, y.account_id], NULL) FROM flags f LEFT JOIN bots x ON x.id = f.bot_id LEFT JOIN bots y ON y.id = f.other_bot_id
			WHERE f.id = $1 AND f.resolved_at IS NULL`, id).Scan(&owners); err != nil {
			return nil, err
		}
		if err := d.disinterested(owners...); err != nil {
			return nil, err
		}
		return nil, changed(d.Exec(ctx, `UPDATE flags SET resolved_at = now(), resolved_by = $2, case_id = $3 WHERE id = $1 AND resolved_at IS NULL`, id, d.by.id, wanted.CaseID))
	case "report":
		var owners []int64
		if err := d.QueryRow(ctx, `
			SELECT CASE target_kind WHEN 'account' THEN ARRAY[target_id] WHEN 'bot' THEN ARRAY(SELECT account_id FROM bots WHERE id = target_id)
				ELSE ARRAY(SELECT b.account_id FROM game_seats s JOIN bots b ON b.id = s.bot_id WHERE s.game_id = target_id) END
			FROM user_reports WHERE id = $1 AND resolved_at IS NULL`, id).Scan(&owners); err != nil {
			return nil, err
		}
		if err := d.disinterested(owners...); err != nil {
			return nil, err
		}
		return nil, changed(d.Exec(ctx, `UPDATE user_reports SET resolved_at = now(), case_id = $2 WHERE id = $1 AND resolved_at IS NULL`, id, wanted.CaseID))
	case "listing-review":
		var account int64
		var ladder string
		if err := d.QueryRow(ctx, `SELECT b.account_id, b.ladder_id FROM listing_reviews r JOIN bots b ON b.id = r.bot_id WHERE r.id = $1 AND r.outcome IS NULL`, id).Scan(&account, &ladder); err != nil {
			return nil, err
		}
		if err := d.disinterested(account); err != nil {
			return nil, err
		}
		enqueue(&d.batch, "official", ladder)
		return nil, changed(d.Exec(ctx, `UPDATE listing_reviews SET outcome = $2, decided_by = $3, decided_at = now(), note = $4 WHERE id = $1 AND outcome IS NULL`,
			id, wanted.Outcome, d.by.id, wanted.Note))
	}
	var sanctionID, account, issuer int64
	var level string
	var ends *time.Time
	if err := d.QueryRow(ctx, `
		SELECT s.id, s.account_id, s.issued_by, s.level::text, s.ends_at FROM appeals p JOIN sanctions s ON s.id = p.sanction_id WHERE p.id = $1 AND p.outcome IS NULL FOR UPDATE OF p`, id).
		Scan(&sanctionID, &account, &issuer, &level, &ends); err != nil {
		return nil, err
	}
	if err := d.disinterested(account); err != nil {
		return nil, err
	}
	switch wanted.Outcome {
	case "revoked":
		if _, err := d.revoke(ctx, sanctionID); err != nil {
			return nil, err
		}
	case "reduced":
		if level != "ranked_ban" || !wanted.EndsAt.Before(*ends) {
			return nil, refuse(http.StatusConflict, "not_reduced", "Only a ban for a time can be shortened.")
		}
		d.audit("reduce_sanction", "account", account, map[string]any{"sanction": sanctionID, "before": ends, "after": wanted.EndsAt})
		d.batch.Queue(`UPDATE sanctions SET ends_at = greatest($2, starts_at) WHERE id = $1`, sanctionID, wanted.EndsAt)
	}
	d.notify(account, "appeal_decided", map[string]any{"sanction_id": sanctionID, "outcome": wanted.Outcome, "ends_at": wanted.EndsAt, "note": wanted.Note})
	return nil, changed(d.Exec(ctx, `UPDATE appeals SET outcome = $2, decided_by = $3, decided_at = now(), note = $4 WHERE id = $1 AND outcome IS NULL`,
		id, wanted.Outcome, d.by.id, wanted.Note))
}

func (s *Server) forceRenameBot(ctx context.Context, d *decision, q *query) (any, error) {
	id, err := pathID(d.r, "bot_id")
	var wanted struct {
		Name   string `json:"name"`
		CaseID int64  `json:"case_id"`
	}
	if err = errors.Join(err, q.done(), body(d.r, &wanted)); err != nil {
		return nil, err
	}
	name, key, err := checkName(wanted.Name)
	if err != nil {
		return nil, err
	}
	if err := d.openCaseFor(ctx, wanted.CaseID); err != nil {
		return nil, err
	}
	var account int64
	var before string
	if err := d.QueryRow(ctx, `SELECT account_id, name FROM bots WHERE id = $1 AND kind = 'user' FOR UPDATE`, id).Scan(&account, &before); err != nil {
		return nil, err
	}
	if err := d.disinterested(account); err != nil {
		return nil, err
	}
	if _, err := d.Exec(ctx, `UPDATE bots SET name = $2, name_key = $3, renamed_at = now() WHERE id = $1`, id, name, key); err != nil {
		return nil, taken(err)
	}
	order(&d.batch, "refresh_bot", id, d.by.id)
	d.audit("rename_bot", "bot", id, map[string]any{"before": before, "after": name, "case": wanted.CaseID})
	return nil, nil
}

func (s *Server) redactContent(ctx context.Context, d *decision, q *query) (any, error) {
	var wanted struct {
		CaseID int64  `json:"case_id"`
		What   string `json:"what"`
		BotID  int64  `json:"bot_id"`
		GameID int64  `json:"game_id"`
		Seat   *int   `json:"seat"`
	}
	if err := errors.Join(q.done(), body(d.r, &wanted)); err != nil {
		return nil, err
	}
	if err := d.openCaseFor(ctx, wanted.CaseID); err != nil {
		return nil, err
	}
	var account int64
	switch wanted.What {
	case "description", "url":
		if err := d.QueryRow(ctx, `SELECT account_id FROM bots WHERE id = $1 AND kind = 'user'`, wanted.BotID).Scan(&account); err != nil {
			return nil, err
		}
		cleared := map[string]string{"description": "''", "url": "NULL"}[wanted.What]
		d.batch.Queue(`UPDATE bots SET `+wanted.What+` = `+cleared+` WHERE id = $1`, wanted.BotID)
		d.audit("redact", "bot", wanted.BotID, map[string]any{"what": wanted.What, "case": wanted.CaseID})
	case "report_notes":
		if wanted.Seat == nil {
			return nil, refuse(http.StatusBadRequest, "bad_body", "Whose notes? Give a seat.")
		}
		if err := d.QueryRow(ctx, `
			SELECT b.account_id FROM game_seats s JOIN games g ON g.id = s.game_id JOIN bots b ON b.id = s.bot_id
			WHERE g.id = $1 AND s.seat = $2 AND g.has_reports AND g.mode <> 'practice'`, wanted.GameID, *wanted.Seat).Scan(&account); err != nil {
			return nil, err
		}
		payload, err := json.Marshal(map[string]any{"game_id": wanted.GameID, "seat": *wanted.Seat})
		if err != nil {
			return nil, err
		}
		d.batch.Queue(`INSERT INTO jobs (kind, key, payload) VALUES ('redact', $1, $2) ON CONFLICT (kind, key) DO UPDATE SET requested_at = now()`,
			fmt.Sprintf("%d:%d", wanted.GameID, *wanted.Seat), payload)
		d.audit("redact", "game", wanted.GameID, map[string]any{"what": wanted.What, "seat": *wanted.Seat, "case": wanted.CaseID})
	default:
		return nil, refuse(http.StatusBadRequest, "bad_body", "Remove what? A description, a url or report_notes.")
	}
	return answer{status: http.StatusAccepted}, d.disinterested(account)
}

func (s *Server) setArenaState(ctx context.Context, d *decision, q *query) (any, error) {
	var wanted struct {
		State string `json:"state"`
	}
	if err := errors.Join(q.done(), body(d.r, &wanted)); err != nil {
		return nil, err
	}
	kind, ok := map[string]string{"open": "resume", "draining": "drain"}[wanted.State]
	if !ok {
		return nil, refuse(http.StatusBadRequest, "bad_body", "The arena is open or draining.")
	}
	return d.command(ctx, kind, nil, "arena", "arena", nil)
}

// command hands an order to the arena.
func (d *decision) command(ctx context.Context, kind string, payload map[string]any, targetKind string, target any, detail map[string]any) (any, error) {
	if payload == nil {
		payload = map[string]any{}
	}
	text, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	var id int64
	err = d.QueryRow(ctx, `INSERT INTO arena_commands (kind, payload, issued_by) VALUES ($1, $2, $3) RETURNING id`, kind, text, d.by.id).Scan(&id)
	d.audit(kind, targetKind, target, detail)
	return answer{http.StatusAccepted, map[string]any{"command_id": id}}, err
}

func (s *Server) commandArena(ctx context.Context, d *decision, q *query) (any, error) {
	var wanted struct {
		Kind   string `json:"kind"`
		GameID int64  `json:"game_id"`
		Seat   *int   `json:"seat"`
		BotID  int64  `json:"bot_id"`
		CaseID *int64 `json:"case_id"`
	}
	if err := errors.Join(q.done(), body(d.r, &wanted)); err != nil {
		return nil, err
	}
	detail := map[string]any{"case": wanted.CaseID}
	switch {
	case wanted.Kind == "disqualify" && wanted.Seat != nil && *wanted.Seat >= 0 && *wanted.Seat <= 3 && wanted.GameID > 0:
		// Nobody here knows who sits in a live game, the decider included: that is the safeguard.
		detail["seat"] = *wanted.Seat
		return d.command(ctx, "disqualify", map[string]any{"game_id": wanted.GameID, "seat": *wanted.Seat}, "game", wanted.GameID, detail)
	case wanted.Kind == "drop_bot" && wanted.BotID > 0:
		var account int64
		if err := d.QueryRow(ctx, `SELECT account_id FROM bots WHERE id = $1`, wanted.BotID).Scan(&account); err != nil {
			return nil, err
		}
		if err := d.disinterested(account); err != nil {
			return nil, err
		}
		return d.command(ctx, "drop_bot", map[string]any{"bot_id": wanted.BotID}, "bot", wanted.BotID, detail)
	}
	return nil, refuse(http.StatusBadRequest, "bad_body", "Disqualify a seat of a game, or drop a bot.")
}

func (s *Server) changeSetting(ctx context.Context, d *decision, q *query) (any, error) {
	var wanted struct {
		Value       json.RawMessage `json:"value"`
		EffectiveAt time.Time       `json:"effective_at"`
		Note        string          `json:"note"`
	}
	if err := errors.Join(q.done(), body(d.r, &wanted)); err != nil {
		return nil, err
	}
	key, ok := settings.Lookup(d.r.PathValue("key"))
	if !ok {
		return nil, errNotFound
	}
	now := time.Now()
	current, err := settings.Load(ctx, d, wanted.EffectiveAt)
	if err != nil {
		return nil, err
	}
	if err := current.Set(key, wanted.Value); err != nil {
		return nil, refuse(http.StatusBadRequest, "bad_value", err.Error())
	}
	if wanted.EffectiveAt.Before(now.Add(key.Lead).Add(-time.Minute)) {
		return nil, refuse(http.StatusConflict, "too_soon", fmt.Sprintf("A change of %s takes effect %s days after its announcement at the earliest.", key.Name, strconv.Itoa(int(key.Lead.Hours()/24))))
	}
	d.batch.Queue(`
		INSERT INTO settings_changes (key, value, public, announced_at, effective_at, changed_by, note) VALUES ($1, $2, $3, least($4::timestamptz, $5::timestamptz), $5, $6, $7)
		ON CONFLICT (key, effective_at) DO NOTHING`, key.Name, []byte(current.Value(key)), !key.Secret, now, wanted.EffectiveAt, d.by.id, wanted.Note)
	d.batch.Queue(`INSERT INTO arena_commands (kind, issued_by) VALUES ('reload_settings', $1)`, d.by.id)
	d.audit("change_setting", "setting", key.Name, map[string]any{"value": wanted.Value, "effective_at": wanted.EffectiveAt})
	return nil, nil
}

func (s *Server) publishAnnouncement(ctx context.Context, d *decision, q *query) (any, error) {
	var a struct {
		Kind        string     `json:"kind"`
		Title       localized  `json:"title"`
		Body        localized  `json:"body"`
		EffectiveAt *time.Time `json:"effective_at"`
	}
	if err := errors.Join(q.done(), body(d.r, &a)); err != nil {
		return nil, err
	}
	if !slices.Contains([]string{"news", "maintenance", "rules", "incident"}, a.Kind) || a.Title.EN == "" || a.Title.JA == "" || a.Body.EN == "" || a.Body.JA == "" {
		return nil, refuse(http.StatusBadRequest, "bad_body", "Give a kind, and a title and a body in both languages.")
	}
	var id int64
	err := d.QueryRow(ctx, `
		INSERT INTO announcements (kind, title_en, title_ja, body_en, body_ja, effective_at) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		a.Kind, a.Title.EN, a.Title.JA, a.Body.EN, a.Body.JA, a.EffectiveAt).Scan(&id)
	if err != nil {
		return nil, err
	}
	if kind, ok := map[string]string{"rules": "rules_change", "maintenance": "maintenance"}[a.Kind]; ok {
		d.notify(0, kind, map[string]any{"announcement_id": id, "title": a.Title, "effective_at": a.EffectiveAt})
	}
	d.audit("announce", "announcement", id, map[string]any{"kind": a.Kind})
	return answer{status: http.StatusCreated}, nil
}

func (s *Server) listAuditLog(ctx context.Context, d *decision, q *query) (any, error) {
	kind, target := q.text("target_kind", 40), q.text("target_id", 80)
	before := int64(1) << 62
	q.cursor(&before)
	if err := q.done(); err != nil {
		return nil, err
	}
	type entry struct {
		ID         int64           `json:"id"`
		Actor      owner           `json:"actor"`
		Action     string          `json:"action"`
		TargetKind string          `json:"target_kind"`
		TargetID   string          `json:"target_id"`
		Detail     json.RawMessage `json:"detail"`
		At         time.Time       `json:"at"`
	}
	const page = 50
	rows, err := d.Query(ctx, `
		SELECT l.id, a.id, a.login, a.avatar_url, a.staff_affiliated, l.action, l.target_kind, l.target_id, l.detail, l.at
		FROM audit_log l JOIN accounts a ON a.id = l.actor_account_id
		WHERE l.id < $1 AND ($2 = '' OR l.target_kind = $2) AND ($3 = '' OR l.target_id = $3) ORDER BY l.id DESC LIMIT $4`, before, kind, target, page+1)
	if err != nil {
		return nil, err
	}
	all, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (e entry, err error) {
		return e, row.Scan(&e.ID, &e.Actor.ID, &e.Actor.Login, &e.Actor.AvatarURL, &e.Actor.Staff, &e.Action, &e.TargetKind, &e.TargetID, &e.Detail, &e.At)
	})
	if err != nil {
		return nil, err
	}
	all, next := paged(q, all, page, func(e entry) any { return e.ID })
	return map[string]any{"entries": all, "next": next}, nil
}
