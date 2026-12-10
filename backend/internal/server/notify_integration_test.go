//go:build integration

package server

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/AntonioMuto/plof/backend/internal/notify"
)

// fakePusher registra i messaggi; i token in fail rispondono con l'errore indicato.
type fakePusher struct {
	mu   sync.Mutex
	sent []notify.Message
	fail map[string]error
}

func (f *fakePusher) Send(_ context.Context, m notify.Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.fail[m.Token]; err != nil {
		return err
	}
	f.sent = append(f.sent, m)
	return nil
}

// take restituisce e svuota i messaggi inviati, tranne quelli di livelli e obiettivi (li
// verifica TestProgress).
func (f *fakePusher) take() []notify.Message {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []notify.Message
	for _, m := range f.sent {
		if m.Kind != notify.KindLevelUp && m.Kind != notify.KindAchievement {
			out = append(out, m)
		}
	}
	f.sent = nil
	return out
}

func dispatch(a *api) {
	a.t.Helper()
	if _, err := a.svc.Notify.Dispatch(context.Background()); err != nil {
		a.t.Fatal(err)
	}
}

func kinds(ms []notify.Message) map[string][]notify.Message {
	out := map[string][]notify.Message{}
	for _, m := range ms {
		out[m.Kind] = append(out[m.Kind], m)
	}
	return out
}

const tokA, tokB = "token-anna-000000000000000000000000", "token-bruno-00000000000000000000000"

