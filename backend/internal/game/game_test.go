package game

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/AntonioMuto/plof/backend/internal/dict"
)

func seedN(n int) Seed {
	var s Seed
	copy(s[:], fmt.Sprintf("seme-di-test-%019d", n))
	return s
}

func configs() []*Config { return []*Config{ItalianConfig(), EnglishConfig()} }

func TestConfigsValid(t *testing.T) {
	for _, c := range configs() {
		if err := c.Validate(); err != nil {
			t.Errorf("%s: %v", c.Lang, err)
		}
	}
	bad := ItalianConfig()
	bad.MaxRepeat = 1 // 5 vocali al massimo una volta: non bastano per 12
	if err := bad.Validate(); err == nil {
		t.Error("attesa configurazione non valida con max_repeat 1")
	}
	bad = ItalianConfig()
	bad.Consonants = append(bad.Consonants, Weight{Tile: "Q", Weight: 1})
	if err := bad.Validate(); err == nil {
		t.Error("la Q da sola non deve essere accettata")
	}
}

func TestSequenceRules(t *testing.T) {
	for _, c := range configs() {
		vowels := map[Tile]bool{}
		for _, w := range c.Vowels {
			vowels[w.Tile] = true
		}
		for n := 0; n < 2000; n++ {
			seq, err := Sequence(seedN(n), c)
			if err != nil {
				t.Fatal(err)
			}
			if len(seq) != Cells {
				t.Fatalf("%s: %d tessere", c.Lang, len(seq))
			}
			counts := map[Tile]int{}
			nv := 0
			for _, x := range seq {
				counts[x]++
				if vowels[x] {
					nv++
				}
				if x == "Q" {
					t.Fatalf("%s: Q da sola nella sequenza", c.Lang)
				}
			}
			if nv != c.VowelsPerSequence {
				t.Fatalf("%s seme %d: %d vocali, attese %d", c.Lang, n, nv, c.VowelsPerSequence)
			}
			for x, k := range counts {
				if k > c.MaxRepeat {
					t.Fatalf("%s seme %d: %s compare %d volte", c.Lang, n, x, k)
				}
			}
			if counts[QU] > 1 {
				t.Fatalf("%s seme %d: più di una QU", c.Lang, n)
			}
		}
	}
}

func TestSequenceDeterministic(t *testing.T) {
	c := ItalianConfig()
	a, _ := Sequence(seedN(7), c)
	b, _ := Sequence(seedN(7), c)
	d, _ := Sequence(seedN(8), c)
	if !slices.Equal(a, b) {
		t.Fatal("stesso seme, sequenze diverse")
	}
	if slices.Equal(a, d) {
		t.Fatal("semi diversi, sequenze uguali")
	}
}

// Regressione: se questa sequenza cambia, cambiano le partite già salvate e la sfida
// giornaliera in corso. Va aggiornata solo con un cambio di versione della configurazione.
func TestSequenceGolden(t *testing.T) {
	seed, err := ParseSeed("706c6f662d676f6c64656e2d736565642d303030303030303030303030303031")
	if err != nil {
		t.Fatal(err)
	}
	seq, err := Sequence(seed, ItalianConfig())
	if err != nil {
		t.Fatal(err)
	}
	got := Word(seq)
	const want = "LOAECISDIEISLEANCDEOLPTPI"
	if got != want {
		t.Fatalf("sequenza = %s, attesa %s", got, want)
	}
}

func TestGravity(t *testing.T) {
	var g Grid
	for k, want := range []int{Cell(4, 2), Cell(3, 2), Cell(2, 2), Cell(1, 2), Cell(0, 2)} {
		got, err := g.Drop(2, "A")
		if err != nil || got != want {
			t.Fatalf("posa %d: cella %d err %v, attesa %d", k, got, err, want)
		}
	}
	if _, err := g.Drop(2, "A"); !errors.Is(err, ErrColumnFull) {
		t.Fatalf("attesa colonna piena, ottenuto %v", err)
	}
	if _, err := g.Drop(5, "A"); !errors.Is(err, ErrColumnOutOfRange) {
		t.Fatalf("attesa colonna fuori range, ottenuto %v", err)
	}
	if !slices.Equal(g.FreeColumns(), []int{0, 1, 3, 4}) {
		t.Fatalf("colonne libere %v", g.FreeColumns())
	}
}

