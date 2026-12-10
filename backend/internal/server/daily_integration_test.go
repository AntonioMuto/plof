//go:build integration

package server

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/AntonioMuto/plof/backend/internal/anticheat"
	"github.com/AntonioMuto/plof/backend/internal/game"
)

// testClock è un orologio finto che avanza di un secondo a ogni lettura (così l'ordine di
// fine è sempre distinto).
type testClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *testClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(time.Second)
	return c.t
}

func (c *testClock) set(t time.Time) {
	c.mu.Lock()
	c.t = t
	c.mu.Unlock()
}

// richDailySeed sceglie un seme la cui griglia, posata come fa playRound, contiene almeno
// minWords parole del dizionario di prova, e lo registra come sfida del giorno.
func richDailySeed(a *api, day string, minWords int) []game.Solution {
	a.t.Helper()
	cfg := game.ItalianConfig()
	for range 2000 {
		seed, _ := game.NewSeed()
		b, err := game.NewBuild(seed, cfg)
		if err != nil {
			a.t.Fatal(err)
		}
		for i := 0; i < game.Cells; i++ {
			g := b.Grid()
			tiles := g.Tiles()
			col := i % game.Size
			for tiles[col] != "" {
				col = (col + 1) % game.Size
			}
			if _, err := b.Place(i, col); err != nil {
				a.t.Fatal(err)
			}
		}
		sol := game.Solve(b.Grid(), cfg, testDict)
		if len(sol) < minWords {
			continue
		}
		if _, err := a.pool.Exec(context.Background(), `INSERT INTO daily_challenges (day, lang, seed, config_version)
			VALUES ($1, 'it', $2, 0)`, day, seed[:]); err != nil {
			a.t.Fatal(err)
		}
		return sol
	}
	a.t.Fatal("nessun seme con abbastanza parole")
	return nil
}

// playDaily gioca la sfida del giorno: posa le tessere come playRound e invia le prime n parole
// della soluzione, a gapMs l'una dall'altra.
func playDaily(a *api, tok string, sol []game.Solution, n, gapMs int) map[string]any {
	a.t.Helper()
	v := a.expect(200, "POST", "/v1/daily/start", tok, map[string]any{"lang": "it"})
	id := v["id"].(string)
	for i := len(v["placements"].([]any)); i < game.Cells; i++ {
		grid := v["grid"].([]any)
		col := i % game.Size
		for grid[col] != "" {
			col = (col + 1) % game.Size
		}
		v = a.expect(200, "POST", "/v1/plays/"+id+"/place", tok, map[string]any{"index": i, "column": col})
	}
	var words []map[string]any
	for i, s := range sol[:n] {
		words = append(words, map[string]any{"word": s.Word, "path": s.Path, "t_ms": 1000 + i*gapMs})
	}
	if len(words) > 0 {
		a.expect(200, "POST", "/v1/plays/"+id+"/words", tok, map[string]any{"words": words})
	}
	return a.expect(200, "POST", "/v1/plays/"+id+"/finish", tok, nil)
}

func points(sol []game.Solution, n int) int {
	p := 0
	for _, s := range sol[:n] {
		p += s.Points
	}
	return p
}

