package game

import (
	"errors"
	"fmt"
	"strings"
)

const (
	// Size è il lato della griglia.
	Size = 5
	// Cells è il numero di celle, e quindi di tessere per round.
	Cells = Size * Size
)

var (
	ErrColumnOutOfRange = errors.New("game: colonna fuori dalla griglia")
	ErrColumnFull       = errors.New("game: colonna piena")
)

// Grid è la griglia 5x5. La cella i sta alla riga i/Size (0 = in alto) e colonna i%Size.
// Una cella vuota ha Tile "".
type Grid struct {
	cells [Cells]Tile
}

// Cell restituisce l'indice di una cella.
func Cell(row, col int) int { return row*Size + col }

// At restituisce la tessera nella cella i.
func (g *Grid) At(i int) Tile { return g.cells[i] }

// Height è il numero di tessere nella colonna col.
func (g *Grid) Height(col int) int {
	h := 0
	for row := Size - 1; row >= 0 && g.cells[Cell(row, col)] != ""; row-- {
		h++
	}
	return h
}

// Drop fa cadere t nella colonna col: la tessera si ferma nella cella libera più in basso.
// Restituisce l'indice della cella occupata.
func (g *Grid) Drop(col int, t Tile) (int, error) {
	if col < 0 || col >= Size {
		return 0, ErrColumnOutOfRange
	}
	h := g.Height(col)
	if h == Size {
		return 0, ErrColumnFull
	}
	i := Cell(Size-1-h, col)
	g.cells[i] = t
	return i, nil
}

// FreeColumns restituisce le colonne non piene, in ordine.
func (g *Grid) FreeColumns() []int {
	var out []int
	for col := 0; col < Size; col++ {
		if g.cells[Cell(0, col)] == "" {
			out = append(out, col)
		}
	}
	return out
}

// Full dice se la griglia è completa.
func (g *Grid) Full() bool {
	for _, t := range g.cells {
		if t == "" {
			return false
		}
	}
	return true
}

// Tiles restituisce una copia delle celle.
func (g *Grid) Tiles() [Cells]Tile { return g.cells }

// GridFromTiles costruisce una griglia già piena (per i test, per ricostruire un round salvato
// o per l'allenamento con griglie note).
func GridFromTiles(tiles []Tile) (Grid, error) {
	var g Grid
	if len(tiles) != Cells {
		return g, fmt.Errorf("game: servono %d tessere, ne ho %d", Cells, len(tiles))
	}
	for i, t := range tiles {
		if !validTile(t) {
			return g, fmt.Errorf("game: tessera non valida %q in posizione %d", t, i)
		}
		g.cells[i] = t
	}
	return g, nil
}

// ParseGrid legge una griglia scritta riga per riga, con le tessere separate da spazi
// (es. "C A S A R / ..."); "/" o un a capo separano le righe. Comodo nei test.
func ParseGrid(s string) (Grid, error) {
	s = strings.ReplaceAll(s, "/", " ")
	var tiles []Tile
	for _, f := range strings.Fields(s) {
		tiles = append(tiles, Tile(strings.ToUpper(f)))
	}
	return GridFromTiles(tiles)
}

// String mostra la griglia su 5 righe; le celle vuote sono ".".
func (g Grid) String() string {
	var b strings.Builder
	for row := 0; row < Size; row++ {
		for col := 0; col < Size; col++ {
			t := g.cells[Cell(row, col)]
			if t == "" {
				t = "."
			}
			fmt.Fprintf(&b, "%-3s", t)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// neighbors[i] sono le celle adiacenti a i nelle 8 direzioni.
var neighbors = func() (n [Cells][]int) {
	for i := 0; i < Cells; i++ {
		r, c := i/Size, i%Size
		for dr := -1; dr <= 1; dr++ {
			for dc := -1; dc <= 1; dc++ {
				rr, cc := r+dr, c+dc
				if (dr != 0 || dc != 0) && rr >= 0 && rr < Size && cc >= 0 && cc < Size {
					n[i] = append(n[i], Cell(rr, cc))
				}
			}
		}
	}
	return
}()

// Neighbors restituisce le celle adiacenti a i (diagonali comprese). Da non modificare.
func Neighbors(i int) []int { return neighbors[i] }

// Adjacent dice se le celle a e b si toccano (diagonali comprese).
func Adjacent(a, b int) bool {
	ra, ca, rb, cb := a/Size, a%Size, b/Size, b%Size
	return a != b && abs(ra-rb) <= 1 && abs(ca-cb) <= 1
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
