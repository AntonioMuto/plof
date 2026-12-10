// Server HTTP delle API di Plof! (spec §10, §12).
//
//	plof-api            avvia il server
//	plof-api -migrate   applica le migrazioni ed esce (passo separato prima del rilascio)
//	plof-api -health    controlla /healthz del server locale (healthcheck di Docker)
//
// Configurazione nelle variabili PLOF_* (vedi internal/platform/config e backend/README.md).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/AntonioMuto/plof/backend/internal/auth"
	"github.com/AntonioMuto/plof/backend/internal/platform/config"
	"github.com/AntonioMuto/plof/backend/internal/platform/db"
	"github.com/AntonioMuto/plof/backend/internal/server"
)

func main() {
	migrateOnly := flag.Bool("migrate", false, "applica le migrazioni ed esce")
	health := flag.Bool("health", false, "controlla /healthz del server locale ed esce")
	flag.Parse()
	if *health {
		os.Exit(checkHealth())
	}

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(*migrateOnly); err != nil {
		slog.Error("avvio fallito", "err", err)
		os.Exit(1)
	}
}

func run(migrateOnly bool) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if migrateOnly || cfg.Dev() {
		if err := db.Migrate(ctx, pool); err != nil {
			return err
		}
		slog.Info("migrazioni applicate")
		if migrateOnly {
			return nil
		}
	}

	ropt, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		return fmt.Errorf("PLOF_REDIS_URL: %w", err)
	}
	rdb := redis.NewClient(ropt)
	defer rdb.Close()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis: %w", err)
	}

	handler, err := newHandler(ctx, cfg, pool, rdb)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	errc := make(chan error, 1)
	go func() {
		slog.Info("in ascolto", "addr", cfg.Addr, "env", cfg.Env)
		if cfg.TestLogin {
			slog.Warn("accesso di prova attivo (PLOF_TEST_LOGIN): chiunque può creare account senza Google")
		}
		errc <- srv.ListenAndServe()
	}()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	slog.Info("arresto in corso")
	sctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(sctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// checkHealth interroga il server in ascolto su PLOF_ADDR: l'immagine non ha curl né shell.
func checkHealth() int {
	addr := os.Getenv("PLOF_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	if strings.HasPrefix(addr, ":") {
		addr = "127.0.0.1" + addr
	}
	c := &http.Client{Timeout: 3 * time.Second}
	res, err := c.Get("http://" + addr + "/healthz")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, "healthz:", res.Status)
		return 1
	}
	return 0
}

func newHandler(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool, rdb *redis.Client) (http.Handler, error) {
	var google auth.GoogleVerifier
	if len(cfg.GoogleClientIDs) > 0 {
		var err error
		if google, err = auth.NewGoogleVerifier(ctx, cfg.GoogleClientIDs); err != nil {
			return nil, err
		}
	}
	configs, dicts, err := server.LoadGameData(cfg)
	if err != nil {
		return nil, err
	}
	srv, err := server.New(server.Deps{Config: cfg, Pool: pool, Redis: rdb, Google: google, Configs: configs, Dicts: dicts})
	if err != nil {
		return nil, err
	}
	return srv.Handler, nil
}
