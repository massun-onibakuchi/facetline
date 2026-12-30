-- Facetline metadata database. PostgreSQL 19. The files of this directory, applied in order, are the
-- schema. `facetline admin migrate` applies those a database does not have yet, each in its own
-- transaction, and then grants.sql. A file that has been released never changes.
--
-- Conventions
--   * Ids are bigint identities. Times are timestamptz in UTC. Ratings are points on the public
--     scale (origin 1500, S = 400 / ln 10); see ARCHITECTURE.md "レーティング".
--   * Seats are 0-based, as in the engine and the bot protocol. UIs print seat + 1.
--   * Facts are insert-only (games, game_seats, audit_log). Everything derived from the result
--     log (quick_*, official_*, head_to_head, *_facts, *_profiles) can be dropped and rebuilt.
--   * Expiry is a timestamp compared on read (cooldowns, sanctions, sessions). No row needs a
--     scheduled job to become correct.
--   * "Valid ranked game": status = 'finished' AND mode IN ('ranked', 'calibration')
--     AND void_kind IS NULL. It is the input to official ratings and public statistics.
--   * "Quick-rating input": seq IS NOT NULL AND NOT quick_excluded. A result is final for quick
--     ratings a fixed number of days after the game finished (setting quick_finality_days).
--     Until then a void sets quick_excluded, a reversed void clears it, and the log is replayed
--     from that game. Afterwards neither touches it. A recomputation therefore never reaches
--     further back than that many days, whatever the age of the log.
--   * Records, replay bundles, thought reports and archives live in object storage, keyed by game
--     id. This database holds no game positions.
--   * Which process may read or write what is part of the design: see grants.sql.
--   * Growth, measured with this file: 1.5 KB per 3-seat game kept forever (games, game_seats,
--     quick_rating_log), plus 0.4 KB kept for 400 days (game_seat_facts).

CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- ---------------------------------------------------------------------------------------------
-- Identity
-- ---------------------------------------------------------------------------------------------

CREATE TYPE account_role AS ENUM ('user', 'staff', 'admin', 'system');

CREATE TABLE accounts (
    id                 bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    -- GitHub numeric user id; NULL once the account is deleted and for the operator account.
    github_id          bigint UNIQUE,
    -- Keyed hash of github_id. Outlives deletion: signing in again revives this row, with the
    -- sanctions that refer to it, instead of creating another. The key can never be rotated.
    github_id_hmac     bytea UNIQUE,
    login              text NOT NULL,
    -- NFKC + case-folded login, for search.
    login_key          text NOT NULL,
    avatar_url         text,
    github_created_at  timestamptz,
    role               account_role NOT NULL DEFAULT 'user',
    -- Public badge for personal bots of people affiliated with the operator.
    staff_affiliated   boolean NOT NULL DEFAULT false,
    terms_version      text,
    terms_accepted_at  timestamptz,
    created_at         timestamptz NOT NULL DEFAULT now(),
    deleted_at         timestamptz,
    CHECK (role = 'system' OR github_id_hmac IS NOT NULL),
    CHECK (role = 'system' OR github_created_at IS NOT NULL),
    CHECK (role = 'system' OR (github_id IS NULL) = (deleted_at IS NOT NULL))
);
CREATE INDEX accounts_login_trgm ON accounts USING gin (login_key gin_trgm_ops);

CREATE TABLE web_sessions (
    token_hash    bytea PRIMARY KEY,
    account_id    bigint NOT NULL REFERENCES accounts ON DELETE CASCADE,
    created_at    timestamptz NOT NULL DEFAULT now(),
    expires_at    timestamptz NOT NULL,
    last_seen_at  timestamptz NOT NULL DEFAULT now(),
    ip            inet,
    user_agent    text
);
CREATE INDEX web_sessions_account ON web_sessions (account_id);

-- Personal API tokens for the management API. No token outlives a year.
CREATE TABLE api_tokens (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id    bigint NOT NULL REFERENCES accounts ON DELETE CASCADE,
    name          text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 64),
    token_hash    bytea NOT NULL UNIQUE,
    access        text NOT NULL CHECK (access IN ('read', 'write')),
    created_at    timestamptz NOT NULL DEFAULT now(),
    expires_at    timestamptz NOT NULL,
    last_used_at  timestamptz,
    revoked_at    timestamptz,
    CHECK (expires_at <= created_at + interval '365 days')
);
CREATE INDEX api_tokens_account ON api_tokens (account_id);

