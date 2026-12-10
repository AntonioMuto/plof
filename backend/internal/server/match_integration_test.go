//go:build integration

package server

import (
	"context"
	"fmt"
	"testing"

	"github.com/AntonioMuto/plof/backend/internal/game"
)

// playRound gioca un round via HTTP a partire dalla vista restituita da start: posa le 25
// tessere, invia fino a maxWords parole presenti nella griglia e chiude. Restituisce i punti.
func playRound(a *api, tok string, v map[string]any, maxWords int) int {
	a.t.Helper()
	id := v["id"].(string)
	for i := len(v["placements"].([]any)); i < game.Cells; i++ {
		grid := v["grid"].([]any)
		col := i % game.Size
		for grid[col] != "" {
			col = (col + 1) % game.Size
		}
		v = a.expect(200, "POST", "/v1/plays/"+id+"/place", tok, map[string]any{"index": i, "column": col})
	}
	var tiles []game.Tile
	for _, x := range v["grid"].([]any) {
		tiles = append(tiles, game.Tile(x.(string)))
	}
	g, _ := game.GridFromTiles(tiles)
	sol := game.Solve(g, game.ItalianConfig(), testDict)
	var words []map[string]any
	for _, s := range sol[:min(maxWords, len(sol))] {
		words = append(words, map[string]any{"word": s.Word, "path": s.Path, "t_ms": 1000})
	}
	if len(words) > 0 {
		a.expect(200, "POST", "/v1/plays/"+id+"/words", tok, map[string]any{"words": words})
	}
	fin := a.expect(200, "POST", "/v1/plays/"+id+"/finish", tok, nil)
	return int(fin["score"].(float64))
}

func startRound(a *api, tok, matchID string, n int) map[string]any {
	a.t.Helper()
	return a.expect(200, "POST", fmt.Sprintf("/v1/matches/%s/rounds/%d/start", matchID, n), tok, nil)
}

func round(v map[string]any, n int) map[string]any {
	return v["rounds"].([]any)[n-1].(map[string]any)
}

