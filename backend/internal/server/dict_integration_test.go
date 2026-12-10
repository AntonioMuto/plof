//go:build integration

package server

import (
	"bytes"
	"compress/gzip"
	"io"
	"strings"
	"testing"
)

func TestDictDownload(t *testing.T) {
	a := setup(t)
	tok := mustLogin(a, "dora")

	if res, _ := raw(a, "GET", "/v1/dict/it", "", nil, nil); res.StatusCode != 401 {
		t.Fatalf("senza accesso: %d", res.StatusCode)
	}
	if res, _ := raw(a, "GET", "/v1/dict/xx", tok, nil, nil); res.StatusCode != 404 {
		t.Fatalf("lingua sconosciuta: %d", res.StatusCode)
	}
	res, b := raw(a, "GET", "/v1/dict/it", tok, nil, map[string]string{"Accept-Encoding": "gzip"})
	if res.StatusCode != 200 || res.Header.Get("Content-Encoding") != "gzip" || res.Header.Get("ETag") == "" {
		t.Fatalf("download: %d %v", res.StatusCode, res.Header)
	}
	zr, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(zr)
	words := strings.Split(strings.TrimSuffix(string(body), "\n"), "\n")
	if len(words) < 10 {
		t.Fatalf("elenco: %d parole", len(words))
	}
	for i := 1; i < len(words); i++ {
		if words[i-1] >= words[i] {
			t.Fatalf("non ordinato: %q >= %q", words[i-1], words[i])
		}
	}
	if res, _ := raw(a, "GET", "/v1/dict/it", tok, nil, map[string]string{"If-None-Match": res.Header.Get("ETag")}); res.StatusCode != 304 {
		t.Fatalf("If-None-Match: %d", res.StatusCode)
	}
}
