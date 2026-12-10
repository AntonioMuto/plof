//go:build integration

package server

import (
	"context"
	"testing"
)

func ids(list any) []string {
	var out []string
	for _, x := range list.([]any) {
		out = append(out, x.(map[string]any)["id"].(string))
	}
	return out
}

func TestFriendsBlocksReports(t *testing.T) {
	a := setup(t)
	ctx := context.Background()
	anna, _, annaID := login(a, "anna", 201)
	bruno, _, brunoID := login(a, "bruno", 201)
	carla, _, carlaID := login(a, "carla", 201)
	a.expect(200, "PATCH", "/v1/me", bruno, map[string]any{"nickname": "Bruno"})

	// richiesta, ripetizione, accettazione incrociata
	if out := a.expect(200, "POST", "/v1/friends", anna, map[string]any{"nickname": "bruno"}); out["status"] != "pending" {
		t.Fatal(out)
	}
	a.expect(200, "POST", "/v1/friends", anna, map[string]any{"user_id": brunoID})
	bf := a.expect(200, "GET", "/v1/friends", bruno, nil)
	if in := ids(bf["incoming"]); len(in) != 1 || in[0] != annaID || len(bf["friends"].([]any)) != 0 {
		t.Fatalf("richieste di bruno: %v", bf)
	}
	if out := a.expect(200, "POST", "/v1/friends", bruno, map[string]any{"user_id": annaID}); out["status"] != "accepted" {
		t.Fatal(out)
	}
	for _, tok := range []string{anna, bruno} {
		f := a.expect(200, "GET", "/v1/friends", tok, nil)
		if len(f["friends"].([]any)) != 1 || len(f["incoming"].([]any)) != 0 || len(f["outgoing"].([]any)) != 0 {
			t.Fatalf("amici: %v", f)
		}
	}
	for body, code := range map[string]string{annaID: "SELF_NOT_ALLOWED", "00000000-0000-0000-0000-000000000000": "USER_NOT_FOUND"} {
		if _, out := a.do("POST", "/v1/friends", anna, map[string]any{"user_id": body}); out["code"] != code {
			t.Errorf("amicizia con %s: %v", body, out)
		}
	}
	if _, out := a.do("POST", "/v1/friends", anna, map[string]any{"nickname": "Pino il Pulcino"}); out["code"] != "USER_NOT_FOUND" {
		t.Errorf("amicizia con un bot: %v", out)
	}

	// rifiutare una richiesta ricevuta
	a.expect(200, "POST", "/v1/friends", carla, map[string]any{"user_id": annaID})
	a.expect(204, "DELETE", "/v1/friends/"+carlaID, anna, nil)
	if f := a.expect(200, "GET", "/v1/friends", carla, nil); len(f["outgoing"].([]any)) != 0 {
		t.Fatalf("richiesta rifiutata ancora in sospeso: %v", f)
	}

	// blocco: l'invito in sospeso viene rifiutato, l'altro sparisce
	m := a.expect(201, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "friend", "opponent": carlaID})
	a.expect(204, "POST", "/v1/blocks", anna, map[string]any{"user_id": carlaID})
	a.expect(204, "POST", "/v1/blocks", anna, map[string]any{"user_id": carlaID}) // idempotente
	if v := a.expect(200, "GET", "/v1/matches/"+m["id"].(string), anna, nil); v["status"] != "declined" {
		t.Fatalf("invito dopo il blocco: %v", v["status"])
	}
	if _, out := a.do("POST", "/v1/friends", carla, map[string]any{"user_id": annaID}); out["code"] != "USER_NOT_FOUND" {
		t.Fatalf("richiesta da bloccata: %v", out)
	}
	if _, out := a.do("POST", "/v1/matches", carla, map[string]any{"lang": "it", "mode": "friend", "opponent": annaID}); out["code"] != "OPPONENT_NOT_FOUND" {
		t.Fatalf("sfida da bloccata: %v", out)
	}
	if _, out := a.do("GET", "/v1/users/"+annaID+"/profile", carla, nil); out["code"] != "USER_NOT_FOUND" {
		t.Fatalf("profilo visto da bloccata: %v", out)
	}
	if b := a.expect(200, "GET", "/v1/blocks", anna, nil); len(b["blocked"].([]any)) != 1 {
		t.Fatalf("bloccati: %v", b)
	}
	a.expect(204, "DELETE", "/v1/blocks/"+carlaID, anna, nil)
	a.expect(200, "GET", "/v1/users/"+annaID+"/profile", carla, nil)

	// il blocco toglie anche l'amicizia
	a.expect(200, "POST", "/v1/friends", carla, map[string]any{"user_id": brunoID})
	a.expect(200, "POST", "/v1/friends", bruno, map[string]any{"user_id": carlaID})
	a.expect(204, "POST", "/v1/blocks", bruno, map[string]any{"user_id": carlaID})
	if f := a.expect(200, "GET", "/v1/friends", carla, nil); len(f["friends"].([]any)) != 0 {
		t.Fatalf("amicizia dopo il blocco: %v", f)
	}

	// segnalazioni
	if _, out := a.do("POST", "/v1/reports", anna, map[string]any{"user_id": carlaID, "reason": "antipatia"}); out["code"] != "REASON_INVALID" {
		t.Fatal(out)
	}
	if _, out := a.do("POST", "/v1/reports", anna, map[string]any{"user_id": carlaID, "reason": "cheating", "match_id": "00000000-0000-0000-0000-000000000000"}); out["code"] != "MATCH_INVALID" {
		t.Fatal(out)
	}
	a.expect(202, "POST", "/v1/reports", anna, map[string]any{"user_id": carlaID, "reason": "cheating", "match_id": m["id"], "note": "troppo veloce"})
	a.expect(202, "POST", "/v1/reports", anna, map[string]any{"user_id": carlaID, "reason": "nickname"})
	var n int
	var reason string
	if err := a.pool.QueryRow(ctx, `SELECT count(*), min(reason) FROM reports WHERE reporter_id = $1`, annaID).Scan(&n, &reason); err != nil || n != 1 || reason != "cheating: troppo veloce" {
		t.Fatalf("segnalazioni: %d %q %v", n, reason, err)
	}
}

