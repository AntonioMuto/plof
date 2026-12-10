// Package config legge la configurazione del server dalle variabili d'ambiente.
package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// Config è la configurazione del processo.
type Config struct {
	Env string // dev, staging, prod
	// TestLogin abilita POST /v1/auth/dev anche fuori da dev, per provare l'app sulla VPS prima
	// di configurare Google. Vietato in prod.
	TestLogin bool
	Addr      string // indirizzo di ascolto, es. :8080

	DatabaseURL string
	RedisURL    string

	JWTSecret  []byte        // almeno 32 byte
	AccessTTL  time.Duration // 15 minuti
	RefreshTTL time.Duration // 30 giorni

	GoogleClientIDs []string // client ID OAuth accettati (app Android, eventuale web)

	DictIT string // percorso dell'elenco di parole italiano
	DictEN string // percorso dell'elenco di parole inglese

	// FCMCredentials è il file JSON dell'account di servizio Firebase; vuoto = notifiche solo nel log.
	FCMCredentials string
}

// Dev dice se il server è in sviluppo (abilita l'accesso di prova senza Google).
func (c *Config) Dev() bool { return c.Env == "dev" }

// FromEnv legge le variabili PLOF_*.
func FromEnv() (*Config, error) {
	c := &Config{
		Env:         get("PLOF_ENV", "dev"),
		Addr:        get("PLOF_ADDR", ":8080"),
		DatabaseURL: os.Getenv("PLOF_DATABASE_URL"),
		RedisURL:    get("PLOF_REDIS_URL", "redis://localhost:6379/0"),
		JWTSecret:   []byte(os.Getenv("PLOF_JWT_SECRET")),
		DictIT:      os.Getenv("PLOF_DICT_IT"),
		DictEN:      os.Getenv("PLOF_DICT_EN"),

		FCMCredentials: os.Getenv("PLOF_FCM_CREDENTIALS"),
		TestLogin:      os.Getenv("PLOF_TEST_LOGIN") == "true",
	}
	var errs []error
	var err error
	if c.AccessTTL, err = time.ParseDuration(get("PLOF_ACCESS_TTL", "15m")); err != nil {
		errs = append(errs, fmt.Errorf("PLOF_ACCESS_TTL: %w", err))
	}
	if c.RefreshTTL, err = time.ParseDuration(get("PLOF_REFRESH_TTL", "720h")); err != nil {
		errs = append(errs, fmt.Errorf("PLOF_REFRESH_TTL: %w", err))
	}
	for _, id := range strings.Split(os.Getenv("PLOF_GOOGLE_CLIENT_IDS"), ",") {
		if id = strings.TrimSpace(id); id != "" {
			c.GoogleClientIDs = append(c.GoogleClientIDs, id)
		}
	}
	switch c.Env {
	case "dev", "staging", "prod":
	default:
		errs = append(errs, fmt.Errorf("PLOF_ENV deve essere dev, staging o prod, non %q", c.Env))
	}
	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("PLOF_DATABASE_URL mancante"))
	}
	if len(c.JWTSecret) < 32 {
		errs = append(errs, errors.New("PLOF_JWT_SECRET deve avere almeno 32 caratteri"))
	}
	if c.TestLogin && c.Env == "prod" {
		errs = append(errs, errors.New("PLOF_TEST_LOGIN non è ammesso con PLOF_ENV=prod"))
	}
	if !c.Dev() && !c.TestLogin && len(c.GoogleClientIDs) == 0 {
		errs = append(errs, errors.New("PLOF_GOOGLE_CLIENT_IDS mancante (obbligatorio fuori da dev, salvo PLOF_TEST_LOGIN)"))
	}
	return c, errors.Join(errs...)
}

func get(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
