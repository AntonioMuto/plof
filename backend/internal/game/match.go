package game

import "slices"

// Outcome è l'esito di un round o di un match dal punto di vista del giocatore A.
type Outcome string

const (
	WinA Outcome = "a"
	WinB Outcome = "b"
	Draw Outcome = "draw"
)

// RoundScore sono i punti dei due giocatori in un round.
type RoundScore struct {
	A int `json:"a"`
	B int `json:"b"`
}

// Winner: il round lo vince chi fa più punti.
func (r RoundScore) Winner() Outcome {
	switch {
	case r.A > r.B:
		return WinA
	case r.B > r.A:
		return WinB
	}
	return Draw
}

// MatchResult riassume un match.
type MatchResult struct {
	Outcome Outcome `json:"outcome"`
	RoundsA int     `json:"rounds_a"` // round vinti da A (es. 2-1)
	RoundsB int     `json:"rounds_b"`
	PointsA int     `json:"points_a"`
	PointsB int     `json:"points_b"`
}

// DecideMatch applica le regole di vittoria (spec §4.1): vince chi vince più round; a parità
// di round vinti decide la somma dei punti; se anche quella è pari, il match è pari.
func DecideMatch(rounds []RoundScore) MatchResult {
	var m MatchResult
	for _, r := range rounds {
		m.PointsA += r.A
		m.PointsB += r.B
		switch r.Winner() {
		case WinA:
			m.RoundsA++
		case WinB:
			m.RoundsB++
		}
	}
	switch {
	case m.RoundsA > m.RoundsB:
		m.Outcome = WinA
	case m.RoundsB > m.RoundsA:
		m.Outcome = WinB
	case m.PointsA > m.PointsB:
		m.Outcome = WinA
	case m.PointsB > m.PointsA:
		m.Outcome = WinB
	default:
		m.Outcome = Draw
	}
	return m
}

// Comparison divide le parole dei due giocatori per il resoconto animato (spec §3.6).
type Comparison struct {
	Common []string `json:"common"`
	OnlyA  []string `json:"only_a"`
	OnlyB  []string `json:"only_b"`
}

// CompareWords confronta le parole trovate da A e da B. Ogni elenco è ordinato alfabeticamente;
// il servizio può riordinarlo per punti o lunghezza.
func CompareWords(a, b []string) Comparison {
	inA := make(map[string]bool, len(a))
	for _, w := range a {
		inA[w] = true
	}
	inB := make(map[string]bool, len(b))
	for _, w := range b {
		inB[w] = true
	}
	var c Comparison
	for w := range inA {
		if inB[w] {
			c.Common = append(c.Common, w)
		} else {
			c.OnlyA = append(c.OnlyA, w)
		}
	}
	for w := range inB {
		if !inA[w] {
			c.OnlyB = append(c.OnlyB, w)
		}
	}
	slices.Sort(c.Common)
	slices.Sort(c.OnlyA)
	slices.Sort(c.OnlyB)
	return c
}