-- ---------------------------------------------------------------------------------------------
-- Rules and ladders
-- ---------------------------------------------------------------------------------------------

-- One immutable row per versioned rule contract. The rules, the action and observation models
-- and the record format a game was played under never change afterwards: a behaviour change is a
-- new row, and the engine keeps every ruleset replayable.
CREATE TABLE rulesets (
    id                    text PRIMARY KEY,
    seats                 smallint NOT NULL CHECK (seats BETWEEN 2 AND 4),
    action_contract       text NOT NULL,
    observation_contract  text NOT NULL,
    record_contract       text NOT NULL,
    catalog_sha256        text NOT NULL CHECK (catalog_sha256 ~ '^[0-9a-f]{64}$'),
    -- Completed turns after which an unfinished game ends drawn.
    turn_cap              integer NOT NULL CHECK (turn_cap > 0),
    created_at            timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE ladders (
    id              text PRIMARY KEY,
    seats           smallint NOT NULL CHECK (seats BETWEEN 2 AND 4),
    ruleset_id      text NOT NULL REFERENCES rulesets,
    initial_ms      integer NOT NULL CHECK (initial_ms > 0),
    increment_ms    integer NOT NULL CHECK (increment_ms >= 0),
    -- Next result-log sequence number. The row lock on this ladder is the result log's single
    -- writer: every append and every recomputation holds it.
    next_seq        bigint NOT NULL DEFAULT 1,
    anchor_bot_id   bigint,
    current_run_id  bigint,
    opened_at       timestamptz NOT NULL DEFAULT now()
);

-- ---------------------------------------------------------------------------------------------
-- Bots
-- ---------------------------------------------------------------------------------------------

CREATE TYPE bot_kind AS ENUM ('user', 'house');
-- The lifecycle the owner and the automatic penalties drive. "suspended" is not stored: a bot
-- is suspended exactly while its account has a sanction in force (see sanctions).
CREATE TYPE bot_status AS ENUM ('pending', 'active', 'paused', 'revalidate', 'retired');

CREATE TABLE bots (
    id               bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id       bigint NOT NULL REFERENCES accounts,
    ladder_id        text NOT NULL REFERENCES ladders,
    kind             bot_kind NOT NULL DEFAULT 'user',
    name             text NOT NULL CHECK (char_length(name) BETWEEN 3 AND 24),
    -- NFKC + case-folded name; unique across every bot ever registered.
    name_key         text NOT NULL UNIQUE,
    description      text NOT NULL DEFAULT '' CHECK (char_length(description) <= 140),
    url              text CHECK (url ~ '^https://'),
    status           bot_status NOT NULL DEFAULT 'pending',
    token_hash       bytea NOT NULL UNIQUE,
    token_issued_at  timestamptz NOT NULL DEFAULT now(),
    -- Games the bot may play at once on its connection. 1 for every user bot.
    concurrent_games smallint NOT NULL DEFAULT 1 CHECK (concurrent_games >= 1),
    -- House bots: the fixed policy this registration stands for. A changed policy is a new bot.
    policy_id        text,
    created_at       timestamptz NOT NULL DEFAULT now(),
    validated_at     timestamptz,
    renamed_at       timestamptz,
    retired_at       timestamptz,
    CHECK ((kind = 'house') = (policy_id IS NOT NULL)),
    CHECK (kind = 'house' OR concurrent_games = 1),
    CHECK ((status = 'retired') = (retired_at IS NOT NULL))
);
CREATE INDEX bots_account ON bots (account_id, ladder_id);
CREATE INDEX bots_name_trgm ON bots USING gin (name_key gin_trgm_ops);

ALTER TABLE ladders ADD FOREIGN KEY (anchor_bot_id) REFERENCES bots;

CREATE TABLE bot_name_history (
    bot_id      bigint NOT NULL REFERENCES bots,
    name        text NOT NULL,
    -- When this name stopped being the bot's name.
    retired_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (bot_id, retired_at)
);

-- ---------------------------------------------------------------------------------------------
-- Games: the result log and its facts
-- ---------------------------------------------------------------------------------------------

CREATE TYPE game_mode AS ENUM ('ranked', 'calibration', 'practice');
CREATE TYPE game_status AS ENUM ('live', 'finished', 'aborted');
CREATE TYPE game_termination AS ENUM ('target_score', 'turn_cap', 'arena_end');
CREATE TYPE void_kind AS ENUM ('fault', 'violation');
CREATE TYPE elimination_reason AS ENUM ('timeout', 'disconnect', 'violation', 'disqualified');

-- A row is inserted when a table forms, without its seats: who sits where is known only to the
-- arena process until the game finishes, so no reader of this database can leak it.
CREATE TABLE games (
    id                 bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ladder_id          text NOT NULL REFERENCES ladders,
    ruleset_id         text NOT NULL REFERENCES rulesets,
    mode               game_mode NOT NULL,
    status             game_status NOT NULL DEFAULT 'live',
    seats              smallint NOT NULL CHECK (seats BETWEEN 2 AND 4),
    initial_ms         integer NOT NULL,
    increment_ms       integer NOT NULL,
    -- Lower bound of the 200-point band holding the table's mean quick rating.
    rating_band        smallint,
    started_at         timestamptz NOT NULL DEFAULT now(),
    finished_at        timestamptz,
    termination        game_termination,
    decisions          integer,
    turns              integer,
    -- Position in the ladder's result log; assigned at finish to ranked and calibration games.
    seq                bigint,
    void_kind          void_kind,
    voided_at          timestamptz,
    void_case_id       bigint,
    -- Not part of the quick-rating input: voided before its result was final for quick ratings.
    quick_excluded     boolean NOT NULL DEFAULT false,
    -- Set once the record passed replay verification and record, replay bundle and reports
    -- are in object storage.
    published_at       timestamptz,
    record_sha256      bytea,
    has_reports        boolean NOT NULL DEFAULT false,
    -- Highlights. upset_p: the winner's first-place probability predicted from the quick
    -- ratings before the game. comeback_deficit: the largest prestige gap to the leader that the
    -- eventual winner trailed by.
    upset_p            real,
    comeback_deficit   smallint,
    UNIQUE (ladder_id, seq),
    CHECK ((status = 'finished') = (finished_at IS NOT NULL AND termination IS NOT NULL
                                    AND decisions IS NOT NULL AND turns IS NOT NULL)),
    CHECK ((seq IS NOT NULL) = (status = 'finished' AND mode IN ('ranked', 'calibration'))),
    CHECK ((void_kind IS NULL) = (voided_at IS NULL)),
    CHECK (NOT quick_excluded OR seq IS NOT NULL),
    CHECK (status <> 'aborted' OR void_kind IS NOT DISTINCT FROM 'fault')
);
-- Only practice games expire. Everything else stays, void or not.
CREATE FUNCTION keep_rated_games() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'game % is not a practice game', OLD.id USING ERRCODE = 'restrict_violation';
END $$;
CREATE TRIGGER games_keep_rated BEFORE DELETE ON games
    FOR EACH ROW WHEN (OLD.mode <> 'practice') EXECUTE FUNCTION keep_rated_games();
-- Arena grid: newest ranked tables first, optionally by seat count.
CREATE INDEX games_arena ON games (id DESC) WHERE mode = 'ranked' AND status = 'finished';
CREATE INDEX games_arena_seats ON games (seats, id DESC) WHERE mode = 'ranked' AND status = 'finished';
CREATE INDEX games_live ON games (id) WHERE status = 'live';
CREATE INDEX games_unpublished ON games (id) WHERE status = 'finished' AND published_at IS NULL;
CREATE INDEX games_finished_at ON games USING brin (finished_at);
CREATE INDEX games_upsets ON games (ladder_id, id DESC) WHERE upset_p < 0.2 AND void_kind IS NULL;
CREATE INDEX games_comebacks ON games (ladder_id, id DESC) WHERE comeback_deficit >= 6 AND void_kind IS NULL;
CREATE INDEX games_void ON games (ladder_id, seq) WHERE void_kind IS NOT NULL OR quick_excluded;

-- Written once, at finish, from the referee's result. mode and finished_at repeat the game's so
-- that a bot's history is one index scan.
CREATE TABLE game_seats (
    game_id               bigint NOT NULL REFERENCES games ON DELETE CASCADE,
    seat                  smallint NOT NULL CHECK (seat BETWEEN 0 AND 3),
    bot_id                bigint NOT NULL REFERENCES bots,
    mode                  game_mode NOT NULL,
    finished_at           timestamptz NOT NULL,
    -- match_placements: 1 is best, equal seats share a place.
    placement             smallint NOT NULL CHECK (placement BETWEEN 1 AND 4),
    -- Seat totals at the end, stand-in play included.
    prestige              smallint NOT NULL,
    purchased_cards       smallint NOT NULL,
    -- 0 if never eliminated, k for the k-th seat eliminated.
    elimination_order     smallint NOT NULL DEFAULT 0,
    elimination_reason    elimination_reason,
    elimination_decision  integer,
    eliminated_at         timestamptz,
    used_ms               integer NOT NULL,
    illegal_submissions   smallint NOT NULL DEFAULT 0,
    reports               integer NOT NULL DEFAULT 0,
    PRIMARY KEY (game_id, seat),
    CHECK ((elimination_order = 0) = (elimination_reason IS NULL)),
    CHECK ((elimination_order = 0) = (elimination_decision IS NULL)),
    CHECK ((elimination_order = 0) = (eliminated_at IS NULL))
);
CREATE INDEX game_seats_bot ON game_seats (bot_id, finished_at DESC, game_id DESC);

-- Outbox between the finish transaction and object storage: the record exists exactly when the
-- result does. The publisher verifies, uploads and deletes the row.
CREATE TABLE record_spool (
    game_id      bigint PRIMARY KEY REFERENCES games ON DELETE CASCADE,
    -- gzip of the facetline-record-v1 JSON.
    record       bytea NOT NULL,
    -- The `arena` object published with the record: ids, seat identities, stand-in policy.
    arena_facts  jsonb NOT NULL,
    -- gzip of the thought reports keyed by decision, if any seat sent one.
    reports      bytea,
    created_at   timestamptz NOT NULL DEFAULT now()
);

-- Per-seat play facts the publisher derives from the verified record by replaying its events.
-- Counts cover the registered bot's own turns only; stand-in turns are excluded.
CREATE TABLE game_seat_facts (
    game_id                   bigint NOT NULL,
    seat                      smallint NOT NULL,
    facts_version             smallint NOT NULL,
    own_turns                 smallint NOT NULL,
    forced_passes             smallint NOT NULL,
    -- A take is recorded as its net change: a gem taken and returned within one take counts in
    -- neither gems_taken nor gems_returned, and takes_double counts takes that gained two of one
    -- color.
    takes_distinct            smallint NOT NULL,
    takes_double              smallint NOT NULL,
    buys_market               smallint NOT NULL,
    buys_reserved             smallint NOT NULL,
    reserves_visible          smallint NOT NULL,
    reserves_blind            smallint NOT NULL,
    reserves_visible_bought   smallint NOT NULL,
    reserves_blind_bought     smallint NOT NULL,
    purchases_tier1           smallint NOT NULL,
    purchases_tier2           smallint NOT NULL,
    purchases_tier3           smallint NOT NULL,
    gems_taken                smallint NOT NULL,
    gems_returned             smallint NOT NULL,
    gold_received             smallint NOT NULL,
    gold_spent                smallint NOT NULL,
    gold_returned             smallint NOT NULL,
    -- Prestige the registered bot earned itself, split by source.
    card_prestige             smallint NOT NULL,
    noble_prestige            smallint NOT NULL,
    -- Largest prestige gap to the leader this seat trailed by after any turn.
    max_deficit               smallint NOT NULL,
    PRIMARY KEY (game_id, seat),
    FOREIGN KEY (game_id, seat) REFERENCES game_seats ON DELETE CASCADE
);

-- Automatic penalties, as history for the owner and as the current gate: a bot may queue once
-- now() is past every `until` of its rows. The arena writes the row when the elimination
-- happens, which can be minutes before the game ends; game_id is filled in by the finish
-- transaction, so that no row ties a bot to a game still in progress. A fault void ends the
-- penalties of its game by setting `until` to the time of the void, and returns a bot that only
-- they sent to 'revalidate' to 'active'. Reversing the void imposes nothing again.
-- bots.status is public, so it turns to 'revalidate' only in the finish transaction, and only if
-- the bot has not been retired meanwhile: changing it earlier would tell a spectator which bot
-- just dropped out of a live game. The row's `until` holds the bot back until then.
CREATE TYPE penalty_kind AS ENUM ('requeue_delay', 'cooldown', 'revalidate', 'ready_check');

CREATE TABLE bot_penalties (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    bot_id      bigint NOT NULL REFERENCES bots,
    kind        penalty_kind NOT NULL,
    game_id     bigint REFERENCES games ON DELETE SET NULL,
    -- When it happened. The arena may write a penalty again after a failure: the key keeps it one row.
    created_at  timestamptz NOT NULL,
    until       timestamptz NOT NULL,
    UNIQUE (bot_id, created_at, kind)
);

-- ---------------------------------------------------------------------------------------------
-- Ratings: pure functions of the valid result log
-- ---------------------------------------------------------------------------------------------

-- Quick rating state after the last valid game of each bot. sigma is the stored value; the
-- displayed value adds the idle-time term from last_game_at on read.
CREATE TABLE quick_ratings (
    bot_id        bigint PRIMARY KEY REFERENCES bots,
    mu            double precision NOT NULL,
    sigma         double precision NOT NULL CHECK (sigma >= 0),
    provisional   boolean NOT NULL DEFAULT true,
    games         integer NOT NULL DEFAULT 0,
    eliminations  integer NOT NULL DEFAULT 0,
    last_seq      bigint,
    last_game_at  timestamptz
);

-- Per-game quick rating change of every seat of every game in the quick-rating input. A game
-- voided before its result was final has no rows; a recomputation rewrites the rows of the
-- games after it, in small batches and outside the ladder lock.
CREATE TABLE quick_rating_log (
    ladder_id     text NOT NULL,
    seq           bigint NOT NULL,
    seat          smallint NOT NULL,
    bot_id        bigint NOT NULL REFERENCES bots,
    mu_before     double precision NOT NULL,
    sigma_before  double precision NOT NULL,
    mu_after      double precision NOT NULL,
    sigma_after   double precision NOT NULL,
    -- The bot's totals with this game, so that a recomputation can start anywhere in the log.
    games         integer NOT NULL,
    eliminations  integer NOT NULL,
    PRIMARY KEY (ladder_id, seq, seat),
    FOREIGN KEY (ladder_id, seq) REFERENCES games (ladder_id, seq)
);
CREATE INDEX quick_rating_log_bot ON quick_rating_log (bot_id, seq DESC);

CREATE TYPE run_status AS ENUM ('running', 'published', 'failed');

-- One simultaneous estimate of a ladder. Rating history charts draw the stored runs and never
-- recompute. Every run is kept for 30 days, then the last published run of each UTC day forever.
CREATE TABLE rating_runs (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ladder_id     text NOT NULL REFERENCES ladders,
    as_of         timestamptz NOT NULL,
    window_start  timestamptz NOT NULL,
    -- Result-log position the run read up to, and how many valid games fell in its window.
    max_seq       bigint NOT NULL,
    games         integer NOT NULL,
    -- Every constant the estimate used, so that the run is reproducible from the log.
    constants     jsonb NOT NULL,
    -- Predicted versus observed results by rating difference, quick versus official gaps and
    -- per-house-bot residuals.
    health        jsonb,
    status        run_status NOT NULL DEFAULT 'running',
    started_at    timestamptz NOT NULL DEFAULT now(),
    finished_at   timestamptz,
    UNIQUE (ladder_id, as_of)
);
ALTER TABLE ladders ADD FOREIGN KEY (current_run_id) REFERENCES rating_runs;

-- listed: ranked row. provisional: fails a volume condition. review: fails the house-bot
-- consistency check and waits for staff. inactive: not active or suspended when the run was
-- made. house: operator bot, never ranked. A reader also drops rows whose bot has stopped
-- being eligible since the run.
CREATE TYPE listing AS ENUM ('listed', 'provisional', 'review', 'inactive', 'house');

CREATE TABLE official_ratings (
    run_id             bigint NOT NULL REFERENCES rating_runs ON DELETE CASCADE,
    bot_id             bigint NOT NULL REFERENCES bots,
    rating             double precision NOT NULL,
    ci_low             double precision NOT NULL,
    ci_high            double precision NOT NULL,
    listing            listing NOT NULL,
    rank               integer,
    rank_low           integer,
    rank_high          integer,
    -- Window counts behind the listing conditions and the standings columns.
    games              integer NOT NULL,
    games_7d           integer NOT NULL,
    house_games        integer NOT NULL,
    general_games      integer NOT NULL,
    general_owners     integer NOT NULL,
    house_z            double precision,
    -- Place credits by place (a tie of k seats spreads over its k places) and eliminations.
    placement_credits  real[] NOT NULL,
    eliminations       integer NOT NULL,
    last_played_at     timestamptz,
    PRIMARY KEY (run_id, bot_id),
    CHECK ((listing = 'listed') = (rank IS NOT NULL)),
    CHECK ((rank IS NULL) = (rank_low IS NULL) AND (rank IS NULL) = (rank_high IS NULL))
);
CREATE INDEX official_ratings_bot ON official_ratings (bot_id, run_id DESC);
CREATE INDEX official_ratings_rank ON official_ratings (run_id, rank) WHERE rank IS NOT NULL;

-- Pairwise results over the current run's window, replaced with each run.
CREATE TABLE head_to_head (
    ladder_id    text NOT NULL REFERENCES ladders,
    bot_id       bigint NOT NULL REFERENCES bots,
    opponent_id  bigint NOT NULL REFERENCES bots,
    games        integer NOT NULL,
    ahead        integer NOT NULL,
    tied         integer NOT NULL,
    PRIMARY KEY (ladder_id, bot_id, opponent_id)
);

-- Style features aggregated from game_seat_facts over the current run's window, replaced with
-- each run.
CREATE TABLE bot_style_profiles (
    bot_id         bigint PRIMARY KEY REFERENCES bots,
    run_id         bigint NOT NULL REFERENCES rating_runs ON DELETE CASCADE,
    games          integer NOT NULL,
    turns          integer NOT NULL,
    features       jsonb NOT NULL,
    -- Nearest bots in feature space, for "plays like" links.
    neighbours     bigint[] NOT NULL DEFAULT '{}'
);

-- Public log of every recomputation of quick ratings.
CREATE TABLE rating_recomputations (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ladder_id       text NOT NULL REFERENCES ladders,
    reason          text NOT NULL CHECK (reason IN ('violation', 'fault', 'reversal', 'repair')),
    from_seq        bigint NOT NULL,
    -- Games that left the input or came back into it.
    games_changed   integer NOT NULL,
    games_replayed  integer NOT NULL,
    started_at      timestamptz NOT NULL DEFAULT now(),
    finished_at     timestamptz
);

-- ---------------------------------------------------------------------------------------------
-- Conduct and moderation
-- ---------------------------------------------------------------------------------------------

CREATE TABLE cases (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    category    text NOT NULL CHECK (category IN
                    ('thrown_games', 'multi_account', 'collusion', 'content', 'attack', 'other')),
    summary     text NOT NULL,
    opened_by   bigint NOT NULL REFERENCES accounts,
    opened_at   timestamptz NOT NULL DEFAULT now(),
    closed_at   timestamptz
);
ALTER TABLE games ADD FOREIGN KEY (void_case_id) REFERENCES cases;

CREATE TYPE sanction_level AS ENUM ('warning', 'ranked_ban', 'permanent_ban');

-- A ban is in force while now() is in [starts_at, ends_at) and it is not revoked. Its account's
-- bots are suspended for exactly that time; nothing flips a status back.
CREATE TABLE sanctions (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id   bigint NOT NULL REFERENCES accounts,
    case_id      bigint NOT NULL REFERENCES cases,
    level        sanction_level NOT NULL,
    starts_at    timestamptz NOT NULL DEFAULT now(),
    ends_at      timestamptz,
    public_note  text NOT NULL DEFAULT '',
    issued_by    bigint NOT NULL REFERENCES accounts,
    revoked_at   timestamptz,
    revoked_by   bigint REFERENCES accounts,
    CHECK ((level = 'ranked_ban') = (ends_at IS NOT NULL))
);
CREATE INDEX sanctions_account ON sanctions (account_id, starts_at DESC);

CREATE TABLE appeals (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    sanction_id   bigint NOT NULL UNIQUE REFERENCES sanctions,
    body          text NOT NULL,
    submitted_at  timestamptz NOT NULL DEFAULT now(),
    outcome       text CHECK (outcome IN ('upheld', 'reduced', 'revoked')),
    decided_by    bigint REFERENCES accounts,
    decided_at    timestamptz,
    note          text
);

-- Machine-raised candidates for staff, about a bot, a pair of bots or an account. A flag never
-- sanctions by itself.
CREATE TABLE flags (
    id                bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind              text NOT NULL CHECK (kind IN
                          ('pair_residual', 'house_residual', 'strength_swing', 'shared_origin',
                           'coplay_placement', 'revalidations')),
    ladder_id         text REFERENCES ladders,
    bot_id            bigint REFERENCES bots,
    other_bot_id      bigint REFERENCES bots,
    account_id        bigint REFERENCES accounts,
    CHECK (bot_id IS NOT NULL OR account_id IS NOT NULL),
    score             double precision NOT NULL,
    evidence          jsonb NOT NULL,
    run_id            bigint REFERENCES rating_runs ON DELETE SET NULL,
    created_at        timestamptz NOT NULL DEFAULT now(),
    resolved_at       timestamptz,
    resolved_by       bigint REFERENCES accounts,
    case_id           bigint REFERENCES cases
);
CREATE INDEX flags_open ON flags (created_at DESC) WHERE resolved_at IS NULL;

CREATE TABLE user_reports (
    id                   bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    reporter_account_id  bigint NOT NULL REFERENCES accounts,
    target_kind          text NOT NULL CHECK (target_kind IN ('bot', 'game', 'account')),
    target_id            bigint NOT NULL,
    category             text NOT NULL,
    body                 text NOT NULL CHECK (char_length(body) <= 2000),
    created_at           timestamptz NOT NULL DEFAULT now(),
    resolved_at          timestamptz,
    case_id              bigint REFERENCES cases
);
CREATE INDEX user_reports_open ON user_reports (created_at DESC) WHERE resolved_at IS NULL;

-- A bot whose results against house bots contradict its official rating stays off the
-- standings until staff decide.
CREATE TABLE listing_reviews (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    bot_id        bigint NOT NULL REFERENCES bots,
    opened_run_id bigint REFERENCES rating_runs ON DELETE SET NULL,
    house_z       double precision NOT NULL,
    opened_at     timestamptz NOT NULL DEFAULT now(),
    outcome       text CHECK (outcome IN ('cleared', 'upheld')),
    decided_by    bigint REFERENCES accounts,
    decided_at    timestamptz,
    note          text
);
CREATE UNIQUE INDEX listing_reviews_open ON listing_reviews (bot_id) WHERE outcome IS NULL;

-- Every staff action. Append-only.
CREATE TABLE audit_log (
    id                bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    actor_account_id  bigint NOT NULL REFERENCES accounts,
    action            text NOT NULL,
    target_kind       text NOT NULL,
    target_id         text NOT NULL,
    detail            jsonb NOT NULL DEFAULT '{}',
    ip                inet,
    at                timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_log_target ON audit_log (target_kind, target_id, at DESC);

-- Where bots connected from. Never disclosed; rows older than 90 days are deleted.
CREATE TABLE connection_log (
    id               bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    bot_id           bigint NOT NULL REFERENCES bots,
    ip               inet NOT NULL,
    user_agent       text,
    connected_at     timestamptz NOT NULL DEFAULT now(),
    disconnected_at  timestamptz,
    close_code       integer
);
CREATE INDEX connection_log_bot ON connection_log (bot_id, connected_at DESC);
CREATE INDEX connection_log_ip ON connection_log (ip, connected_at DESC);
CREATE INDEX connection_log_age ON connection_log USING brin (connected_at);

-- ---------------------------------------------------------------------------------------------
-- Operations
-- ---------------------------------------------------------------------------------------------

-- Work for the jobs process. A job is enqueued in the transaction that causes it, so neither exists
-- without the other. kind and key name the work, of which one row is enough while it waits. Whoever
-- asks for the same work again sets requested_at: if it is running already it runs once more, because
-- it may have read too early. A finished job is deleted; a failed one waits for run_at and is tried
-- again. One process at a time runs jobs (it holds an advisory lock), so a started_at found at its
-- start is a leftover of a crash.
CREATE TABLE jobs (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind          text NOT NULL,
    key           text NOT NULL,
    payload       jsonb NOT NULL DEFAULT '{}',
    requested_at  timestamptz NOT NULL DEFAULT now(),
    run_at        timestamptz NOT NULL DEFAULT now(),
    started_at    timestamptz,
    attempts      integer NOT NULL DEFAULT 0,
    last_error    text,
    UNIQUE (kind, key)
);
CREATE INDEX jobs_due ON jobs (run_at, id) WHERE started_at IS NULL;

-- When each periodic job last succeeded: what decides that it is due, and what the alarm for a job
-- that silently stopped reads.
CREATE TABLE schedules (
    name          text PRIMARY KEY,
    succeeded_at  timestamptz NOT NULL
);

-- Commands from the web tier to the arena process, which looks for them every second.
CREATE TABLE arena_commands (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind        text NOT NULL CHECK (kind IN
                    ('disqualify', 'drop_bot', 'refresh_bot', 'drain', 'resume', 'reload_settings',
                     'refresh_histories')),
    payload     jsonb NOT NULL DEFAULT '{}',
    issued_by   bigint REFERENCES accounts,
    issued_at   timestamptz NOT NULL DEFAULT now(),
    applied_at  timestamptz,
    outcome     text
);
CREATE INDEX arena_commands_pending ON arena_commands (id) WHERE applied_at IS NULL;

-- Tunable numbers and their history. The value in force for a key is the row with the latest
-- effective_at that is not in the future. Non-public keys hold detection thresholds.
CREATE TABLE settings_changes (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    key           text NOT NULL,
    value         jsonb NOT NULL,
    public        boolean NOT NULL DEFAULT true,
    announced_at  timestamptz NOT NULL DEFAULT now(),
    effective_at  timestamptz NOT NULL,
    changed_by    bigint REFERENCES accounts,
    note          text NOT NULL DEFAULT '',
    CHECK (effective_at >= announced_at),
    UNIQUE (key, effective_at)
);

CREATE TABLE announcements (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind          text NOT NULL CHECK (kind IN ('news', 'maintenance', 'rules', 'incident')),
    title_en      text NOT NULL,
    title_ja      text NOT NULL,
    body_en       text NOT NULL,
    body_ja       text NOT NULL,
    published_at  timestamptz NOT NULL DEFAULT now(),
    effective_at  timestamptz
);

-- Daily per-ladder archives of records and metadata in object storage.
CREATE TABLE archives (
    ladder_id   text NOT NULL REFERENCES ladders,
    day         date NOT NULL,
    object_key  text NOT NULL,
    sha256      bytea NOT NULL,
    bytes       bigint NOT NULL,
    games       integer NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (ladder_id, day)
);

-- ---------------------------------------------------------------------------------------------
-- Notifications
-- ---------------------------------------------------------------------------------------------

CREATE TABLE notifications (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id  bigint NOT NULL REFERENCES accounts ON DELETE CASCADE,
    kind        text NOT NULL,
    payload     jsonb NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    read_at     timestamptz
);
CREATE INDEX notifications_account ON notifications (account_id, id DESC);

CREATE TABLE webhooks (
    id                    bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id            bigint NOT NULL REFERENCES accounts ON DELETE CASCADE,
    url                   text NOT NULL CHECK (url ~ '^https://'),
    -- Signing secret, sealed with the public key of the jobs process, which alone can open it.
    secret_ciphertext     bytea NOT NULL,
    kinds                 text[] NOT NULL,
    created_at            timestamptz NOT NULL DEFAULT now(),
    consecutive_failures  integer NOT NULL DEFAULT 0,
    disabled_at           timestamptz
);
CREATE INDEX webhooks_account ON webhooks (account_id);
