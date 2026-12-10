//go:build integration

package server

import (
	"context"
	"testing"
)

func walletOf(a *api, tok string) (rubies, locked int) {
	a.t.Helper()
	w := a.expect(200, "GET", "/v1/me/wallet", tok, nil)
	return int(w["rubies"].(float64)) - progressRubies(a, tok), int(w["locked"].(float64))
}

// rubiesPlayer crea un giocatore che rispetta i requisiti (le regole di anzianità sono allentate nei test).
func rubiesPlayer(a *api, name string) string {
	tok := mustLogin(a, name)
	a.expect(200, "PATCH", "/v1/me", tok, map[string]any{"birth_year": 1990})
	return tok
}

func TestRubiesChallenge(t *testing.T) {
	a := setup(t)
	ctx := context.Background()
	r := &a.svc.Match.Rubies
	r.MinAccountAge, r.MinRounds = 0, 0

	// requisiti
	nuovo := mustLogin(a, "nuovo")
	if out := a.expect(403, "POST", "/v1/matches", nuovo, map[string]any{"lang": "it", "mode": "rubies", "stake": 50}); out["code"] != "RUBIES_NOT_ELIGIBLE" {
		t.Fatalf("senza età dichiarata: %v", out)
	}
	minore := mustLogin(a, "minore")
	a.expect(200, "PATCH", "/v1/me", minore, map[string]any{"birth_year": 2015})
	a.expect(403, "POST", "/v1/matches", minore, map[string]any{"lang": "it", "mode": "rubies", "stake": 50})
	r.MinRounds = 20
	anna := rubiesPlayer(a, "anna")
	a.expect(403, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "rubies", "stake": 50})
	r.MinRounds = 0

	if out := a.expect(400, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "rubies", "stake": 70}); out["code"] != "STAKE_INVALID" {
		t.Fatal(out)
	}
	if out := a.expect(409, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "rubies", "stake": 500}); out["code"] != "RUBIES_INSUFFICIENT" {
		t.Fatal(out)
	}
	bruno := rubiesPlayer(a, "bruno")
	brunoNick := a.expect(200, "GET", "/v1/me", bruno, nil)["nickname"]
	a.expect(400, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "rubies", "stake": 50, "opponent_nickname": brunoNick})

	// match completo: poste bloccate, il vincitore prende 200 - 10%
	m := a.expect(201, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "rubies", "stake": 100})
	id := m["id"].(string)
	if c, l := walletOf(a, anna); c != 200 || l != 100 || m["stake"] != 100.0 {
		t.Fatalf("posta di anna non bloccata: %d disponibili, %d bloccati", c, l)
	}
	// una Sfida da 50 non si abbina a una da 100
	playRound(a, anna, startRound(a, anna, id, 1), 3)
	other := a.expect(201, "POST", "/v1/matches", bruno, map[string]any{"lang": "it", "mode": "rubies", "stake": 50})
	if other["id"] == id {
		t.Fatal("abbinate poste diverse")
	}
	mb := a.expect(201, "POST", "/v1/matches", bruno, map[string]any{"lang": "it", "mode": "rubies", "stake": 100})
	if mb["id"] != id {
		t.Fatalf("bruno doveva entrare nella Sfida di anna: %v", mb)
	}
	if c, l := walletOf(a, bruno); c != 150 || l != 150 {
		t.Fatalf("poste di bruno: %d disponibili, %d bloccati", c, l)
	}
	for _, s := range []struct {
		tok   string
		round int
		words int
	}{{bruno, 1, 2}, {bruno, 2, 4}, {anna, 2, 1}, {anna, 3, 5}, {bruno, 3, 2}} {
		playRound(a, s.tok, startRound(a, s.tok, id, s.round), s.words)
	}
	av := a.expect(200, "GET", "/v1/matches/"+id, anna, nil)
	ac, al := walletOf(a, anna)
	bc, bl := walletOf(a, bruno)
	switch av["result"] {
	case "win":
		if ac != 200+180 || bc != 150 || av["rubies"] != 80.0 {
			t.Fatalf("vittoria di anna: anna %d, bruno %d, %v", ac, bc, av["rubies"])
		}
	case "loss":
		if ac != 200 || bc != 150+180 || av["rubies"] != -100.0 {
			t.Fatalf("vittoria di bruno: anna %d, bruno %d, %v", ac, bc, av["rubies"])
		}
	case "draw":
		if ac != 300 || bc != 250 {
			t.Fatalf("pareggio: anna %d, bruno %d", ac, bc)
		}
	}
	if al != 0 || bl != 50 { // a bruno resta bloccata la Sfida da 50 in attesa
		t.Fatalf("poste ancora bloccate: anna %d, bruno %d", al, bl)
	}

	// niente seconda Sfida tra gli stessi due entro 24 ore
	m2 := a.expect(201, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "rubies", "stake": 50})
	playRound(a, anna, startRound(a, anna, m2["id"].(string), 1), 2)
	if j := a.expect(201, "POST", "/v1/matches", bruno, map[string]any{"lang": "it", "mode": "rubies", "stake": 50}); j["id"] == m2["id"] {
		t.Fatal("anna e bruno riabbinati entro 24 ore")
	}
	// la Sfida appena chiusa ha spostato il rating di anna (forse in un'altra fascia):
	// qui si verifica solo la regola delle 24 ore, quindi si riparte tutti da 1500
	if _, err := a.pool.Exec(ctx, `DELETE FROM ratings`); err != nil {
		t.Fatal(err)
	}
	carla := rubiesPlayer(a, "carla")
	if j := a.expect(201, "POST", "/v1/matches", carla, map[string]any{"lang": "it", "mode": "rubies", "stake": 50}); j["id"] != m2["id"] {
		t.Fatalf("carla doveva entrare nella Sfida di anna: %v", j)
	}

	// gli amici non si abbinano mai
	dario, erika := rubiesPlayer(a, "dario"), rubiesPlayer(a, "erika")
	m3 := a.expect(201, "POST", "/v1/matches", dario, map[string]any{"lang": "it", "mode": "rubies", "stake": 250})
	playRound(a, dario, startRound(a, dario, m3["id"].(string), 1), 2)
	darioID := a.expect(200, "GET", "/v1/me", dario, nil)["id"]
	erikaID := a.expect(200, "GET", "/v1/me", erika, nil)["id"]
	if _, err := a.pool.Exec(ctx, `INSERT INTO friends (user_id, friend_id, status) VALUES ($1, $2, 'accepted')`, darioID, erikaID); err != nil {
		t.Fatal(err)
	}
	if j := a.expect(201, "POST", "/v1/matches", erika, map[string]any{"lang": "it", "mode": "rubies", "stake": 250}); j["id"] == m3["id"] {
		t.Fatal("due amici abbinati in una Sfida a rubini")
	}
}

