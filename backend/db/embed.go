// Package db embeds the SQL migrations so the binary can migrate on start.
package db

import "embed"

// Migrations holds db/migrations/*.sql.
//
//go:embed migrations/*.sql
var Migrations embed.FS
