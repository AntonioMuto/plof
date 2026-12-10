// Package auth gestisce l'accesso (Google, spec ACC-01), i token di sessione e l'account
// (profilo base, eliminazione: spec ACC-08).
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/AntonioMuto/plof/backend/internal/platform/httpx"
)

const issuer = "plof"

// Tokens emette e verifica gli access token (JWT HS256, vita breve).
type Tokens struct {
	secret    []byte
	accessTTL time.Duration
	now       func() time.Time
}

// NewTokens crea l'emettitore. secret deve avere almeno 32 byte.
func NewTokens(secret []byte, accessTTL time.Duration) (*Tokens, error) {
	if len(secret) < 32 {
		return nil, errors.New("auth: segreto JWT troppo corto")
	}
	return &Tokens{secret: secret, accessTTL: accessTTL, now: time.Now}, nil
}

// Issue crea un access token per l'utente.
func (t *Tokens) Issue(userID string) (string, time.Time, error) {
	now := t.now()
	exp := now.Add(t.accessTTL)
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    issuer,
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(exp),
	})
	s, err := tok.SignedString(t.secret)
	return s, exp, err
}

// Parse verifica un access token e restituisce l'ID utente.
func (t *Tokens) Parse(s string) (string, error) {
	var c jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(s, &c, func(*jwt.Token) (any, error) { return t.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(t.now),
	)
	if err != nil {
		return "", fmt.Errorf("auth: token non valido: %w", err)
	}
	if c.Subject == "" {
		return "", errors.New("auth: token senza utente")
	}
	return c.Subject, nil
}

// newRefreshToken genera un refresh token casuale e il suo hash (solo l'hash va nel database).
func newRefreshToken() (token string, hash []byte, err error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", nil, err
	}
	token = base64.RawURLEncoding.EncodeToString(b[:])
	return token, hashRefresh(token), nil
}

func hashRefresh(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

// ---------------------------------------------------------------- middleware

type ctxKey struct{}

// Middleware richiede un access token valido nell'intestazione Authorization: Bearer.
func (t *Tokens) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || raw == "" {
			httpx.JSON(w, http.StatusUnauthorized, httpx.ErrUnauthorized)
			return
		}
		uid, err := t.Parse(strings.TrimSpace(raw))
		if err != nil {
			httpx.JSON(w, http.StatusUnauthorized, httpx.ErrUnauthorized)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, uid)))
	})
}

// UserID restituisce l'utente autenticato (stringa vuota fuori dal middleware).
func UserID(ctx context.Context) string {
	s, _ := ctx.Value(ctxKey{}).(string)
	return s
}

// WithUserID mette un utente nel contesto (per i test degli altri pacchetti).
func WithUserID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}
