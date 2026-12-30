package web

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/massun-onibakuchi/facetline/server/internal/settings"
)

func (s *Server) getOwner(r *http.Request, q *query) (any, error) {
	ctx := r.Context()
	id, err := pathID(r, "account_id")
	if err != nil {
		return nil, err
	}
	if err := q.done(); err != nil {
		return nil, err
	}
	var o owner
	if err := s.db.QueryRow(ctx, `SELECT id, login, avatar_url, staff_affiliated FROM accounts WHERE id = $1`, id).Scan(&o.ID, &o.Login, &o.AvatarURL, &o.Staff); err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, `SELECT`+refSQL+`FROM bots b JOIN accounts a ON a.id = b.account_id WHERE a.id = $1 ORDER BY b.ladder_id, b.id`, id)
	if err != nil {
		return nil, err
	}
	bots := []botRef{}
	var b botRef
	if _, err := pgx.ForEachRow(rows, b.ref(), func() error { bots = append(bots, b); return nil }); err != nil {
		return nil, err
	}
	return map[string]any{"owner": o, "bots": bots}, nil
}

func (s *Server) search(r *http.Request, q *query) (any, error) {
	ctx := r.Context()
	text, ladder := q.text("q", 39), q.text("ladder", 16)
	if len([]rune(text)) < 2 {
		q.fail("q", "want at least two characters")
	}
	if err := q.done(); err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, `
		SELECT`+refSQL+`FROM bots b JOIN accounts a ON a.id = b.account_id LEFT JOIN quick_ratings q ON q.bot_id = b.id
		WHERE b.name_key LIKE $1 AND ($2 = '' OR b.ladder_id = $2) ORDER BY b.status = 'retired', q.last_game_at DESC NULLS LAST, b.id LIMIT 10`, pattern(text), ladder)
	if err != nil {
		return nil, err
	}
	bots := []botRef{}
	var b botRef
	if _, err := pgx.ForEachRow(rows, b.ref(), func() error { bots = append(bots, b); return nil }); err != nil {
		return nil, err
	}
	rows, err = s.db.Query(ctx, `
		SELECT a.id, a.login, a.avatar_url, a.staff_affiliated FROM accounts a
		WHERE a.login_key LIKE $1 AND a.deleted_at IS NULL AND EXISTS (SELECT FROM bots b WHERE b.account_id = a.id AND ($2 = '' OR b.ladder_id = $2))
		ORDER BY length(a.login_key), a.login_key LIMIT 10`, pattern(text), ladder)
	if err != nil {
		return nil, err
	}
	owners, err := pgx.CollectRows(rows, pgx.RowToStructByPos[owner])
	if err != nil {
		return nil, err
	}
	return map[string]any{"bots": bots, "owners": append([]owner{}, owners...)}, nil
}

func (s *Server) listArchives(r *http.Request, q *query) (any, error) {
	ladder := q.text("ladder", 16)
	var after struct {
		Day    time.Time `json:"d"`
		Ladder string    `json:"l"`
	}
	follows := q.cursor(&after)
	if err := q.done(); err != nil {
		return nil, err
	}
	const page = 60
	rows, err := s.db.Query(r.Context(), `
		SELECT ladder_id, day, object_key, sha256, bytes, games FROM archives
		WHERE ($1 = '' OR ladder_id = $1) AND (NOT $2 OR day < $3::date OR day = $3::date AND ladder_id > $4) ORDER BY day DESC, ladder_id LIMIT $5`,
		ladder, follows, after.Day, after.Ladder, page+1)
	if err != nil {
		return nil, err
	}
	type archive struct {
		Ladder string `json:"ladder"`
		Day    string `json:"day"`
		URL    string `json:"url"`
		SHA256 string `json:"sha256"`
		Bytes  int64  `json:"bytes"`
		Games  int    `json:"games"`
	}
	var all []archive
	var a archive
	var day time.Time
	var key string
	var sum []byte
	if _, err := pgx.ForEachRow(rows, []any{&a.Ladder, &day, &key, &sum, &a.Bytes, &a.Games}, func() error {
		a.Day, a.URL, a.SHA256 = day.Format(time.DateOnly), s.DataURL+"/"+key, hex.EncodeToString(sum)
		all = append(all, a)
		return nil
	}); err != nil {
		return nil, err
	}
	list, next := paged(q, all, page, func(a archive) any {
		after.Day, _ = time.Parse(time.DateOnly, a.Day)
		after.Ladder = a.Ladder
		return after
	})
	return map[string]any{"archives": list, "next": next}, nil
}

type localized struct {
	EN string `json:"en"`
	JA string `json:"ja"`
}

type announcement struct {
	ID          int64      `json:"id"`
	Kind        string     `json:"kind"`
	Title       localized  `json:"title"`
	Body        localized  `json:"body"`
	PublishedAt time.Time  `json:"published_at"`
	EffectiveAt *time.Time `json:"effective_at"`
}

