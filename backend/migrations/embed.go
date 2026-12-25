// Package migrations embeds the ordered PostgreSQL schema history.
package migrations

import "embed"

// Version is the schema version this binary requires.
const Version = 5

//go:embed *.sql
var Files embed.FS
