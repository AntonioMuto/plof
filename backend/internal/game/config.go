// Package game è il motore di Plof!: una libreria pura, senza I/O.
// Dato il seme, le pose e le parole, calcola griglia e punteggio (spec §10.4).
//
// Le regole seguono la specifica (docs/specifica.md, §3 e §4.5): griglia 5x5 a gravità,
// 25 tessere generate dal seme, unione di tessere adiacenti in 8 direzioni.
package game

import (
	"errors"
	"fmt"
)

// Tile è una tessera: una lettera A-Z oppure la tessera doppia "QU".
type Tile string

// QU è l'unica tessera da due lettere: la Q non compare mai da sola (spec §3.3).
const QU Tile = "QU"

// Letters è il numero di lettere della tessera (QU vale 2, anche per il bonus di lunghezza).
func (t Tile) Letters() int { return len(t) }

// Lang è la lingua di gioco.
type Lang string

const (
	Italian Lang = "it"
	English Lang = "en"
)

// Weight è il peso di estrazione di una tessera. Max, se > 0, limita quante volte la
// tessera può comparire in una sequenza e ha la precedenza su Config.MaxRepeat.
type Weight struct {
	Tile   Tile `json:"tile"`
	Weight int  `json:"weight"`
	Max    int  `json:"max,omitempty"`
}

// Config raccoglie i parametri di gioco di una lingua. Corrisponde a una riga della
// tabella game_config (spec §11), così si può bilanciare il gioco senza nuove release.
type Config struct {
	Lang Lang `json:"lang"`

	VowelsPerSequence int          `json:"vowels_per_sequence"` // vocali su 25 tessere
	Vowels            []Weight     `json:"vowels"`
	Consonants        []Weight     `json:"consonants"`
	MaxRepeat         int          `json:"max_repeat"` // 0 = nessun limite
	Values            map[Tile]int `json:"values"`

	MinWordLetters       int `json:"min_word_letters"`        // 3
	LengthBonusAfter     int `json:"length_bonus_after"`      // 4: il bonus parte dalla quinta lettera
	LengthBonusPerLetter int `json:"length_bonus_per_letter"` // 5

	TileTimeoutMs  int `json:"tile_timeout_ms"`  // 3000
	NetworkGraceMs int `json:"network_grace_ms"` // 1500
	LinkDurationMs int `json:"link_duration_ms"` // 90000
}

// ItalianConfig restituisce la configurazione iniziale per l'italiano (spec §3.3 e §3.4).
func ItalianConfig() *Config {
	return &Config{
		Lang:              Italian,
		VowelsPerSequence: 12,
		Vowels: []Weight{
			{Tile: "A", Weight: 117}, {Tile: "E", Weight: 118}, {Tile: "I", Weight: 113},
			{Tile: "O", Weight: 98}, {Tile: "U", Weight: 30},
		},
		Consonants: []Weight{
			{Tile: "N", Weight: 69}, {Tile: "L", Weight: 65}, {Tile: "R", Weight: 64}, {Tile: "T", Weight: 56},
			{Tile: "S", Weight: 50}, {Tile: "C", Weight: 45}, {Tile: "D", Weight: 37}, {Tile: "P", Weight: 30},
			{Tile: "M", Weight: 25}, {Tile: "V", Weight: 21}, {Tile: "G", Weight: 16}, {Tile: "Z", Weight: 12},
			{Tile: "F", Weight: 10}, {Tile: "B", Weight: 9}, {Tile: "H", Weight: 5}, {Tile: QU, Weight: 4, Max: 1},
		},
		MaxRepeat: 4,
		Values: map[Tile]int{
			"A": 1, "E": 1, "I": 1, "O": 1,
			"C": 2, "R": 2, "S": 2, "T": 2,
			"L": 3, "M": 3, "N": 3, "U": 3,
			"B": 5, "D": 5, "F": 5, "G": 5, "P": 5, "V": 5,
			"H": 8, "Z": 8, QU: 8,
		},
		MinWordLetters:       3,
		LengthBonusAfter:     4,
		LengthBonusPerLetter: 5,
		TileTimeoutMs:        3000,
		NetworkGraceMs:       1500,
		LinkDurationMs:       90000,
	}
}

