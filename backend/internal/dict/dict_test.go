package dict

import (
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"casa", "CASA", true},
		{"  Città ", "CITTA", true},
		{"perché", "PERCHE", true},
		{"PARETE", "PARETE", true},
		{"l'acqua", "", false},
		{"auto-stop", "", false},
		{"due parole", "", false},
		{"abc1", "", false},
		{"ψυχή", "", false},
		{"", "", false},
	}
	for _, c := range cases {
		got, ok := Normalize(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("Normalize(%q) = %q, %v; voglio %q, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestTrie(t *testing.T) {
	tr := FromWords("casa", "case", "caso", "cassa", "ca", "rete", "re", "casa")
	if tr.Len() != 7 {
		t.Fatalf("Len = %d, voglio 7", tr.Len())
	}
	for _, w := range []string{"CASA", "CASE", "CASO", "CASSA", "CA", "RETE", "RE"} {
		if !tr.Contains(w) {
			t.Errorf("manca %s", w)
		}
	}
	for _, w := range []string{"C", "CAS", "CASSE", "RET", "RETEX", "", "ZZZ"} {
		if tr.Contains(w) {
			t.Errorf("non dovrebbe contenere %q", w)
		}
	}
	n, ok := tr.Walk(Root, "CAS")
	if !ok || tr.Terminal(n) {
		t.Fatalf("CAS deve essere un prefisso non terminale")
	}
	if _, ok := tr.Next(n, 'Z'); ok {
		t.Fatalf("CASZ non deve esistere")
	}
}

func TestLoad(t *testing.T) {
	src := "# commento\ncasa\nCasa\nab\nl'acqua\n\ncittà\n" + strings.Repeat("a", 26) + "\n"
	tr, st, err := Load(strings.NewReader(src), LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := LoadStats{Lines: 6, Added: 2, Duplicates: 1, Rejected: 1, OutOfRange: 2}
	if st != want {
		t.Fatalf("stats = %+v, voglio %+v", st, want)
	}
	if !tr.Contains("CITTA") || !tr.Contains("CASA") {
		t.Fatal("parole mancanti")
	}
}