func TestFriendMatchAPI(t *testing.T) {
	a := setup(t)
	anna, _, annaID := login(a, "anna", 201)
	bruno, _, brunoID := login(a, "bruno", 201)
	a.expect(200, "PATCH", "/v1/me", bruno, map[string]any{"nickname": "Bruno"})

	if out := a.expect(404, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "friend", "opponent_nickname": "nessuno"}); out["code"] != "OPPONENT_NOT_FOUND" {
		t.Fatal(out)
	}
	a.expect(400, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "friend", "opponent": annaID})
	a.expect(400, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "rubies"})

	m := a.expect(201, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "friend", "opponent_nickname": "bruno"})
	id := m["id"].(string)
	if m["status"] != "pending" || m["your_turn"] != true || m["next_round"] != 1.0 || m["opponent"].(map[string]any)["id"] != brunoID {
		t.Fatalf("match appena creato: %v", m)
	}

	bv := a.expect(200, "GET", "/v1/matches/"+id, bruno, nil)
	if bv["invited"] != true || bv["your_turn"] == true {
		t.Fatalf("vista di bruno prima del round 1 di anna: %v", bv)
	}
	if out := a.expect(409, "POST", "/v1/matches/"+id+"/rounds/1/start", bruno, nil); out["code"] != "NOT_YOUR_TURN" {
		t.Fatal(out)
	}
	if out := a.expect(409, "POST", "/v1/matches/"+id+"/rounds/2/start", anna, nil); out["code"] != "NOT_YOUR_TURN" {
		t.Fatal(out)
	}
	_, other := a.do("GET", "/v1/matches/"+id, mustLogin(a, "intruso"), nil)
	if other["code"] != "MATCH_NOT_FOUND" {
		t.Fatalf("un estraneo vede il match: %v", other)
	}

	scores := map[string][3]int{}
	playN := func(tok, who string, n, words int) {
		v := startRound(a, tok, id, n)
		s := scores[who]
		s[n-1] = playRound(a, tok, v, words)
		scores[who] = s
	}

	// round 1 di anna; riprendere un round avviato non lo ricomincia
	v1 := startRound(a, anna, id, 1)
	v1b := startRound(a, anna, id, 1)
	if v1["id"] != v1b["id"] {
		t.Fatal("riavviare un round in corso deve riprenderlo")
	}
	s := scores["anna"]
	s[0] = playRound(a, anna, v1, 6)
	scores["anna"] = s
	if out := a.expect(409, "POST", "/v1/matches/"+id+"/rounds/1/start", anna, nil); out["code"] != "ROUND_ALREADY_PLAYED" {
		t.Fatal(out)
	}

	// bruno non vede ancora i punti di anna nel round 1
	bv = a.expect(200, "GET", "/v1/matches/"+id, bruno, nil)
	r1 := round(bv, 1)
	if bv["your_turn"] != true || bv["next_round"] != 1.0 || r1["opponent_played"] != true || r1["opponent_score"] != nil {
		t.Fatalf("bruno non deve vedere il punteggio di anna: %v", bv)
	}
	if bv["due_at"] == nil {
		t.Fatal("manca la scadenza del turno")
	}
	if out := a.expect(409, "GET", "/v1/matches/"+id+"/recap?round=1", anna, nil); out["code"] != "RECAP_UNAVAILABLE" {
		t.Fatal(out)
	}

	playN(bruno, "bruno", 1, 2) // vale come accettazione
	playN(bruno, "bruno", 2, 3)
	if v := a.expect(200, "GET", "/v1/matches/"+id, anna, nil); v["status"] != "active" || v["next_round"] != 2.0 || round(v, 2)["opponent_score"] != nil {
		t.Fatalf("vista di anna dopo i round di bruno: %v", v)
	}

	rc := a.expect(200, "GET", "/v1/matches/"+id+"/recap?round=1", anna, nil)
	you, opp := rc["you"].(map[string]any), rc["opponent"].(map[string]any)
	if int(you["score"].(float64)) != scores["anna"][0] || int(opp["score"].(float64)) != scores["bruno"][0] ||
		len(you["grid"].([]any)) != game.Cells || opp["player"].(map[string]any)["nickname"] != "Bruno" {
		t.Fatalf("resoconto del round 1: %v", rc)
	}
	// parole possibili e sfuggite: l'elenco c'è sempre (anche vuoto, se le ha trovate tutte)
	if missed, ok := you["missed"].([]any); !ok || you["possible_words"].(float64) < float64(len(you["words"].([]any))+len(missed)) {
		t.Fatalf("resoconto senza parole possibili o sfuggite: %v", you)
	}
	nCommon, nYou := len(rc["common"].([]any)), len(rc["only_you"].([]any))
	if nCommon+nYou != len(you["words"].([]any)) {
		t.Fatalf("parole in comune + solo mie != parole mie: %v", rc)
	}

	playN(anna, "anna", 2, 1)
	playN(anna, "anna", 3, 4)
	playN(bruno, "bruno", 3, 5)

	var rs []game.RoundScore
	for n := range 3 {
		rs = append(rs, game.RoundScore{A: scores["anna"][n], B: scores["bruno"][n]})
	}
	want := game.DecideMatch(rs)
	av := a.expect(200, "GET", "/v1/matches/"+id, anna, nil)
	wantResult := map[game.Outcome]string{game.WinA: "win", game.WinB: "loss", game.Draw: "draw"}[want.Outcome]
	if av["status"] != "finished" || av["result"] != wantResult || av["your_turn"] == true ||
		int(av["rounds_won"].(float64)) != want.RoundsA || int(av["rounds_lost"].(float64)) != want.RoundsB {
		t.Fatalf("match concluso: %v (atteso %+v)", av, want)
	}
	if out := a.expect(409, "POST", "/v1/matches/"+id+"/rounds/3/start", anna, nil); out["code"] != "MATCH_CLOSED" {
		t.Fatal(out)
	}
	if list := a.expect(200, "GET", "/v1/matches?status=finished", bruno, nil)["matches"].([]any); len(list) != 1 {
		t.Fatalf("lista dei conclusi: %v", list)
	}

	// statistiche e testa a testa salvate con la chiusura
	var matches, wins, rounds, points int
	if err := a.pool.QueryRow(context.Background(), `SELECT matches, wins, rounds_total, points_total FROM user_stats
		WHERE user_id = $1 AND lang = 'it'`, annaID).Scan(&matches, &wins, &rounds, &points); err != nil {
		t.Fatal(err)
	}
	if matches != 1 || rounds != 3 || points != want.PointsA || (wins == 1) != (want.Outcome == game.WinA) {
		t.Fatalf("statistiche di anna: %d match, %d vinti, %d round, %d punti", matches, wins, rounds, points)
	}
	var h2h int
	if err := a.pool.QueryRow(context.Background(), `SELECT wins_a + wins_b + draws FROM head_to_head`).Scan(&h2h); err != nil || h2h != 1 {
		t.Fatalf("testa a testa: %d %v", h2h, err)
	}
}

func mustLogin(a *api, name string) string {
	tok, _, _ := login(a, name, 201)
	return tok
}

