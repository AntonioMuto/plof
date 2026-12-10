package game

import (
	"errors"

	"github.com/AntonioMuto/plof/backend/internal/dict"
)

// Verdict è l'esito di una parola inviata (spec §3.2).
type Verdict string

const (
	Valid     Verdict = "valid"     // valida e nuova: punti assegnati
	Duplicate Verdict = "duplicate" // già trovata: nessun punto
	Invalid   Verdict = "invalid"   // non valida: nessun punto e nessuna penalità
)

// Reason spiega perché una parola non è valida. Sono codici stabili: il client li traduce.
type Reason string

const (
	ReasonBadPath   Reason = "bad_path"  // percorso non valido (WORD_INVALID_PATH)
	ReasonTooShort  Reason = "too_short" // meno di MinWordLetters lettere
	ReasonNotInDict Reason = "not_in_dictionary"
	ReasonMismatch  Reason = "word_mismatch" // la parola dichiarata dal client non è quella del percorso
	ReasonLate      Reason = "late"          // inviata dopo la fine del round
)

// Submission è una parola inviata e il suo esito.
type Submission struct {
	Word    string  `json:"word"`
	Path    []int   `json:"path"`
	TMs     int     `json:"t_ms"`
	Verdict Verdict `json:"verdict"`
	Reason  Reason  `json:"reason,omitempty"`
	Points  int     `json:"points"`
}

// Link è la fase di unione di un round. Il server ricontrolla ogni parola: adiacenza, celle
// non ripetute, dizionario, tempo; il punteggio lo calcola solo lui (spec §5.1).
type Link struct {
	grid  Grid
	cfg   *Config
	dict  *dict.Trie
	found map[string]bool
	valid []Submission
	score int
}

var ErrGridNotFull = errors.New("game: la griglia non è completa")

// NewLink avvia la fase di unione su una griglia completa.
func NewLink(g Grid, c *Config, d *dict.Trie) (*Link, error) {
	if !g.Full() {
		return nil, ErrGridNotFull
	}
	return &Link{grid: g, cfg: c, dict: d, found: map[string]bool{}}, nil
}

// Submit valuta una parola. claimed è la parola che il client dice di aver formato (può essere
// vuota): se non coincide con il percorso la parola è rifiutata. tMs è il momento dell'invio
// in millisecondi dall'inizio dell'unione.
func (l *Link) Submit(claimed string, path []int, tMs int) Submission {
	s := Submission{Path: append([]int(nil), path...), TMs: tMs, Verdict: Invalid}
	tiles, err := l.grid.Trace(path)
	if err != nil {
		s.Word, s.Reason = claimed, ReasonBadPath
		return s
	}
	s.Word = Word(tiles)
	switch {
	case tMs < 0 || tMs > l.cfg.LinkDurationMs+l.cfg.NetworkGraceMs:
		s.Reason = ReasonLate
	case claimed != "" && claimed != s.Word:
		s.Reason = ReasonMismatch
	case Letters(tiles) < l.cfg.MinWordLetters:
		s.Reason = ReasonTooShort
	case !l.dict.Contains(s.Word):
		s.Reason = ReasonNotInDict
	case l.found[s.Word]:
		s.Verdict = Duplicate
	default:
		s.Verdict = Valid
		s.Points = l.cfg.Score(tiles)
		l.found[s.Word] = true
		l.valid = append(l.valid, s)
		l.score += s.Points
	}
	return s
}

// Score è il punteggio ufficiale del round.
func (l *Link) Score() int { return l.score }

// Words restituisce le parole valide nell'ordine in cui sono state trovate.
func (l *Link) Words() []Submission { return append([]Submission(nil), l.valid...) }
