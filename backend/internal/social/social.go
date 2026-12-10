// Package social gestisce amici, blocchi e segnalazioni (spec §8.3 MUL-09, MUL-11).
//
// Un'amicizia è una sola riga di friends: user_id ha chiesto, friend_id ha ricevuto. Finché è
// 'pending' è una richiesta; quando il destinatario la accetta diventa 'accepted'. Le query che
// cercano gli amici guardano quindi entrambe le direzioni.
package social

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AntonioMuto/plof/backend/internal/notify"
	"github.com/AntonioMuto/plof/backend/internal/progress"
)

var (
	ErrUserNotFound    = errors.New("social: utente non trovato")
	ErrSelf            = errors.New("social: non puoi farlo con te stesso")
	ErrTooManyFriends  = errors.New("social: troppi amici")
	ErrTooManyRequests = errors.New("social: troppe richieste in sospeso")
	ErrReasonInvalid   = errors.New("social: motivo non valido")
	ErrTooManyReports  = errors.New("social: troppe segnalazioni oggi")
	ErrMatchInvalid    = errors.New("social: match non valido per la segnalazione")
)

// Limits sono i limiti anti-abuso.
type Limits struct {
	MaxFriends      int // amici accettati
	MaxPending      int // richieste inviate in attesa
	ReportsPerDay   int
	ReportReasonMax int // lunghezza massima della nota
}

// Service gestisce il social.
type Service struct {
	pool   *pgxpool.Pool
	Limits Limits
}

// NewService crea il servizio.
func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, Limits: Limits{MaxFriends: 300, MaxPending: 50, ReportsPerDay: 20, ReportReasonMax: 500}}
}

// User è un giocatore nelle liste.
type User struct {
	ID       string    `json:"id"`
	Nickname string    `json:"nickname"`
	AvatarID string    `json:"avatar_id"`
	Since    time.Time `json:"since"`
}

// Friends è la lista amici con le richieste in sospeso.
type Friends struct {
	Friends  []User `json:"friends"`
	Incoming []User `json:"incoming"` // richieste ricevute
	Outgoing []User `json:"outgoing"` // richieste inviate
}

// List restituisce amici e richieste.
func (s *Service) List(ctx context.Context, userID string) (*Friends, error) {
	f := &Friends{Friends: []User{}, Incoming: []User{}, Outgoing: []User{}}
	rows, err := s.pool.Query(ctx, `SELECT u.id::text, u.nickname, u.avatar_id, f.created_at,
			CASE WHEN f.status = 'accepted' THEN 'friend' WHEN f.user_id = $1 THEN 'out' ELSE 'in' END
		FROM friends f JOIN users u ON u.id = CASE WHEN f.user_id = $1 THEN f.friend_id ELSE f.user_id END
		WHERE (f.user_id = $1 OR f.friend_id = $1) AND u.deleted_at IS NULL
		ORDER BY lower(u.nickname)`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			u    User
			kind string
		)
		if err := rows.Scan(&u.ID, &u.Nickname, &u.AvatarID, &u.Since, &kind); err != nil {
			return nil, err
		}
		switch kind {
		case "friend":
			f.Friends = append(f.Friends, u)
		case "in":
			f.Incoming = append(f.Incoming, u)
		default:
			f.Outgoing = append(f.Outgoing, u)
		}
	}
	return f, rows.Err()
}

// Target indica un giocatore per id o per nickname.
type Target struct {
	UserID   string `json:"user_id"`
	Nickname string `json:"nickname"`
}

// resolve trova il giocatore. Chi ha bloccato o è stato bloccato risulta inesistente: il blocco
// non si rivela. I bot non si aggiungono agli amici.
func resolve(ctx context.Context, tx pgx.Tx, userID string, t Target) (string, error) {
	var id string
	var err error
	switch {
	case t.UserID != "":
		err = tx.QueryRow(ctx, `SELECT id::text FROM users WHERE id::text = $1 AND deleted_at IS NULL AND NOT is_bot`, t.UserID).Scan(&id)
	case t.Nickname != "":
		err = tx.QueryRow(ctx, `SELECT id::text FROM users WHERE lower(nickname) = lower($1) AND deleted_at IS NULL AND NOT is_bot`,
			t.Nickname).Scan(&id)
	default:
		return "", ErrUserNotFound
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrUserNotFound
	}
	if err != nil {
		return "", err
	}
	if id == userID {
		return "", ErrSelf
	}
	return id, nil
}

