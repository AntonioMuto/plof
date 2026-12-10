package match

import (
	"context"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5"

	"github.com/AntonioMuto/plof/backend/internal/game"
	"github.com/AntonioMuto/plof/backend/internal/notify"
	"github.com/AntonioMuto/plof/backend/internal/play"
	"github.com/AntonioMuto/plof/backend/internal/progress"
	"github.com/AntonioMuto/plof/backend/internal/wallet"
)

// finalize chiude un match completo: vincitore (spec §4.1), statistiche e testa a testa,
// tutto nella stessa transazione (spec §11).
func (s *Service) finalize(ctx context.Context, tx pgx.Tx, m *matchRow, actor string) error {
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
	if err := s.progress(ctx, tx, m, res.Outcome); err != nil {
		return err
	}
	if m.Mode == "bot" {
		// i match contro il computer restano fuori da statistiche e testa a testa (spec §11)
		return s.rewardBot(ctx, tx, m, res.Outcome)
	}
	if err := s.notifyResult(ctx, tx, m, res, actor); err != nil {
		return err
	}
	for _, seat := range []Seat{SeatA, SeatB} {
		st := statsFor(plays, seat)
		st.outcome(res.Outcome, seat)
		if err := addStats(ctx, tx, m.player(seat), m.Lang, st); err != nil {
			return err
		}
	}
	if err := addHeadToHead(ctx, tx, m, res.Outcome); err != nil {
		return err
	}
	if err := s.updateRatings(ctx, tx, m, res.Outcome); err != nil {
		return err
	}
	if m.Stake > 0 {
		return s.settleStakes(ctx, tx, m, res.Outcome) // nella Sfida a rubini conta solo il piatto
	}
	return s.reward(ctx, tx, m, res.Outcome)
}

// progress assegna esperienza e obiettivi di fine match ai giocatori umani.
func (s *Service) progress(ctx context.Context, tx pgx.Tx, m *matchRow, o game.Outcome) error {
	botLevel := 0
	if m.Mode == "bot" && m.PlayerB != nil {
		if err := tx.QueryRow(ctx, `SELECT coalesce(bot_level, 0) FROM users WHERE id = $1`, *m.PlayerB).Scan(&botLevel); err != nil {
			return err
		}
	}
	for _, seat := range []Seat{SeatA, SeatB} {
		uid := m.player(seat)
		if uid == "" || (m.Mode == "bot" && seat == SeatB) {
			continue
		}
		r := progress.Draw
		switch {
		case o == game.WinA && seat == SeatA, o == game.WinB && seat == SeatB:
			r = progress.Win
		case o != game.Draw:
			r = progress.Loss
		}
		if err := progress.Match(ctx, tx, uid, m.ID, r, botLevel, s.now()); err != nil {
			return err
		}
	}
	return nil
}

// notifyResult avvisa della fine del match chi non l'ha appena chiuso giocando.
func (s *Service) notifyResult(ctx context.Context, tx pgx.Tx, m *matchRow, res game.MatchResult, actor string) error {
	for _, seat := range []Seat{SeatA, SeatB} {
		uid := m.player(seat)
		if uid == "" || uid == actor {
			continue
		}
		won, lost := res.RoundsA, res.RoundsB
		if seat == SeatB {
			won, lost = lost, won
		}
		result := "draw"
		switch {
		case res.Outcome == game.Draw:
		case (res.Outcome == game.WinA) == (seat == SeatA):
			result = "win"
		default:
			result = "loss"
		}
		opp, err := nickname(ctx, tx, m.player(seat.Other()))
		if err != nil {
			return err
		}
		if err := notify.Enqueue(ctx, tx, uid, notify.KindResult,
			notify.Data("match_id", m.ID, "opponent", opp, "won", won, "lost", lost, "result", result),
			"result:"+m.ID+":"+uid); err != nil {
			return err
		}
	}
	return nil
}

// settleStakes regola le poste della Sfida a rubini (spec §6.3): il vincitore prende il piatto
// meno la commissione; in pareggio, o se l'avversario non è mai entrato, le poste tornano indietro.
func (s *Service) settleStakes(ctx context.Context, tx pgx.Tx, m *matchRow, o game.Outcome) error {
	if m.Stake == 0 {
		return nil
	}
	seats := []Seat{SeatA}
	if m.PlayerB != nil {
		seats = append(seats, SeatB)
	}
	for _, seat := range seats {
		if err := wallet.Unlock(ctx, tx, m.player(seat), m.Stake); err != nil {
			return err
		}
	}
	if m.PlayerB == nil || o == game.Draw {
		for _, seat := range seats {
			uid := m.player(seat)
			if _, err := wallet.Tx(ctx, tx, uid, m.Stake, wallet.ReasonStakeRefund, "match", &m.ID,
				"stake-refund:"+m.ID+":"+uid); err != nil {
				return err
			}
		}
		return nil
	}
	winner := m.PlayerA
	if o == game.WinB {
		winner = *m.PlayerB
	}
	_, err := wallet.Tx(ctx, tx, winner, m.potPayout(s.Rubies.FeePercent), wallet.ReasonStakeWin, "match", &m.ID, "stake-win:"+m.ID)
	return err
}

