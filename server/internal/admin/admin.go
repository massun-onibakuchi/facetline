// Package admin is what operators do on the host, as the owner of the database: apply the schema,
// create ladders and house bots, grant roles.
package admin

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/massun-onibakuchi/facetline/db"
	"github.com/massun-onibakuchi/facetline/engine"
	"github.com/massun-onibakuchi/facetline/server/internal/house"
	"github.com/massun-onibakuchi/facetline/server/internal/names"
)

// Migrate brings the schema up to date, states the grants again and sets the passwords of the
// processes' roles.
func Migrate(ctx context.Context, conn *pgx.Conn, passwords map[string]string) (applied []string, err error) {
	// Held until the connection ends: two migrations cannot run at once.
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock(hashtext('facetline admin migrate'))`); err != nil {
		return nil, err
	}
	if _, err := conn.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return nil, err
	}
	files, err := fs.Glob(db.Migrations, "migrations/*.sql")
	if err != nil {
		return nil, err
	}
	slices.Sort(files)
	for _, file := range files {
		name := path.Base(file)
		var done bool
		if err := conn.QueryRow(ctx, `SELECT EXISTS (SELECT FROM schema_migrations WHERE name = $1)`, name).Scan(&done); err != nil {
			return applied, err
		}
		if done {
			continue
		}
		sql, err := fs.ReadFile(db.Migrations, file)
		if err != nil {
			return applied, err
		}
		err = pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
			// The simple protocol takes a whole file.
			if _, err := tx.Conn().PgConn().Exec(ctx, string(sql)).ReadAll(); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO schema_migrations (name) VALUES ($1)`, name)
			return err
		})
		if err != nil {
			return applied, fmt.Errorf("%s: %w", name, err)
		}
		applied = append(applied, name)
	}
	if _, err := conn.PgConn().Exec(ctx, db.Grants).ReadAll(); err != nil {
		return applied, fmt.Errorf("grants.sql: %w", err)
	}
	for role, password := range passwords {
		var sql string
		if err := conn.QueryRow(ctx, `SELECT format('ALTER ROLE %I PASSWORD %L', $1::text, $2::text)`, role, password).Scan(&sql); err != nil {
			return applied, err
		}
		if _, err := conn.Exec(ctx, sql); err != nil {
			return applied, fmt.Errorf("password of %s: %w", role, err)
		}
	}
	return applied, nil
}

// control is every ladder's time control.
var control = engine.TimeControl{InitialMS: 120_000, IncrementMS: 3_000}

// Init creates what an arena cannot run without: the rulesets, the ladders, the operator's account,
// the house bots of the staircase and the anchor. What exists already stays, except that house bots
// get the tokens that belong to key.
func Init(ctx context.Context, conn *pgx.Conn, key []byte) error {
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		var operator int64
		err := tx.QueryRow(ctx, `SELECT id FROM accounts WHERE role = 'system'`).Scan(&operator)
		if errors.Is(err, pgx.ErrNoRows) {
			err = tx.QueryRow(ctx, `
				INSERT INTO accounts (login, login_key, role, staff_affiliated) VALUES ('facetline', 'facetline', 'system', true) RETURNING id`).Scan(&operator)
		}
		if err != nil {
			return err
		}
		for _, r := range engine.Rulesets {
			if _, err := tx.Exec(ctx, `
				INSERT INTO rulesets (id, seats, action_contract, observation_contract, record_contract, catalog_sha256, turn_cap)
				VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT (id) DO NOTHING`,
				r.ID, r.Seats, engine.ActionContract, engine.ObservationContract, engine.RecordContract, engine.CatalogSHA256, r.TurnCap); err != nil {
				return err
			}
			ladder := fmt.Sprintf("%dp", r.Seats)
			if _, err := tx.Exec(ctx, `
				INSERT INTO ladders (id, seats, ruleset_id, initial_ms, increment_ms) VALUES ($1, $2, $3, $4, $5) ON CONFLICT (id) DO NOTHING`,
				ladder, r.Seats, r.ID, control.InitialMS, control.IncrementMS); err != nil {
				return err
			}
			for _, s := range house.Staircase(r.Seats) {
				bot := HouseBot{Ladder: ladder, Policy: s.ID, Name: s.Name, Description: s.About, AtOnce: s.AtOnce}
				id, err := addHouseBot(ctx, tx, operator, bot, key)
				if err != nil {
					return fmt.Errorf("%s: %w", bot.Name, err)
				}
				if s.Anchor {
					if _, err := tx.Exec(ctx, `UPDATE ladders SET anchor_bot_id = $2 WHERE id = $1 AND anchor_bot_id IS NULL`, ladder, id); err != nil {
						return err
					}
				}
			}
		}
		return nil
	})
}

// HouseBot is a policy on a ladder.
type HouseBot struct {
	Ladder, Policy, Name, Description string
	AtOnce                            int // games at a time
}

// AddHouseBot registers a policy that is not part of this program, such as a neural one.
func AddHouseBot(ctx context.Context, conn *pgx.Conn, bot HouseBot, key []byte) error {
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		var operator int64
		if err := tx.QueryRow(ctx, `SELECT id FROM accounts WHERE role = 'system'`).Scan(&operator); err != nil {
			return err
		}
		_, err := addHouseBot(ctx, tx, operator, bot, key)
		return err
	})
}

func addHouseBot(ctx context.Context, tx pgx.Tx, operator int64, bot HouseBot, key []byte) (id int64, err error) {
	hash := sha256.Sum256([]byte(house.Token(key, bot.Policy, bot.Ladder)))
	name, nameKey, err := names.Bot(bot.Name)
	if err != nil {
		return 0, err
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO bots (account_id, ladder_id, kind, name, name_key, description, status, token_hash, concurrent_games, policy_id, validated_at)
		VALUES ($1, $2, 'house', $3, $4, $5, 'active', $6, $7, $8, now())
		ON CONFLICT (name_key) DO UPDATE SET token_hash = excluded.token_hash, token_issued_at = now(),
			concurrent_games = excluded.concurrent_games, description = excluded.description
		WHERE bots.kind = 'house' AND bots.policy_id = excluded.policy_id AND bots.ladder_id = excluded.ladder_id
		RETURNING id`,
		operator, bot.Ladder, name, nameKey, bot.Description, hash[:], bot.AtOnce, bot.Policy).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, errors.New("the name belongs to another bot")
	}
	return id, err
}

// GrantRole gives an account a role: user, staff or admin.
func GrantRole(ctx context.Context, conn *pgx.Conn, login, role string) error {
	if !slices.Contains([]string{"user", "staff", "admin"}, role) {
		return fmt.Errorf("no role %q", role)
	}
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		var id int64
		var before string
		err := tx.QueryRow(ctx, `SELECT id, role::text FROM accounts WHERE login_key = $1 AND deleted_at IS NULL AND role <> 'system' FOR UPDATE`, names.Key(login)).Scan(&id, &before)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("nobody has signed in as %q", login)
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE accounts SET role = $2::account_role WHERE id = $1`, id, role); err != nil {
			return err
		}
		detail, err := json.Marshal(map[string]string{"before": before, "after": role})
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO audit_log (actor_account_id, action, target_kind, target_id, detail)
			SELECT id, 'grant_role', 'account', $1::text, $2 FROM accounts WHERE role = 'system'`, fmt.Sprint(id), detail)
		return err
	})
}