// EnglishConfig restituisce la configurazione iniziale per l'inglese (spec §4.5).
// I pesi seguono le frequenze delle lettere in inglese e vanno tarati con i dati di gioco.
func EnglishConfig() *Config {
	return &Config{
		Lang:              English,
		VowelsPerSequence: 10,
		Vowels: []Weight{
			{Tile: "A", Weight: 82}, {Tile: "E", Weight: 127}, {Tile: "I", Weight: 70},
			{Tile: "O", Weight: 75}, {Tile: "U", Weight: 28},
		},
		Consonants: []Weight{
			{Tile: "T", Weight: 91}, {Tile: "N", Weight: 67}, {Tile: "S", Weight: 63}, {Tile: "H", Weight: 61},
			{Tile: "R", Weight: 60}, {Tile: "D", Weight: 43}, {Tile: "L", Weight: 40}, {Tile: "C", Weight: 28},
			{Tile: "M", Weight: 24}, {Tile: "W", Weight: 24}, {Tile: "F", Weight: 22}, {Tile: "G", Weight: 20},
			{Tile: "Y", Weight: 20}, {Tile: "P", Weight: 19}, {Tile: "B", Weight: 15}, {Tile: "V", Weight: 10},
			{Tile: "K", Weight: 8}, {Tile: "J", Weight: 2, Max: 1}, {Tile: "X", Weight: 2, Max: 1},
			{Tile: "Z", Weight: 2, Max: 1}, {Tile: QU, Weight: 2, Max: 1},
		},
		MaxRepeat: 4,
		Values: map[Tile]int{
			"A": 1, "E": 1, "I": 1, "L": 1, "N": 1, "O": 1, "R": 1, "S": 1, "T": 1, "U": 1,
			"D": 2, "G": 2,
			"B": 3, "C": 3, "M": 3, "P": 3,
			"F": 4, "H": 4, "V": 4, "W": 4, "Y": 4,
			"K": 5,
			"J": 8, "X": 8,
			QU: 10, "Z": 10,
		},
		MinWordLetters:       3,
		LengthBonusAfter:     4,
		LengthBonusPerLetter: 5,
		TileTimeoutMs:        3000,
		NetworkGraceMs:       1500,
		LinkDurationMs:       90000,
	}
}

// ConfigFor restituisce la configurazione iniziale di una lingua.
func ConfigFor(l Lang) (*Config, error) {
	switch l {
	case Italian:
		return ItalianConfig(), nil
	case English:
		return EnglishConfig(), nil
	}
	return nil, fmt.Errorf("game: lingua non supportata %q", l)
}

// Validate controlla la coerenza della configurazione. Va chiamata quando si carica
// una configurazione dal database, prima di usarla.
func (c *Config) Validate() error {
	var errs []error
	if c.VowelsPerSequence < 0 || c.VowelsPerSequence > Cells {
		errs = append(errs, fmt.Errorf("vowels_per_sequence %d fuori da 0..%d", c.VowelsPerSequence, Cells))
	}
	seen := map[Tile]bool{}
	check := func(group string, ws []Weight, need int) {
		capacity := 0
		for _, w := range ws {
			if !validTile(w.Tile) {
				errs = append(errs, fmt.Errorf("%s: tessera non valida %q", group, w.Tile))
			}
			if seen[w.Tile] {
				errs = append(errs, fmt.Errorf("%s: tessera %s ripetuta", group, w.Tile))
			}
			seen[w.Tile] = true
			if w.Weight <= 0 {
				errs = append(errs, fmt.Errorf("%s: peso di %s deve essere > 0", group, w.Tile))
			}
			if _, ok := c.Values[w.Tile]; !ok {
				errs = append(errs, fmt.Errorf("%s: manca il valore di %s", group, w.Tile))
			}
			capacity += c.maxFor(w, need)
		}
		if capacity < need {
			errs = append(errs, fmt.Errorf("%s: con i limiti di ripetizione si possono estrarre al massimo %d tessere, ne servono %d", group, capacity, need))
		}
	}
	check("vowels", c.Vowels, c.VowelsPerSequence)
	check("consonants", c.Consonants, Cells-c.VowelsPerSequence)
	if c.MinWordLetters < 2 {
		errs = append(errs, errors.New("min_word_letters deve essere almeno 2"))
	}
	if c.LengthBonusAfter < 0 || c.LengthBonusPerLetter < 0 {
		errs = append(errs, errors.New("bonus di lunghezza negativo"))
	}
	if c.TileTimeoutMs <= 0 || c.LinkDurationMs <= 0 || c.NetworkGraceMs < 0 {
		errs = append(errs, errors.New("tempi non validi"))
	}
	return errors.Join(errs...)
}

// maxFor è il numero massimo di copie di una tessera in una sequenza.
func (c *Config) maxFor(w Weight, fallback int) int {
	if w.Max > 0 {
		return w.Max
	}
	if c.MaxRepeat > 0 {
		return c.MaxRepeat
	}
	return fallback
}

func validTile(t Tile) bool {
	if t == QU {
		return true
	}
	return len(t) == 1 && t[0] >= 'A' && t[0] <= 'Z' && t[0] != 'Q'
}
