//go:build integration

package server

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/AntonioMuto/plof/backend/internal/platform/ratelimit"
)

func TestRateLimits(t *testing.T) {
	a := setup(t)
	anna, bruno := mustLogin(a, "anna"), mustLogin(a, "bruno")
	now := time.Now()
	a.svc.UserLimit.SetClock(func() time.Time { return now })
	a.svc.UserLimit.SetRules(
		ratelimit.Rule{Name: "all", Prefix: "/v1/", Limit: 5, Window: time.Minute},
		ratelimit.Rule{Name: "reports", Method: "POST", Prefix: "/v1/reports", Limit: 1, Window: time.Minute},
	)

	for i := range 5 {
		if st, _ := a.do("GET", "/v1/me", anna, nil); st != 200 {
			t.Fatalf("richiesta %d: %d", i, st)
		}
	}
	req, _ := http.NewRequest("GET", a.srv.URL+"/v1/me", nil)
	req.Header.Set("Authorization", "Bearer "+anna)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("sesta richiesta: %d", res.StatusCode)
	}
	if s, _ := strconv.Atoi(res.Header.Get("Retry-After")); s < 1 || s > 61 {
		t.Fatalf("Retry-After: %q", res.Header.Get("Retry-After"))
	}
	// il limite è per utente: bruno non ne risente
	if st, _ := a.do("GET", "/v1/me", bruno, nil); st != 200 {
		t.Fatalf("bruno: %d", st)
	}
	// limite specifico più stretto del generale
	a.do("POST", "/v1/reports", bruno, map[string]any{"nickname": "nessuno", "reason": "other"})
	if _, out := a.do("POST", "/v1/reports", bruno, map[string]any{"nickname": "nessuno", "reason": "other"}); out["code"] != "RATE_LIMITED" {
		t.Fatalf("segnalazioni: %v", out)
	}
	// finestra successiva: si riparte
	now = now.Add(time.Minute)
	if st, _ := a.do("GET", "/v1/me", anna, nil); st != 200 {
		t.Fatalf("dopo la finestra: %d", st)
	}

	// per IP sulle rotte di accesso
	// contatore nuovo: i login iniziali non contano
	a.svc.IPLimit.SetRules(ratelimit.Rule{Name: "auth-test", Prefix: "/v1/auth/", Limit: 2, Window: time.Minute})
	login(a, "carla", 201)
	login(a, "dario", 201)
	if st, out := a.do("POST", "/v1/auth/dev", "", map[string]any{"name": "erika"}); st != 429 || out["code"] != "RATE_LIMITED" {
		t.Fatalf("accessi dallo stesso IP: %d %v", st, out)
	}
}
