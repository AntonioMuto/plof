//go:build integration

package server

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/AntonioMuto/plof/backend/internal/wallet"
)

func credit(a *api, userID string, amount int64, key string) {
	a.t.Helper()
	err := pgx.BeginFunc(context.Background(), a.pool, func(tx pgx.Tx) error {
		_, err := wallet.Tx(context.Background(), tx, userID, amount, "test", "", nil, key)
		return err
	})
	if err != nil {
		a.t.Fatal(err)
	}
}

func items(c map[string]any) map[string]map[string]any {
	out := map[string]map[string]any{}
	for _, x := range c["items"].([]any) {
		it := x.(map[string]any)
		out[it["id"].(string)] = it
	}
	return out
}

func TestShop(t *testing.T) {
	a := setup(t)
	now := time.Date(2026, 3, 11, 15, 0, 0, 0, time.UTC) // mercoledì
	a.svc.Shop.SetClock(func() time.Time { return now })
	anna, _, annaID := login(a, "anna", 201)

	c := a.expect(200, "GET", "/v1/shop/catalog", anna, nil)
	if c["week"] != "2026-03-09" || c["ends_at"] != "2026-03-16T00:00:00Z" || c["rubies"].(float64) != 300 {
		t.Fatalf("catalogo: %v", c)
	}
	list := c["items"].([]any)
	featured := 0
	for i, x := range list {
		it := x.(map[string]any)
		if it["featured"] == true {
			if i != featured {
				t.Fatalf("gli oggetti in evidenza vanno per primi: %v", list)
			}
			featured++
		}
	}
	first := list[0].(map[string]any)
	if featured != 6 || first["discount_pct"].(float64) != 30 ||
		first["final_price"].(float64) != first["price"].(float64)-float64(int(first["price"].(float64))*30/100) {
		t.Fatalf("rotazione: %d in evidenza, primo %v", featured, first)
	}
	byID := items(c)
	if byID["avatar-01"]["owned"] != true || byID["tile-gold"]["price"] != nil || byID["tile-gold"]["unlock"] == nil || byID["tile-wood"]["owned"] != false {
		t.Fatalf("oggetti: %v %v %v", byID["avatar-01"], byID["tile-gold"], byID["tile-wood"])
	}
	// la rotazione è stabile nella settimana
	if again := a.expect(200, "GET", "/v1/shop/catalog", anna, nil)["items"].([]any)[0].(map[string]any); again["id"] != first["id"] {
		t.Fatalf("rotazione cambiata: %v / %v", again["id"], first["id"])
	}

	inv := a.expect(200, "GET", "/v1/me/inventory", anna, nil)
	av := inv["avatars"].(map[string]any)
	if len(inv["items"].([]any)) != 8 || av["owned"].(float64) != 8 || av["total"].(float64) != 12 ||
		inv["equipped"].(map[string]any)["avatar"] != "avatar-01" || inv["equipped"].(map[string]any)["tile"] != nil {
		t.Fatalf("inventario iniziale: %v", inv)
	}

	// errori d'acquisto
	for item, code := range map[string]string{
		"tile-glass": "RUBIES_INSUFFICIENT", "tile-gold": "ITEM_NOT_FOR_SALE", "avatar-02": "ITEM_OWNED", "nulla": "ITEM_NOT_FOUND",
	} {
		if _, out := a.do("POST", "/v1/shop/buy", anna, map[string]any{"item_id": item}); out["code"] != code {
			t.Errorf("acquisto %s: %v, atteso %s", item, out, code)
		}
	}
	if rubies(a, anna) != 300 {
		t.Fatal("un acquisto fallito ha toccato il saldo")
	}

	credit(a, annaID, 40000, "test-shop-"+annaID)
	// oggetto scontato: si paga il prezzo della settimana
	p := a.expect(200, "POST", "/v1/shop/buy", anna, map[string]any{"item_id": first["id"]})
	if p["paid"] != first["final_price"] || p["rubies"].(float64) != 40300-first["final_price"].(float64) {
		t.Fatalf("acquisto scontato: %v", p)
	}
	if _, out := a.do("POST", "/v1/shop/buy", anna, map[string]any{"item_id": first["id"]}); out["code"] != "ITEM_OWNED" {
		t.Fatalf("secondo acquisto: %v", out)
	}

	// due acquisti contemporanei dello stesso oggetto: si paga una volta sola
	target := "tile-wood"
	if byID[target]["featured"] == true || first["id"] == target {
		target = "trail-ink"
	}
	before := rubies(a, anna)
	var wg sync.WaitGroup
	ok := make(chan int, 4)
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			st, _ := a.do("POST", "/v1/shop/buy", anna, map[string]any{"item_id": target})
			ok <- st
		}()
	}
	wg.Wait()
	close(ok)
	succeeded := 0
	for st := range ok {
		if st == 200 {
			succeeded++
		}
	}
	price := byID[target]["final_price"].(float64)
	if succeeded != 1 || float64(rubies(a, anna)) != float64(before)-price {
		t.Fatalf("acquisti contemporanei: %d riusciti, saldo %d → %d (prezzo %v)", succeeded, before, rubies(a, anna), price)
	}

	// equipaggiamento
	slot := map[string]string{"tile-wood": "tile", "trail-ink": "trail"}[target]
	if _, out := a.do("POST", "/v1/me/equip", anna, map[string]any{"slot": "frame", "item_id": "frame-gold"}); out["code"] != "ITEM_NOT_OWNED" {
		t.Fatalf("equip non posseduto: %v", out)
	}
	if _, out := a.do("POST", "/v1/me/equip", anna, map[string]any{"slot": "table", "item_id": target}); out["code"] != "ITEM_WRONG_SLOT" {
		t.Fatalf("equip slot sbagliato: %v", out)
	}
	if _, out := a.do("POST", "/v1/me/equip", anna, map[string]any{"slot": "cappello", "item_id": target}); out["code"] != "SLOT_INVALID" {
		t.Fatalf("slot inesistente: %v", out)
	}
	inv = a.expect(200, "POST", "/v1/me/equip", anna, map[string]any{"slot": slot, "item_id": target})
	if inv["equipped"].(map[string]any)[slot] != target {
		t.Fatalf("equipaggiato: %v", inv["equipped"])
	}
	inv = a.expect(200, "POST", "/v1/me/equip", anna, map[string]any{"slot": slot, "item_id": ""})
	if inv["equipped"].(map[string]any)[slot] != nil {
		t.Fatalf("tolto: %v", inv["equipped"])
	}

	// avatar: solo quelli posseduti, sia da /me/equip sia da PATCH /me
	if _, out := a.do("PATCH", "/v1/me", anna, map[string]any{"avatar_id": "avatar-astronaut"}); out["code"] != "AVATAR_NOT_OWNED" {
		t.Fatalf("avatar non posseduto: %v", out)
	}
	if me := a.expect(200, "PATCH", "/v1/me", anna, map[string]any{"avatar_id": "avatar-05"}); me["avatar_id"] != "avatar-05" {
		t.Fatalf("avatar gratuito: %v", me)
	}
	a.expect(200, "POST", "/v1/shop/buy", anna, map[string]any{"item_id": "avatar-astronaut"})
	a.expect(200, "POST", "/v1/me/equip", anna, map[string]any{"slot": "avatar", "item_id": "avatar-astronaut"})
	if me := a.expect(200, "GET", "/v1/me", anna, nil); me["avatar_id"] != "avatar-astronaut" {
		t.Fatalf("avatar comprato: %v", me)
	}
	inv = a.expect(200, "GET", "/v1/me/inventory", anna, nil)
	if inv["avatars"].(map[string]any)["owned"].(float64) != 9 {
		t.Fatalf("raccolta avatar: %v", inv["avatars"])
	}

	// gli acquisti compaiono nei movimenti
	h := a.expect(200, "GET", "/v1/me/wallet/history", anna, nil)
	shopTx := 0
	for _, x := range h["entries"].([]any) {
		if x.(map[string]any)["reason"] == "shop_buy" {
			shopTx++
		}
	}
	if shopTx != 3 {
		t.Fatalf("movimenti del negozio: %d (%v)", shopTx, h)
	}

	// la settimana dopo cambia la rotazione (date diverse, scelta diversa con alta probabilità)
	now = now.AddDate(0, 0, 7)
	if c := a.expect(200, "GET", "/v1/shop/catalog", anna, nil); c["week"] != "2026-03-16" {
		t.Fatalf("settimana successiva: %v", c["week"])
	}
}
