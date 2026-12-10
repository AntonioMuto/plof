// Package server collega i moduli e costruisce le rotte HTTP delle API (spec §12).
package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/AntonioMuto/plof/backend/internal/auth"
	"github.com/AntonioMuto/plof/backend/internal/bot"
	"github.com/AntonioMuto/plof/backend/internal/daily"
	"github.com/AntonioMuto/plof/backend/internal/dict"
	"github.com/AntonioMuto/plof/backend/internal/game"
	"github.com/AntonioMuto/plof/backend/internal/match"
	"github.com/AntonioMuto/plof/backend/internal/notify"
	"github.com/AntonioMuto/plof/backend/internal/platform/config"
	"github.com/AntonioMuto/plof/backend/internal/platform/httpx"
	"github.com/AntonioMuto/plof/backend/internal/platform/ratelimit"
	"github.com/AntonioMuto/plof/backend/internal/play"
	"github.com/AntonioMuto/plof/backend/internal/profile"
	"github.com/AntonioMuto/plof/backend/internal/shop"
	"github.com/AntonioMuto/plof/backend/internal/social"
	"github.com/AntonioMuto/plof/backend/internal/wallet"
)

// Server raccoglie il gestore HTTP e i servizi (il worker e i test li usano direttamente).
type Server struct {
	Handler http.Handler
	Play    *play.Service
	Match   *match.Service
	Wallet  *wallet.Service
	Daily   *daily.Service
	Shop    *shop.Service
	Social  *social.Service
	Notify  *notify.Service
	// Limiti di richieste: per IP sulle rotte di accesso, per utente sulle altre.
	IPLimit, UserLimit *ratelimit.Limiter
}

// Deps sono le dipendenze del server.
type Deps struct {
	Config  *config.Config
	Pool    *pgxpool.Pool
	Redis   *redis.Client
	Google  auth.GoogleVerifier // nil: accesso Google non disponibile
	Configs map[game.Lang]*game.Config
	Dicts   map[game.Lang]*dict.Trie // una lingua senza dizionario non è giocabile
	Pusher  notify.Pusher            // invio delle notifiche (solo il worker invia); nil = log
	// Tune, se presente, regola i servizi prima dell'uso (es. nei test: niente conto alla rovescia).
	Tune func(*Server)
}

