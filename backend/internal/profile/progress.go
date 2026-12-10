package profile

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/AntonioMuto/plof/backend/internal/progress"
)

// Progress è livello ed esperienza del giocatore, con tutti gli obiettivi (spec §7.2): quelli
// sbloccati hanno la data.
type Progress struct {
	Level        int           `json:"level"`
	XP           int           `json:"xp"`
	LevelXP      int           `json:"level_xp"` // esperienza a cui è iniziato il livello attuale
	NextXP       int           `json:"next_xp"`  // esperienza che serve per il prossimo
	Achievements []Achievement `json:"achievements"`
}

// Achievement è un obiettivo: la regola dice cosa serve (il client la mostra tradotta).
type Achievement struct {
	ID         string          `json:"id"`
	Rule       json.RawMessage `json:"rule"`
	RewardItem *string         `json:"reward_item,omitempty"`
	Rubies     int             `json:"reward_rubies,omitempty"`
	UnlockedAt *time.Time      `json:"unlocked_at,omitempty"`
}

// Progress legge i progressi di un giocatore.
func (s *Service) Progress(ctx context.Context, uid string) (*Progress, error) {
	p := &Progress{}
	if err := s.pool.QueryRow(ctx, `SELECT xp FROM users WHERE id = $1`, uid).Scan(&p.XP); err != nil {
		return nil, err
	}
	p.Level = progress.LevelFor(p.XP)
	p.LevelXP, p.NextXP = progress.XPFor(p.Level), progress.XPFor(p.Level+1)
	rows, err := s.pool.Query(ctx, `SELECT a.id, a.rule, a.reward_item, a.reward_coins, u.unlocked_at
		FROM achievements a LEFT JOIN user_achievements u ON u.achievement_id = a.id AND u.user_id = $1
		ORDER BY u.unlocked_at NULLS LAST, a.reward_coins, a.id`, uid)
	if err != nil {
		return nil, err
	}
	p.Achievements, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Achievement, error) {
		var a Achievement
		err := r.Scan(&a.ID, &a.Rule, &a.RewardItem, &a.Rubies, &a.UnlockedAt)
		return a, err
	})
	return p, err
}
