package dict

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExport(t *testing.T) {
	tr := FromWords("casa", "cane", "ape", "quota", "albero")
	var got []string
	tr.Each(func(w []byte) { got = append(got, string(w)) })
	want := []string{"ALBERO", "APE", "CANE", "CASA", "QUOTA"}
	if len(got) != len(want) {
		t.Fatalf("Each: %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Each: %v", got)
		}
	}
	e, err := NewExport(tr)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 200 || rec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("risposta: %d %v", rec.Code, rec.Header())
	}
	zr, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(zr)
	if string(body) != "ALBERO\nAPE\nCANE\nCASA\nQUOTA\n" {
		t.Fatalf("corpo: %q", body)
	}
	// senza gzip arriva in chiaro
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Body.String() != string(body) {
		t.Fatalf("in chiaro: %q", rec.Body.String())
	}
	// ETag
	req = httptest.NewRequest("GET", "/", nil)
	req.Header.Set("If-None-Match", rec.Header().Get("ETag"))
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotModified {
		t.Fatalf("If-None-Match: %d", rec.Code)
	}
}
