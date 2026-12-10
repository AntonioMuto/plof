package match

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/AntonioMuto/plof/backend/internal/game"
	"github.com/AntonioMuto/plof/backend/internal/rating"
)

// Matchmaking regola l'abbinamento per rating (spec §4, MUL-02). La finestra di rating accettata
// si allarga con l'attesa del match aperto; dopo OpenAfter un match casuale accetta chiunque
// (con pochi giocatori online è meglio giocare che aspettare). La Sfida a rubini resta sempre
// nella stessa fascia (spec §6.3).
type Matchmaking struct {
	Window    float64       // differenza di rating accettata subito
	PerHour   float64       // allargamento per ogni ora di attesa
	OpenAfter time.Duration // poi, nei match casuali, nessun limite
}

// DefaultMatchmaking restituisce valori iniziali da tarare.
func DefaultMatchmaking() Matchmaking {
	return Matchmaking{Window: 150, PerHour: 100, OpenAfter: 6 * time.Hour}
}

// ranked dice se il match conta per il rating: solo avversari casuali (con o senza posta).
// I match tra amici restano fuori, così due amici non possono gonfiarsi il rating a vicenda.
func ranked(m *matchRow) bool {
	return (m.Mode == "random" || m.Mode == "rubies") && m.PlayerB != nil
}

func loadRating(ctx context.Context, tx pgx.Tx, userID, lang string) (rating.Rating, time.Time, error) {
	if _, err := tx.Exec(ctx, `INSERT INTO ratings (user_id, lang) VALUES ($1, $2) ON CONFLICT DO NOTHING`, userID, lang); err != nil {
		return rating.Rating{}, time.Time{}, err
	}
	var (
		r  rating.Rating
		at time.Time
	)
	err := tx.QueryRow(ctx, `SELECT rating, rating_dev, volatility, updated_at FROM ratings
		WHERE user_id = $1 AND lang = $2 FOR UPDATE`, userID, lang).Scan(&r.R, &r.RD, &r.Vol, &at)
	return r, at, err
}

// updateRatings aggiorna il rating dei due giocatori con l'esito del match. Va chiamata nella
// transazione che chiude il match (spec §13.3).
func (s *Service) updateRatings(ctx context.Context, tx pgx.Tx, m *matchRow, o game.Outcome) error {
	if !ranked(m) {
		return nil
	}
	ids := []string{m.PlayerA, *m.PlayerB}
	if ids[0] > ids[1] { // stesso ordine di blocco per tutti: niente deadlock
		ids[0], ids[1] = ids[1], ids[0]
	}
	cur := map[string]rating.Rating{}
	now := s.now()
	for _, id := range ids {
		r, at, err := loadRating(ctx, tx, id, m.Lang)
		if err != nil {
			return err
		}
		cur[id] = s.Rating.Idle(r, now.Sub(at))
	}
	scoreA := 0.5
	switch o {
	case game.WinA:
		scoreA = 1
	case game.WinB:
		scoreA = 0
	}
	a, b := cur[m.PlayerA], cur[*m.PlayerB]
	next := map[string]rating.Rating{
		m.PlayerA:  s.Rating.Update(a, []rating.Result{{Opp: b, Score: scoreA}}),
		*m.PlayerB: s.Rating.Update(b, []rating.Result{{Opp: a, Score: 1 - scoreA}}),
	}
	for id, r := range next {
		if _, err := tx.Exec(ctx, `UPDATE ratings SET rating = $3, rating_dev = $4, volatility = $5, updated_at = $6
			WHERE user_id = $1 AND lang = $2`, id, m.Lang, r.R, r.RD, r.Vol, now); err != nil {
			return err
		}
	}
	return nil
}

// myRating è il rating del giocatore nella lingua (1500 se non ha ancora giocato).
func myRating(ctx context.Context, tx pgx.Tx, userID string, lang game.Lang) (float64, error) {
	var r float64
	err := tx.QueryRow(ctx, `SELECT coalesce((SELECT rating FROM ratings WHERE user_id = $1 AND lang = $2), 1500)`,
		userID, lang).Scan(&r)
	return r, err
}
