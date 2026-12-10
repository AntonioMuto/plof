// Package match gestisce i match 1v1 asincroni di 3 round (spec §4.1, §13.3): creazione con un
// amico o con un avversario casuale, turni alternati con scadenza, chiusura con vincitore,
// statistiche e testa a testa, resoconto affiancato (spec §3.6).
package match

// Rounds è il numero di round di un match.
const Rounds = 3

// Seat indica il giocatore: A ha creato il match, B è l'avversario.
type Seat int

const (
	SeatA Seat = 0
	SeatB Seat = 1
)

// Slot è una giocata: un giocatore, un round.
type Slot struct {
	Seat  Seat
	Round int // 1..3
}

// Order è l'ordine delle giocate, pensato per ridurre l'attesa come in Ruzzle (spec §4.1):
// A gioca il round 1; B il round 1 e il 2; A il 2 e il 3; B il 3.
var Order = [2 * Rounds]Slot{
	{SeatA, 1}, {SeatB, 1}, {SeatB, 2}, {SeatA, 2}, {SeatA, 3}, {SeatB, 3},
}

// Played dice, per ogni giocatore e round, se la giocata è conclusa.
type Played [2][Rounds]bool

// Next è la prossima giocata attesa; false se il match è completo.
func (p Played) Next() (Slot, bool) {
	for _, s := range Order {
		if !p[s.Seat][s.Round-1] {
			return s, true
		}
	}
	return Slot{}, false
}

// CanPlay dice se seat può iniziare il round adesso.
func (p Played) CanPlay(seat Seat, round int) bool {
	s, ok := p.Next()
	return ok && s.Seat == seat && s.Round == round
}

// Visible dice se viewer può vedere i risultati del round: solo dopo averlo giocato lui stesso.
func (p Played) Visible(viewer Seat, round int) bool { return p[viewer][round-1] }

// Complete dice se tutte le giocate sono concluse.
func (p Played) Complete() bool {
	_, ok := p.Next()
	return !ok
}

// Other è l'avversario.
func (s Seat) Other() Seat { return 1 - s }
