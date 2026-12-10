package match

import (
	"context"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5"

	"github.com/AntonioMuto/plof/backend/internal/game"
	"github.com/AntonioMuto/plof/backend/internal/play"
)

// finalize chiude un match completo: vincitore (spec §4.1), statistiche e testa a testa,
// tutto nella stessa transazione (spec §11).
// TODO: rubini (spec §6.2), rating Glicko-2 per i match casuali, notifiche push.
func (s *Service) finalize(ctx context.Context, tx pgx.Tx, m *matchRow) error {
	plays, err := loadPlays(ctx, tx, m.ID, m)
	if err != nil {
		return err
	}
	var scores [Rounds]game.RoundScore
	for _, p := range plays {
		if p.Seat == SeatA {
			scores[p.Round-1].A = p.Score
		} else {
			scores[p.Round-1].B = p.Score
		}
	}
	res := game.DecideMatch(scores[:])
	var winner *string
	switch res.Outcome {
	case game.WinA:
		winner = &m.PlayerA
	case game.WinB:
		winner = m.PlayerB
	}
	if _, err := tx.Exec(ctx, `UPDATE matches SET status = 'finished', winner = $2, rounds_a = $3, rounds_b = $4,
		finished_at = now() WHERE id = $1`, m.ID, winner, res.RoundsA, res.RoundsB); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM turns WHERE match_id = $1`, m.ID); err != nil {
		return err
	}
	for _, seat := range []Seat{SeatA, SeatB} {
		st := statsFor(plays, seat)
		st.outcome(res.Outcome, seat)
		if err := addStats(ctx, tx, m.player(seat), m.Lang, st); err != nil {
			return err
		}
	}
	return addHeadToHead(ctx, tx, m, res.Outcome)
}

type statDelta struct {
	wins, losses, draws int
	bestRound, match    int
	words, rounds       int
	points              int
	longest, best       string
	bestPoints          int
}

func (d *statDelta) outcome(o game.Outcome, seat Seat) {
	switch {
	case o == game.Draw:
		d.draws = 1
	case (o == game.WinA) == (seat == SeatA):
		d.wins = 1
	default:
		d.losses = 1
	}
}

func statsFor(plays []playRow, seat Seat) statDelta {
	var d statDelta
	for _, p := range plays {
		if p.Seat != seat || !p.Done {
			continue
		}
		d.rounds++
		d.points += p.Score
		d.match += p.Score
		d.bestRound = max(d.bestRound, p.Score)
		d.words += len(p.Words)
		for _, w := range p.Words {
			if len(w.Word) > len(d.longest) {
				d.longest = w.Word
			}
			if w.Points > d.bestPoints {
				d.best, d.bestPoints = w.Word, w.Points
			}
		}
	}
	return d
}

func addStats(ctx context.Context, tx pgx.Tx, userID, lang string, d statDelta) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO user_stats (user_id, lang, matches, wins, losses, draws, best_round_score, best_match_score,
			words_total, rounds_total, points_total, longest_word, best_word, best_word_points)
		VALUES ($1, $2, 1, $3, $4, $5, $6, $7, $8, $9, $10, NULLIF($11, ''), NULLIF($12, ''), $13)
		ON CONFLICT (user_id, lang) DO UPDATE SET
			matches = user_stats.matches + 1,
			wins = user_stats.wins + EXCLUDED.wins,
			losses = user_stats.losses + EXCLUDED.losses,
			draws = user_stats.draws + EXCLUDED.draws,
			best_round_score = GREATEST(user_stats.best_round_score, EXCLUDED.best_round_score),
			best_match_score = GREATEST(user_stats.best_match_score, EXCLUDED.best_match_score),
			words_total = user_stats.words_total + EXCLUDED.words_total,
			rounds_total = user_stats.rounds_total + EXCLUDED.rounds_total,
			points_total = user_stats.points_total + EXCLUDED.points_total,
			longest_word = CASE WHEN length(coalesce(EXCLUDED.longest_word, '')) > length(coalesce(user_stats.longest_word, ''))
				THEN EXCLUDED.longest_word ELSE user_stats.longest_word END,
			best_word = CASE WHEN EXCLUDED.best_word_points > user_stats.best_word_points
				THEN EXCLUDED.best_word ELSE user_stats.best_word END,
			best_word_points = GREATEST(user_stats.best_word_points, EXCLUDED.best_word_points)`,
		userID, lang, d.wins, d.losses, d.draws, d.bestRound, d.match, d.words, d.rounds, d.points,
		d.longest, d.best, d.bestPoints)
	return err
}

