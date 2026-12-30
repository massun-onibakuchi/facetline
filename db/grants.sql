-- What each process may do to the database. Applied after the migrations on every deploy: the file
-- states the whole of it, so a grant that is removed here is gone after the next one.
--
--   * arena writes results and nothing about people. It reads no key that identifies an account.
--   * web writes what a signed-in person or staff asked for. It cannot write a result or a
--     rating, raise a role, register a house bot, rewrite the audit log, or read where bots
--     connect from and records that are not published yet.
--   * jobs writes what can be derived again and deletes what has expired. It cannot touch who
--     sat where, how a game ended, or any staff decision.
--   * Roles, house bots, ladders and rulesets change only through `facetline admin` on the host,
--     as the owner of the schema.
--
-- House bots have no database access at all. Passwords are set by `facetline admin migrate`, not here.
-- tools/check_schema.mjs proves the refusals.

BEGIN;

DO $$
DECLARE r text;
BEGIN
    FOREACH r IN ARRAY ARRAY['facetline_arena', 'facetline_web', 'facetline_jobs'] LOOP
        IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = r) THEN
            EXECUTE format('CREATE ROLE %I LOGIN', r);
        END IF;
    END LOOP;
END $$;

REVOKE ALL ON ALL TABLES IN SCHEMA public FROM PUBLIC, facetline_arena, facetline_web, facetline_jobs;

-- A public request that would hold a connection for longer is refused instead.
ALTER ROLE facetline_web SET statement_timeout = '5s';
ALTER ROLE facetline_web SET idle_in_transaction_session_timeout = '10s';
-- A finish that cannot get through is retried from the journal.
ALTER ROLE facetline_arena SET statement_timeout = '10s';
ALTER ROLE facetline_arena SET idle_in_transaction_session_timeout = '10s';
ALTER ROLE facetline_jobs SET idle_in_transaction_session_timeout = '60s';

-- ---------------------------------------------------------------------------------------------
-- arena
-- ---------------------------------------------------------------------------------------------

GRANT SELECT (id, login, github_created_at, role, staff_affiliated, deleted_at) ON accounts TO facetline_arena;
GRANT SELECT ON rulesets, ladders, bots, games, game_seats, bot_penalties, quick_ratings,
    quick_rating_log, sanctions, settings_changes, arena_commands, connection_log TO facetline_arena;

GRANT INSERT ON games, game_seats, record_spool, bot_penalties, quick_ratings, quick_rating_log,
    connection_log, jobs TO facetline_arena;
GRANT UPDATE (next_seq) ON ladders TO facetline_arena;
GRANT UPDATE (status, finished_at, termination, decisions, turns, seq, void_kind, voided_at, upset_p)
    ON games TO facetline_arena;
GRANT UPDATE (mu, sigma, provisional, games, eliminations, last_seq, last_game_at)
    ON quick_ratings TO facetline_arena;
GRANT UPDATE (status, validated_at) ON bots TO facetline_arena;
GRANT UPDATE (game_id) ON bot_penalties TO facetline_arena;
GRANT UPDATE (disconnected_at, close_code) ON connection_log TO facetline_arena;
GRANT UPDATE (applied_at, outcome) ON arena_commands TO facetline_arena;

-- ---------------------------------------------------------------------------------------------
-- web
-- ---------------------------------------------------------------------------------------------

GRANT SELECT ON accounts, web_sessions, api_tokens, rulesets, ladders, bots, bot_name_history, games,
    game_seats, game_seat_facts, bot_penalties, quick_ratings, quick_rating_log, rating_runs,
    official_ratings, head_to_head, bot_style_profiles, rating_recomputations, cases, sanctions,
    appeals, flags, user_reports, listing_reviews, audit_log, arena_commands, settings_changes,
    announcements, archives, notifications TO facetline_web;
GRANT SELECT (id, account_id, url, kinds, created_at, consecutive_failures, disabled_at)
    ON webhooks TO facetline_web;

-- Accounts and sign-in. `role` and `staff_affiliated` are absent on purpose.
GRANT INSERT (github_id, github_id_hmac, login, login_key, avatar_url, github_created_at)
    ON accounts TO facetline_web;
GRANT UPDATE (github_id, github_id_hmac, login, login_key, avatar_url, terms_version,
    terms_accepted_at, deleted_at) ON accounts TO facetline_web;
GRANT INSERT, UPDATE, DELETE ON web_sessions TO facetline_web;
GRANT INSERT, DELETE ON api_tokens, webhooks TO facetline_web;
GRANT UPDATE (last_used_at, revoked_at) ON api_tokens TO facetline_web;

