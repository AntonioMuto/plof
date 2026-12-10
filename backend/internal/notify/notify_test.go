package notify

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCompose(t *testing.T) {
	title, body := compose("it", KindTurn, Data("opponent", "Bruno", "round", 2))
	if title != "Tocca a te!" || body != "Bruno ha giocato: ora tocca a te nel round 2." {
		t.Fatalf("%q %q", title, body)
	}
	title, body = compose("en", KindResult, Data("opponent", "Anna", "won", 1, "lost", 2, "result", "loss"))
	if title != "Match over" || body != "Anna won 2-1. Rematch?" {
		t.Fatalf("%q %q", title, body)
	}
	// lingua sconosciuta: inglese
	if title, _ := compose("fr", KindInvite, nil); title != "New challenge" {
		t.Fatalf("%q", title)
	}
	// ogni tipo ha un testo in entrambe le lingue e una preferenza
	for kind := range pref {
		keys := []string{kind}
		if kind == KindResult {
			keys = []string{kind + ":win", kind + ":loss", kind + ":draw"}
		}
		for _, lang := range []string{"it", "en"} {
			for _, k := range keys {
				if _, ok := texts[lang][k]; !ok {
					t.Errorf("manca il testo %s/%s", lang, k)
				}
			}
		}
	}
}

func TestFCMSend(t *testing.T) {
	var got map[string]any
	status, reply := 200, `{"name":"x"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	}))
	defer srv.Close()
	f := NewFCMWith(srv.Client(), srv.URL)
	m := Message{Token: "tok", Title: "T", Body: "B", Kind: KindTurn, Data: Data("match_id", "m1"), Tag: "m1"}
	if err := f.Send(context.Background(), m); err != nil {
		t.Fatal(err)
	}
	msg := got["message"].(map[string]any)
	data := msg["data"].(map[string]any)
	android := msg["android"].(map[string]any)["notification"].(map[string]any)
	if msg["token"] != "tok" || data["kind"] != KindTurn || data["match_id"] != "m1" || android["tag"] != "m1" || android["channel_id"] != "turns" {
		t.Fatalf("messaggio: %v", got)
	}

	for _, c := range []struct {
		status int
		reply  string
		want   error
	}{
		{404, `{"error":{"status":"NOT_FOUND","details":[{"errorCode":"UNREGISTERED"}]}}`, ErrUnregistered},
		{400, `{"error":{"status":"INVALID_ARGUMENT","message":"bad"}}`, ErrPermanent},
		{503, `{"error":{"status":"UNAVAILABLE"}}`, nil},
		{429, `{"error":{"status":"RESOURCE_EXHAUSTED"}}`, nil},
	} {
		status, reply = c.status, c.reply
		err := f.Send(context.Background(), m)
		switch {
		case err == nil:
			t.Errorf("%d: nessun errore", c.status)
		case c.want == nil && (errors.Is(err, ErrUnregistered) || errors.Is(err, ErrPermanent)):
			t.Errorf("%d: doveva essere temporaneo: %v", c.status, err)
		case c.want != nil && !errors.Is(err, c.want):
			t.Errorf("%d: %v, atteso %v", c.status, err, c.want)
		}
	}
}

func TestNewFCMValidates(t *testing.T) {
	if _, err := NewFCM([]byte(`{"project_id":"p"}`)); err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("credenziali incomplete: %v", err)
	}
}
