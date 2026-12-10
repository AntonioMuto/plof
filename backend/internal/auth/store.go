package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// User è il profilo base dell'account.
type User struct {
	ID             string    `json:"id"`
	Nickname       string    `json:"nickname"`
	AvatarID       string    `json:"avatar_id"`
	BirthYear      *int      `json:"birth_year"`
	UILang         string    `json:"ui_lang"`
	GameLang       string    `json:"game_lang"`
	Level          int       `json:"level"`
	XP             int       `json:"xp"`
	TitleID        *string   `json:"title_id"`
	ProfilePrivate bool      `json:"profile_private"`
	CreatedAt      time.Time `json:"created_at"`
	Rubies         int64     `json:"rubies"`
}

// Patch sono i campi modificabili dall'utente (nil = invariato).
type Patch struct {
	Nickname       *string `json:"nickname"`
	AvatarID       *string `json:"avatar_id"`
	BirthYear      *int    `json:"birth_year"`
	UILang         *string `json:"ui_lang"`
	GameLang       *string `json:"game_lang"`
	ProfilePrivate *bool   `json:"profile_private"`
}

var (
	ErrUserNotFound    = errors.New("auth: utente non trovato")
	ErrNicknameTaken   = errors.New("auth: nickname già in uso")
	ErrBirthYearLocked = errors.New("auth: anno di nascita già dichiarato")
	ErrRefreshInvalid  = errors.New("auth: refresh token non valido")
	ErrRefreshReuse    = errors.New("auth: refresh token già usato")
)

// Store salva utenti e refresh token in PostgreSQL.
type Store struct {
	pool *pgxpool.Pool
	// OnCreate, se presente, viene eseguita nella transazione che crea un utente
	// (es. il bonus di benvenuto in rubini). Se fallisce, l'utente non viene creato.
	OnCreate func(ctx context.Context, tx pgx.Tx, userID string) error
}

// NewStore crea lo store.
func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

const userCols = `id::text, nickname, avatar_id, birth_year, ui_lang, game_lang, level, xp, title_id, profile_private, created_at,
	coalesce((SELECT coins FROM wallets w WHERE w.user_id = users.id), 0)`

func scanUser(row pgx.Row) (*User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Nickname, &u.AvatarID, &u.BirthYear, &u.UILang, &u.GameLang, &u.Level, &u.XP,
		&u.TitleID, &u.ProfilePrivate, &u.CreatedAt, &u.Rubies)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	return &u, err
}