// potPayout è quanto riceve il vincitore: il piatto meno la commissione.
func (m *matchRow) potPayout(feePercent int64) int64 {
	pot := 2 * m.Stake
	return pot - pot*feePercent/100
}

// reward accredita i rubini di fine match (spec §6.2). Solo per i match completati: gli scaduti
// non danno rubini. Contro lo stesso amico si premiano al massimo FriendMatchesPerDay match al
// giorno, così due amici non si passano vittorie a vicenda.
func (s *Service) reward(ctx context.Context, tx pgx.Tx, m *matchRow, o game.Outcome) error {
	if m.PlayerB == nil {
		return nil
	}
	if m.Mode == "friend" && s.Rewards.FriendMatchesPerDay > 0 {
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM wallet_tx t JOIN matches x ON x.id = t.ref_id
			WHERE t.user_id = $1 AND t.ref_type = 'match' AND t.created_at >= date_trunc('day', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'
			  AND x.mode = 'friend' AND ((x.player_a = $1 AND x.player_b = $2) OR (x.player_a = $2 AND x.player_b = $1))`,
			m.PlayerA, *m.PlayerB).Scan(&n); err != nil {
			return err
		}
		if n >= s.Rewards.FriendMatchesPerDay {
			return nil
		}
	}
	for _, seat := range []Seat{SeatA, SeatB} {
		amount, reason := s.Rewards.MatchLoss, wallet.ReasonMatchLoss
		switch {
		case o == game.Draw:
			amount, reason = s.Rewards.MatchDraw, wallet.ReasonMatchDraw
		case (o == game.WinA) == (seat == SeatA):
			amount, reason = s.Rewards.MatchWin, wallet.ReasonMatchWin
		}
		uid := m.player(seat)
		if _, err := wallet.Tx(ctx, tx, uid, amount, reason, "match", &m.ID, rewardKey(m.ID, uid)); err != nil {
			return err
		}
	}
	return nil
}

func rewardKey(matchID, userID string) string { return "match:" + matchID + ":" + userID }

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
				// attesa): nessun vincitore, nessuna statistica, poste restituite
				if _, err := tx.Exec(ctx, `UPDATE matches SET status = 'expired', finished_at = now() WHERE id = $1`, matchID); err != nil {
					return err
				}
				return s.settleStakes(ctx, tx, m, game.Draw)
			}
			winner := m.player(loser.Other())
			if _, err := tx.Exec(ctx, `UPDATE matches SET status = 'expired', winner = $2, finished_at = now() WHERE id = $1`,
				matchID, winner); err != nil {
				return err
			}
			n++
			// entrambi avvisati: chi vince a tavolino e chi ha lasciato scadere il turno
			for kind, uid := range map[string]string{notify.KindExpiredWin: winner, notify.KindExpiredLoss: inactive} {
				opp, err := nickname(ctx, tx, m.player(m.seat(uid).Other()))
				if err != nil {
					return err
				}
				if err := notify.Enqueue(ctx, tx, uid, kind, notify.Data("match_id", matchID, "opponent", opp), kind+":"+matchID); err != nil {
					return err
				}
			}
			if m.Mode == "bot" {
				return nil // nessuna statistica e nessun premio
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
			if err := addHeadToHead(ctx, tx, m, o); err != nil {
				return err
			}
			// chi lascia scadere il turno perde anche nel rating
			if err := s.updateRatings(ctx, tx, m, o); err != nil {
				return err
			}
			// esperienza e obiettivi della vittoria per chi è rimasto; niente per chi è sparito
			if err := progress.Match(ctx, tx, winner, matchID, progress.Win, 0, s.now()); err != nil {
				return err
			}
			// chi abbandona perde la posta, come in una sconfitta; nessun premio negli altri modi
			return s.settleStakes(ctx, tx, m, o)
		})
		if err != nil {
			return n, err
		}
		if done {
			v, err := s.voidWaiting(ctx)
			return n + v, err
		}
	}
}

// voidWaiting annulla i match casuali e le Sfide a rubini rimasti senza avversario oltre la
// scadenza di un turno, restituendo le poste.
func (s *Service) voidWaiting(ctx context.Context) (int, error) {
	n := 0
	for {
		done := false
		err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
			var id string
			err := tx.QueryRow(ctx, `SELECT id::text FROM matches
				WHERE status = 'pending' AND player_b IS NULL AND mode IN ('random', 'rubies') AND created_at < $1
				ORDER BY created_at LIMIT 1 FOR UPDATE SKIP LOCKED`, s.now().Add(-s.TurnTimeout)).Scan(&id)
			if errors.Is(err, pgx.ErrNoRows) {
				done = true
				return nil
			}
			if err != nil {
				return err
			}
			m, err := lockMatch(ctx, tx, id, "")
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE matches SET status = 'void', finished_at = now() WHERE id = $1`, id); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `DELETE FROM turns WHERE match_id = $1`, id); err != nil {
				return err
			}
			n++
			return s.settleStakes(ctx, tx, m, game.Draw)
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
