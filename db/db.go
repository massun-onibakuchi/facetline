// Package db holds the schema of the metadata database, as ordered migrations, and what each
// process may do to it.
package db

import "embed"

// Migrations holds migrations/NNNN_name.sql.
//
//go:embed migrations/*.sql
var Migrations embed.FS

// Grants is applied after the migrations on every deploy.
//
//go:embed grants.sql
var Grants string
