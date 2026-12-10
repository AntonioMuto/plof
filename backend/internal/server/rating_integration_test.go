//go:build integration

package server

import (
	"context"
	"testing"
)

func setRating(a *api, userID string, r, rd float64) {
	a.t.Helper()
	if _, err := a.pool.Exec(context.Background(), `INSERT INTO ratings (user_id, lang, rating, rating_dev) VALUES ($1, 'it', $2, $3)
		ON CONFLICT (user_id, lang) DO UPDATE SET rating = $2, rating_dev = $3, updated_at = now()`, userID, r, rd); err != nil {
		a.t.Fatal(err)
	}
}

func ratingOf(a *api, userID string) (r, rd float64, ok bool) {
	a.t.Helper()
	err := a.pool.QueryRow(context.Background(), `SELECT rating, rating_dev FROM ratings WHERE user_id = $1 AND lang = 'it'`, userID).Scan(&r, &rd)
	return r, rd, err == nil
}

// openRandom crea un match casuale e gioca il round 1, così altri possono entrarci.
func openRandom(a *api, tok, mode string, stake int) string {
	a.t.Helper()
	m := a.expect(201, "POST", "/v1/matches", tok, map[string]any{"lang": "it", "mode": mode, "stake": stake})
	if m["opponent"] != nil {
		a.t.Fatalf("doveva aprire un match nuovo: %v", m)
	}
	id := m["id"].(string)
	playRound(a, tok, startRound(a, tok, id, 1), 2)
	return id
}

