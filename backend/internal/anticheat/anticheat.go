// Package anticheat contiene i controlli sui round giocati per riconoscere i risolutori
// automatici (spec §5.2): velocità, copertura delle parole possibili, intervalli tra le parole.
//
// I controlli segnalano; la decisione (escludere dalla classifica, revisione, ban) spetta a chi
// li usa. Le soglie sono prudenti: un falso positivo toglie un premio a un giocatore onesto.
package anticheat

import (
	"slices"

	"github.com/AntonioMuto/plof/backend/internal/play"
)

// Rules sono le soglie dei controlli.
type Rules struct {
	MinWords       int     // sotto questo numero di parole non si giudica
	MaxCoverage    float64 // parole trovate / parole possibili
	MaxWordsPerSec float64 // sul round intero (90 s)
	MinGapMs       int     // intervallo minimo credibile tra due parole consecutive
	MaxFastGaps    int     // quanti intervalli sotto MinGapMs si tollerano
	RoundMs        int
}

// DefaultRules: un umano raramente supera il 30-40% delle parole possibili in 90 s (spec §5.2).
func DefaultRules() Rules {
	return Rules{MinWords: 10, MaxCoverage: 0.6, MaxWordsPerSec: 1.2, MinGapMs: 250, MaxFastGaps: 3, RoundMs: 90_000}
}

// Verdict è l'esito dei controlli.
type Verdict struct {
	Suspicious bool     `json:"suspicious"`
	Reasons    []string `json:"reasons,omitempty"` // coverage, speed, gaps
}

// Check valuta le parole valide di un round; possible è il numero di parole presenti nella griglia.
func (r Rules) Check(words []play.Word, possible int) Verdict {
	var v Verdict
	if len(words) < r.MinWords {
		return v
	}
	if possible > 0 && float64(len(words))/float64(possible) > r.MaxCoverage {
		v.Reasons = append(v.Reasons, "coverage")
	}
	if float64(len(words))/(float64(r.RoundMs)/1000) > r.MaxWordsPerSec {
		v.Reasons = append(v.Reasons, "speed")
	}
	ts := make([]int, len(words))
	for i, w := range words {
		ts[i] = w.TMs
	}
	slices.Sort(ts)
	fast := 0
	for i := 1; i < len(ts); i++ {
		if ts[i]-ts[i-1] < r.MinGapMs {
			fast++
		}
	}
	if fast > r.MaxFastGaps {
		v.Reasons = append(v.Reasons, "gaps")
	}
	v.Suspicious = len(v.Reasons) > 0
	return v
}