func TestRubiesRefunds(t *testing.T) {
	a := setup(t)
	ctx := context.Background()
	a.svc.Match.Rubies.MinAccountAge, a.svc.Match.Rubies.MinRounds = 0, 0
	anna, bruno := rubiesPlayer(a, "anna"), rubiesPlayer(a, "bruno")

	// Sfida rimasta senza avversario oltre 48 ore: annullata, posta restituita
	m := a.expect(201, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "rubies", "stake": 250})
	playRound(a, anna, startRound(a, anna, m["id"].(string), 1), 2)
	if _, err := a.pool.Exec(ctx, `UPDATE matches SET created_at = now() - interval '3 days' WHERE id = $1`, m["id"]); err != nil {
		t.Fatal(err)
	}
	if n, err := a.svc.Match.ExpireDue(ctx); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if v := a.expect(200, "GET", "/v1/matches/"+m["id"].(string), anna, nil); v["status"] != "void" {
		t.Fatalf("Sfida senza avversario: %v", v)
	}
	if c, l := walletOf(a, anna); c != 300 || l != 0 {
		t.Fatalf("posta non restituita: %d disponibili, %d bloccati", c, l)
	}

	// abbandono: chi non gioca entro 48 ore perde la posta
	m2 := a.expect(201, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "rubies", "stake": 100})
	playRound(a, anna, startRound(a, anna, m2["id"].(string), 1), 2)
	a.expect(201, "POST", "/v1/matches", bruno, map[string]any{"lang": "it", "mode": "rubies", "stake": 100})
	if _, err := a.pool.Exec(ctx, `UPDATE turns SET due_at = now() - interval '1 minute'`); err != nil {
		t.Fatal(err)
	}
	if n, err := a.svc.Match.ExpireDue(ctx); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if c, l := walletOf(a, anna); c != 380 || l != 0 {
		t.Fatalf("anna vince per abbandono: %d disponibili, %d bloccati", c, l)
	}
	if c, l := walletOf(a, bruno); c != 200 || l != 0 {
		t.Fatalf("bruno perde la posta: %d disponibili, %d bloccati", c, l)
	}
	var total int
	_ = a.pool.QueryRow(ctx, `SELECT (SELECT sum(coins + locked) FROM wallets) -
		(SELECT coalesce(sum(amount), 0) FROM wallet_tx WHERE reason IN ('level_up', 'achievement'))`).Scan(&total)
	if total != 300+300-20 {
		t.Fatalf("rubini totali %d: la commissione del 10%% deve uscire dal sistema", total)
	}
}