// UserByGoogleSub trova o crea l'utente legato a un account Google. created dice se è nuovo.
func (s *Store) UserByGoogleSub(ctx context.Context, sub, uiLang string) (u *User, created bool, err error) {
	u, err = scanUser(s.pool.QueryRow(ctx,
		`SELECT `+userCols+` FROM users WHERE google_sub = $1 AND deleted_at IS NULL`, sub))
	if !errors.Is(err, ErrUserNotFound) {
		return u, false, err
	}
	// Nickname provvisorio: l'utente lo cambia al primo avvio. In caso di collisione si riprova.
	for range 8 {
		n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
		if err != nil {
			return nil, false, err
		}
		nick := fmt.Sprintf("Giocatore%06d", n.Int64())
		var u *User
		err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
			var id string
			if err := tx.QueryRow(ctx, `INSERT INTO users (google_sub, nickname, ui_lang, game_lang) VALUES ($1, $2, $3, $3)
				ON CONFLICT (google_sub) DO NOTHING RETURNING id::text`, sub, nick, uiLang).Scan(&id); err != nil {
				return err
			}
			if s.OnCreate != nil {
				if err := s.OnCreate(ctx, tx, id); err != nil {
					return err
				}
			}
			var err error
			u, err = scanUser(tx.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE id = $1`, id))
			return err
		})
		switch {
		case err == nil:
			return u, true, nil
		case errors.Is(err, pgx.ErrNoRows):
			// un'altra richiesta ha creato l'utente nel frattempo
			u, err = scanUser(s.pool.QueryRow(ctx,
				`SELECT `+userCols+` FROM users WHERE google_sub = $1 AND deleted_at IS NULL`, sub))
			return u, false, err
		case isUnique(err, "users_nickname_ci"):
			continue
		default:
			return nil, false, err
		}
	}
	return nil, false, errors.New("auth: impossibile generare un nickname libero")
}

// User restituisce un utente attivo.
func (s *Store) User(ctx context.Context, id string) (*User, error) {
	return scanUser(s.pool.QueryRow(ctx,
		`SELECT `+userCols+` FROM users WHERE id = $1 AND deleted_at IS NULL`, id))
}

// UpdateUser applica una modifica già validata.
func (s *Store) UpdateUser(ctx context.Context, id string, p Patch) (*User, error) {
	if p.BirthYear != nil {
		// l'età si dichiara una volta sola: impedisce di aggirare i limiti per i minori (spec ACC-09)
		var current *int
		if err := s.pool.QueryRow(ctx, `SELECT birth_year FROM users WHERE id = $1 AND deleted_at IS NULL`, id).Scan(&current); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrUserNotFound
			}
			return nil, err
		}
		if current != nil && *current != *p.BirthYear {
			return nil, ErrBirthYearLocked
		}
	}
	u, err := scanUser(s.pool.QueryRow(ctx, `
		UPDATE users SET
			nickname        = COALESCE($2, nickname),
			avatar_id       = COALESCE($3, avatar_id),
			birth_year      = COALESCE($4, birth_year),
			ui_lang         = COALESCE($5, ui_lang),
			game_lang       = COALESCE($6, game_lang),
			profile_private = COALESCE($7, profile_private)
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING `+userCols,
		id, p.Nickname, p.AvatarID, p.BirthYear, p.UILang, p.GameLang, p.ProfilePrivate))
	if isUnique(err, "users_nickname_ci") {
		return nil, ErrNicknameTaken
	}
	return u, err
}

// DeleteUser elimina l'account: scollega Google, anonimizza il nickname e revoca le sessioni.
// Le partite restano, legate a un utente anonimo, così gli avversari non perdono lo storico.
func (s *Store) DeleteUser(ctx context.Context, id string) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE users SET deleted_at = now(), google_sub = NULL, nickname = 'deleted-' || id::text,
				avatar_id = 'avatar-01', birth_year = NULL, title_id = NULL, profile_private = true
			WHERE id = $1 AND deleted_at IS NULL`, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrUserNotFound
		}
		if _, err = tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`, id); err != nil {
			return err
		}
		// niente più notifiche a un account eliminato
		if _, err = tx.Exec(ctx, `DELETE FROM devices WHERE user_id = $1`, id); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `DELETE FROM notifications WHERE user_id = $1 AND sent_at IS NULL`, id)
		return err
	})
}

// SaveRefresh salva l'hash di un nuovo refresh token.
func (s *Store) SaveRefresh(ctx context.Context, userID string, hash []byte, exp time.Time) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`, userID, hash, exp)
	return err
}

// RotateRefresh consuma un refresh token e ne registra uno nuovo, in una transazione.
// Se il token era già stato usato, è probabile un furto: si revocano tutte le sessioni.
func (s *Store) RotateRefresh(ctx context.Context, oldHash, newHash []byte, newExp time.Time) (userID string, err error) {
	reuse := false
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var (
			id      int64
			revoked *time.Time
			expires time.Time
			deleted *time.Time
		)
		err := tx.QueryRow(ctx, `
			SELECT t.id, t.user_id::text, t.revoked_at, t.expires_at, u.deleted_at
			FROM refresh_tokens t JOIN users u ON u.id = t.user_id
			WHERE t.token_hash = $1 FOR UPDATE OF t`, oldHash).Scan(&id, &userID, &revoked, &expires, &deleted)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrRefreshInvalid
		}
		if err != nil {
			return err
		}
		if revoked != nil {
			reuse = true
			_, err := tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`, userID)
			return err // la transazione si chiude con successo: la revoca deve restare
		}
		if deleted != nil || time.Now().After(expires) {
			return ErrRefreshInvalid
		}
		if _, err := tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = now() WHERE id = $1`, id); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`,
			userID, newHash, newExp)
		return err
	})
	if err != nil {
		return "", err
	}
	if reuse {
		return "", ErrRefreshReuse
	}
	return userID, nil
}

// RevokeRefresh chiude una sessione (logout).
func (s *Store) RevokeRefresh(ctx context.Context, hash []byte) error {
	_, err := s.pool.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = now() WHERE token_hash = $1 AND revoked_at IS NULL`, hash)
	return err
}

func isUnique(err error, constraint string) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23505" && pe.ConstraintName == constraint
}