func TestRandomMatchAPI(t *testing.T) {
	a := setup(t)
	carla, dario, erika := mustLogin(a, "carla"), mustLogin(a, "dario"), mustLogin(a, "erika")

	mc := a.expect(201, "POST", "/v1/matches", carla, map[string]any{"lang": "it", "mode": "random"})
	if mc["opponent"] != nil || mc["your_turn"] != true {
		t.Fatalf("match casuale appena creato: %v", mc)
	}
	// carla non ha ancora giocato il round 1: dario non entra nel suo match
	md := a.expect(201, "POST", "/v1/matches", dario, map[string]any{"lang": "it", "mode": "random"})
	if md["id"] == mc["id"] || md["opponent"] != nil {
		t.Fatalf("dario non doveva entrare nel match di carla: %v", md)
	}
	playRound(a, carla, startRound(a, carla, mc["id"].(string), 1), 3)
	if v := a.expect(200, "GET", "/v1/matches/"+mc["id"].(string), carla, nil); v["your_turn"] == true || v["due_at"] != nil {
		t.Fatalf("in attesa di avversario: nessun turno né scadenza: %v", v)
	}

	me := a.expect(201, "POST", "/v1/matches", erika, map[string]any{"lang": "it", "mode": "random"})
	if me["id"] != mc["id"] || me["status"] != "active" || me["your_turn"] != true || me["next_round"] != 1.0 {
		t.Fatalf("erika doveva entrare nel match di carla: %v", me)
	}
	if v := a.expect(200, "GET", "/v1/matches/"+mc["id"].(string), carla, nil); v["opponent"] == nil {
		t.Fatalf("carla deve vedere l'avversario: %v", v)
	}
}

func TestMatchLimits(t *testing.T) {
	a := setup(t)
	f := mustLogin(a, "franco")
	a.svc.Match.MaxActive = 2
	for range 2 {
		a.expect(201, "POST", "/v1/matches", f, map[string]any{"lang": "it", "mode": "random"})
	}
	if out := a.expect(409, "POST", "/v1/matches", f, map[string]any{"lang": "it", "mode": "random"}); out["code"] != "TOO_MANY_MATCHES" {
		t.Fatal(out)
	}
}

func TestMatchExpiryAndAbandon(t *testing.T) {
	a := setup(t)
	ctx := context.Background()
	anna, bruno := mustLogin(a, "anna"), mustLogin(a, "bruno")
	brunoNick := a.expect(200, "GET", "/v1/me", bruno, nil)["nickname"]

	// 1) anna gioca il round 1, bruno non risponde entro 48 h e perde
	m1 := a.expect(201, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "friend", "opponent_nickname": brunoNick})
	playRound(a, anna, startRound(a, anna, m1["id"].(string), 1), 2)
	playRound(a, bruno, startRound(a, bruno, m1["id"].(string), 1), 2)
	// tocca ancora a bruno (round 2): la sua scadenza passa
	if _, err := a.pool.Exec(ctx, `UPDATE turns SET due_at = now() - interval '1 minute' WHERE match_id = $1`, m1["id"]); err != nil {
		t.Fatal(err)
	}

	// 2) invito mai accettato: scade senza vincitore
	m2 := a.expect(201, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "friend", "opponent_nickname": brunoNick})
	playRound(a, anna, startRound(a, anna, m2["id"].(string), 1), 2)
	if _, err := a.pool.Exec(ctx, `UPDATE turns SET due_at = now() - interval '1 minute' WHERE match_id = $1`, m2["id"]); err != nil {
		t.Fatal(err)
	}

	n, err := a.svc.Match.ExpireDue(ctx)
	if err != nil || n != 1 {
		t.Fatalf("ExpireDue = %d, %v; atteso 1 match con vincitore", n, err)
	}
	if v := a.expect(200, "GET", "/v1/matches/"+m1["id"].(string), anna, nil); v["status"] != "expired" || v["result"] != "win" {
		t.Fatalf("anna deve vincere per abbandono: %v", v)
	}
	if v := a.expect(200, "GET", "/v1/matches/"+m1["id"].(string), bruno, nil); v["result"] != "loss" {
		t.Fatalf("bruno deve perdere per abbandono: %v", v)
	}
	if v := a.expect(200, "GET", "/v1/matches/"+m2["id"].(string), anna, nil); v["status"] != "expired" || v["result"] != "draw" {
		t.Fatalf("invito scaduto: %v", v)
	}

	// 3) round avviato e abbandonato con lo stato perso: il worker lo chiude a 0 punti
	m3 := a.expect(201, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "random"})
	startRound(a, anna, m3["id"].(string), 1)
	a.mr.FlushAll()
	if _, err := a.pool.Exec(ctx, `UPDATE round_plays SET started_at = now() - interval '1 hour' WHERE status <> 'done'`); err != nil {
		t.Fatal(err)
	}
	if n, err := a.svc.Match.SettleStalePlays(ctx); err != nil || n != 1 {
		t.Fatalf("SettleStalePlays = %d, %v", n, err)
	}
	v := a.expect(200, "GET", "/v1/matches/"+m3["id"].(string), anna, nil)
	if r := round(v, 1); r["you_played"] != true || r["your_score"] != 0.0 {
		t.Fatalf("round abbandonato: %v", v)
	}
}
