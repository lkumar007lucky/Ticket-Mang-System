// Package migrations embeds the SQL migration files (NNN_name.up.sql / NNN_name.down.sql).
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