func TestRatingAndMatchmaking(t *testing.T) {
	a := setup(t)
	ctx := context.Background()
	user := func(name string, r, rd float64) (string, string) {
		tok, _, id := login(a, name, 201)
		setRating(a, id, r, rd)
		return tok, id
	}
	anna, annaID := user("anna", 1500, 80)
	bruno, brunoID := user("bruno", 1900, 80)
	carla, carlaID := user("carla", 1520, 300)
	eva, evaID := user("eva", 1500, 80)

	brunoMatch := openRandom(a, bruno, "random", 0)
	annaMatch := openRandom(a, anna, "random", 0) // 400 punti da bruno: troppi, apre il suo
	// carla sceglie il rating più vicino, non il match più vecchio
	if m := a.expect(201, "POST", "/v1/matches", carla, map[string]any{"lang": "it", "mode": "random"}); m["id"] != annaMatch {
		t.Fatalf("carla doveva entrare nel match di anna: %v", m["id"])
	}
	// la finestra si allarga con l'attesa: dopo 3 ore bastano 150 + 3×100 punti
	if _, err := a.pool.Exec(ctx, `UPDATE matches SET created_at = created_at - interval '3 hours' WHERE id = $1`, brunoMatch); err != nil {
		t.Fatal(err)
	}
	if m := a.expect(201, "POST", "/v1/matches", eva, map[string]any{"lang": "it", "mode": "random"}); m["id"] != brunoMatch {
		t.Fatalf("eva doveva entrare nel match di bruno dopo l'attesa: %v", m["id"])
	}

	// fine match: il vincitore sale, il perdente scende, l'incertezza cala
	for _, s := range []struct {
		tok   string
		round int
		words int
	}{{carla, 1, 1}, {carla, 2, 1}, {anna, 2, 6}, {anna, 3, 6}, {carla, 3, 1}} {
		playRound(a, s.tok, startRound(a, s.tok, annaMatch, s.round), s.words)
	}
	v := a.expect(200, "GET", "/v1/matches/"+annaMatch, anna, nil)
	ra, rda, _ := ratingOf(a, annaID)
	rc, rdc, _ := ratingOf(a, carlaID)
	switch v["result"] {
	case "win":
		if ra <= 1500 || rc >= 1520 {
			t.Fatalf("anna ha vinto: anna %.1f, carla %.1f", ra, rc)
		}
	case "loss":
		if ra >= 1500 || rc <= 1520 {
			t.Fatalf("anna ha perso: anna %.1f, carla %.1f", ra, rc)
		}
	}
	if rda >= 80 || rdc >= 300 {
		t.Fatalf("l'incertezza deve calare: %.1f %.1f", rda, rdc)
	}
	// carla, con il rating incerto, si sposta molto più di anna
	if d1, d2 := abs(ra-1500), abs(rc-1520); v["result"] != "draw" && d2 <= d1 {
		t.Fatalf("variazioni: anna %.1f, carla %.1f", d1, d2)
	}

	// i match tra amici non contano
	gino, _, ginoID := login(a, "gino", 201)
	a.expect(200, "PATCH", "/v1/me", gino, map[string]any{"nickname": "Gino"})
	playMatch(a, anna, gino, "Gino")
	if _, _, ok := ratingOf(a, ginoID); ok {
		t.Fatal("un match tra amici ha creato un rating")
	}

	// profilo: rating e fascia per lingua
	p := a.expect(200, "GET", "/v1/users/"+brunoID+"/profile", anna, nil)
	if r := p["ratings"].(map[string]any)["it"].(map[string]any); r["tier"] != "diamond" || r["rating"].(float64) != 1900 || r["provisional"] != false {
		t.Fatalf("rating nel profilo: %v", p["ratings"])
	}

	// classifica: nella generale solo i rating non provvisori
	setRating(a, carlaID, 1520, 300)
	lb := a.expect(200, "GET", "/v1/leaderboards/rating?lang=it", carla, nil)
	rows := lb["rows"].([]any)
	if len(rows) != 3 || rows[0].(map[string]any)["user_id"] != brunoID || lb["me"] != nil {
		t.Fatalf("classifica generale: %v", lb)
	}
	lbe := a.expect(200, "GET", "/v1/leaderboards/rating?lang=it", eva, nil)
	if me := lbe["me"].(map[string]any); me["user_id"] != evaID || me["rank"].(float64) < 2 {
		t.Fatalf("la mia riga: %v", lbe["me"])
	}
	a.expect(200, "POST", "/v1/friends", carla, map[string]any{"user_id": annaID})
	a.expect(200, "POST", "/v1/friends", anna, map[string]any{"user_id": carlaID})
	lbf := a.expect(200, "GET", "/v1/leaderboards/rating?lang=it&scope=friends", carla, nil)
	if len(lbf["rows"].([]any)) != 2 || lbf["me"].(map[string]any)["provisional"] != true {
		t.Fatalf("classifica tra amici: %v", lbf)
	}
	a.expect(400, "GET", "/v1/leaderboards/rating?lang=fr", carla, nil)
}

func TestRubiesSameTier(t *testing.T) {
	a := setup(t)
	r := &a.svc.Match.Rubies
	r.MinAccountAge, r.MinRounds = 0, 0
	gold := rubiesPlayer(a, "oro")
	bronze := rubiesPlayer(a, "bronzo")
	silver := rubiesPlayer(a, "argento")
	id := func(tok string) string { return a.expect(200, "GET", "/v1/me", tok, nil)["id"].(string) }
	setRating(a, id(gold), 1700, 80)
	setRating(a, id(bronze), 1440, 80)
	setRating(a, id(silver), 1460, 80)

	goldMatch := openRandom(a, gold, "rubies", 50)
	// anche dopo giorni di attesa la Sfida a rubini resta nella fascia
	if _, err := a.pool.Exec(context.Background(), `UPDATE matches SET created_at = created_at - interval '30 hours' WHERE id = $1`, goldMatch); err != nil {
		t.Fatal(err)
	}
	bronzeMatch := openRandom(a, bronze, "rubies", 50)
	// 20 punti di differenza ma fasce diverse (bronzo / argento): niente abbinamento
	if m := a.expect(201, "POST", "/v1/matches", silver, map[string]any{"lang": "it", "mode": "rubies", "stake": 50}); m["id"] == bronzeMatch || m["id"] == goldMatch {
		t.Fatalf("abbinamento tra fasce diverse: %v", m["id"])
	}
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
