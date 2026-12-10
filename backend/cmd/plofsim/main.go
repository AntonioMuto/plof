// plofsim genera griglie con pose automatiche e, se gli si passa un elenco di parole,
// le risolve. Serve per provare il motore e per tarare pesi e distribuzione delle lettere
// (spec §3.3 e §16: parole possibili per griglia).
//
//	go run ./cmd/plofsim -lang it
//	go run ./cmd/plofsim -lang it -dict parole.txt -seed <64 cifre esadecimali>
//	go run ./cmd/plofsim -lang it -dict parole.txt -n 1000      # statistiche su 1000 griglie
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"time"

	"github.com/AntonioMuto/plof/backend/internal/dict"
	"github.com/AntonioMuto/plof/backend/internal/game"
)

func main() {
	lang := flag.String("lang", "it", "lingua di gioco: it o en")
	seedHex := flag.String("seed", "", "seme in esadecimale (64 cifre); vuoto = casuale")
	dictPath := flag.String("dict", "", "elenco di parole, una per riga")
	n := flag.Int("n", 1, "numero di griglie da generare")
	top := flag.Int("top", 15, "parole migliori da mostrare per griglia")
	flag.Parse()

	cfg, err := game.ConfigFor(game.Lang(*lang))
	if err != nil {
		log.Fatal(err)
	}
	if err := cfg.Validate(); err != nil {
		log.Fatal(err)
	}

	var d *dict.Trie
	if *dictPath != "" {
		f, err := os.Open(*dictPath)
		if err != nil {
			log.Fatal(err)
		}
		start := time.Now()
		var st dict.LoadStats
		d, st, err = dict.Load(f, dict.LoadOptions{MinLen: cfg.MinWordLetters})
		f.Close()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("dizionario: %d parole, %d nodi, caricato in %v (scartate: %d non valide, %d per lunghezza, %d doppie)\n\n",
			d.Len(), d.Nodes(), time.Since(start).Round(time.Millisecond), st.Rejected, st.OutOfRange, st.Duplicates)
	}

	var counts, points []int
	for i := 0; i < *n; i++ {
		seed, err := pickSeed(*seedHex, i)
		if err != nil {
			log.Fatal(err)
		}
		b, err := game.NewBuild(seed, cfg)
		if err != nil {
			log.Fatal(err)
		}
		for !b.Done() {
			if _, err := b.PlaceAuto(b.Next()); err != nil {
				log.Fatal(err)
			}
		}
		g := b.Grid()
		if *n == 1 {
			fmt.Printf("seme %s\n\n%s\n", seed.Hex(), g)
		}
		if d == nil {
			continue
		}
		sol := game.Solve(g, cfg, d)
		total := 0
		for _, s := range sol {
			total += s.Points
		}
		counts = append(counts, len(sol))
		points = append(points, total)
		if *n == 1 {
			fmt.Printf("%d parole, %d punti possibili\n", len(sol), total)
			for _, s := range sol[:min(*top, len(sol))] {
				fmt.Printf("  %-12s %3d\n", s.Word, s.Points)
			}
		}
	}
	if *n > 1 && d != nil {
		fmt.Printf("%d griglie\n", *n)
		fmt.Printf("parole per griglia: %s\n", summary(counts))
		fmt.Printf("punti possibili:    %s\n", summary(points))
	}
}

func pickSeed(h string, i int) (game.Seed, error) {
	if h != "" && i == 0 {
		return game.ParseSeed(h)
	}
	return game.NewSeed()
}

func summary(xs []int) string {
	s := slices.Clone(xs)
	slices.Sort(s)
	sum := 0
	for _, x := range s {
		sum += x
	}
	q := func(p float64) int { return s[int(p*float64(len(s)-1))] }
	return fmt.Sprintf("min %d · p10 %d · mediana %d · media %d · p90 %d · max %d",
		s[0], q(0.1), q(0.5), sum/len(s), q(0.9), s[len(s)-1])
}