func (s *Server) listAnnouncements(r *http.Request, q *query) (any, error) {
	before := int64(1) << 62
	q.cursor(&before)
	if err := q.done(); err != nil {
		return nil, err
	}
	const page = 20
	rows, err := s.db.Query(r.Context(), `
		SELECT id, kind, title_en, title_ja, body_en, body_ja, published_at, effective_at FROM announcements
		WHERE id < $1 AND published_at <= now() ORDER BY id DESC LIMIT $2`, before, page+1)
	if err != nil {
		return nil, err
	}
	var all []announcement
	var a announcement
	if _, err := pgx.ForEachRow(rows, []any{&a.ID, &a.Kind, &a.Title.EN, &a.Title.JA, &a.Body.EN, &a.Body.JA, &a.PublishedAt, &a.EffectiveAt}, func() error {
		all = append(all, a)
		return nil
	}); err != nil {
		return nil, err
	}
	list, next := paged(q, all, page, func(a announcement) any { return a.ID })
	return map[string]any{"announcements": list, "next": next}, nil
}

func (s *Server) listSettings(r *http.Request, q *query) (any, error) {
	if err := q.done(); err != nil {
		return nil, err
	}
	current, err := s.settings.get(r.Context())
	if err != nil {
		return nil, err
	}
	type change struct {
		Value       json.RawMessage `json:"value"`
		AnnouncedAt time.Time       `json:"announced_at"`
		EffectiveAt time.Time       `json:"effective_at"`
		Note        string          `json:"note"`
	}
	type setting struct {
		Key         string          `json:"key"`
		Value       json.RawMessage `json:"value"`
		EffectiveAt time.Time       `json:"effective_at"`
		History     []change        `json:"history"`
	}
	rows, err := s.db.Query(r.Context(), `SELECT key, value, announced_at, effective_at, note FROM settings_changes WHERE public ORDER BY effective_at`)
	if err != nil {
		return nil, err
	}
	history := map[string][]change{}
	var key string
	var c change
	if _, err := pgx.ForEachRow(rows, []any{&key, &c.Value, &c.AnnouncedAt, &c.EffectiveAt, &c.Note}, func() error {
		c.Value = append(json.RawMessage(nil), c.Value...)
		history[key] = append(history[key], c)
		return nil
	}); err != nil {
		return nil, err
	}
	var opened time.Time
	if err := s.db.QueryRow(r.Context(), `SELECT coalesce(min(opened_at), now()) FROM ladders`).Scan(&opened); err != nil {
		return nil, err
	}
	all := []setting{}
	now := time.Now()
	for _, k := range settings.Keys {
		if k.Secret {
			continue
		}
		x := setting{Key: k.Name, Value: current.Value(k), EffectiveAt: opened, History: append([]change{}, history[k.Name]...)}
		for _, c := range x.History {
			if !c.EffectiveAt.After(now) {
				x.EffectiveAt = c.EffectiveAt
			}
		}
		all = append(all, x)
	}
	return map[string]any{"settings": all}, nil
}

// getOEmbed describes how another site shows a game or a bot's page.
func (s *Server) getOEmbed(r *http.Request, q *query) (any, error) {
	address := q.text("url", 500)
	width, height := q.number("maxwidth", 1, 10_000), q.number("maxheight", 1, 10_000)
	if err := q.done(); err != nil {
		return nil, err
	}
	u, err := url.Parse(address)
	if err != nil || !strings.HasPrefix(address, s.PublicURL+"/") {
		return nil, errNotFound
	}
	kind, rest, _ := strings.Cut(strings.TrimPrefix(u.Path, "/"), "/")
	id, err := strconv.ParseInt(strings.Trim(rest, "/"), 10, 64)
	if err != nil {
		return nil, errNotFound
	}
	title, w, h := "", 720, 540
	switch kind {
	case "games":
		if _, err := s.finished(r.Context(), id); err != nil {
			return nil, err
		}
		title = fmt.Sprintf("Facetline game %d", id)
	case "bots":
		b, err := s.refsOne(r.Context(), id)
		if err != nil {
			return nil, err
		}
		title, w, h = b.Name+" on Facetline", 480, 200
	default:
		return nil, errNotFound
	}
	if width != nil {
		w = min(w, *width)
	}
	if height != nil {
		h = min(h, *height)
	}
	from := fmt.Sprintf("%s/embed/%s/%d", s.PublicURL, kind, id)
	if d := u.Query().Get("d"); d != "" {
		from += "?d=" + url.QueryEscape(d)
	}
	return map[string]any{
		"version": "1.0", "type": "rich", "title": title, "provider_name": "Facetline", "width": w, "height": h,
		"html": fmt.Sprintf(`<iframe src="%s" width="%d" height="%d" title="%s" loading="lazy" style="border:0" allowfullscreen></iframe>`,
			html.EscapeString(from), w, h, html.EscapeString(title)),
	}, nil
}
