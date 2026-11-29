// Package db holds the management API's SQL migrations and sqlc query sources.
package db

import "embed"

// Migrations contains the goose migrations, embedded so the binary can migrate without extra files.
//
//go:embed migrations/*.sql
var Migrations embed.FS
