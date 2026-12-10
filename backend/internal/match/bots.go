package match

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/AntonioMuto/plof/backend/internal/bot"
	"github.com/AntonioMuto/plof/backend/internal/game"
	"github.com/AntonioMuto/plof/backend/internal/wallet"
)

// BotView è un personaggio nella galleria (spec §4.2).
type BotView struct {
	ID       string              `json:"id"`
	Name     string              `json:"name"`
	Level    int                 `json:"level"`
	Rive     string              `json:"rive_asset"`
	Phrases  map[string][]string `json:"phrases"`
	Unlocked bool                `json:"unlocked"`
	Wins     int                 `json:"wins"`   // match vinti contro il bot
	Losses   int                 `json:"losses"` // match persi contro il bot
}

// Bots restituisce la galleria dei personaggi di una lingua, ordinati per difficoltà: il primo è
// sempre sbloccato, gli altri si sbloccano battendo il precedente.
func (s *Service) Bots(ctx context.Context, userID string, lang game.Lang) ([]BotView, error) {
	rows, err := s.pool.Query(ctx, `SELECT b.id, b.level,
			count(*) FILTER (WHERE m.winner = $1) AS wins,
			count(*) FILTER (WHERE m.winner = b.user_id) AS losses
		FROM bots b LEFT JOIN matches m ON m.player_b = b.user_id AND m.player_a = $1 AND m.mode = 'bot'
			AND m.status IN ('finished', 'expired')
		WHERE b.lang = $2 GROUP BY b.id, b.level ORDER BY b.level, b.id`, userID, lang)
	if err != nil {
		return nil, err
	}
	out := []BotView{}
	beaten := map[int]bool{0: true}
	for rows.Next() {
		var v BotView
		if err := rows.Scan(&v.ID, &v.Level, &v.Wins, &v.Losses); err != nil {
			rows.Close()
			return nil, err
		}
		p, ok := bot.ByID(v.ID)
		if !ok {
			continue // tolto dal catalogo
		}
		v.Name, v.Rive, v.Phrases = p.Name, p.Rive, p.Phrases
		out = append(out, v)
		if v.Wins > 0 {
			beaten[v.Level] = true
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Unlocked = beaten[out[i].Level-1]
	}
	return out, nil
}

// resolveBot trova l'utente del bot scelto e controlla che sia sbloccato.
func (s *Service) resolveBot(ctx context.Context, tx pgx.Tx, userID string, req CreateRequest) (string, error) {
	p, ok := bot.ByID(req.BotID)
	if !ok || p.Lang != req.Lang {
		return "", ErrBotNotFound
	}
	var botUser string
	err := tx.QueryRow(ctx, `SELECT user_id::text FROM bots WHERE id = $1`, p.ID).Scan(&botUser)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrBotNotFound
	}
	if err != nil {
		return "", err
	}
	if p.Level > 1 {
		var unlocked bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM matches m JOIN bots b ON b.user_id = m.player_b
			WHERE m.mode = 'bot' AND m.player_a = $1 AND m.winner = $1 AND b.lang = $2 AND b.level = $3)`,
			userID, p.Lang, p.Level-1).Scan(&unlocked); err != nil {
			return "", err
		}
		if !unlocked {
			return "", ErrBotLocked
		}
	}
	return botUser, nil
}

// playBot fa giocare al bot il round n, subito e tutto sul server (spec §13.5).
func (s *Service) playBot(ctx context.Context, tx pgx.Tx, m *matchRow, n int) error {
	var (
		botID   string
		roundID string
		seedB   []byte
	)
	if err := tx.QueryRow(ctx, `SELECT b.id, r.id::text, r.seed FROM bots b, rounds r
		WHERE b.user_id = $1 AND r.match_id = $2 AND r.round_no = $3`, *m.PlayerB, m.ID, n).Scan(&botID, &roundID, &seedB); err != nil {
		return err
	}
	p, ok := bot.ByID(botID)
	if !ok {
		return ErrBotNotFound
	}
	var seed game.Seed
	copy(seed[:], seedB)
	res, err := bot.Play(p, seed, s.configs[m.langCode], s.dicts[m.langCode])
	if err != nil {
		return err
	}
	wj, err := json.Marshal(res.Words)
	if err != nil {
		return err
	}
	pj, err := json.Marshal(res.Placements)
	if err != nil {
		return err
	}
	g := make([]string, len(res.Grid))
	for i, t := range res.Grid {
		g[i] = string(t)
	}
	_, err = tx.Exec(ctx, `INSERT INTO round_plays (round_id, user_id, status, grid, placements, words, score, finished_at)
		VALUES ($1, $2, 'done', $3, $4, $5, $6, now()) ON CONFLICT (round_id, user_id) DO NOTHING`,
		roundID, *m.PlayerB, strings.Join(g, " "), pj, wj, res.Score)
	return err
}

// rewardBot premia la vittoria contro il computer: premio ridotto secondo il livello e al massimo
// BotWinsPerDay vittorie premiate al giorno (spec §6.2), così non si "coltivano" rubini.
func (s *Service) rewardBot(ctx context.Context, tx pgx.Tx, m *matchRow, o game.Outcome) error {
	if o != game.WinA {
		return nil
	}
	var level int
	if err := tx.QueryRow(ctx, `SELECT level FROM bots WHERE user_id = $1`, *m.PlayerB).Scan(&level); err != nil {
		return err
	}
	if level < 1 || level > len(s.Rewards.BotWin) {
		return nil
	}
	var today int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM wallet_tx WHERE user_id = $1 AND reason = $2
		AND created_at >= date_trunc('day', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'`,
		m.PlayerA, wallet.ReasonBotWin).Scan(&today); err != nil {
		return err
	}
	if today >= s.Rewards.BotWinsPerDay {
		return nil
	}
	_, err := wallet.Tx(ctx, tx, m.PlayerA, s.Rewards.BotWin[level-1], wallet.ReasonBotWin, "match", &m.ID, rewardKey(m.ID, m.PlayerA))
	return err
}