-- Bots. Without `kind`, `policy_id` and `concurrent_games` every bot made here is a user bot, and
-- the policies keep every process away from house bots: whoever could replace a house bot's token
-- could play as a fixed policy and move the scale all ratings hang on.
GRANT INSERT (account_id, ladder_id, name, name_key, description, url, token_hash) ON bots TO facetline_web;
GRANT UPDATE (name, name_key, description, url, status, token_hash, token_issued_at, renamed_at,
    retired_at) ON bots TO facetline_web;
GRANT INSERT, DELETE ON bot_name_history TO facetline_web;
ALTER TABLE bots ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS bots_read ON bots;
DROP POLICY IF EXISTS bots_register ON bots;
DROP POLICY IF EXISTS bots_change ON bots;
CREATE POLICY bots_read ON bots FOR SELECT USING (true);
CREATE POLICY bots_register ON bots FOR INSERT TO facetline_web WITH CHECK (kind = 'user');
CREATE POLICY bots_change ON bots FOR UPDATE TO facetline_arena, facetline_web USING (kind = 'user');

-- Staff decisions. A void marks a game; it never edits the result.
GRANT UPDATE (void_kind, voided_at, void_case_id, quick_excluded) ON games TO facetline_web;
GRANT DELETE ON bot_penalties TO facetline_web;
GRANT INSERT ON cases, sanctions, appeals, user_reports, audit_log, arena_commands, settings_changes,
    announcements, rating_recomputations, jobs TO facetline_web;
GRANT SELECT (kind, key), UPDATE (requested_at) ON jobs TO facetline_web;
GRANT UPDATE (closed_at) ON cases TO facetline_web;
GRANT UPDATE (ends_at, revoked_at, revoked_by) ON sanctions TO facetline_web;
GRANT UPDATE (outcome, decided_by, decided_at, note) ON appeals, listing_reviews TO facetline_web;
GRANT UPDATE (resolved_at, resolved_by, case_id) ON flags TO facetline_web;
GRANT UPDATE (resolved_at, case_id) ON user_reports TO facetline_web;

GRANT UPDATE (read_at) ON notifications TO facetline_web;
GRANT DELETE ON notifications TO facetline_web;

-- ---------------------------------------------------------------------------------------------
-- jobs
-- ---------------------------------------------------------------------------------------------

GRANT SELECT (id, login, github_created_at, role, staff_affiliated, created_at, deleted_at)
    ON accounts TO facetline_jobs;
GRANT SELECT (expires_at) ON web_sessions, api_tokens TO facetline_jobs;
GRANT SELECT ON rulesets, ladders, bots, bot_name_history, games, game_seats, record_spool,
    game_seat_facts, bot_penalties, quick_ratings, quick_rating_log, rating_runs, official_ratings,
    head_to_head, bot_style_profiles, rating_recomputations, cases, sanctions, appeals, flags,
    user_reports, listing_reviews, audit_log, connection_log, arena_commands, settings_changes,
    announcements, archives, notifications, webhooks TO facetline_jobs;

-- Publishing.
GRANT UPDATE (published_at, record_sha256, has_reports, comeback_deficit) ON games TO facetline_jobs;
GRANT DELETE ON record_spool TO facetline_jobs;
GRANT INSERT, DELETE ON game_seat_facts TO facetline_jobs;
GRANT INSERT ON archives TO facetline_jobs;

-- Ratings and statistics.
GRANT UPDATE (current_run_id) ON ladders TO facetline_jobs;
GRANT INSERT, UPDATE, DELETE ON rating_runs, official_ratings, head_to_head, bot_style_profiles,
    quick_ratings, quick_rating_log TO facetline_jobs;
GRANT UPDATE (games_replayed, finished_at) ON rating_recomputations TO facetline_jobs;
-- Candidates for staff, never decided ones.
GRANT INSERT (kind, ladder_id, bot_id, other_bot_id, account_id, score, evidence, run_id)
    ON flags TO facetline_jobs;
GRANT INSERT (bot_id, opened_run_id, house_z) ON listing_reviews TO facetline_jobs;

-- Notifications.
GRANT INSERT ON notifications TO facetline_jobs;
GRANT UPDATE (consecutive_failures, disabled_at) ON webhooks TO facetline_jobs;

-- Expiry. Of games only practice games can go: a trigger keeps the rest.
GRANT DELETE ON games, web_sessions, api_tokens, connection_log, notifications, arena_commands TO facetline_jobs;

GRANT SELECT, INSERT, UPDATE, DELETE ON jobs, schedules TO facetline_jobs;

COMMIT;