func blocked(ctx context.Context, tx pgx.Tx, a, b string) (bool, error) {
	var x bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM blocks
		WHERE (user_id = $1 AND blocked_id = $2) OR (user_id = $2 AND blocked_id = $1))`, a, b).Scan(&x)
	return x, err
}

// lockPair serializza le operazioni sulla stessa coppia (due richieste incrociate contemporanee).
func lockPair(ctx context.Context, tx pgx.Tx, a, b string) error {
	if a > b {
		a, b = b, a
	}
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1 || ':' || $2))`, a, b)
	return err
}

// Add invia una richiesta di amicizia; se l'altro l'aveva già chiesta, la accetta. Restituisce
// lo stato risultante: "pending" o "accepted". Ripetere una richiesta non ha effetti.
func (s *Service) Add(ctx context.Context, userID string, t Target) (string, *User, error) {
	var (
		status string
		other  string
	)
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		if other, err = resolve(ctx, tx, userID, t); err != nil {
			return err
		}
		if b, err := blocked(ctx, tx, userID, other); err != nil || b {
			if err == nil {
				err = ErrUserNotFound
			}
			return err
		}
		if err := lockPair(ctx, tx, userID, other); err != nil {
			return err
		}
		var from string
		err = tx.QueryRow(ctx, `SELECT user_id::text, status FROM friends
			WHERE (user_id = $1 AND friend_id = $2) OR (user_id = $2 AND friend_id = $1)`, userID, other).Scan(&from, &status)
		switch {
		case err == nil && status == "accepted":
			return nil
		case err == nil && from == userID:
			return nil // richiesta già inviata
		case err == nil:
			// l'altro me l'aveva chiesta: accetto
			if err := s.checkFriends(ctx, tx, userID, other); err != nil {
				return err
			}
			status = "accepted"
			if _, err := tx.Exec(ctx, `UPDATE friends SET status = 'accepted', created_at = now() WHERE user_id = $1 AND friend_id = $2`,
				other, userID); err != nil {
				return err
			}
			if err := progress.Friends(ctx, tx, userID, other); err != nil {
				return err
			}
			return s.notifyFriend(ctx, tx, other, userID, notify.KindFriendAccepted)
		case !errors.Is(err, pgx.ErrNoRows):
			return err
		}
		var pending int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM friends WHERE user_id = $1 AND status = 'pending'`, userID).Scan(&pending); err != nil {
			return err
		}
		if pending >= s.Limits.MaxPending {
			return ErrTooManyRequests
		}
		if err := s.checkFriends(ctx, tx, userID, ""); err != nil {
			return err
		}
		status = "pending"
		if _, err = tx.Exec(ctx, `INSERT INTO friends (user_id, friend_id, status) VALUES ($1, $2, 'pending')`, userID, other); err != nil {
			return err
		}
		return s.notifyFriend(ctx, tx, other, userID, notify.KindFriendRequest)
	})
	if err != nil {
		return "", nil, err
	}
	u := &User{ID: other}
	err = s.pool.QueryRow(ctx, `SELECT nickname, avatar_id, now() FROM users WHERE id = $1`, other).Scan(&u.Nickname, &u.AvatarID, &u.Since)
	return status, u, err
}

// notifyFriend avvisa to di una richiesta (o di un'accettazione) di from. Una al giorno per
// coppia e tipo: chiedere, ritirare e richiedere non diventa un modo per tempestare di notifiche.
func (s *Service) notifyFriend(ctx context.Context, tx pgx.Tx, to, from, kind string) error {
	var nick string
	if err := tx.QueryRow(ctx, `SELECT nickname FROM users WHERE id = $1`, from).Scan(&nick); err != nil {
		return err
	}
	return notify.Enqueue(ctx, tx, to, kind, notify.Data("user_id", from, "opponent", nick),
		kind+":"+from+":"+to+":"+time.Now().UTC().Format(time.DateOnly))
}

// checkFriends controlla il tetto di amici dei due giocatori (other vuoto: solo userID).
func (s *Service) checkFriends(ctx context.Context, tx pgx.Tx, ids ...string) error {
	for _, id := range ids {
		if id == "" {
			continue
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM friends WHERE (user_id = $1 OR friend_id = $1) AND status = 'accepted'`,
			id).Scan(&n); err != nil {
			return err
		}
		if n >= s.Limits.MaxFriends {
			return ErrTooManyFriends
		}
	}
	return nil
}