func TestCancelSearch(t *testing.T) {
	a := setup(t)
	a.svc.Match.Rubies.MinAccountAge, a.svc.Match.Rubies.MinRounds = 0, 0
	anna, bruno, carla := rubiesPlayer(a, "anna"), rubiesPlayer(a, "bruno"), rubiesPlayer(a, "carla")

	// ricerca a rubini annullata dopo aver giocato il round 1: posta restituita
	m := a.expect(201, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "rubies", "stake": 250})
	id := m["id"].(string)
	playRound(a, anna, startRound(a, anna, id, 1), 2)
	if _, l := walletOf(a, anna); l != 250 {
		t.Fatalf("posta non bloccata: %d", l)
	}
	if out := a.expect(404, "POST", "/v1/matches/"+id+"/cancel", bruno, nil); out["code"] != "MATCH_NOT_FOUND" {
		t.Fatal(out)
	}
	a.expect(204, "POST", "/v1/matches/"+id+"/cancel", anna, nil)
	if v := a.expect(200, "GET", "/v1/matches/"+id, anna, nil); v["status"] != "void" || v["your_turn"] == true {
		t.Fatalf("ricerca annullata: %v", v)
	}
	if c, l := walletOf(a, anna); c != 300 || l != 0 {
		t.Fatalf("posta non restituita: %d disponibili, %d bloccati", c, l)
	}
	a.expect(409, "POST", "/v1/matches/"+id+"/cancel", anna, nil)
	// nessuno entra più nel match annullato
	if mb := a.expect(201, "POST", "/v1/matches", bruno, map[string]any{"lang": "it", "mode": "rubies", "stake": 250}); mb["id"] == id {
		t.Fatal("bruno è entrato in un match annullato")
	}

	// invito a un amico non ancora accettato: si annulla; dopo l'accettazione no
	carlaNick := a.expect(200, "GET", "/v1/me", carla, nil)["nickname"]
	inv := a.expect(201, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "friend", "opponent_nickname": carlaNick})
	a.expect(204, "POST", "/v1/matches/"+inv["id"].(string)+"/cancel", anna, nil)
	inv2 := a.expect(201, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "friend", "opponent_nickname": carlaNick})
	a.expect(200, "POST", "/v1/matches/"+inv2["id"].(string)+"/accept", carla, nil)
	if out := a.expect(409, "POST", "/v1/matches/"+inv2["id"].(string)+"/cancel", anna, nil); out["code"] != "NOT_CANCELLABLE" {
		t.Fatal(out)
	}
}
