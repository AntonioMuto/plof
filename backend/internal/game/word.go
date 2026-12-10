package game

import (
	"errors"
	"strings"
)

var (
	ErrPathEmpty       = errors.New("game: percorso vuoto")
	ErrPathOutOfRange  = errors.New("game: cella fuori dalla griglia")
	ErrPathRepeated    = errors.New("game: cella usata due volte")
	ErrPathNotAdjacent = errors.New("game: celle non adiacenti")
	ErrPathEmptyCell   = errors.New("game: cella vuota")
)

// Trace segue un percorso sulla griglia e restituisce le tessere toccate. Il percorso deve
// passare per celle adiacenti (8 direzioni) senza riusarne nessuna (spec §3.2).
func (g *Grid) Trace(path []int) ([]Tile, error) {
	if len(path) == 0 {
		return nil, ErrPathEmpty
	}
	var used [Cells]bool
	tiles := make([]Tile, len(path))
	for k, i := range path {
		if i < 0 || i >= Cells {
			return nil, ErrPathOutOfRange
		}
		if used[i] {
			return nil, ErrPathRepeated
		}
		if k > 0 && !Adjacent(path[k-1], i) {
			return nil, ErrPathNotAdjacent
		}
		if g.cells[i] == "" {
			return nil, ErrPathEmptyCell
		}
		used[i] = true
		tiles[k] = g.cells[i]
	}
	return tiles, nil
}

// Word unisce le tessere in una parola (QU diventa due lettere).
func Word(tiles []Tile) string {
	var b strings.Builder
	for _, t := range tiles {
		b.WriteString(string(t))
	}
	return b.String()
}

// Letters conta le lettere delle tessere (QU vale 2).
func Letters(tiles []Tile) int {
	n := 0
	for _, t := range tiles {
		n += t.Letters()
	}
	return n
}

// Score calcola i punti di una parola nella modalità classica (spec §3.4): somma dei valori
// delle tessere più LengthBonusPerLetter punti per ogni lettera oltre LengthBonusAfter.
func (c *Config) Score(tiles []Tile) int {
	s := 0
	for _, t := range tiles {
		s += c.Values[t]
	}
	if n := Letters(tiles); n > c.LengthBonusAfter {
		s += (n - c.LengthBonusAfter) * c.LengthBonusPerLetter
	}
	return s
}
