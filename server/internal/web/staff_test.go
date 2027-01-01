package web_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"
)

func (town *town) member(id int64, login string) (*person, int64) {
	town.t.Helper()
	p := town.signIn(id, login)
	return p, town.one(`SELECT id FROM accounts WHERE github_id = $1`, id)
}

func TestStaffDecisions(t *testing.T) {
	town := build(t)
	boss, bossID := town.member(10, "boss")
	mod, modID := town.member(11, "mod")
	town.exec(`UPDATE accounts SET role = 'admin' WHERE id = $1`, bossID)
	town.exec(`UPDATE accounts SET role = 'staff' WHERE id = $1`, modID)
	ann, annID := town.member(12, "ann")
	created := ann.call(town, "POST", "/v1/me/bots", "/v1/me/bots", map[string]any{"ladder": "2p", "name": "Beryl", "description": "Spam."}, 201)
	token, botID := created["token"].(string), id(created["bot"].(map[string]any)["bot"].(map[string]any)["id"])
	town.play(token, true, 1, anyMove)
	town.eventually(1, `SELECT count(*) FROM bots WHERE id = $1 AND status = 'active'`, botID)
	town.play(token, false, 3, anyMove)
	town.eventually(3, `SELECT count(*) FROM games WHERE mode = 'ranked' AND published_at IS NOT NULL`)
	counted := `SELECT games FROM quick_ratings WHERE bot_id = $1`
	if n := town.one(counted, botID); n != 3 {
		t.Fatalf("%d games count", n)
	}

	ann.call(town, "GET", "/v1/admin/cases", "/v1/admin/cases", nil, 403)
	key := mod.call(town, "POST", "/v1/me/tokens", "/v1/me/tokens", map[string]any{"name": "api", "access": "write"}, 201)
	r, err := http.NewRequest("GET", town.origin+"/v1/admin/cases", nil)
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("Authorization", "Bearer "+key["secret"].(string))
	response, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusForbidden {
		t.Errorf("a staff API token reached the moderation API: %s", response.Status)
	}
	opened := mod.call(town, "POST", "/v1/admin/cases", "/v1/admin/cases", map[string]any{"category": "thrown_games", "summary": "Lost on purpose."}, 201)
	matter := id(opened["id"])

	// A void takes its games out of the ratings, and its reversal puts them back.
	first := town.one(`SELECT min(id) FROM games WHERE mode = 'ranked'`)
	before := town.one(`SELECT round(mu * 1000) FROM quick_ratings WHERE bot_id = $1`, botID)
	void := func(body map[string]any, want int) map[string]any {
		t.Helper()
		body["case_id"], body["kind"] = matter, "violation"
		return mod.call(town, "POST", "/v1/admin/voids", "/v1/admin/voids", body, want)
	}
	done := `SELECT count(*) FROM rating_recomputations WHERE finished_at IS NOT NULL`
	if answer := void(map[string]any{"game_ids": []int64{first}}, 202); answer["games_voided"] != 1.0 || len(answer["recomputations"].([]any)) != 1 {
		t.Errorf("the void did %v", answer)
	}
	void(map[string]any{"game_ids": []int64{first}}, 409)
	town.eventually(1, done)
	if n := town.one(counted, botID); n != 2 {
		t.Errorf("%d games count after one of three was voided", n)
	}
	if game := town.get("/v1/games/{game_id}", fmt.Sprintf("/v1/games/%d", first)); game["void"] == nil {
		t.Errorf("the game does not say that it is void: %v", game)
	}
	mod.call(town, "POST", "/v1/admin/voids/reversals", "/v1/admin/voids/reversals", map[string]any{"case_id": matter, "game_ids": []int64{first}}, 202)
	town.eventually(2, done)
	if n, rating := town.one(counted, botID), town.one(`SELECT round(mu * 1000) FROM quick_ratings WHERE bot_id = $1`, botID); n != 3 || rating != before {
		t.Errorf("%d games and a strength of %d after the reversal, not 3 and %d", n, rating, before)
	}
	if n := len(town.get("/v1/ladders/{ladder}/recomputations", "/v1/ladders/2p/recomputations")["recomputations"].([]any)); n != 2 {
		t.Errorf("%d recomputations are public", n)
	}
	// Once results are final a void leaves the quick rating alone, and the public count follows all the same.
	career := func() any {
		return town.get("/v1/bots/{bot_id}", fmt.Sprintf("/v1/bots/%d", botID))["career"].(map[string]any)["games"]
	}
	void(map[string]any{"game_ids": []int64{first}}, 202)
	town.eventually(3, done)
	town.exec(`UPDATE games SET finished_at = finished_at - interval '40 days' WHERE id = $1`, first)
	mod.call(town, "POST", "/v1/admin/voids/reversals", "/v1/admin/voids/reversals", map[string]any{"case_id": matter, "game_ids": []int64{first}}, 202)
	if n := career(); n != 3.0 {
		t.Errorf("%v games in the career after a late reversal", n)
	}
	void(map[string]any{"game_ids": []int64{first}}, 202)
	if n := career(); n != 2.0 {
		t.Errorf("%v games in the career after a late void", n)
	}
	mod.call(town, "POST", "/v1/admin/voids/reversals", "/v1/admin/voids/reversals", map[string]any{"case_id": matter, "game_ids": []int64{first}}, 202)

	// A fault of the arena costs nobody anything, also if it turns out to have been none.
	town.exec(`INSERT INTO bot_penalties (bot_id, kind, game_id, created_at, until) VALUES ($1, 'revalidate', $2, now(), now() + interval '1 hour')`, botID, first)
	town.exec(`UPDATE bots SET status = 'revalidate' WHERE id = $1`, botID)
	mod.call(town, "POST", "/v1/admin/voids", "/v1/admin/voids", map[string]any{"case_id": matter, "kind": "fault", "game_ids": []int64{first}}, 202)
	mod.call(town, "POST", "/v1/admin/voids/reversals", "/v1/admin/voids/reversals", map[string]any{"case_id": matter, "game_ids": []int64{first}}, 202)
	if n := town.one(`SELECT count(*) FROM bots b WHERE id = $1 AND status = 'active' AND NOT EXISTS (SELECT FROM bot_penalties WHERE bot_id = b.id AND kind = 'revalidate')`, botID); n != 1 {
		t.Error("the bot still pays for the fault")
	}

	town.exec(`UPDATE games SET finished_at = finished_at + interval '40 days' WHERE id = $1`, first)
	together := map[string]any{"accounts": []int64{annID}, "ladder": "2p", "from": time.Now().Add(-time.Hour), "to": time.Now().Add(time.Hour)}
	if answer := void(map[string]any{"together": together}, 202); answer["games_voided"] != 3.0 {
		t.Errorf("the void of an account's games did %v", answer)
	}

	// Sanctions, an appeal, and its decision.
	ban := map[string]any{"account_id": annID, "case_id": matter, "level": "ranked_ban", "days": 30, "public_note": "Thrown games."}
	sanction := id(mod.call(town, "POST", "/v1/admin/sanctions", "/v1/admin/sanctions", ban, 201)["id"])
	town.eventually(1, `SELECT count(*) FROM notifications WHERE kind = 'sanction' AND account_id = $1 AND jsonb_array_length(payload->'game_ids') = 3`, annID)
	if me := ann.call(town, "GET", "/v1/me", "/v1/me", nil, 200); len(me["sanctions"].([]any)) != 1 {
		t.Errorf("the account does not show its sanction: %v", me)
	}
	const conduct = "/v1/me/bots/{bot_id}/conduct"
	conductPath := fmt.Sprintf("/v1/me/bots/%d/conduct", botID)
	mod.call(town, "GET", conduct, conductPath, nil, 404)
	if got := ann.call(town, "GET", conduct, conductPath, nil, 200)["status"]; got != "suspended" {
		t.Errorf("the suspended bot's conduct shows status %v", got)
	}
	ann.call(town, "PUT", "/v1/me/sanctions/{sanction_id}/appeal", fmt.Sprintf("/v1/me/sanctions/%d/appeal", sanction), map[string]any{"body": "I did not."}, 204)
	queue := mod.call(town, "GET", "/v1/admin/queue", "/v1/admin/queue", nil, 200)
	appeal := id(queue["appeals"].([]any)[0].(map[string]any)["id"])
	path := fmt.Sprintf("/v1/admin/queue/appeal/%d", appeal)
	const resolve = "/v1/admin/queue/{kind}/{item_id}"
	mod.call(town, "PUT", resolve, path, map[string]any{"outcome": "reduced", "ends_at": time.Now().AddDate(1, 0, 0), "note": "longer?"}, 409)
	mod.call(town, "PUT", resolve, path, map[string]any{"outcome": "reduced", "ends_at": time.Now().AddDate(0, 0, 3), "note": "First time."}, 204)
	mod.call(town, "PUT", resolve, path, map[string]any{"outcome": "upheld", "note": "again"}, 404)
	town.eventually(1, `SELECT count(*) FROM notifications WHERE kind = 'appeal_decided' AND account_id = $1`, annID)
	mod.call(town, "DELETE", "/v1/admin/sanctions/{sanction_id}", fmt.Sprintf("/v1/admin/sanctions/%d", sanction), nil, 204)

	forGood := map[string]any{"account_id": annID, "case_id": matter, "public_note": "Again."}
	mod.call(town, "POST", "/v1/admin/permanent-bans", "/v1/admin/permanent-bans", forGood, 403)
	boss.call(town, "POST", "/v1/admin/permanent-bans", "/v1/admin/permanent-bans", forGood, 201)
	ann.call(town, "POST", "/v1/me/bots", "/v1/me/bots", map[string]any{"ladder": "2p", "name": "Beryl Two"}, 403)

	// Nobody decides about themselves.
	own := map[string]any{"account_id": modID, "case_id": matter, "level": "warning", "public_note": "Me."}
	mod.call(town, "POST", "/v1/admin/sanctions", "/v1/admin/sanctions", own, 403)

	town.exec(`INSERT INTO flags (kind, ladder_id, bot_id, score, evidence) VALUES ('strength_swing', '2p', $1, 4.5, '{"games": 40}')`, botID)
	town.exec(`INSERT INTO listing_reviews (bot_id, house_z) VALUES ($1, -4.2)`, botID)
	ann.call(town, "POST", "/v1/me/reports", "/v1/me/reports", map[string]any{"target": map[string]any{"kind": "bot", "id": botID}, "category": "other", "body": "Mine."}, 202)
	queue = mod.call(town, "GET", "/v1/admin/queue", "/v1/admin/queue", nil, 200)
	for list, how := range map[string][2]any{
		"flags": {"flag", map[string]any{"outcome": "escalated", "case_id": matter}}, "reports": {"report", map[string]any{"outcome": "dismissed"}},
		"listing_reviews": {"listing-review", map[string]any{"outcome": "cleared", "note": "Chance."}},
	} {
		item := id(queue[list].([]any)[0].(map[string]any)["id"])
		mod.call(town, "PUT", resolve, fmt.Sprintf("/v1/admin/queue/%s/%d", how[0], item), how[1], 204)
	}

	mod.call(town, "PUT", "/v1/admin/bots/{bot_id}/name", fmt.Sprintf("/v1/admin/bots/%d/name", botID), map[string]any{"name": "Renamed One", "case_id": matter}, 204)
	mod.call(town, "POST", "/v1/admin/redactions", "/v1/admin/redactions", map[string]any{"case_id": matter, "what": "description", "bot_id": botID}, 202)
	bot := town.get("/v1/bots/{bot_id}", fmt.Sprintf("/v1/bots/%d", botID))
	if bot["description"] != "" || bot["bot"].(map[string]any)["name"] != "Renamed One" {
		t.Errorf("the bot is still %v", bot)
	}

	// The arena.
	mod.call(town, "PUT", "/v1/admin/arena/state", "/v1/admin/arena/state", map[string]any{"state": "draining"}, 403)
	boss.call(town, "PUT", "/v1/admin/arena/state", "/v1/admin/arena/state", map[string]any{"state": "draining"}, 202)
	town.eventually(1, `SELECT count(*) FROM arena_commands WHERE kind = 'drain' AND applied_at IS NOT NULL`)
	if status := town.get("/v1/status", "/v1/status"); status["arena"] != "draining" {
		t.Errorf("the status is %v", status)
	}
	boss.call(town, "PUT", "/v1/admin/arena/state", "/v1/admin/arena/state", map[string]any{"state": "open"}, 202)
	mod.call(town, "POST", "/v1/admin/arena/commands", "/v1/admin/arena/commands", map[string]any{"kind": "drop_bot", "bot_id": botID, "case_id": matter}, 202)
	mod.call(town, "POST", "/v1/admin/arena/commands", "/v1/admin/arena/commands", map[string]any{"kind": "disqualify", "game_id": 1, "seat": 0, "case_id": matter}, 202)

	setting := func(key string, value any, at time.Time, want int) {
		t.Helper()
		boss.call(town, "PUT", "/v1/admin/settings/{key}", "/v1/admin/settings/"+key, map[string]any{"value": value, "effective_at": at, "note": "Test."}, want)
	}
	setting("rating_quick", map[string]any{"tau": 2}, time.Now().AddDate(0, 0, 1), 409)
	setting("rating_quick", map[string]any{"tau": -2}, time.Now().AddDate(0, 1, 0), 400)
	setting("match_bands", []any{}, time.Now().AddDate(0, 1, 0), 400)
	setting("rating_quick", map[string]any{"tau": 2}, time.Now().AddDate(0, 1, 0), 204)
	town.get("/v1/settings", "/v1/settings")

	news := map[string]any{"kind": "rules", "title": map[string]any{"en": "New rules", "ja": "新しい規則"}, "body": map[string]any{"en": "From May.", "ja": "5月から。"}, "effective_at": time.Now().AddDate(0, 0, 14)}
	mod.call(town, "POST", "/v1/admin/announcements", "/v1/admin/announcements", news, 201)
	town.eventually(1, `SELECT count(*) FROM notifications WHERE kind = 'rules_change'`)
	town.get("/v1/announcements", "/v1/announcements")

	mod.call(town, "PUT", "/v1/admin/cases/{case_id}/closure", fmt.Sprintf("/v1/admin/cases/%d/closure", matter), nil, 204)
	void(map[string]any{"game_ids": []int64{first}}, 409)
	mod.call(town, "GET", "/v1/admin/cases", "/v1/admin/cases?open=false", nil, 200)
	var actions []string
	for _, e := range mod.call(town, "GET", "/v1/admin/audit-log", "/v1/admin/audit-log", nil, 200)["entries"].([]any) {
		actions = append(actions, e.(map[string]any)["action"].(string))
	}
	for _, action := range []string{"open_case", "void_games", "reverse_voids", "sanction", "revoke_sanction", "resolve_flag", "rename_bot", "redact", "drain", "resume", "disqualify", "change_setting", "announce", "close_case"} {
		if !slices.Contains(actions, action) {
			t.Errorf("the audit log misses %s: %v", action, actions)
		}
	}
}