// Remove toglie un amico, ritira una richiesta inviata o rifiuta una ricevuta. Idempotente.
func (s *Service) Remove(ctx context.Context, userID, otherID string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM friends WHERE (user_id = $1 AND friend_id::text = $2) OR (user_id::text = $2 AND friend_id = $1)`,
		userID, otherID)
	return err
}

// Block blocca un giocatore: sparisce l'amicizia, gli inviti a match in attesa tra i due vengono
// rifiutati e da qui in poi nessuno dei due può sfidare o aggiungere l'altro.
func (s *Service) Block(ctx context.Context, userID string, t Target) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		other, err := resolve(ctx, tx, userID, t)
		if err != nil {
			return err
		}
		if err := lockPair(ctx, tx, userID, other); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO blocks (user_id, blocked_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, userID, other); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM friends WHERE (user_id = $1 AND friend_id = $2) OR (user_id = $2 AND friend_id = $1)`,
			userID, other); err != nil {
			return err
		}
		// inviti tra amici non ancora accettati: come un rifiuto
		_, err = tx.Exec(ctx, `WITH d AS (
				UPDATE matches SET status = 'declined', finished_at = now()
				WHERE mode = 'friend' AND status = 'pending'
				  AND ((player_a = $1 AND player_b = $2) OR (player_a = $2 AND player_b = $1))
				RETURNING id)
			DELETE FROM turns WHERE match_id IN (SELECT id FROM d)`, userID, other)
		return err
	})
}

// Unblock toglie il blocco. Idempotente.
func (s *Service) Unblock(ctx context.Context, userID, otherID string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM blocks WHERE user_id = $1 AND blocked_id::text = $2`, userID, otherID)
	return err
}

// Blocked restituisce i giocatori bloccati.
func (s *Service) Blocked(ctx context.Context, userID string) ([]User, error) {
	rows, err := s.pool.Query(ctx, `SELECT u.id::text, u.nickname, u.avatar_id, b.created_at FROM blocks b
		JOIN users u ON u.id = b.blocked_id WHERE b.user_id = $1 ORDER BY b.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (User, error) {
		var u User
		return u, r.Scan(&u.ID, &u.Nickname, &u.AvatarID, &u.Since)
	})
	if out == nil {
		out = []User{}
	}
	return out, err
}

// ReportReasons sono i motivi ammessi per una segnalazione.
var ReportReasons = map[string]bool{"cheating": true, "nickname": true, "abuse": true, "other": true}

// ReportRequest è una segnalazione.
type ReportRequest struct {
	Target
	MatchID string `json:"match_id"`
	Reason  string `json:"reason"` // cheating, nickname, abuse, other
	Note    string `json:"note"`
}

// Report registra una segnalazione per la moderazione. Una segnalazione aperta sullo stesso
// giocatore non si duplica.
func (s *Service) Report(ctx context.Context, userID string, req ReportRequest) error {
	if !ReportReasons[req.Reason] || len(req.Note) > s.Limits.ReportReasonMax {
		return ErrReasonInvalid
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		other, err := resolve(ctx, tx, userID, req.Target)
		if err != nil {
			return err
		}
		var matchID *string
		if req.MatchID != "" {
			var ok bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM matches WHERE id::text = $1
				AND ((player_a = $2 AND player_b = $3) OR (player_a = $3 AND player_b = $2)))`,
				req.MatchID, userID, other).Scan(&ok); err != nil {
				return err
			}
			if !ok {
				return ErrMatchInvalid
			}
			matchID = &req.MatchID
		}
		if _, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE id = $1 FOR UPDATE`, userID); err != nil {
			return err
		}
		var today int
		var open bool
		if err := tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE created_at > now() - interval '1 day'),
				coalesce(bool_or(reported_id = $2 AND resolved_at IS NULL), false)
			FROM reports WHERE reporter_id = $1`, userID, other).Scan(&today, &open); err != nil {
			return err
		}
		if open {
			return nil
		}
		if today >= s.Limits.ReportsPerDay {
			return ErrTooManyReports
		}
		reason := req.Reason
		if req.Note != "" {
			reason += ": " + req.Note
		}
		_, err = tx.Exec(ctx, `INSERT INTO reports (reporter_id, reported_id, match_id, reason) VALUES ($1, $2, $3, $4)`,
			userID, other, matchID, reason)
		return err
	})
}