func TestDailyChallenge(t *testing.T) {
	a := setup(t)
	ctx := context.Background()
	d := a.svc.Daily
	clock := &testClock{}
	clock.set(time.Date(2026, 3, 10, 10, 0, 0, 0, time.UTC))
	d.SetClock(clock.now)
	sol := richDailySeed(a, "2026-03-10", 5)
	n := len(sol)
	// il server riporta i tempi delle parole al suo orologio (qui tutto in pochi ms): nei test
	// conta solo la copertura, e solo chi trova tutte le parole è sospetto
	d.AntiCheat = anticheat.Rules{MinWords: 3, MaxCoverage: (float64(n) - 0.5) / float64(n), MaxWordsPerSec: 100, MaxFastGaps: 1000, RoundMs: 90000}
	anna, _, annaID := login(a, "anna", 201)
	bruno, _, brunoID := login(a, "bruno", 201)
	carla, _, _ := login(a, "carla", 201)
	dario, _, darioID := login(a, "dario", 201)
	eva, _, evaID := login(a, "eva", 201)
	base := rubies(a, anna)

	st := a.expect(200, "GET", "/v1/daily?lang=it", anna, nil)
	if st["day"] != "2026-03-10" || st["played"] != false || st["participants"].(float64) != 0 {
		t.Fatalf("stato iniziale: %v", st)
	}
	if len(st["prizes"].([]any)) != 5 {
		t.Fatalf("tabella premi: %v", st["prizes"])
	}

	// riprendere il round non ne crea un altro; finito, non si rigioca
	v1 := a.expect(200, "POST", "/v1/daily/start", anna, map[string]any{"lang": "it"})
	v2 := a.expect(200, "POST", "/v1/daily/start", anna, map[string]any{"lang": "it"})
	if v1["id"] != v2["id"] {
		t.Fatalf("ripresa: %v != %v", v1["id"], v2["id"])
	}
	if st := a.expect(200, "GET", "/v1/daily?lang=it", anna, nil); st["in_progress"] != v1["id"] {
		t.Fatalf("in corso: %v", st)
	}
	fin := playDaily(a, anna, sol, n-1, 1000)
	if int(fin["score"].(float64)) != points(sol, n-1) {
		t.Fatalf("punti anna: %v, attesi %d", fin["score"], points(sol, n-1))
	}
	if _, out := a.do("POST", "/v1/daily/start", anna, map[string]any{"lang": "it"}); out["code"] != "DAILY_ALREADY_PLAYED" {
		t.Fatalf("seconda partita: %v", out)
	}
	// bonus serie del primo giorno
	if got := rubies(a, anna); got != base+10 {
		t.Fatalf("rubini dopo la serie: %d, attesi %d", got, base+10)
	}

	// tutti hanno la stessa griglia; pari punti → chi ha finito prima
	playDaily(a, bruno, sol, 2, 1000)
	playDaily(a, carla, sol, 2, 1000)
	cheat := playDaily(a, dario, sol, n, 10) // tutte le parole
	if cheat["grid"] == nil || fin["grid"] == nil {
		t.Fatalf("griglia mancante nel risultato")
	}
	for i, x := range cheat["grid"].([]any) {
		if x != fin["grid"].([]any)[i] {
			t.Fatalf("griglie diverse alla cella %d", i)
		}
	}
	a.expect(200, "POST", "/v1/daily/start", eva, map[string]any{"lang": "it"}) // abbandona

	st = a.expect(200, "GET", "/v1/daily?lang=it", bruno, nil)
	if st["played"] != true || st["rank"].(float64) != 3 || st["participants"].(float64) != 4 {
		t.Fatalf("stato di bruno: %v", st)
	}
	lb := a.expect(200, "GET", "/v1/daily/today/leaderboard?lang=it", carla, nil)
	rows := lb["rows"].([]any)
	if len(rows) != 4 || rows[0].(map[string]any)["user_id"] != darioID || rows[1].(map[string]any)["user_id"] != annaID ||
		rows[2].(map[string]any)["user_id"] != brunoID {
		t.Fatalf("classifica: %v", rows)
	}
	if me := lb["me"].(map[string]any); me["rank"].(float64) != 4 || lb["closed"] != false {
		t.Fatalf("la mia riga: %v", lb)
	}

	// amici: solo anna e bruno
	if _, err := a.pool.Exec(ctx, `INSERT INTO friends (user_id, friend_id, status) VALUES ($1, $2, 'accepted')`, annaID, brunoID); err != nil {
		t.Fatal(err)
	}
	lb = a.expect(200, "GET", "/v1/daily/2026-03-10/leaderboard?lang=it&scope=friends", bruno, nil)
	if rows := lb["rows"].([]any); len(rows) != 2 || lb["me"].(map[string]any)["rank"].(float64) != 3 {
		t.Fatalf("classifica amici: %v", lb)
	}
	a.expect(400, "GET", "/v1/daily/today/leaderboard?scope=nemici", bruno, nil)
	a.expect(400, "GET", "/v1/daily/ieri/leaderboard", bruno, nil)

	// tu contro il primo: solo dopo aver giocato
	vs := a.expect(200, "GET", "/v1/daily/today/recap/vs-top?lang=it", bruno, nil)
	if vs["same"] != false || vs["top"].(map[string]any)["nickname"] == "" || len(vs["you"].(map[string]any)["words"].([]any)) != 2 {
		t.Fatalf("vs-top: %v", vs)
	}
	if _, out := a.do("GET", "/v1/daily/today/recap/vs-top?lang=it", eva, nil); out["code"] != "DAILY_NOT_PLAYED" {
		t.Fatalf("vs-top senza aver giocato: %v", out)
	}
	if _, out := a.do("POST", "/v1/daily/today/replay", anna, map[string]any{"lang": "it"}); out["code"] != "DAILY_NOT_ARCHIVED" {
		t.Fatalf("archivio di oggi: %v", out)
	}

	// chiusura: non prima della tolleranza dopo mezzanotte
	clock.set(time.Date(2026, 3, 11, 0, 5, 0, 0, time.UTC))
	if k, err := d.Close(ctx); err != nil || k != 0 {
		t.Fatalf("chiusura anticipata: %d %v", k, err)
	}
	before := map[string]int{"anna": rubies(a, anna), "bruno": rubies(a, bruno), "carla": rubies(a, carla), "dario": rubies(a, dario), "eva": rubies(a, eva)}
	clock.set(time.Date(2026, 3, 11, 0, 11, 0, 0, time.UTC))
	if k, err := d.Close(ctx); err != nil || k != 1 {
		t.Fatalf("chiusura: %d %v", k, err)
	}
	if k, err := d.Close(ctx); err != nil || k != 0 {
		t.Fatalf("seconda chiusura: %d %v", k, err)
	}
	var flagged bool
	if err := a.pool.QueryRow(ctx, `SELECT flagged FROM daily_entries WHERE user_id = $1`, darioID).Scan(&flagged); err != nil || !flagged {
		t.Fatalf("dario non segnalato: %v %v", flagged, err)
	}
	var evaScore int
	if err := a.pool.QueryRow(ctx, `SELECT score FROM daily_entries WHERE user_id = $1`, evaID).Scan(&evaScore); err != nil || evaScore != 0 {
		t.Fatalf("round abbandonato di eva: %d %v", evaScore, err)
	}
	// anna 1ª (1000), bruno 2° (600), carla 3ª (400), eva 4ª (partecipazione: il primo 10% di 4 è 1 posto)
	want := map[string]int{"anna": 1000, "bruno": 600, "carla": 400, "dario": 0, "eva": 30}
	for name, tok := range map[string]string{"anna": anna, "bruno": bruno, "carla": carla, "dario": dario, "eva": eva} {
		// eva riceve anche il bonus serie quando il suo round viene chiuso
		extra := 0
		if name == "eva" {
			extra = 10
		}
		if got := rubies(a, tok) - before[name]; got != want[name]+extra {
			t.Errorf("premio di %s: %d, atteso %d", name, got, want[name]+extra)
		}
	}
	// notifiche solo ai premiati: podio (anna, bruno, carla), non a chi ha solo partecipato
	var notified int
	if err := a.pool.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE kind = 'daily_prize' AND user_id <> $1`, evaID).Scan(&notified); err != nil || notified != 3 {
		t.Fatalf("notifiche dei premi: %d %v", notified, err)
	}
	lb = a.expect(200, "GET", "/v1/daily/2026-03-10/leaderboard?lang=it", dario, nil)
	if rows := lb["rows"].([]any); lb["closed"] != true || len(rows) != 4 || rows[0].(map[string]any)["prize"].(float64) != 1000 || lb["me"] != nil {
		t.Fatalf("classifica chiusa: %v", lb)
	}
	if vs := a.expect(200, "GET", "/v1/daily/2026-03-10/recap/vs-top?lang=it", anna, nil); vs["same"] != true {
		t.Fatalf("anna è la prima: %v", vs)
	}

	// archivio: si rigioca come allenamento, senza toccare la classifica
	rv := a.expect(201, "POST", "/v1/daily/2026-03-10/replay", bruno, map[string]any{"lang": "it"})
	if rv["kind"] != nil && rv["kind"] != "practice" {
		t.Fatalf("replay: %v", rv)
	}
	// secondo giorno consecutivo: la serie sale a 2 (+20)
	r0 := rubies(a, anna)
	clock.set(time.Date(2026, 3, 11, 9, 0, 0, 0, time.UTC))
	playDaily(a, anna, nil, 0, 1000)
	st = a.expect(200, "GET", "/v1/daily?lang=it", anna, nil)
	if s := st["streak"].(map[string]any); s["current"].(float64) != 2 || s["best"].(float64) != 2 {
		t.Fatalf("serie: %v", st["streak"])
	}
	if got := rubies(a, anna) - r0; got != 20 {
		t.Fatalf("bonus serie del secondo giorno: %d", got)
	}
	// il giorno dopo ancora senza giocare la serie si azzera
	clock.set(time.Date(2026, 3, 13, 9, 0, 0, 0, time.UTC))
	if s := a.expect(200, "GET", "/v1/daily?lang=it", anna, nil)["streak"].(map[string]any); s["current"].(float64) != 0 || s["best"].(float64) != 2 {
		t.Fatalf("serie interrotta: %v", s)
	}
}
