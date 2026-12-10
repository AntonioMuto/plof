package profile

import (
	"context"
	"errors"
	"strconv"

	"github.com/jackc/pgx/v5"

	"github.com/AntonioMuto/plof/backend/internal/rating"
)

// Row è una riga della classifica per rating.
type Row struct {
	Rank     int    `json:"rank"`
	UserID   string `json:"user_id"`
	Nickname string `json:"nickname"`
	AvatarID string `json:"avatar_id"`
	Rating
}

// Board è una pagina della classifica per rating (spec §8.5, LDB-03).
type Board struct {
	Lang       string `json:"lang"`
	Scope      string `json:"scope"`
	Rows       []Row  `json:"rows"`
	Me         *Row   `json:"me,omitempty"`
	NextOffset *int   `json:"next_offset,omitempty"`
	Total      int    `json:"total"` // giocatori in classifica (con lo stesso filtro)
}

const pageSize = 50

// Leaderboard restituisce la classifica per rating di una lingua. Nella generale entrano solo i
// rating non provvisori (abbastanza partite); tra amici entrano tutti.
func (s *Service) Leaderboard(ctx context.Context, viewer, lang, scope string, offset int) (*Board, error) {
	b := &Board{Lang: lang, Scope: scope, Rows: []Row{}}
	cond := `r.rating_dev <= ` + strconv.Itoa(rating.ProvisionalRD)
	if scope == "friends" {
		cond = `(r.user_id = $2 OR r.user_id IN (
			SELECT friend_id FROM friends WHERE user_id = $2 AND status = 'accepted'
			UNION SELECT user_id FROM friends WHERE friend_id = $2 AND status = 'accepted'))`
	}
	from := ` FROM ratings r JOIN users u ON u.id = r.user_id
		WHERE r.lang = $1 AND u.deleted_at IS NULL AND NOT u.is_bot AND $2::uuid IS NOT NULL AND ` + cond
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*)`+from, lang, viewer).Scan(&b.Total); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT u.id::text, u.nickname, u.avatar_id, r.rating, r.rating_dev`+from+`
			ORDER BY r.rating DESC, u.id LIMIT `+strconv.Itoa(pageSize+1)+` OFFSET $3`, lang, viewer, offset)
		if err != nil {
			return err
		}
		i := 0
		b.Rows, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Row, error) {
			var (
				row   Row
				x, rd float64
			)
			err := r.Scan(&row.UserID, &row.Nickname, &row.AvatarID, &x, &rd)
			row.Rating = ratingView(x, rd)
			i++
			row.Rank = offset + i
			return row, err
		})
		if err != nil {
			return err
		}
		if b.Rows == nil {
			b.Rows = []Row{}
		}
		if len(b.Rows) > pageSize {
			b.Rows = b.Rows[:pageSize]
			next := offset + pageSize
			b.NextOffset = &next
		}
		var (
			me    Row
			x, rd float64
		)
		err = tx.QueryRow(ctx, `SELECT u.id::text, u.nickname, u.avatar_id, r.rating, r.rating_dev`+from+` AND r.user_id = $2`,
			lang, viewer).Scan(&me.UserID, &me.Nickname, &me.AvatarID, &x, &rd)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // non in classifica (provvisorio o mai giocato)
		}
		if err != nil {
			return err
		}
		me.Rating = ratingView(x, rd)
		if err := tx.QueryRow(ctx, `SELECT count(*) + 1`+from+` AND (r.rating > $3 OR (r.rating = $3 AND u.id < $2))`,
			lang, viewer, x).Scan(&me.Rank); err != nil {
			return err
		}
		b.Me = &me
		return nil
	})
	return b, err
}
