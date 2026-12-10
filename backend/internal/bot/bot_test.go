package bot

import (
	"strings"
	"testing"

	"github.com/AntonioMuto/plof/backend/internal/dict"
	"github.com/AntonioMuto/plof/backend/internal/game"
)

var testDict = dict.FromWords(strings.Fields(`
	are ora ore era tre rete arte nota note oro ira ire ali ala alto alte rana rane lana lino
	letto sale sole sera pane cane cena dente denti ente enti anno onda donna mare more amore
	tana tane toni tono nero neri nera lento lenta lente lenti sana sano sani rosa rose riso
	orto orti odio ode odi ago ape api ara aria arie ieri iena oasi asta aste asti oste oca
	otto tetto toro tori tira tiro tra rio noi nei nel notte seta sete sotto ratto latte lato
	lati dito dita data date dati dado dadi casa case cosa cose rete reti mano meno mente
	tenore tesoro teatro castello cantare cantore lettore lettera ritorno sentiero stazione
	torre tetti sono sera serata seno sale salto saltare tanto tonno torta torte vino vena
	vela vele velo verde vero vera vere vento venti vita vite voce voto volo volta molto
	monte monti mondo nonno nonna anima animale arena aereo aroma asino ostia ostile`)...)

func seeds(n int) []game.Seed {
	out := make([]game.Seed, n)
	for i := range out {
		copy(out[i][:], []byte("bot-test-seed-00000000000000000"))
		out[i][30] = byte(i)
		out[i][29] = byte(i >> 8)
	}
	return out
}

func TestCatalog(t *testing.T) {
	ids := map[string]bool{}
	for _, lang := range []game.Lang{game.Italian, game.English} {
		levels := map[int]bool{}
		for _, p := range Catalog {
			if p.Lang != lang {
				continue
			}
			if ids[p.ID] {
				t.Errorf("id ripetuto %s", p.ID)
			}
			ids[p.ID] = true
			levels[p.Level] = true
			if p.Coverage[0] <= 0 || p.Coverage[1] < p.Coverage[0] || !strings.Contains(p.Name, " ") {
				t.Errorf("profilo %s non valido: %+v", p.ID, p)
			}
		}
		for l := 1; l <= MaxLevel; l++ {
			if !levels[l] {
				t.Errorf("%s: manca il livello %d", lang, l)
			}
		}
	}
	if p, ok := ByID("nonna-rina"); !ok || p.Level != 2 {
		t.Errorf("ByID: %+v %v", p, ok)
	}
}

func TestPlayIsValidAndDeterministic(t *testing.T) {
	cfg := game.ItalianConfig()
	for _, p := range Catalog[:MaxLevel] {
		for _, seed := range seeds(5) {
			r1, err := Play(p, seed, cfg, testDict)
			if err != nil {
				t.Fatal(err)
			}
			r2, _ := Play(p, seed, cfg, testDict)
			if r1.Score != r2.Score || len(r1.Words) != len(r2.Words) || strings.Join(tiles(r1.Grid), "") != strings.Join(tiles(r2.Grid), "") {
				t.Fatalf("%s: non deterministico", p.ID)
			}
			// stessa sequenza del giocatore: la griglia è una permutazione delle tessere del seme
			if len(r1.Placements) != game.Cells {
				t.Fatalf("%s: %d pose", p.ID, len(r1.Placements))
			}
			g, err := game.GridFromTiles(r1.Grid)
			if err != nil {
				t.Fatal(err)
			}
			score, last := 0, 0
			for _, w := range r1.Words {
				tr, err := g.Trace(w.Path)
				if err != nil || game.Word(tr) != w.Word || !testDict.Contains(w.Word) {
					t.Fatalf("%s: parola %q non valida (%v)", p.ID, w.Word, err)
				}
				if w.TMs < last+1500 || w.TMs > cfg.LinkDurationMs {
					t.Fatalf("%s: tempi %d dopo %d", p.ID, w.TMs, last)
				}
				last = w.TMs
				score += w.Points
			}
			if score != r1.Score {
				t.Fatalf("%s: punti %d, somma %d", p.ID, r1.Score, score)
			}
			if r1.Possible > 0 && len(r1.Words) == 0 {
				t.Fatalf("%s: nessuna parola su %d", p.ID, r1.Possible)
			}
		}
	}
}

func tiles(ts []game.Tile) []string {
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = string(t)
	}
	return out
}

// I livelli alti costruiscono griglie migliori e trovano più punti.
func TestLevelsGetStronger(t *testing.T) {
	cfg := game.ItalianConfig()
	var possible, score [MaxLevel + 1]float64
	ss := seeds(40)
	for _, p := range Catalog[:MaxLevel] {
		for _, seed := range ss {
			r, err := Play(p, seed, cfg, testDict)
			if err != nil {
				t.Fatal(err)
			}
			possible[p.Level] += float64(r.Possible) / float64(len(ss))
			score[p.Level] += float64(r.Score) / float64(len(ss))
		}
	}
	t.Logf("parole possibili per livello: %.1f", possible[1:])
	t.Logf("punti medi per livello: %.1f", score[1:])
	if possible[3] <= possible[1] || possible[6] <= possible[2] {
		t.Errorf("le strategie non migliorano la griglia: %.1f", possible[1:])
	}
	for l := 2; l <= MaxLevel; l++ {
		if score[l] < score[l-1] {
			t.Errorf("livello %d più debole del %d: %.1f < %.1f", l, l-1, score[l], score[l-1])
		}
	}
}

func BenchmarkPlayLevel6(b *testing.B) {
	cfg := game.ItalianConfig()
	p, _ := ByID("professore")
	seed := seeds(1)[0]
	for b.Loop() {
		if _, err := Play(p, seed, cfg, testDict); err != nil {
			b.Fatal(err)
		}
	}
}
