// Package server collega i moduli e costruisce le rotte HTTP delle API (spec §12).
package server

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/AntonioMuto/plof/backend/internal/auth"
	"github.com/AntonioMuto/plof/backend/internal/dict"
	"github.com/AntonioMuto/plof/backend/internal/game"
	"github.com/AntonioMuto/plof/backend/internal/platform/config"
	"github.com/AntonioMuto/plof/backend/internal/platform/httpx"
	"github.com/AntonioMuto/plof/backend/internal/play"
)

// Deps sono le dipendenze del server.
type Deps struct {
	Config  *config.Config
	Pool    *pgxpool.Pool
	Redis   *redis.Client
	Google  auth.GoogleVerifier // nil: accesso Google non disponibile
	Configs map[game.Lang]*game.Config
	Dicts   map[game.Lang]*dict.Trie // una lingua senza dizionario non è giocabile
}

// New costruisce il gestore HTTP.
func New(d Deps) (http.Handler, error) {
	tokens, err := auth.NewTokens(d.Config.JWTSecret, d.Config.AccessTTL)
	if err != nil {
		return nil, err
	}
	authH := &auth.Handlers{
		Store: auth.NewStore(d.Pool), Tokens: tokens, Google: d.Google,
		RefreshTTL: d.Config.RefreshTTL, Dev: d.Config.Dev(),
	}
	playH := &play.Handlers{Service: play.NewService(play.NewRedisStore(d.Redis, 2*time.Hour), d.Configs, d.Dicts)}

	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Recoverer, middleware.Timeout(20*time.Second))
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		status, code := "ok", http.StatusOK
		if d.Pool.Ping(r.Context()) != nil || d.Redis.Ping(r.Context()).Err() != nil {
			status, code = "degraded", http.StatusServiceUnavailable
		}
		httpx.JSON(w, code, map[string]string{"status": status})
	})
	r.Route("/v1", func(r chi.Router) {
		authH.PublicRoutes(r)
		r.Group(func(r chi.Router) {
			r.Use(tokens.Middleware)
			authH.Routes(r)
			playH.Routes(r)
		})
	})
	r.NotFound(func(w http.ResponseWriter, r *http.Request) { httpx.JSON(w, http.StatusNotFound, httpx.ErrNotFound) })
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		httpx.JSON(w, http.StatusMethodNotAllowed, httpx.E(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed"))
	})
	return r, nil
}
