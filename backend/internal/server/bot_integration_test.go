//go:build integration

package server

import (
	"context"
	"testing"
)

func botsOf(a *api, tok string) map[string]map[string]any {
	a.t.Helper()
	out := map[string]map[string]any{}
	for _, b := range a.expect(200, "GET", "/v1/bots?lang=it", tok, nil)["bots"].([]any) {
		m := b.(map[string]any)
		out[m["id"].(string)] = m
	}
	return out
}

// playBotMatch gioca un match intero contro il bot trovando tutte le parole possibili.
func playBotMatch(a *api, tok, botID string) map[string]any {
	a.t.Helper()
	m := a.expect(201, "POST", "/v1/matches", tok, map[string]any{"lang": "it", "mode": "bot", "bot_id": botID})
	id := m["id"].(string)
	if m["status"] != "active" || m["your_turn"] != true || m["opponent"].(map[string]any)["bot_id"] != botID {
		a.t.Fatalf("match col bot appena creato: %v", m)
	}
	for n := 1; n <= 3; n++ {
		playRound(a, tok, startRound(a, tok, id, n), 1000)
		v := a.expect(200, "GET", "/v1/matches/"+id, tok, nil)
		// il bot ha già giocato: il resoconto del round è subito disponibile
		if r := round(v, n); r["opponent_played"] != true || r["opponent_score"] == nil {
			a.t.Fatalf("round %d: il bot non ha giocato: %v", n, v)
		}
		a.expect(200, "GET", "/v1/matches/"+id+"/recap?round="+string(rune('0'+n)), tok, nil)
	}
	v := a.expect(200, "GET", "/v1/matches/"+id, tok, nil)
	if v["status"] != "finished" || v["your_turn"] != false {
		a.t.Fatalf("match col bot non chiuso: %v", v)
	}
	return v
}

func TestBotMatches(t *testing.T) {
	a := setup(t)
	ctx := context.Background()
	anna, _, annaID := login(a, "anna", 201)

	bots := botsOf(a, anna)
	if len(bots) != 6 || bots["pino"]["unlocked"] != true || bots["nonna-rina"]["unlocked"] != false || bots["professore"]["level"] != 6.0 {
		t.Fatalf("galleria: %v", bots)
	}
	if out := a.expect(403, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "bot", "bot_id": "nonna-rina"}); out["code"] != "BOT_LOCKED" {
		t.Fatal(out)
	}
	if out := a.expect(404, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "bot", "bot_id": "pip"}); out["code"] != "BOT_NOT_FOUND" {
		t.Fatal(out)
	}
	// i bot non si sfidano come amici
	a.expect(404, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "friend", "opponent_nickname": "Pino il Pulcino"})

	// gioca contro Pino finché non vince (trovando tutte le parole vince quasi sempre)
	a.svc.Match.Rewards.BotWinsPerDay = 1
	wins := 0
	for i := 0; i < 5 && wins < 2; i++ {
		before := rubies(a, anna)
		v := playBotMatch(a, anna, "pino")
		got := rubies(a, anna) - before
		want := 0
		if v["result"] == "win" {
			wins++
			if wins == 1 {
				want = 10 // la seconda vittoria supera il tetto giornaliero
			}
		}
		if got != want {
			t.Fatalf("partita %d (%v): rubini %d, attesi %d", i, v["result"], got, want)
		}
	}
	if wins == 0 {
		t.Fatal("nessuna vittoria contro Pino in 5 partite")
	}
	bots = botsOf(a, anna)
	if bots["nonna-rina"]["unlocked"] != true || bots["dottor-quark"]["unlocked"] != false || bots["pino"]["wins"].(float64) != float64(wins) {
		t.Fatalf("sblocco dopo la vittoria: %v", bots)
	}
	a.expect(201, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "bot", "bot_id": "nonna-rina"})

	// fuori da statistiche e testa a testa
	var stats, h2h int
	if err := a.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM user_stats WHERE user_id = $1),
		(SELECT count(*) FROM head_to_head)`, annaID).Scan(&stats, &h2h); err != nil {
		t.Fatal(err)
	}
	if stats != 0 || h2h != 0 {
		t.Fatalf("i match col bot non vanno nelle statistiche: %d %d", stats, h2h)
	}
}
