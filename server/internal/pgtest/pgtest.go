// Package pgtest gives a test a database of its own, set up like the real one: the same migrations,
// the same grants, and a login for every process. Tests that use it need a PostgreSQL server, named by
// FACETLINE_TEST_DATABASE_URL with a user who may create databases, and are skipped without one.
package pgtest

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/url"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/massun-onibakuchi/facetline/server/internal/admin"
)

// HouseKey is the key the house bots of a test database were made with.
var HouseKey = []byte("a key for tests")

// DB is a database for one test.
type DB struct {
	t   testing.TB
	url url.URL
}

var (
	once     sync.Once
	template string
	failed   error
)

const password = "for tests"

// Open makes a database that is dropped when the test ends.
func Open(t testing.TB) *DB {
	t.Helper()
	server := os.Getenv("FACETLINE_TEST_DATABASE_URL")
	if server == "" {
		t.Skip("needs FACETLINE_TEST_DATABASE_URL")
	}
	base, err := url.Parse(server)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	owner, err := pgx.Connect(ctx, server)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close(ctx)
	name := fmt.Sprintf("facetline_test_%d_%d", time.Now().Unix(), rand.Uint32())
	once.Do(func() { template, failed = prepare(ctx, owner, *base, name+"_template") })
	if failed != nil {
		t.Fatal(failed)
	}
	if _, err := owner.Exec(ctx, "CREATE DATABASE "+name+" TEMPLATE "+template); err != nil {
		t.Fatal(err)
	}
	d := &DB{t: t, url: *base}
	d.url.Path = "/" + name
	t.Cleanup(func() {
		owner, err := pgx.Connect(ctx, server)
		if err != nil {
			return
		}
		defer owner.Close(ctx)
		owner.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)")
	})
	return d
}

func prepare(ctx context.Context, owner *pgx.Conn, base url.URL, name string) (string, error) {
	if _, err := owner.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		return "", err
	}
	base.Path = "/" + name
	conn, err := pgx.Connect(ctx, base.String())
	if err != nil {
		return "", err
	}
	defer conn.Close(ctx)
	// Roles belong to the whole server: packages that are tested side by side take turns.
	if _, err := owner.Exec(ctx, "SELECT pg_advisory_lock(7043)"); err != nil {
		return "", err
	}
	defer owner.Exec(ctx, "SELECT pg_advisory_unlock(7043)")
	_, err = admin.Migrate(ctx, conn, map[string]string{"facetline_arena": password, "facetline_web": password, "facetline_jobs": password})
	if err != nil {
		return "", err
	}
	return name, admin.Init(ctx, conn, HouseKey)
}

// As returns a pool that is logged in as a process's role, or as the owner with "".
func (d *DB) As(role string) *pgxpool.Pool {
	d.t.Helper()
	u := d.url
	if role != "" {
		u.User = url.UserPassword("facetline_"+role, password)
	}
	pool, err := pgxpool.New(context.Background(), u.String())
	if err != nil {
		d.t.Fatal(err)
	}
	d.t.Cleanup(pool.Close)
	return pool
}
