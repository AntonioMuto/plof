// Worker dei job in background (spec §10.3): scadenza dei turni, chiusura dei round abbandonati.
// Più avanti: notifiche push, bot, chiusura della sfida giornaliera e premi.
//
// Usa la stessa configurazione PLOF_* del server API.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/AntonioMuto/plof/backend/internal/platform/config"
	"github.com/AntonioMuto/plof/backend/internal/platform/db"
	"github.com/AntonioMuto/plof/backend/internal/server"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("worker fermo", "err", err)
		os.Exit(1)
	}
}

func run() error {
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
	ropt, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		return fmt.Errorf("PLOF_REDIS_URL: %w", err)
	}
	rdb := redis.NewClient(ropt)
	defer rdb.Close()

	configs, dicts, err := server.LoadGameData(cfg)
	if err != nil {
		return err
	}
	pusher, err := server.Pusher(cfg)
	if err != nil {
		return err
	}
	srv, err := server.New(server.Deps{Config: cfg, Pool: pool, Redis: rdb, Configs: configs, Dicts: dicts, Pusher: pusher})
	if err != nil {
		return err
	}

	// le notifiche partono ogni pochi secondi: "tocca a te" non deve arrivare un minuto dopo
	go func() {
		t := time.NewTicker(3 * time.Second)
		defer t.Stop()
		for {
			for {
				n, err := srv.Notify.Dispatch(ctx)
				if err != nil {
					slog.Error("invio notifiche", "err", err)
				}
				if err != nil || n < srv.Notify.Batch {
					break // coda smaltita (o errore): si riprova al prossimo giro
				}
			}
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()

	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	slog.Info("worker avviato")
	for {
		if n, err := srv.Match.SettleStalePlays(ctx); err != nil {
			slog.Error("round abbandonati", "err", err)
		} else if n > 0 {
			slog.Info("round abbandonati chiusi", "n", n)
		}
		if n, err := srv.Match.ExpireDue(ctx); err != nil {
			slog.Error("turni scaduti", "err", err)
		} else if n > 0 {
			slog.Info("match scaduti", "n", n)
		}
		if n, err := srv.Notify.Reminders(ctx); err != nil {
			slog.Error("promemoria dei turni", "err", err)
		} else if n > 0 {
			slog.Info("promemoria accodati", "n", n)
		}
		if n, err := srv.Daily.Close(ctx); err != nil {
			slog.Error("chiusura sfida giornaliera", "err", err)
		} else if n > 0 {
			slog.Info("sfide giornaliere chiuse", "n", n)
		}
		select {
		case <-ctx.Done():
			slog.Info("worker fermato")
			return nil
		case <-tick.C:
		}
	}
}
