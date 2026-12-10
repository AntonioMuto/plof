package game

import (
	"cmp"
	"slices"

	"github.com/AntonioMuto/plof/backend/internal/dict"
)

// Solution è una parola presente nella griglia, con un percorso che la forma.
type Solution struct {
	Word   string `json:"word"`
	Path   []int  `json:"path"`
	Points int    `json:"points"`
}

// Solve trova tutte le parole del dizionario presenti nella griglia (ricerca in profondità
// guidata dal trie). Serve per la schermata di fine round (parole totali, punteggio potenziale,
// migliori parole mancate), per i bot e per l'anti-cheat (copertura).
//
// Il risultato è ordinato per punti decrescenti, poi per parola. Per ogni parola si tiene il
// primo percorso trovato: nella modalità classica i punti non dipendono dal percorso.
func Solve(g Grid, c *Config, d *dict.Trie) []Solution {
	seen := map[string]bool{}
	var out []Solution
	var used [Cells]bool
	path := make([]int, 0, Cells)
	tiles := make([]Tile, 0, Cells)

	var visit func(cell int, node dict.Node)
	visit = func(cell int, node dict.Node) {
		t := g.cells[cell]
		if t == "" {
			return
		}
		n, ok := d.Walk(node, string(t))
		if !ok {
			return
		}
		used[cell] = true
		path = append(path, cell)
		tiles = append(tiles, t)

		if d.Terminal(n) && Letters(tiles) >= c.MinWordLetters {
			if w := Word(tiles); !seen[w] {
				seen[w] = true
				out = append(out, Solution{Word: w, Path: slices.Clone(path), Points: c.Score(tiles)})
			}
		}
		for _, nb := range neighbors[cell] {
			if !used[nb] {
				visit(nb, n)
			}
		}

		used[cell] = false
		path = path[:len(path)-1]
		tiles = tiles[:len(tiles)-1]
	}
	for cell := 0; cell < Cells; cell++ {
		visit(cell, dict.Root)
	}

	slices.SortFunc(out, func(a, b Solution) int {
		if r := cmp.Compare(b.Points, a.Points); r != 0 {
			return r
		}
		return cmp.Compare(a.Word, b.Word)
	})
	return out
}

// Missed restituisce le soluzioni non trovate dal giocatore, già ordinate per punti
// (le "migliori parole mancate" del resoconto, spec §3.5).
func Missed(all []Solution, found []Submission) []Solution {
	got := make(map[string]bool, len(found))
	for _, s := range found {
		if s.Verdict == Valid {
			got[s.Word] = true
		}
	}
	var out []Solution
	for _, s := range all {
		if !got[s.Word] {
			out = append(out, s)
		}
	}
	return out
}
