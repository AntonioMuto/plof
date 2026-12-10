package main

import (
	"slices"
	"testing"

	"github.com/AntonioMuto/plof/backend/internal/game"
)

func TestPlayable(t *testing.T) {
	src := map[string]bool{"casa": true, "città": true, "re": true, "l'acqua": true, "quadro": true,
		"soqquadro": true, "jazz": true, "qat": true, "Casa": true}
	got, st := playable(src, game.ItalianConfig())
	if want := []string{"CASA", "CITTA", "QUADRO"}; !slices.Equal(got, want) {
		t.Fatalf("italiano: %v, voglio %v", got, want)
	}
	if st.invalid != 1 || st.short != 1 || st.unplayable != 3 {
		t.Fatalf("statistiche: %+v", st)
	}
	// in inglese la J c'è, ma la Z una volta sola
	if got, _ := playable(map[string]bool{"jam": true, "jazz": true, "queen": true}, game.EnglishConfig()); !slices.Equal(got, []string{"JAM", "QUEEN"}) {
		t.Fatalf("inglese: %v", got)
	}
}