func TestBuild(t *testing.T) {
	c := ItalianConfig()
	b, err := NewBuild(seedN(1), c)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(b.Revealed()); got != 2 {
		t.Fatalf("all'inizio il client deve conoscere 2 tessere, ne conosce %d", got)
	}
	if _, err := b.Place(1, 0); !errors.Is(err, ErrWrongIndex) {
		t.Fatalf("attesa ErrWrongIndex, ottenuto %v", err)
	}
	for i := 0; i < 5; i++ {
		if _, err := b.Place(i, 0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := b.Place(5, 0); !errors.Is(err, ErrColumnFull) {
		t.Fatalf("attesa colonna piena, ottenuto %v", err)
	}
	if got := len(b.Revealed()); got != 7 {
		t.Fatalf("dopo 5 pose il client deve conoscere 7 tessere, ne conosce %d", got)
	}
	// il resto in automatico: mai nella colonna 0, che è piena
	for !b.Done() {
		p, err := b.PlaceAuto(b.Next())
		if err != nil {
			t.Fatal(err)
		}
		if p.Column == 0 || !p.Auto {
			t.Fatalf("posa automatica non valida: %+v", p)
		}
	}
	g := b.Grid()
	if !g.Full() {
		t.Fatal("griglia non piena")
	}
	if _, err := b.PlaceAuto(25); !errors.Is(err, ErrBuildDone) {
		t.Fatalf("attesa ErrBuildDone, ottenuto %v", err)
	}
	if len(b.Revealed()) != Cells {
		t.Fatal("a fine costruzione le tessere rivelate sono 25")
	}

	// il replay ricostruisce la stessa griglia; una posa alterata viene rifiutata
	r, err := ReplayBuild(seedN(1), c, b.Placements())
	if err != nil {
		t.Fatal(err)
	}
	if r.Grid() != b.Grid() {
		t.Fatal("replay diverso")
	}
	ps := b.Placements()
	ps[7].Column = (ps[7].Column + 1) % Size
	if _, err := ReplayBuild(seedN(1), c, ps); err == nil {
		t.Fatal("replay di pose alterate accettato")
	}
}

func TestAutoPlacementDeterministic(t *testing.T) {
	c := ItalianConfig()
	grid := func() Grid {
		b, _ := NewBuild(seedN(42), c)
		for !b.Done() {
			if _, err := b.PlaceAuto(b.Next()); err != nil {
				t.Fatal(err)
			}
		}
		return b.Grid()
	}
	if grid() != grid() {
		t.Fatal("pose automatiche non riproducibili")
	}
}

const testGrid = `
C  A  S  A  R
E  T  E  P  O
R  O  M  A  N
I  L  U  N  E
QU A  D  R  O`

var testDict = dict.FromWords("casa", "case", "sete", "seta", "roma", "quadro", "quadri", "torre",
	"ape", "rete", "re", "mano", "nero", "luna", "lume", "tre", "ora", "ore", "porre", "zebra")

func TestTrace(t *testing.T) {
	g, err := ParseGrid(testGrid)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		path []int
		word string
		err  error
	}{
		{[]int{0, 1, 2, 3}, "CASA", nil},
		{[]int{2, 7, 6, 5}, "SETE", nil},
		{[]int{20, 21, 22, 23, 24}, "QUADRO", nil},
		{[]int{}, "", ErrPathEmpty},
		{[]int{0, 1, 0}, "", ErrPathRepeated},
		{[]int{0, 2}, "", ErrPathNotAdjacent},
		{[]int{4, 5}, "", ErrPathNotAdjacent}, // fine riga 0 e inizio riga 1 non si toccano
		{[]int{24, 25}, "", ErrPathOutOfRange},
		{[]int{-1}, "", ErrPathOutOfRange},
	}
	for _, c := range cases {
		tiles, err := g.Trace(c.path)
		if !errors.Is(err, c.err) || (err == nil && Word(tiles) != c.word) {
			t.Errorf("Trace(%v) = %q, %v; voglio %q, %v", c.path, Word(tiles), err, c.word, c.err)
		}
	}
}

func TestScore(t *testing.T) {
	it, en := ItalianConfig(), EnglishConfig()
	cases := []struct {
		c     *Config
		tiles []Tile
		want  int
	}{
		{it, []Tile{"P", "A", "R", "E", "T", "E"}, 22}, // esempio della spec §4.4
		{it, []Tile{"C", "A", "S", "A"}, 6},
		{it, []Tile{QU, "A", "D", "R", "O"}, 27}, // QU conta 2 lettere: 6 lettere, +10
		{it, []Tile{QU, "I"}, 9},                 // 3 lettere: nessun bonus
		{en, []Tile{QU, "I", "Z"}, 21},
		{en, []Tile{"S", "T", "R", "E", "E", "T"}, 16}, // 6 + 2 lettere oltre la quarta
	}
	for _, c := range cases {
		if got := c.c.Score(c.tiles); got != c.want {
			t.Errorf("%s %s = %d, voglio %d", c.c.Lang, Word(c.tiles), got, c.want)
		}
	}
}

func TestLink(t *testing.T) {
	g, _ := ParseGrid(testGrid)
	c := ItalianConfig()
	if _, err := NewLink(Grid{}, c, testDict); !errors.Is(err, ErrGridNotFull) {
		t.Fatalf("attesa ErrGridNotFull, ottenuto %v", err)
	}
	l, err := NewLink(g, c, testDict)
	if err != nil {
		t.Fatal(err)
	}
	type step struct {
		claimed string
		path    []int
		tMs     int
		verdict Verdict
		reason  Reason
		points  int
	}
	for _, s := range []step{
		{"CASA", []int{0, 1, 2, 3}, 1000, Valid, "", 6},
		{"CASA", []int{0, 1, 2, 3}, 2000, Duplicate, "", 0},
		{"", []int{20, 21, 22, 23, 24}, 3000, Valid, "", 27},
		{"RE", []int{10, 5}, 4000, Invalid, ReasonTooShort, 0},
		{"CAS", []int{0, 1, 2}, 5000, Invalid, ReasonNotInDict, 0},
		{"CASE", []int{0, 1, 2, 3}, 6000, Invalid, ReasonMismatch, 0},
		{"CA", []int{0, 2}, 7000, Invalid, ReasonBadPath, 0},
		{"SETE", []int{2, 7, 6, 5}, 91500, Valid, "", 6}, // dentro la tolleranza di rete
		{"ROMA", []int{10, 11, 12, 13}, 91501, Invalid, ReasonLate, 0},
	} {
		got := l.Submit(s.claimed, s.path, s.tMs)
		if got.Verdict != s.verdict || got.Reason != s.reason || got.Points != s.points {
			t.Errorf("Submit(%q, %v) = %s/%s/%d; voglio %s/%s/%d", s.claimed, s.path,
				got.Verdict, got.Reason, got.Points, s.verdict, s.reason, s.points)
		}
	}
	if l.Score() != 39 || len(l.Words()) != 3 {
		t.Fatalf("punteggio %d con %d parole, attesi 39 con 3", l.Score(), len(l.Words()))
	}
}

func TestSolve(t *testing.T) {
	g, _ := ParseGrid(testGrid)
	c := ItalianConfig()
	sol := Solve(g, c, testDict)
	var words []string
	for _, s := range sol {
		words = append(words, s.Word)
	}
	// RE è nel dizionario ma ha 2 lettere; ZEBRA e TORRE non sono nella griglia
	want := []string{"QUADRO", "CASA", "CASE", "ROMA", "SETE", "SETA", "RETE", "MANO", "LUNA", "APE", "ORA", "ORE", "TRE"}
	for _, w := range want {
		if !slices.Contains(words, w) {
			t.Errorf("il risolutore non trova %s (trovate: %v)", w, words)
		}
	}
	for _, w := range []string{"RE", "ZEBRA", "TORRE"} {
		if slices.Contains(words, w) {
			t.Errorf("il risolutore trova %s, che non dovrebbe", w)
		}
	}
	if sol[0].Word != "QUADRO" {
		t.Errorf("la parola migliore dovrebbe essere QUADRO, è %s", sol[0].Word)
	}

	l, _ := NewLink(g, c, testDict)
	l.Submit("", sol[0].Path, 0)
	missed := Missed(sol, l.Words())
	if len(missed) != len(sol)-1 || slices.ContainsFunc(missed, func(s Solution) bool { return s.Word == "QUADRO" }) {
		t.Errorf("parole mancate errate: %v", missed)
	}
}

// Proprietà: su griglie generate da semi casuali, ogni soluzione del risolutore è accettata
// dalla fase di unione con gli stessi punti, e il totale coincide.
func TestSolverAgreesWithLink(t *testing.T) {
	words := []string{"ARTE", "RETE", "TETTO", "NOTA", "NOTE", "ORA", "ORE", "TRE", "ERA", "ARE",
		"RANE", "RANA", "LANA", "LINO", "LETTO", "SALE", "SOLE", "SERA", "PANE", "CANE", "CENA",
		"QUADRO", "QUALE", "QUOTA", "ACQUA", "ANNO", "ONDA", "DONNA", "MARE", "MORE", "AMORE"}
	d := dict.FromWords(words...)
	for _, c := range configs() {
		for n := 0; n < 300; n++ {
			b, _ := NewBuild(seedN(n), c)
			for !b.Done() {
				if _, err := b.PlaceAuto(b.Next()); err != nil {
					t.Fatal(err)
				}
			}
			sol := Solve(b.Grid(), c, d)
			l, _ := NewLink(b.Grid(), c, d)
			total := 0
			for _, s := range sol {
				got := l.Submit(s.Word, s.Path, 0)
				if got.Verdict != Valid || got.Points != s.Points {
					t.Fatalf("seme %d: %s → %+v", n, s.Word, got)
				}
				total += s.Points
			}
			if l.Score() != total {
				t.Fatalf("seme %d: totale %d, atteso %d", n, l.Score(), total)
			}
		}
	}
}

func TestDecideMatch(t *testing.T) {
	cases := []struct {
		name   string
		rounds []RoundScore
		want   MatchResult
	}{
		{"2-1", []RoundScore{{100, 80}, {70, 90}, {60, 50}}, MatchResult{WinA, 2, 1, 230, 220}},
		{"B vince 2-1 con meno punti", []RoundScore{{200, 80}, {70, 90}, {60, 61}}, MatchResult{WinB, 1, 2, 330, 231}},
		{"1-1 con un pareggio, decide la somma", []RoundScore{{100, 80}, {50, 90}, {60, 60}}, MatchResult{WinB, 1, 1, 210, 230}},
		{"pareggio totale", []RoundScore{{100, 80}, {80, 100}, {60, 60}}, MatchResult{Draw, 1, 1, 240, 240}},
	}
	for _, c := range cases {
		if got := DecideMatch(c.rounds); got != c.want {
			t.Errorf("%s: %+v, voglio %+v", c.name, got, c.want)
		}
	}
}

func TestCompareWords(t *testing.T) {
	c := CompareWords([]string{"CASA", "RETE", "ORE", "PARETE"}, []string{"ORE", "TORTA", "CASA", "CASA"})
	if !slices.Equal(c.Common, []string{"CASA", "ORE"}) || !slices.Equal(c.OnlyA, []string{"PARETE", "RETE"}) ||
		!slices.Equal(c.OnlyB, []string{"TORTA"}) {
		t.Fatalf("%+v", c)
	}
}

func BenchmarkSolve(b *testing.B) {
	g, _ := ParseGrid(testGrid)
	c := ItalianConfig()
	for b.Loop() {
		Solve(g, c, testDict)
	}
}
