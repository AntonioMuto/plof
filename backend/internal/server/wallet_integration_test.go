//go:build integration

package server

import (
	"context"
	"fmt"
	"sync"
	"testing"
)

// rubies è il saldo senza i premi di livelli e obiettivi, che i test dei rubini non controllano
// (li verifica TestProgress).
func rubies(a *api, tok string) int {
	a.t.Helper()
	return int(a.expect(200, "GET", "/v1/me/wallet", tok, nil)["rubies"].(float64)) - progressRubies(a, tok)
}

func progressRubies(a *api, tok string) int {
	a.t.Helper()
	id := a.expect(200, "GET", "/v1/me", tok, nil)["id"].(string)
	var n int
	if err := a.pool.QueryRow(context.Background(), `SELECT coalesce(sum(amount), 0) FROM wallet_tx
		WHERE user_id = $1 AND reason IN ('level_up', 'achievement')`, id).Scan(&n); err != nil {
		a.t.Fatal(err)
	}
	return n
}

func TestWalletAPI(t *testing.T) {
	a := setup(t)
	tok, _, _ := login(a, "anna", 201)

	if me := a.expect(200, "GET", "/v1/me", tok, nil); me["rubies"] != 300.0 {
		t.Fatalf("bonus di benvenuto mancante: %v", me)
	}
	login(a, "anna", 200) // un secondo accesso non ripete il benvenuto
	if r := rubies(a, tok); r != 300 {
		t.Fatalf("saldo %d, atteso 300", r)
	}

	b := a.expect(200, "POST", "/v1/rewards/login", tok, nil)
	if b["granted"] != true || b["amount"] != 50.0 || b["rubies"] != 350.0 || b["next_at"] == nil {
		t.Fatalf("bonus giornaliero: %v", b)
	}
	if b := a.expect(200, "POST", "/v1/rewards/login", tok, nil); b["granted"] != false || b["rubies"] != 350.0 {
		t.Fatalf("il bonus giornaliero si riscatta una volta sola: %v", b)
	}

	// riscatti concorrenti: ne passa uno solo
	other, _, _ := login(a, "bruno", 201)
	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		granted int
	)
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, out := a.do("POST", "/v1/rewards/login", other, nil)
			if out["granted"] == true {
				mu.Lock()
				granted++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if granted != 1 || rubies(a, other) != 350 {
		t.Fatalf("riscatti concorrenti: %d concessi, saldo %d", granted, rubies(a, other))
	}

	h := a.expect(200, "GET", "/v1/me/wallet/history", tok, nil)["entries"].([]any)
	if len(h) != 2 || h[0].(map[string]any)["reason"] != "daily_login" || h[1].(map[string]any)["reason"] != "welcome" ||
		h[0].(map[string]any)["balance_after"] != 350.0 {
		t.Fatalf("storico: %v", h)
	}
	a.expect(400, "GET", "/v1/me/wallet/history?cursor=abc", tok, nil)

	// il saldo non può andare sotto zero, neanche per un errore di programmazione
	var n int
	err := a.pool.QueryRow(context.Background(), `SELECT count(*) FROM wallets WHERE coins < 0`).Scan(&n)
	if err != nil || n != 0 {
		t.Fatal("saldo negativo", err)
	}
}

// playMatch gioca un match tra amici fino alla fine e restituisce l'id.
func playMatch(a *api, anna, bruno, brunoNick string) string {
	a.t.Helper()
	m := a.expect(201, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "friend", "opponent_nickname": brunoNick})
	id := m["id"].(string)
	for _, s := range []struct {
		tok   string
		round int
		words int
	}{{anna, 1, 3}, {bruno, 1, 2}, {bruno, 2, 4}, {anna, 2, 1}, {anna, 3, 5}, {bruno, 3, 2}} {
		playRound(a, s.tok, startRound(a, s.tok, id, s.round), s.words)
	}
	return id
}

func TestMatchRewards(t *testing.T) {
	a := setup(t)
	a.svc.Match.Rewards.FriendMatchesPerDay = 2
	anna, bruno := mustLogin(a, "anna"), mustLogin(a, "bruno")
	nick := a.expect(200, "GET", "/v1/me", bruno, nil)["nickname"].(string)

	want := map[string]float64{"win": 60, "loss": 15, "draw": 30}
	for i := range 3 {
		before := rubies(a, anna)
		id := playMatch(a, anna, bruno, nick)
		v := a.expect(200, "GET", "/v1/matches/"+id, anna, nil)
		if v["status"] != "finished" {
			t.Fatalf("match %d non concluso: %v", i, v)
		}
		if i < 2 {
			if v["rubies"] != want[v["result"].(string)] || rubies(a, anna) != before+int(want[v["result"].(string)]) {
				t.Fatalf("match %d: premio %v per %v, saldo %d → %d", i, v["rubies"], v["result"], before, rubies(a, anna))
			}
			continue
		}
		// terzo match con lo stesso amico nello stesso giorno: oltre il tetto, niente rubini
		if v["rubies"] != nil || rubies(a, anna) != before {
			t.Fatalf("oltre il tetto giornaliero non si guadagnano rubini: %v", v)
		}
	}
}

func TestExpiredMatchNoRubies(t *testing.T) {
	a := setup(t)
	ctx := context.Background()
	anna, bruno := mustLogin(a, "anna"), mustLogin(a, "bruno")
	nick := a.expect(200, "GET", "/v1/me", bruno, nil)["nickname"]
	m := a.expect(201, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "friend", "opponent_nickname": nick})
	id := m["id"].(string)
	playRound(a, anna, startRound(a, anna, id, 1), 2)
	playRound(a, bruno, startRound(a, bruno, id, 1), 2)
	if _, err := a.pool.Exec(ctx, `UPDATE turns SET due_at = now() - interval '1 minute'`); err != nil {
		t.Fatal(err)
	}
	if n, err := a.svc.Match.ExpireDue(ctx); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	v := a.expect(200, "GET", fmt.Sprintf("/v1/matches/%s", id), anna, nil)
	if v["result"] != "win" || v["rubies"] != nil || rubies(a, anna) != 300 {
		t.Fatalf("vittoria per abbandono senza rubini: %v, saldo %d", v, rubies(a, anna))
	}
}
