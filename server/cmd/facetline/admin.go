package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"flag"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/nacl/box"

	"github.com/massun-onibakuchi/facetline/server/internal/admin"
	"github.com/massun-onibakuchi/facetline/server/internal/recovery"
)

const adminUsage = `Usage: facetline admin <command>

  keys                         print new values for every secret of deploy/example.env that this
                               installation makes for itself

The others need DATABASE_URL to name the owner of the database:

  migrate                      apply new migrations and the grants, and set the passwords of the
                               processes' roles from ARENA_DB_PASSWORD, WEB_DB_PASSWORD and JOBS_DB_PASSWORD
  init                         create the ladders, the operator's account and the house bots, whose
                               tokens follow from HOUSEBOTS_KEY; running it again changes nothing else
  house-bot [flags]            register a policy that this program does not contain
  grant-role <login> <role>    make somebody who has signed in user, staff or admin
  import-records               after restoring a backup and before starting the arena: store the games
                               that were published later, from the buckets of OBJECTS_*
`

func runAdmin(ctx context.Context, args []string) error {
	name := ""
	if len(args) > 0 {
		name, args = args[0], args[1:]
	}
	run, ok := map[string]func(context.Context, []string) error{
		"keys": adminKeys, "migrate": adminMigrate, "init": adminInit, "house-bot": adminHouseBot, "grant-role": adminGrantRole, "import-records": adminImport,
	}[name]
	if !ok {
		fmt.Fprint(os.Stderr, adminUsage)
		return flag.ErrHelp
	}
	return run(ctx, args)
}

// asOwner connects to the database as its owner.
func asOwner(ctx context.Context, f func(*pgx.Conn) error) error {
	env, err := required("DATABASE_URL")
	if err != nil {
		return err
	}
	conn, err := pgx.Connect(ctx, env["DATABASE_URL"])
	if err != nil {
		return err
	}
	defer conn.Close(context.WithoutCancel(ctx))
	return f(conn)
}

func adminKeys(context.Context, []string) error {
	random := func() []byte {
		b := make([]byte, 32)
		rand.Read(b) // never fails
		return b
	}
	for _, name := range []string{"POSTGRES_PASSWORD", "ARENA_DB_PASSWORD", "WEB_DB_PASSWORD", "JOBS_DB_PASSWORD", "BACKUP_CIPHER_PASS", "SESSION_KEY", "ACCOUNT_HMAC_KEY", "HOUSEBOTS_KEY"} {
		fmt.Printf("%s=%s\n", name, hex.EncodeToString(random()))
	}
	public, private, err := box.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	fmt.Printf("WEBHOOK_PUBLIC_KEY=%s\nWEBHOOK_PRIVATE_KEY=%s\n", base64.RawURLEncoding.EncodeToString(public[:]), base64.RawURLEncoding.EncodeToString(private[:]))
	return nil
}

func adminMigrate(ctx context.Context, _ []string) error {
	passwords := map[string]string{}
	for role, variable := range map[string]string{"facetline_arena": "ARENA_DB_PASSWORD", "facetline_web": "WEB_DB_PASSWORD", "facetline_jobs": "JOBS_DB_PASSWORD"} {
		if password := os.Getenv(variable); password != "" {
			passwords[role] = password
		}
	}
	return asOwner(ctx, func(conn *pgx.Conn) error {
		applied, err := admin.Migrate(ctx, conn, passwords)
		for _, name := range applied {
			fmt.Println("applied", name)
		}
		return err
	})
}

func adminInit(ctx context.Context, _ []string) error {
	keys, err := secrets("HOUSEBOTS_KEY")
	if err != nil {
		return err
	}
	return asOwner(ctx, func(conn *pgx.Conn) error { return admin.Init(ctx, conn, keys["HOUSEBOTS_KEY"]) })
}

func adminHouseBot(ctx context.Context, args []string) error {
	var bot admin.HouseBot
	f := flag.NewFlagSet("admin house-bot", flag.ContinueOnError)
	f.StringVar(&bot.Ladder, "ladder", "", "2p, 3p or 4p")
	f.StringVar(&bot.Policy, "policy", "", "id of the policy; another policy needs another id")
	f.StringVar(&bot.Name, "name", "", "public name")
	f.StringVar(&bot.Description, "about", "", "public description")
	f.IntVar(&bot.AtOnce, "at-once", 16, "games it may play at once")
	if err := parse(f, args); err != nil {
		return err
	}
	keys, err := secrets("HOUSEBOTS_KEY")
	if err != nil {
		return err
	}
	return asOwner(ctx, func(conn *pgx.Conn) error { return admin.AddHouseBot(ctx, conn, bot, keys["HOUSEBOTS_KEY"]) })
}

func adminGrantRole(ctx context.Context, args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("grant-role takes a login and a role")
	}
	return asOwner(ctx, func(conn *pgx.Conn) error { return admin.GrantRole(ctx, conn, args[0], args[1]) })
}

func adminImport(ctx context.Context, _ []string) error {
	env, err := required("OBJECTS_PUBLIC_BUCKET", "OBJECTS_PRIVATE_BUCKET")
	if err != nil {
		return err
	}
	public, err := bucket(env["OBJECTS_PUBLIC_BUCKET"])
	if err != nil {
		return err
	}
	private, err := bucket(env["OBJECTS_PRIVATE_BUCKET"])
	if err != nil {
		return err
	}
	db, err := openPool(ctx, 4)
	if err != nil {
		return err
	}
	defer db.Close()
	outcome, err := recovery.Import(ctx, db, public, private)
	if outcome != nil {
		fmt.Printf("stored %d games\n", len(outcome.Stored))
		for id, reason := range outcome.Lost {
			fmt.Printf("lost game %d: %v\n", id, reason)
		}
	}
	return err
}
