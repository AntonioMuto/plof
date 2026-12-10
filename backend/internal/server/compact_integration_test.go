//go:build integration

package server

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/AntonioMuto/plof/backend/internal/game"
)

// raw fa una richiesta senza la decompressione automatica di Go e restituisce le intestazioni e
// i byte arrivati davvero sulla rete.
func raw(a *api, method, path, tok string, body any, hdr map[string]string) (*http.Response, []byte) {
	a.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, a.srv.URL+path, rd)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+tok)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	res, err := (&http.Transport{DisableCompression: true}).RoundTrip(req)
	if err != nil {
		a.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res, b
}

func TestCompactResponses(t *testing.T) {
	a := setup(t)
	tok := mustLogin(a, "anna")

	// un round intero: le risposte alle pose non ripetono le pose già note
	v := a.expect(201, "POST", "/v1/practice", tok, map[string]any{"lang": "it"})
	id := v["id"].(string)
	total := 0
	for i := 0; i < game.Cells; i++ {
		grid := v["grid"].([]any)
		col := i % game.Size
		for grid[col] != "" {
			col = (col + 1) % game.Size
		}
		res, b := raw(a, "POST", "/v1/plays/"+id+"/place", tok, map[string]any{"index": i, "column": col}, nil)
		if res.StatusCode != 200 {
			t.Fatalf("posa %d: %d %s", i, res.StatusCode, b)
		}
		total += len(b)
		_ = json.Unmarshal(b, &v)
		if n := len(v["placements"].([]any)); n != 1 {
			t.Fatalf("posa %d: %d pose nella risposta, attesa solo la nuova", i, n)
		}
	}
	t.Logf("25 pose: %d byte in tutto, %d in media", total, total/game.Cells)
	if total/game.Cells > 600 {
		t.Fatalf("risposte alle pose troppo pesanti: %d byte in media", total/game.Cells)
	}
	full := a.expect(200, "GET", "/v1/plays/"+id, tok, nil)
	if len(full["placements"].([]any)) != game.Cells {
		t.Fatal("lo stato completo deve avere tutte le pose (ripresa dopo un'interruzione)")
	}

	// invio parole: esito senza percorsi né griglia
	res, b := raw(a, "POST", "/v1/plays/"+id+"/words", tok, map[string]any{"words": []map[string]any{
		{"word": "ZZZ", "path": []int{0, 1, 2}, "t_ms": 100}}}, nil)
	var sub map[string]any
	_ = json.Unmarshal(b, &sub)
	r0 := sub["results"].([]any)[0].(map[string]any)
	if res.StatusCode != 200 || r0["path"] != nil || r0["t_ms"] != nil || sub["play"].(map[string]any)["grid"] != nil || len(b) > 300 {
		t.Fatalf("risposta all'invio (%d byte): %s", len(b), b)
	}

	// gzip sulle risposte grandi
	res, b = raw(a, "GET", "/v1/shop/catalog", tok, nil, map[string]string{"Accept-Encoding": "gzip"})
	if res.Header.Get("Content-Encoding") != "gzip" {
		t.Fatalf("catalogo non compresso: %v", res.Header)
	}
	zr, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	plain, _ := io.ReadAll(zr)
	t.Logf("catalogo: %d byte, %d compresso", len(plain), len(b))
	if len(b)*3 > len(plain) {
		t.Fatalf("compressione scarsa: %d → %d", len(plain), len(b))
	}

	// ETag: la seconda richiesta uguale non riceve il corpo
	res, _ = raw(a, "GET", "/v1/shop/catalog", tok, nil, nil)
	tag := res.Header.Get("ETag")
	if tag == "" || res.Header.Get("Cache-Control") != "private, no-cache" {
		t.Fatalf("intestazioni: %v", res.Header)
	}
	res, b = raw(a, "GET", "/v1/shop/catalog", tok, nil, map[string]string{"If-None-Match": tag})
	if res.StatusCode != http.StatusNotModified || len(b) != 0 {
		t.Fatalf("atteso 304 senza corpo: %d, %d byte", res.StatusCode, len(b))
	}
	// cambiano i dati, cambia l'ETag
	a.expect(200, "POST", "/v1/rewards/login", tok, nil)
	if res, _ = raw(a, "GET", "/v1/shop/catalog", tok, nil, map[string]string{"If-None-Match": tag}); res.StatusCode != 200 {
		t.Fatalf("dopo il bonus il saldo è cambiato: atteso 200, %d", res.StatusCode)
	}
	// gli errori non hanno ETag
	if res, _ = raw(a, "GET", "/v1/plays/nessuno", tok, nil, nil); res.StatusCode != 404 || res.Header.Get("ETag") != "" {
		t.Fatalf("errore: %d %v", res.StatusCode, res.Header)
	}
}