func TestNotifications(t *testing.T) {
	a := setup(t)
	ctx := context.Background()
	push := &fakePusher{fail: map[string]error{}}
	a.svc.Notify.SetPusher(push)
	var shift time.Duration // il tempo reale più uno scostamento: le righe nuove hanno l'ora del database
	a.svc.Notify.SetClock(func() time.Time { return time.Now().Add(shift) })

	anna, _, annaID := login(a, "anna", 201)
	bruno, _, brunoID := login(a, "bruno", 201)
	a.expect(200, "PATCH", "/v1/me", anna, map[string]any{"nickname": "Anna"})
	a.expect(200, "PATCH", "/v1/me", bruno, map[string]any{"nickname": "Bruno", "ui_lang": "en"})
	a.expect(204, "POST", "/v1/me/devices", anna, map[string]any{"token": tokA})
	a.expect(204, "POST", "/v1/me/devices", bruno, map[string]any{"token": tokB, "platform": "android"})
	a.expect(400, "POST", "/v1/me/devices", bruno, map[string]any{"token": "corto"})

	// anna crea e gioca il round 1: a bruno arriva l'invito, in inglese
	m := a.expect(201, "POST", "/v1/matches", anna, map[string]any{"lang": "it", "mode": "friend", "opponent_nickname": "Bruno"})
	id := m["id"].(string)
	dispatch(a)
	if got := push.take(); len(got) != 0 {
		t.Fatalf("notifiche alla sola creazione: %v", got)
	}
	playRound(a, anna, startRound(a, anna, id, 1), 2)
	dispatch(a)
	got := push.take()
	if len(got) != 1 || got[0].Kind != notify.KindInvite || got[0].Token != tokB ||
		got[0].Title != "New challenge" || !strings.Contains(got[0].Body, "Anna") || got[0].Data["match_id"] != id || got[0].Tag != id {
		t.Fatalf("invito: %+v", got)
	}
	dispatch(a)
	if len(push.take()) != 0 {
		t.Fatal("una notifica inviata due volte")
	}

	// bruno gioca i round 1 e 2: una sola notifica, ad anna, quando il turno passa a lei
	playRound(a, bruno, startRound(a, bruno, id, 1), 1)
	playRound(a, bruno, startRound(a, bruno, id, 2), 1)
	dispatch(a)
	got = push.take()
	if len(got) != 1 || got[0].Kind != notify.KindTurn || got[0].Token != tokA || got[0].Title != "Tocca a te!" || got[0].Data["round"] != "2" {
		t.Fatalf("tocca ad anna: %+v", got)
	}

	// fine match: avvisato solo chi non l'ha chiuso
	playRound(a, anna, startRound(a, anna, id, 2), 3)
	playRound(a, anna, startRound(a, anna, id, 3), 3)
	push.take()
	dispatch(a)
	push.take() // "tocca a te" a bruno per il round 3
	playRound(a, bruno, startRound(a, bruno, id, 3), 1)
	dispatch(a)
	got = push.take()
	if len(got) != 1 || got[0].Kind != notify.KindResult || got[0].Token != tokA || got[0].Data["result"] == "" {
		t.Fatalf("fine match: %+v", got)
	}

	// preferenze: bruno spegne le notifiche social
	if p := a.expect(200, "PATCH", "/v1/me/notifications", bruno, map[string]any{"social": false}); p["social"] != false || p["turns"] != true {
		t.Fatalf("preferenze: %v", p)
	}
	a.expect(200, "POST", "/v1/friends", anna, map[string]any{"user_id": brunoID})
	dispatch(a)
	if got := push.take(); len(got) != 0 {
		t.Fatalf("notifica a chi le ha spente: %+v", got)
	}
	var outcome string
	if err := a.pool.QueryRow(ctx, `SELECT outcome FROM notifications WHERE kind = 'friend_request'`).Scan(&outcome); err != nil || outcome != "muted" {
		t.Fatalf("esito: %q %v", outcome, err)
	}
	a.expect(200, "POST", "/v1/friends", bruno, map[string]any{"user_id": annaID})
	dispatch(a)
	if got := kinds(push.take()); len(got[notify.KindFriendAccepted]) != 1 {
		t.Fatalf("amicizia accettata: %v", got)
	}

	// errori temporanei: si riprova più tardi; token non più valido: il dispositivo sparisce
	push.fail[tokA] = errors.New("fcm 503")
	m2 := a.expect(201, "POST", "/v1/matches", bruno, map[string]any{"lang": "it", "mode": "friend", "opponent": annaID})
	id2 := m2["id"].(string)
	playRound(a, bruno, startRound(a, bruno, id2, 1), 1)
	dispatch(a)
	if len(push.take()) != 0 {
		t.Fatal("inviata nonostante l'errore")
	}
	delete(push.fail, tokA)
	dispatch(a)
	if len(push.take()) != 0 {
		t.Fatal("riprovata prima del tempo")
	}
	shift += 2 * time.Minute
	dispatch(a)
	if got := push.take(); len(got) != 1 || got[0].Kind != notify.KindInvite {
		t.Fatalf("nuovo tentativo: %+v", got)
	}
	push.fail[tokB] = notify.ErrUnregistered
	playRound(a, anna, startRound(a, anna, id2, 1), 1)
	playRound(a, anna, startRound(a, anna, id2, 2), 1)
	dispatch(a)
	var devices int
	if err := a.pool.QueryRow(ctx, `SELECT count(*) FROM devices WHERE user_id = $1`, brunoID).Scan(&devices); err != nil || devices != 0 {
		t.Fatalf("dispositivo non più valido ancora registrato: %d %v", devices, err)
	}

	// promemoria: a 24 ore e a 2 ore dalla scadenza del turno di bruno, una volta sola ciascuno
	a.expect(204, "POST", "/v1/me/devices", bruno, map[string]any{"token": tokB + "-new"})
	delete(push.fail, tokB)
	push.take()
	shift += 25 * time.Hour
	a.svc.Notify.MaxAge = 100 * time.Hour // le righe hanno l'ora vera del database, l'orologio è avanti
	if n, err := a.svc.Notify.Reminders(ctx); err != nil || n != 1 {
		t.Fatalf("promemoria a 24 ore: %d %v", n, err)
	}
	if n, _ := a.svc.Notify.Reminders(ctx); n != 0 {
		t.Fatal("promemoria ripetuto")
	}
	dispatch(a)
	if got := push.take(); len(got) != 1 || got[0].Kind != notify.KindTurnReminder || got[0].Token != tokB+"-new" {
		t.Fatalf("promemoria: %+v", got)
	}
	shift += 22 * time.Hour
	if n, _ := a.svc.Notify.Reminders(ctx); n != 1 {
		t.Fatal("manca l'ultimo avviso a 2 ore")
	}
	dispatch(a)
	if got := push.take(); len(got) != 1 || got[0].Kind != notify.KindTurnLastCall || got[0].Title != "Last 2 hours!" {
		t.Fatalf("ultimo avviso: %+v", got)
	}

	// notifiche troppo vecchie non partono
	a.svc.Notify.MaxAge = 12 * time.Hour
	if _, err := a.pool.Exec(ctx, `INSERT INTO notifications (user_id, kind, dedupe_key, created_at, next_at)
		VALUES ($1, 'turn', 'vecchia', $2, $2)`, annaID, time.Now().Add(shift-13*time.Hour)); err != nil {
		t.Fatal(err)
	}
	dispatch(a)
	if len(push.take()) != 0 {
		t.Fatal("inviata una notifica scaduta")
	}

	// account eliminato: niente più dispositivi
	a.expect(204, "DELETE", "/v1/me", anna, nil)
	if err := a.pool.QueryRow(ctx, `SELECT count(*) FROM devices WHERE user_id = $1`, annaID).Scan(&devices); err != nil || devices != 0 {
		t.Fatalf("dispositivi dopo l'eliminazione: %d", devices)
	}
}
