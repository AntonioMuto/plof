package match

import "testing"

func TestOrder(t *testing.T) {
	var p Played
	want := []Slot{{SeatA, 1}, {SeatB, 1}, {SeatB, 2}, {SeatA, 2}, {SeatA, 3}, {SeatB, 3}}
	for i, w := range want {
		s, ok := p.Next()
		if !ok || s != w {
			t.Fatalf("passo %d: %+v, atteso %+v", i, s, w)
		}
		if !p.CanPlay(w.Seat, w.Round) {
			t.Fatalf("passo %d: %+v deve poter giocare", i, w)
		}
		if p.CanPlay(w.Seat.Other(), w.Round) || p.CanPlay(w.Seat, w.Round%Rounds+1) {
			t.Fatalf("passo %d: solo %+v può giocare", i, w)
		}
		p[w.Seat][w.Round-1] = true
	}
	if !p.Complete() {
		t.Fatal("match non completo dopo 6 giocate")
	}
}

func TestVisible(t *testing.T) {
	var p Played
	p[SeatA][0] = true // A ha giocato il round 1
	if !p.Visible(SeatA, 1) || p.Visible(SeatB, 1) {
		t.Fatal("B non deve vedere il round 1 prima di averlo giocato")
	}
	p[SeatB][0] = true
	if !p.Visible(SeatB, 1) {
		t.Fatal("dopo averlo giocato B vede il round 1")
	}
}