// New costruisce il server.
func New(d Deps) (*Server, error) {
	tokens, err := auth.NewTokens(d.Config.JWTSecret, d.Config.AccessTTL)
	if err != nil {
		return nil, err
	}
	walletSvc := wallet.NewService(d.Pool)
	users := auth.NewStore(d.Pool)
	users.OnCreate = func(ctx context.Context, tx pgx.Tx, userID string) error {
		_, err := wallet.Tx(ctx, tx, userID, walletSvc.Rewards.Welcome, wallet.ReasonWelcome, "", nil, "welcome:"+userID)
		return err
	}
	shopSvc := shop.NewService(d.Pool)
	authH := &auth.Handlers{
		Store: users, Tokens: tokens, Google: d.Google,
		RefreshTTL: d.Config.RefreshTTL, Dev: d.Config.Dev(), TestLogin: d.Config.TestLogin,
		AvatarAllowed: shopSvc.AvatarAllowed,
	}
	shopH := &shop.Handlers{Service: shopSvc}
	socialSvc := social.NewService(d.Pool)
	socialH := &social.Handlers{Service: socialSvc}
	profileH := &profile.Handlers{Service: profile.NewService(d.Pool)}
	notifySvc := notify.NewService(d.Pool, d.Pusher)
	notifyH := &notify.Handlers{Service: notifySvc}
	if err := bot.Sync(context.Background(), d.Pool); err != nil {
		return nil, fmt.Errorf("bot: %w", err)
	}
	playSvc := play.NewService(play.NewRedisStore(d.Redis, 2*time.Hour), d.Configs, d.Dicts)
	matchSvc := match.NewService(d.Pool, playSvc, d.Configs, d.Dicts)
	dailySvc := daily.NewService(d.Pool, playSvc, d.Configs, d.Dicts)
	playH := &play.Handlers{Service: playSvc}
	dailyH := &daily.Handlers{Service: dailySvc}
	matchH := &match.Handlers{Service: matchSvc}
	walletH := &wallet.Handlers{Service: walletSvc}

	exports := map[game.Lang]*dict.Export{}
	for lang, t := range d.Dicts {
		e, err := dict.NewExport(t)
		if err != nil {
			return nil, fmt.Errorf("dizionario %s: %w", lang, err)
		}
		exports[lang] = e
		slog.Info("dizionario scaricabile", "lang", lang, "bytes", e.Size())
	}

	ipLimit := ratelimit.New(d.Redis, DefaultIPRules()...)
	userLimit := ratelimit.New(d.Redis, DefaultUserRules()...)

	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Recoverer, middleware.Timeout(20*time.Second))
	// gzip per le risposte JSON (dal client Android con OkHttp è trasparente); le piccole
	// risposte del round restano comunque sotto la soglia di convenienza
	r.Use(middleware.Compress(5, "application/json"))
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		status, code := "ok", http.StatusOK
		if d.Pool.Ping(r.Context()) != nil || d.Redis.Ping(r.Context()).Err() != nil {
			status, code = "degraded", http.StatusServiceUnavailable
		}
		httpx.JSON(w, code, map[string]string{"status": status})
	})
	r.Route("/v1", func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(ipLimit.Middleware(ratelimit.IP))
			authH.PublicRoutes(r)
		})
		// elenco delle parole per la validazione immediata sul telefono: ETag proprio, già compresso
		r.With(tokens.Middleware).Get("/dict/{lang}", func(w http.ResponseWriter, r *http.Request) {
			e := exports[game.Lang(chi.URLParam(r, "lang"))]
			if e == nil {
				httpx.JSON(w, http.StatusNotFound, httpx.ErrNotFound)
				return
			}
			e.ServeHTTP(w, r)
		})
		r.Group(func(r chi.Router) {
			r.Use(tokens.Middleware, userLimit.Middleware(func(r *http.Request) string { return auth.UserID(r.Context()) }), httpx.ETag)
			authH.Routes(r)
			playH.Routes(r)
			matchH.Routes(r)
			walletH.Routes(r)
			dailyH.Routes(r)
			shopH.Routes(r)
			socialH.Routes(r)
			profileH.Routes(r)
			notifyH.Routes(r)
		})
	})
	r.NotFound(func(w http.ResponseWriter, r *http.Request) { httpx.JSON(w, http.StatusNotFound, httpx.ErrNotFound) })
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		httpx.JSON(w, http.StatusMethodNotAllowed, httpx.E(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed"))
	})
	srv := &Server{Handler: r, Play: playSvc, Match: matchSvc, Wallet: walletSvc, Daily: dailySvc, Shop: shopSvc, Social: socialSvc, Notify: notifySvc, IPLimit: ipLimit, UserLimit: userLimit}
	if d.Tune != nil {
		d.Tune(srv)
	}
	return srv, nil
}

// LoadGameData restituisce configurazioni e dizionari delle lingue. Una lingua senza elenco di
// parole resta senza dizionario, quindi non giocabile.
func LoadGameData(cfg *config.Config) (map[game.Lang]*game.Config, map[game.Lang]*dict.Trie, error) {
	configs := map[game.Lang]*game.Config{game.Italian: game.ItalianConfig(), game.English: game.EnglishConfig()}
	dicts := map[game.Lang]*dict.Trie{}
	for lang, path := range map[game.Lang]string{game.Italian: cfg.DictIT, game.English: cfg.DictEN} {
		if path == "" {
			slog.Warn("dizionario non configurato: lingua non giocabile", "lang", lang)
			continue
		}
		f, err := os.Open(path)
		if err != nil {
			return nil, nil, fmt.Errorf("dizionario %s: %w", lang, err)
		}
		d, _, err := dict.Load(f, dict.LoadOptions{MinLen: configs[lang].MinWordLetters})
		f.Close()
		if err != nil {
			return nil, nil, fmt.Errorf("dizionario %s: %w", lang, err)
		}
		dicts[lang] = d
		slog.Info("dizionario caricato", "lang", lang, "words", d.Len())
	}
	return configs, dicts, nil
}

// Pusher crea il canale di invio delle notifiche dalla configurazione: FCM se c'è il file
// delle credenziali, altrimenti solo log.
func Pusher(cfg *config.Config) (notify.Pusher, error) {
	if cfg.FCMCredentials == "" {
		if !cfg.Dev() {
			slog.Warn("PLOF_FCM_CREDENTIALS non impostato: le notifiche push non vengono inviate")
		}
		return notify.LogPusher{}, nil
	}
	b, err := os.ReadFile(cfg.FCMCredentials)
	if err != nil {
		return nil, fmt.Errorf("PLOF_FCM_CREDENTIALS: %w", err)
	}
	return notify.NewFCM(b)
}
