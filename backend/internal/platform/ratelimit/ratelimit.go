// Package ratelimit limita le richieste per utente e per IP con finestre fisse in Redis
// (spec §10.1: "Redis: ... rate limiting"). Condiviso tra le repliche dell'API.
package ratelimit

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/AntonioMuto/plof/backend/internal/platform/httpx"
)

// Rule è un limite: al massimo Limit richieste per Window. Si applica alle richieste con il
// metodo indicato ("" = tutti) il cui percorso comincia con Prefix.
type Rule struct {
	Name   string
	Method string
	Prefix string
	Limit  int
	Window time.Duration
}

func (r Rule) matches(req *http.Request) bool {
	return (r.Method == "" || r.Method == req.Method) && strings.HasPrefix(req.URL.Path, r.Prefix)
}

// Limiter applica le regole. Le regole si possono cambiare a caldo (test, configurazione).
type Limiter struct {
	rdb *redis.Client
	now func() time.Time

	mu    sync.RWMutex
	rules []Rule
}

// New crea un limitatore con le regole indicate.
func New(rdb *redis.Client, rules ...Rule) *Limiter {
	return &Limiter{rdb: rdb, now: time.Now, rules: rules}
}

// SetClock sostituisce l'orologio (per i test).
func (l *Limiter) SetClock(now func() time.Time) { l.now = now }

// SetRules sostituisce le regole.
func (l *Limiter) SetRules(rules ...Rule) {
	l.mu.Lock()
	l.rules = rules
	l.mu.Unlock()
}

// allow conta la richiesta e dice se rientra nel limite; in caso contrario restituisce dopo
// quanto si può riprovare. Se Redis non risponde la richiesta passa: meglio un limite saltato
// che il gioco fermo.
func (l *Limiter) allow(ctx context.Context, rule Rule, who string) (bool, time.Duration) {
	now := l.now()
	slot := now.UnixMilli() / rule.Window.Milliseconds()
	key := "rl:" + rule.Name + ":" + who + ":" + strconv.FormatInt(slot, 10)
	pipe := l.rdb.TxPipeline()
	incr := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, rule.Window+time.Second)
	if _, err := pipe.Exec(ctx); err != nil {
		slog.WarnContext(ctx, "rate limit non disponibile", "err", err)
		return true, 0
	}
	if incr.Val() <= int64(rule.Limit) {
		return true, 0
	}
	end := time.UnixMilli((slot + 1) * rule.Window.Milliseconds())
	return false, end.Sub(now)
}

// Middleware applica le regole che corrispondono alla richiesta; key dà l'identità (utente o IP).
func (l *Limiter) Middleware(key func(*http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			who := key(r)
			l.mu.RLock()
			rules := l.rules
			l.mu.RUnlock()
			for _, rule := range rules {
				if who == "" || !rule.matches(r) {
					continue
				}
				if ok, retry := l.allow(r.Context(), rule, who); !ok {
					secs := int(retry.Seconds()) + 1
					w.Header().Set("Retry-After", strconv.Itoa(secs))
					httpx.JSON(w, http.StatusTooManyRequests,
						httpx.E(http.StatusTooManyRequests, "RATE_LIMITED", "too many requests, retry in %d s", secs))
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// IP è la chiave per indirizzo del client (dopo middleware.RealIP, che dietro Caddy usa
// X-Real-IP impostato dal proxy).
func IP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
