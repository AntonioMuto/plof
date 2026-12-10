// plofdev avvia il backend completo sul proprio computer senza installare niente: PostgreSQL
// incorporato (i dati restano tra un avvio e l'altro), Redis in memoria, accesso di prova.
// Serve per provare l'app Android dall'emulatore o da un telefono sulla stessa rete.
//
//	go run ./cmd/plofdev                       # dizionari da ../deploy/dict (vedi cmd/plofdict)
//	go run ./cmd/plofdev -addr :8080 -reset    # ricomincia da un database vuoto
//
// Dall'emulatore il server è http://10.0.2.2:8080; da un telefono, http://<IP del PC>:8080.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/alicebob/miniredis/v2"
	embeddedpostgres "github.com/fergusstrange/embedded-postgres"
	"github.com/redis/go-redis/v9"

	"github.com/AntonioMuto/plof/backend/internal/platform/config"
	"github.com/AntonioMuto/plof/backend/internal/platform/db"
	"github.com/AntonioMuto/plof/backend/internal/server"
)

func main() {
	addr := flag.String("addr", ":8080", "indirizzo di ascolto")
	dicts := flag.String("dict", "../deploy/dict", "cartella con it.txt ed en.txt")
	reset := flag.Bool("reset", false, "cancella il database e ricomincia")
	pgPort := flag.Uint("pg-port", 54330, "porta del PostgreSQL incorporato")
	flag.Parse()
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))
	if err := run(*addr, *dicts, *reset, uint32(*pgPort)); err != nil {
		slog.Error("plofdev", "err", err)
		os.Exit(1)
	}
}

func run(addr, dicts string, reset bool, pgPort uint32) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	base := filepath.Join(cache, "plofdev")
	if reset {
		_ = os.RemoveAll(base)
	}
	pg := embeddedpostgres.NewDatabase(embeddedpostgres.DefaultConfig().
		Version(embeddedpostgres.V17).Port(pgPort).
		Database("plof").Username("plof").Password("plof").
		DataPath(filepath.Join(base, "data")).RuntimePath(filepath.Join(base, "run")).
		BinariesPath(filepath.Join(base, "bin")).Logger(io.Discard))
	slog.Info("avvio PostgreSQL incorporato", "dati", filepath.Join(base, "data"))
	if err := pg.Start(); err != nil {
		return fmt.Errorf("postgres: %w (se è rimasto acceso da un avvio precedente, chiudilo o usa -reset)", err)
	}
	defer func() { _ = pg.Stop() }()

	mr, err := miniredis.Run()
	if err != nil {
		return err
	}
	defer mr.Close()

	cfg := &config.Config{
		Env: "dev", Addr: addr,
		DatabaseURL: fmt.Sprintf("postgres://plof:plof@localhost:%d/plof?sslmode=disable", pgPort),
		JWTSecret:   []byte("plofdev-solo-per-prove-in-locale!!"),
		AccessTTL:   15 * time.Minute, RefreshTTL: 30 * 24 * time.Hour,
	}
	for lang, f := range map[*string]string{&cfg.DictIT: "it.txt", &cfg.DictEN: "en.txt"} {
		if p := filepath.Join(dicts, f); fileExists(p) {
			*lang = p
		}
	}
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		return err
	}
	configs, dictMap, err := server.LoadGameData(cfg)
	if err != nil {
		return err
	}
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	srv, err := server.New(server.Deps{Config: cfg, Pool: pool, Redis: rdb, Configs: configs, Dicts: dictMap})
	if err != nil {
		return err
	}
	hs := &http.Server{Addr: addr, Handler: srv.Handler, ReadHeaderTimeout: 5 * time.Second}
	errc := make(chan error, 1)
	go func() { errc <- hs.ListenAndServe() }()
	slog.Info("Plof! in ascolto", "emulatore", "http://10.0.2.2"+port(addr), "rete locale", lanURLs(addr))
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return hs.Shutdown(sctx)
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func port(addr string) string {
	_, p, err := net.SplitHostPort(addr)
	if err != nil {
		return ":8080"
	}
	return ":" + p
}

// lanURLs sono gli indirizzi da scrivere nell'app su un telefono collegato alla stessa rete.
func lanURLs(addr string) []string {
	var out []string
	ifaces, _ := net.InterfaceAddrs()
	for _, a := range ifaces {
		if ip, ok := a.(*net.IPNet); ok && ip.IP.To4() != nil && !ip.IP.IsLoopback() {
			out = append(out, "http://"+ip.IP.String()+port(addr))
		}
	}
	return out
}