func TestProfiles(t *testing.T) {
	a := setup(t)
	anna, _, annaID := login(a, "anna", 201)
	bruno, _, brunoID := login(a, "bruno", 201)
	carla := mustLogin(a, "carla")
	a.expect(200, "PATCH", "/v1/me", bruno, map[string]any{"nickname": "Bruno"})
	a.expect(200, "POST", "/v1/friends", anna, map[string]any{"user_id": brunoID})
	a.expect(200, "POST", "/v1/friends", bruno, map[string]any{"user_id": annaID})
	matchID := playMatch(a, anna, bruno, "Bruno")

	me := a.expect(200, "GET", "/v1/users/me/profile", anna, nil)
	total := me["stats"].(map[string]any)["total"].(map[string]any)
	if me["relation"] != "self" || total["matches"].(float64) != 1 || me["head_to_head"] != nil {
		t.Fatalf("il mio profilo: %v", me)
	}
	if me["last_30_days"].(map[string]any)["matches"].(float64) != 1 || me["vs_friends"].(map[string]any)["matches"].(float64) != 1 {
		t.Fatalf("periodi: %v %v", me["last_30_days"], me["vs_friends"])
	}
	if br := me["best_round"].(map[string]any); len(br["grid"].([]any)) != 25 || br["score"].(float64) != total["best_round_score"].(float64) {
		t.Fatalf("miglior round: %v (stats %v)", br, total["best_round_score"])
	}
	if me["showcase"].(map[string]any)["avatar"] != "avatar-01" || me["avatars"].(map[string]any)["owned"].(float64) != 8 {
		t.Fatalf("vetrina: %v %v", me["showcase"], me["avatars"])
	}
	if total["longest_word"] != nil && me["favourite_letter"] == nil {
		t.Fatalf("lettera preferita mancante: %v", me)
	}

	// visto da un amico: testa a testa con l'ultimo match
	seen := a.expect(200, "GET", "/v1/users/"+annaID+"/profile", bruno, nil)
	hh := seen["head_to_head"].(map[string]any)
	if seen["relation"] != "friend" || hh["your_wins"].(float64)+hh["their_wins"].(float64)+hh["draws"].(float64) != 1 ||
		hh["last_match"].(map[string]any)["id"] != matchID {
		t.Fatalf("profilo visto da bruno: %v", seen)
	}
	hh2 := a.expect(200, "GET", "/v1/users/"+brunoID+"/head-to-head", anna, nil)
	if hh2["your_wins"] != hh["their_wins"] || hh2["their_wins"] != hh["your_wins"] {
		t.Fatalf("testa a testa simmetrico: %v / %v", hh, hh2)
	}
	ms := a.expect(200, "GET", "/v1/users/"+annaID+"/matches?limit=5", carla, nil)["matches"].([]any)
	if len(ms) != 1 || ms[0].(map[string]any)["opponent"].(map[string]any)["id"] != brunoID {
		t.Fatalf("ultimi match: %v", ms)
	}
	a.expect(400, "GET", "/v1/users/"+annaID+"/matches?limit=500", carla, nil)
	a.expect(404, "GET", "/v1/users/nessuno/profile", carla, nil)

	// profilo privato: chi non è amico vede solo l'intestazione
	a.expect(200, "PATCH", "/v1/me", anna, map[string]any{"profile_private": true})
	p := a.expect(200, "GET", "/v1/users/"+annaID+"/profile", carla, nil)
	if p["private"] != true || p["stats"] != nil || p["nickname"] == nil {
		t.Fatalf("profilo privato visto da estranea: %v", p)
	}
	if _, out := a.do("GET", "/v1/users/"+annaID+"/matches", carla, nil); out["code"] != "PROFILE_PRIVATE" {
		t.Fatalf("match di profilo privato: %v", out)
	}
	if p := a.expect(200, "GET", "/v1/users/"+annaID+"/profile", bruno, nil); p["stats"] == nil {
		t.Fatal("un amico deve vedere il profilo privato")
	}
}
