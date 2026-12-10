package game

import (
	"errors"
	"fmt"
)

var (
	ErrBuildDone     = errors.New("game: tutte le tessere sono già state posate")
	ErrWrongIndex    = errors.New("game: indice della tessera non atteso")
	ErrNoFreeColumns = errors.New("game: nessuna colonna libera")
)

// Placement è la posa di una tessera.
type Placement struct {
	Index  int  `json:"index"`          // posizione nella sequenza (0..24)
	Column int  `json:"column"`         // colonna scelta (o estratta, se automatica)
	Cell   int  `json:"cell"`           // cella occupata
	Auto   bool `json:"auto,omitempty"` // posa automatica per tempo scaduto
}

// Build è la fase di costruzione di un round (spec §3.1).
//
// Il motore non misura il tempo: è il servizio a decidere, con l'ora di rivelazione della
// tessera, se chiamare Place (in tempo) o PlaceAuto (oltre 3 s + tolleranza).
type Build struct {
	seed       Seed
	seq        []Tile
	grid       Grid
	placements []Placement
}

// NewBuild avvia la costruzione: genera la sequenza dal seme.
func NewBuild(seed Seed, c *Config) (*Build, error) {
	seq, err := Sequence(seed, c)
	if err != nil {
		return nil, err
	}
	return &Build{seed: seed, seq: seq}, nil
}

// ReplayBuild ricostruisce una costruzione dalle pose salvate (es. dopo un riavvio del server
// o per l'audit di una partita) e controlla che siano coerenti.
func ReplayBuild(seed Seed, c *Config, ps []Placement) (*Build, error) {
	b, err := NewBuild(seed, c)
	if err != nil {
		return nil, err
	}
	for _, p := range ps {
		var got Placement
		if p.Auto {
			got, err = b.PlaceAuto(p.Index)
		} else {
			got, err = b.Place(p.Index, p.Column)
		}
		if err != nil {
			return nil, fmt.Errorf("game: replay posa %d: %w", p.Index, err)
		}
		if got != p {
			return nil, fmt.Errorf("game: replay posa %d: attesa %+v, ottenuta %+v", p.Index, p, got)
		}
	}
	return b, nil
}

// Next è l'indice della prossima tessera da posare (25 a costruzione finita).
func (b *Build) Next() int { return len(b.placements) }

// Done dice se la griglia è completa.
func (b *Build) Done() bool { return b.Next() == Cells }

// Current è la tessera da posare adesso.
func (b *Build) Current() (Tile, bool) { return b.tile(b.Next()) }

// Preview è l'unica tessera successiva visibile al giocatore (anteprima di 1).
func (b *Build) Preview() (Tile, bool) { return b.tile(b.Next() + 1) }

// Revealed restituisce le tessere che il client può conoscere in questo momento: quelle già
// posate, la corrente e la successiva. Il resto della sequenza resta sul server (spec §5.1).
func (b *Build) Revealed() []Tile {
	n := min(b.Next()+2, Cells)
	return append([]Tile(nil), b.seq[:n]...)
}

func (b *Build) tile(i int) (Tile, bool) {
	if i >= Cells {
		return "", false
	}
	return b.seq[i], true
}

// Place posa la tessera index nella colonna col. index deve essere quello atteso (Next):
// protegge dai messaggi ripetuti o fuori ordine (spec §15, replay).
func (b *Build) Place(index, col int) (Placement, error) {
	if err := b.checkIndex(index); err != nil {
		return Placement{}, err
	}
	cell, err := b.grid.Drop(col, b.seq[index])
	if err != nil {
		return Placement{}, err
	}
	p := Placement{Index: index, Column: col, Cell: cell}
	b.placements = append(b.placements, p)
	return p, nil
}

// PlaceAuto posa la tessera index in una colonna libera estratta dal seme. L'estrazione
// dipende solo da seme e indice, quindi è riproducibile e uguale anche ripetendo il replay.
func (b *Build) PlaceAuto(index int) (Placement, error) {
	if err := b.checkIndex(index); err != nil {
		return Placement{}, err
	}
	free := b.grid.FreeColumns()
	if len(free) == 0 {
		return Placement{}, ErrNoFreeColumns
	}
	col := free[b.seed.stream("auto", uint64(index)).intn(len(free))]
	cell, err := b.grid.Drop(col, b.seq[index])
	if err != nil {
		return Placement{}, err
	}
	p := Placement{Index: index, Column: col, Cell: cell, Auto: true}
	b.placements = append(b.placements, p)
	return p, nil
}

func (b *Build) checkIndex(index int) error {
	if b.Done() {
		return ErrBuildDone
	}
	if index != b.Next() {
		return fmt.Errorf("%w: ricevuto %d, atteso %d", ErrWrongIndex, index, b.Next())
	}
	return nil
}

// Grid restituisce la griglia attuale.
func (b *Build) Grid() Grid { return b.grid }

// Placements restituisce le pose fatte finora.
func (b *Build) Placements() []Placement { return append([]Placement(nil), b.placements...) }
