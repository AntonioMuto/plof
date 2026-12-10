//go:build integration

// Test di integrazione: PostgreSQL vero (embedded, scaricato alla prima esecuzione),
// Redis in memoria (miniredis) e il server HTTP completo.
//
//	go test -tags integration ./internal/server
package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	embeddedpostgres "github.com/fergusstrange/embedded-postgres"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/redis/go-redis/v9"

	"github.com/AntonioMuto/plof/backend/internal/dict"
	"github.com/AntonioMuto/plof/backend/internal/game"
	"github.com/AntonioMuto/plof/backend/internal/platform/config"
	"github.com/AntonioMuto/plof/backend/internal/platform/db"
	"github.com/AntonioMuto/plof/backend/internal/platform/ratelimit"
	"github.com/AntonioMuto/plof/backend/migrations"
)

const pgPort = 54329

var dbURL = fmt.Sprintf("postgres://plof:plof@localhost:%d/plof?sslmode=disable", pgPort)

func TestMain(m *testing.M) {
	runtime, _ := os.MkdirTemp("", "plof-pg-")
	pg := embeddedpostgres.NewDatabase(embeddedpostgres.DefaultConfig().
		Version(embeddedpostgres.V17).Port(pgPort).
		Database("plof").Username("plof").Password("plof").
		RuntimePath(runtime).Logger(io.Discard))
	if err := pg.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "avvio PostgreSQL embedded:", err)
		os.Exit(1)
	}
	code := m.Run()
	_ = pg.Stop()
	_ = os.RemoveAll(runtime)
	os.Exit(code)
}

var testDict = dict.FromWords(strings.Fields(`
	are ora ore era tre rete arte nota note oro ira ire ali ala alto alte rana rane lana lino
	letto sale sole sera pane cane cena dente denti ente enti anno onda donna mare more amore
	tana tane toni tono nero neri nera lento lenta lente lenti sana sano sani rosa rose riso
	orto orti odio ode odi ago ape api ara aria arie ieri iena oasi asta aste asti oste oca
	otto tetto toro tori tira tiro tra rio noi nei nel notte seta sete sotto ratto latte lato
	lati dito dita data date dati dado dadi`)...)

type api struct {
	t    *testing.T
	srv  *httptest.Server
	svc  *Server
	pool *pgxpool.Pool
	mr   *miniredis.Miniredis
}

func (a *api) do(method, path, token string, body any) (int, map[string]any) {
	a.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, a.srv.URL+path, rd)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		a.t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func (a *api) expect(wantStatus int, method, path, token string, body any) map[string]any {
	a.t.Helper()
	st, out := a.do(method, path, token, body)
	if st != wantStatus {
		a.t.Fatalf("%s %s: stato %d, atteso %d (%v)", method, path, st, wantStatus, out)
	}
	return out
}

// realCountdown mantiene i 3 s di conto alla rovescia (solo il test dell'allenamento lo verifica).
var realCountdown bool