func addHeadToHead(ctx context.Context, tx pgx.Tx, m *matchRow, o game.Outcome) error {
	if m.PlayerB == nil {
		return nil
	}
	a, b := m.PlayerA, *m.PlayerB
	winsFirst, winsSecond, draws := 0, 0, 0
	switch o {
	case game.WinA:
		winsFirst = 1
	case game.WinB:
		winsSecond = 1
	default:
		draws = 1
	}
	if a > b { // la riga ha sempre user_a < user_b
		a, b = b, a
		winsFirst, winsSecond = winsSecond, winsFirst
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO head_to_head (user_a, user_b, wins_a, wins_b, draws, last_match) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (user_a, user_b) DO UPDATE SET wins_a = head_to_head.wins_a + EXCLUDED.wins_a,
			wins_b = head_to_head.wins_b + EXCLUDED.wins_b, draws = head_to_head.draws + EXCLUDED.draws,
			last_match = EXCLUDED.last_match`, a, b, winsFirst, winsSecond, draws, m.ID)
	return err
}

// ExpireDue chiude i match con il turno scaduto (spec §4.1): chi non ha giocato in tempo perde.
// Un match in cui l'avversario non è mai entrato scade senza vincitore. Restituisce quanti match ha chiuso.
func (s *Service) ExpireDue(ctx context.Context) (int, error) {
	n := 0
	for {
		done := false
		err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
			var matchID, inactive string
			err := tx.QueryRow(ctx, `SELECT t.match_id::text, t.user_id::text FROM turns t
				JOIN matches m ON m.id = t.match_id
				WHERE t.due_at < $1 AND m.status IN ('pending', 'active')
				ORDER BY t.due_at LIMIT 1 FOR UPDATE OF m SKIP LOCKED`, s.now()).Scan(&matchID, &inactive)
			if errors.Is(err, pgx.ErrNoRows) {
				done = true
				return nil
			}
			if err != nil {
				return err
			}
			m, err := lockMatch(ctx, tx, matchID, "")
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `DELETE FROM turns WHERE match_id = $1`, matchID); err != nil {
				return err
			}
			loser := m.seat(inactive)
			if m.Status == "pending" {
				// l'avversario non è mai entrato nel match (invito non accettato o casuale in
				// attesa): nessun vincitore, nessuna statistica
				_, err := tx.Exec(ctx, `UPDATE matches SET status = 'expired', finished_at = now() WHERE id = $1`, matchID)
				return err
			}
			winner := m.player(loser.Other())
			if _, err := tx.Exec(ctx, `UPDATE matches SET status = 'expired', winner = $2, finished_at = now() WHERE id = $1`,
				matchID, winner); err != nil {
				return err
			}
			plays, err := loadPlays(ctx, tx, matchID, m)
			if err != nil {
				return err
			}
			o := game.WinA
			if loser == SeatA {
				o = game.WinB
			}
			for _, seat := range []Seat{SeatA, SeatB} {
				d := statsFor(plays, seat)
				d.outcome(o, seat)
				if err := addStats(ctx, tx, m.player(seat), m.Lang, d); err != nil {
					return err
				}
			}
			n++
			return addHeadToHead(ctx, tx, m, o)
		})
		if err != nil || done {
			return n, err
		}
	}
}

// SettleStalePlays chiude d'ufficio i round dei match avviati e mai chiusi (app chiusa a metà):
// il round vale con le parole già inviate. Restituisce quanti round ha chiuso.
func (s *Service) SettleStalePlays(ctx context.Context) (int, error) {
	rows, err := s.pool.Query(ctx, `SELECT p.id::text, p.user_id::text FROM round_plays p
		WHERE p.status <> 'done' AND p.round_id IS NOT NULL AND p.started_at < $1 LIMIT 200`,
		s.now().Add(-s.StaleAfter))
	if err != nil {
		return 0, err
	}
	type stale struct{ id, user string }
	var list []stale
	for rows.Next() {
		var x stale
		if err := rows.Scan(&x.id, &x.user); err != nil {
			rows.Close()
			return 0, err
		}
		list = append(list, x)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	n := 0
	for _, x := range list {
		_, err := s.play.Finish(ctx, x.user, x.id)
		if errors.Is(err, play.ErrNotFound) {
			err = s.settleLost(ctx, x.id)
		}
		if err != nil {
			slog.ErrorContext(ctx, "chiusura round abbandonato", "play", x.id, "err", err)
			continue
		}
		n++
	}
	return n, nil
}
