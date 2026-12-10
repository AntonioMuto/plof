package server

import (
	"time"

	"github.com/AntonioMuto/plof/backend/internal/platform/ratelimit"
)

// DefaultIPRules limitano per IP le rotte senza accesso (login, rinnovo dei token).
func DefaultIPRules() []ratelimit.Rule {
	return []ratelimit.Rule{
		{Name: "auth", Prefix: "/v1/auth/", Limit: 30, Window: time.Minute},
	}
}

// DefaultUserRules limitano per utente le rotte autenticate. Un round fa circa 30 richieste in
// due minuti: il limite generale lascia ampio margine e ferma solo gli abusi. Le azioni che
// toccano altri giocatori o il portafoglio hanno limiti propri.
func DefaultUserRules() []ratelimit.Rule {
	return []ratelimit.Rule{
		{Name: "all", Prefix: "/v1/", Limit: 300, Window: time.Minute},
		{Name: "matches", Method: "POST", Prefix: "/v1/matches", Limit: 60, Window: time.Minute},
		{Name: "friends", Method: "POST", Prefix: "/v1/friends", Limit: 30, Window: time.Minute},
		{Name: "blocks", Method: "POST", Prefix: "/v1/blocks", Limit: 30, Window: time.Minute},
		{Name: "reports", Method: "POST", Prefix: "/v1/reports", Limit: 10, Window: time.Minute},
		{Name: "shop", Method: "POST", Prefix: "/v1/shop/", Limit: 20, Window: time.Minute},
		{Name: "profile", Method: "PATCH", Prefix: "/v1/me", Limit: 20, Window: time.Minute},
	}
}
