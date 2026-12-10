// Package migrations contiene le migrazioni SQL (goose), incluse nel binario.
package migrations

import "embed"

// FS contiene i file *.sql.
//
//go:embed *.sql
var FS embed.FS
