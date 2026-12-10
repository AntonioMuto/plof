package auth

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/coreos/go-oidc/v3/oidc"
)

// GoogleVerifier verifica un ID token di Google (ottenuto dall'app con Credential Manager)
// e restituisce l'identificativo stabile dell'account ("sub"). Non si salva l'email:
// al gioco basta il sub (spec §15, minimizzazione dei dati).
type GoogleVerifier interface {
	Verify(ctx context.Context, idToken string) (sub string, err error)
}

type googleVerifier struct {
	v         *oidc.IDTokenVerifier
	clientIDs []string
}

const googleCerts = "https://www.googleapis.com/oauth2/v3/certs"

// NewGoogleVerifier usa le chiavi pubbliche di Google (scaricate e tenute in cache alla prima
// verifica) e accetta solo token emessi per uno dei client ID indicati.
func NewGoogleVerifier(ctx context.Context, clientIDs []string) (GoogleVerifier, error) {
	if len(clientIDs) == 0 {
		return nil, errors.New("auth: nessun client ID Google configurato")
	}
	keys := oidc.NewRemoteKeySet(ctx, googleCerts)
	// Emittente e destinatario si controllano a mano: Google usa due forme dell'emittente
	// e l'app può avere più client ID.
	v := oidc.NewVerifier("https://accounts.google.com", keys, &oidc.Config{SkipClientIDCheck: true, SkipIssuerCheck: true})
	return &googleVerifier{v: v, clientIDs: clientIDs}, nil
}

func (g *googleVerifier) Verify(ctx context.Context, raw string) (string, error) {
	tok, err := g.v.Verify(ctx, raw)
	if err != nil {
		return "", fmt.Errorf("auth: token Google non valido: %w", err)
	}
	if tok.Issuer != "https://accounts.google.com" && tok.Issuer != "accounts.google.com" {
		return "", fmt.Errorf("auth: emittente non valido %q", tok.Issuer)
	}
	if !slices.ContainsFunc(tok.Audience, func(a string) bool { return slices.Contains(g.clientIDs, a) }) {
		return "", errors.New("auth: token emesso per un'altra app")
	}
	if tok.Subject == "" {
		return "", errors.New("auth: token senza sub")
	}
	return tok.Subject, nil
}