func setup(t *testing.T) *api {
	ctx := context.Background()
	pool, err := db.Open(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	resetSchema(t, pool)

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	cfg := &config.Config{
		Env: "dev", JWTSecret: []byte("test-secret-test-secret-test-secret!"),
		AccessTTL: 15 * time.Minute, RefreshTTL: 24 * time.Hour,
	}
	srvs, err := New(Deps{
		Config: cfg, Pool: pool, Redis: rdb,
		Configs: map[game.Lang]*game.Config{game.Italian: game.ItalianConfig()},
		Dicts:   map[game.Lang]*dict.Trie{game.Italian: testDict},
		Tune: func(s *Server) {
			// i test giocano molti round di fila con lo stesso utente: limiti larghi, tranne
			// nel test dedicato che li stringe
			s.UserLimit.SetRules(ratelimit.Rule{Name: "all", Prefix: "/v1/", Limit: 100000, Window: time.Minute})
			if !realCountdown {
				s.Play.Countdown = 0 // niente attesa prima dell'unione: i match hanno molti round
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(srvs.Handler)
	t.Cleanup(srv.Close)
	return &api{t: t, srv: srv, svc: srvs, pool: pool, mr: mr}
}

// resetSchema porta lo schema a zero e di nuovo all'ultima versione: verifica anche le
// sezioni "Down" delle migrazioni.
func resetSchema(t *testing.T, pool *pgxpool.Pool) {
	ctx := context.Background()
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()
	p, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatal("up:", err)
	}
	if _, err := p.DownTo(ctx, 0); err != nil {
		t.Fatal("down:", err)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal("up di nuovo:", err)
	}
}

func login(a *api, name string, want int) (access, refresh, id string) {
	out := a.expect(want, "POST", "/v1/auth/dev", "", map[string]any{"name": name})
	u := out["user"].(map[string]any)
	return out["access_token"].(string), out["refresh_token"].(string), u["id"].(string)
}

func TestAccountAPI(t *testing.T) {
	a := setup(t)

	a.expect(200, "GET", "/healthz", "", nil)
	if out := a.expect(404, "GET", "/v1/non-esiste", "", nil); out["code"] != "NOT_FOUND" {
		t.Fatalf("404 senza codice: %v", out)
	}

	anna, annaRefresh, annaID := login(a, "anna", 201)
	_, _, again := login(a, "anna", 200)
	if again != annaID {
		t.Fatal("secondo accesso: utente diverso")
	}
	bruno, _, _ := login(a, "bruno", 201)

	a.expect(401, "GET", "/v1/me", "", nil)
	a.expect(401, "GET", "/v1/me", "token-falso", nil)
	me := a.expect(200, "GET", "/v1/me", anna, nil)
	if !strings.HasPrefix(me["nickname"].(string), "Giocatore") || me["game_lang"] != "it" {
		t.Fatalf("profilo iniziale: %v", me)
	}

	// nickname: formato e unicità senza distinzione di maiuscole
	if out := a.expect(400, "PATCH", "/v1/me", anna, map[string]any{"nickname": "a"}); out["code"] != "NICKNAME_INVALID" {
		t.Fatal(out)
	}
	a.expect(200, "PATCH", "/v1/me", anna, map[string]any{"nickname": "Anna_99", "game_lang": "en"})
	if out := a.expect(409, "PATCH", "/v1/me", bruno, map[string]any{"nickname": "anna_99"}); out["code"] != "NICKNAME_TAKEN" {
		t.Fatal(out)
	}
	a.expect(400, "PATCH", "/v1/me", anna, map[string]any{"ui_lang": "fr"})
	a.expect(400, "PATCH", "/v1/me", anna, map[string]any{"campo_sconosciuto": 1})

	// anno di nascita: si dichiara una volta
	a.expect(200, "PATCH", "/v1/me", anna, map[string]any{"birth_year": 2000})
	a.expect(200, "PATCH", "/v1/me", anna, map[string]any{"birth_year": 2000})
	if out := a.expect(409, "PATCH", "/v1/me", anna, map[string]any{"birth_year": 2012}); out["code"] != "BIRTH_YEAR_LOCKED" {
		t.Fatal(out)
	}
	me = a.expect(200, "GET", "/v1/me", anna, nil)
	if me["nickname"] != "Anna_99" || me["game_lang"] != "en" || me["birth_year"] != 2000.0 {
		t.Fatalf("profilo dopo le modifiche: %v", me)
	}

	// refresh a rotazione; riusare un token già usato revoca tutte le sessioni
	out := a.expect(200, "POST", "/v1/auth/refresh", "", map[string]any{"refresh_token": annaRefresh})
	newRefresh := out["refresh_token"].(string)
	a.expect(200, "GET", "/v1/me", out["access_token"].(string), nil)
	a.expect(401, "POST", "/v1/auth/refresh", "", map[string]any{"refresh_token": annaRefresh})
	a.expect(401, "POST", "/v1/auth/refresh", "", map[string]any{"refresh_token": newRefresh})
	a.expect(401, "POST", "/v1/auth/refresh", "", map[string]any{"refresh_token": "inventato"})

	// logout
	_, r2, _ := login(a, "anna", 200)
	a.expect(204, "POST", "/v1/auth/logout", "", map[string]any{"refresh_token": r2})
	a.expect(401, "POST", "/v1/auth/refresh", "", map[string]any{"refresh_token": r2})

	// eliminazione: il nickname si libera e un nuovo accesso crea un account nuovo
	a.expect(204, "DELETE", "/v1/me", anna, nil)
	a.expect(401, "GET", "/v1/me", anna, nil)
	a.expect(200, "PATCH", "/v1/me", bruno, map[string]any{"nickname": "Anna_99"})
	_, _, newID := login(a, "anna", 201)
	if newID == annaID {
		t.Fatal("dopo l'eliminazione l'accesso deve creare un nuovo account")
	}
}

func TestPracticeRoundAPI(t *testing.T) {
	realCountdown = true
	defer func() { realCountdown = false }()
	a := setup(t)
	tok, _, _ := login(a, "carla", 201)
	other, _, _ := login(a, "dario", 201)

	a.expect(401, "POST", "/v1/practice", "", map[string]any{"lang": "it"})
	if out := a.expect(503, "POST", "/v1/practice", tok, map[string]any{"lang": "en"}); out["code"] != "LANG_UNAVAILABLE" {
		t.Fatal(out)
	}
	v := a.expect(201, "POST", "/v1/practice", tok, map[string]any{"lang": "it"})
	id := v["id"].(string)
	if strings.Contains(fmt.Sprint(v), "seed") {
		t.Fatal("il seme non deve uscire dal server")
	}
	a.expect(404, "GET", "/v1/plays/"+id, other, nil)

	for i := 0; i < game.Cells; i++ {
		grid := v["grid"].([]any)
		col := i % game.Size
		for grid[col] != "" {
			col = (col + 1) % game.Size
		}
		v = a.expect(200, "POST", "/v1/plays/"+id+"/place", tok, map[string]any{"index": i, "column": col})
	}
	if v["phase"] != "countdown" {
		t.Fatalf("attesa fase countdown, è %v", v["phase"])
	}
	if out := a.expect(409, "POST", "/v1/plays/"+id+"/place", tok, map[string]any{"index": 25, "column": 0}); out["code"] != "BUILD_DONE" {
		t.Fatal(out)
	}

	var tiles []game.Tile
	for _, x := range v["grid"].([]any) {
		tiles = append(tiles, game.Tile(x.(string)))
	}
	g, err := game.GridFromTiles(tiles)
	if err != nil {
		t.Fatal(err)
	}
	sol := game.Solve(g, game.ItalianConfig(), testDict)

	time.Sleep(3 * time.Second) // conto alla rovescia prima dell'unione
	words := []map[string]any{{"word": "ZZZ", "path": []int{0, 1, 2}, "t_ms": 100}}
	want := 0
	for _, s := range sol[:min(5, len(sol))] {
		words = append(words, map[string]any{"word": s.Word, "path": s.Path, "t_ms": 500})
		want += s.Points
	}
	out := a.expect(200, "POST", "/v1/plays/"+id+"/words", tok, map[string]any{"words": words})
	res := out["results"].([]any)
	if res[0].(map[string]any)["verdict"] != "invalid" {
		t.Fatalf("ZZZ accettata: %v", res[0])
	}
	if got := out["play"].(map[string]any)["score"].(float64); int(got) != want {
		t.Fatalf("punteggio %v, atteso %d", got, want)
	}

	fin := a.expect(200, "POST", "/v1/plays/"+id+"/finish", tok, nil)
	if int(fin["score"].(float64)) != want || int(fin["possible_words"].(float64)) != len(sol) {
		t.Fatalf("riepilogo: %v", fin)
	}
	if out := a.expect(409, "POST", "/v1/plays/"+id+"/words", tok, map[string]any{"words": words}); out["code"] != "ROUND_OVER" {
		t.Fatal(out)
	}
}
