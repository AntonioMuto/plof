package anticheat

import (
	"fmt"
	"slices"
	"testing"

	"github.com/AntonioMuto/plof/backend/internal/play"
)

func words(n, every int) []play.Word {
	out := make([]play.Word, n)
	for i := range out {
		out[i] = play.Word{Word: fmt.Sprintf("W%d", i), TMs: 1000 + i*every}
	}
	return out
}

func TestCheck(t *testing.T) {
	r := DefaultRules()
	cases := []struct {
		name     string
		words    []play.Word
		possible int
		reasons  []string
	}{
		{"umano tipico", words(40, 2000), 300, nil},
		{"poche parole", words(5, 10), 6, nil},
		{"copertura altissima", words(40, 2000), 50, []string{"coverage"}},
		{"troppo veloce", words(150, 500), 1000, []string{"speed"}},
		{"intervalli impossibili", words(30, 100), 500, []string{"gaps"}},
	}
	for _, c := range cases {
		v := r.Check(c.words, c.possible)
		if v.Suspicious != (len(c.reasons) > 0) || !slices.Equal(v.Reasons, c.reasons) {
			t.Errorf("%s: %+v, attesi %v", c.name, v, c.reasons)
		}
	}
}
