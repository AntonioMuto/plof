//go:build integration

package server

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/AntonioMuto/plof/backend/internal/progress"
)

// inTx esegue f in una transazione, come fanno gli eventi di gioco.
func inTx(a *api, f func(tx pgx.Tx) error) {
	a.t.Helper()
	if err := pgx.BeginFunc(context.Background(), a.pool, f); err != nil {
		a.t.Fatal(err)
	}
}

func unlocked(a *api, tok string) map[string]bool {
	a.t.Helper()
	out := map[string]bool{}
	for _, x := range a.expect(200, "GET", "/v1/me/progress", tok, nil)["achievements"].([]any) {
		ach := x.(map[string]any)
		if ach["unlocked_at"] != nil {
			out[ach["id"].(string)] = true
		}
	}
	return out
}

func TestProgress(t *testing.T) {
	a := setup(t)
	ctx := context.Background()
	anna, _, annaID := login(a, "anna", 201)
	bruno, _, brunoID := login(a, "bruno", 201)
	nick := a.expect(200, "GET", "/v1/me", bruno, nil)["nickname"].(string)

	p := a.expect(200, "GET", "/v1/me/progress", anna, nil)
	if p["level"] != 1.0 || p["xp"] != 0.0 || p["next_xp"] != 100.0 || len(p["achievements"].([]any)) != 11 || len(unlocked(a, anna)) != 0 {
		t.Fatalf("progressi iniziali: %v", p)
	}

	// un match tra amici: esperienza per round e risultato; chi vince sblocca la prima vittoria
	id := playMatch(a, anna, bruno, nick)
	v := a.expect(200, "GET", "/v1/matches/"+id, anna, nil)
	winTok, loseTok := anna, bruno
	if v["result"] == "loss" {
		winTok, loseTok = bruno, anna
	}
	for _, tok := range []string{anna, bruno} {
		xp := a.expect(200, "GET", "/v1/me/progress", tok, nil)["xp"].(float64)
		// tre round da 10-30 XP più 15-40 per il risultato
		if xp < 3*10+15 || xp > 3*30+40 {
			t.Fatalf("esperienza dopo un match: %v", xp)
		}
	}
	if v["result"] != "draw" {
		if !unlocked(a, winTok)["first-win"] || unlocked(a, loseTok)["first-win"] {
			t.Fatal("prima vittoria non sbloccata o sbloccata a chi ha perso")
		}
		prof := a.expect(200, "GET", "/v1/users/me/profile", winTok, nil)
		if ach := prof["achievements"].([]any); len(ach) == 0 || ach[0] != "first-win" {
			t.Fatalf("obiettivi nel profilo: %v", prof["achievements"])
		}
	}

	// salita di livello: 100 rubini per livello, oggetto al quinto, una notifica per livello
	before := rubies(a, anna) + progressRubies(a, anna)
	var xp, lvl int
	if err := a.pool.QueryRow(ctx, `SELECT xp, level FROM users WHERE id = $1`, annaID).Scan(&xp, &lvl); err != nil {
		t.Fatal(err)
	}
	inTx(a, func(tx pgx.Tx) error { return progress.AddXP(ctx, tx, annaID, progress.XPFor(5)-xp, "test:lvl5") })
	inTx(a, func(tx pgx.Tx) error { return progress.AddXP(ctx, tx, annaID, 5000, "test:lvl5") }) // stessa causa: nulla
	p = a.expect(200, "GET", "/v1/me/progress", anna, nil)
	if p["level"] != 5.0 || p["xp"] != 1000.0 || p["level_xp"] != 1000.0 || p["next_xp"] != 1500.0 {
		t.Fatalf("livello 5: %v", p)
	}
	if got := rubies(a, anna) + progressRubies(a, anna); got != before+100*(5-lvl) {
		t.Fatalf("rubini dei livelli: %d → %d", before, got)
	}
	var owned, notes int
	if err := a.pool.QueryRow(ctx, `SELECT count(*) FROM inventory WHERE user_id = $1 AND item_id = 'avatar-level-5' AND source = 'level'`,
		annaID).Scan(&owned); err != nil || owned != 1 {
		t.Fatalf("oggetto del livello 5: %d %v", owned, err)
	}
	if err := a.pool.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE user_id = $1 AND kind = 'level_up'`,
		annaID).Scan(&notes); err != nil || notes != 4 {
		t.Fatalf("notifiche di livello: %d %v", notes, err)
	}
	if lvl := a.expect(200, "GET", "/v1/users/me/profile", bruno, nil)["level"]; lvl == 5.0 {
		t.Fatal("il livello di anna è finito a bruno")
	}

	// obiettivi delle parole: una sola volta, con premio in rubini e oggetto
	before = rubies(a, anna) + progressRubies(a, anna)
	for range 2 {
		inTx(a, func(tx pgx.Tx) error {
			return progress.Round(ctx, tx, annaID, "x", []string{"AIUOLE", "SCALINATA"}, 120, false)
		})
	}
	u := unlocked(a, anna)
	if !u["vowels"] || !u["word-8"] || !u["round-100"] || u["z-words"] {
		t.Fatalf("obiettivi delle parole: %v", u)
	}
	if got := rubies(a, anna) + progressRubies(a, anna); got != before+200+150+100 {
		t.Fatalf("premi degli obiettivi: %d → %d", before, got)
	}
	for _, item := range []string{"title-vowel-king", "avatar-wordsmith"} {
		if err := a.pool.QueryRow(ctx, `SELECT count(*) FROM inventory WHERE user_id = $1 AND item_id = $2 AND source = 'achievement'`,
			annaID, item).Scan(&owned); err != nil || owned != 1 {
			t.Fatalf("oggetto %s: %d %v", item, owned, err)
		}
	}

	// computer: esperienza ridotta, e niente dopo il tetto giornaliero
	progress.Default.BotMatchesPerDay = 1
	defer func() { progress.Default.BotMatchesPerDay = 10 }()
	var x0, x1, x2 int
	a.pool.QueryRow(ctx, `SELECT xp FROM users WHERE id = $1`, brunoID).Scan(&x0)
	inTx(a, func(tx pgx.Tx) error { return progress.Match(ctx, tx, brunoID, "b1", progress.Win, 6, time.Now()) })
	a.pool.QueryRow(ctx, `SELECT xp FROM users WHERE id = $1`, brunoID).Scan(&x1)
	inTx(a, func(tx pgx.Tx) error { return progress.Match(ctx, tx, brunoID, "b2", progress.Win, 2, time.Now()) })
	a.pool.QueryRow(ctx, `SELECT xp FROM users WHERE id = $1`, brunoID).Scan(&x2)
	if x1-x0 != progress.Default.Win/progress.Default.BotFactor || x2 != x1 || !unlocked(a, bruno)["bot-6"] {
		t.Fatalf("match col computer: %d → %d → %d, obiettivi %v", x0, x1, x2, unlocked(a, bruno))
	}

	// podio della sfida giornaliera: obiettivo e cornice al primo
	inTx(a, func(tx pgx.Tx) error { return progress.DailyRank(ctx, tx, brunoID, 1) })
	if err := a.pool.QueryRow(ctx, `SELECT count(*) FROM inventory WHERE user_id = $1 AND item_id = 'frame-daily-champion'`,
		brunoID).Scan(&owned); err != nil || owned != 1 || !unlocked(a, bruno)["daily-podium"] {
		t.Fatalf("podio: %d %v", owned, err)
	}
}
