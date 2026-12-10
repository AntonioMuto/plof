// Package notify gestisce le notifiche push (spec MUL-05, §10.3): dispositivi, preferenze, coda
// in uscita scritta nelle transazioni degli eventi e invio a Firebase Cloud Messaging dal worker.
package notify

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Enqueue mette in coda una notifica per userID. Va chiamata dentro la transazione dell'evento:
// se la transazione fallisce, la notifica sparisce con lei. La stessa dedupeKey non viene mai
// accodata due volte (job ripetuti, richieste ripetute).
func Enqueue(ctx context.Context, tx pgx.Tx, userID, kind string, data map[string]string, dedupeKey string) error {
	if data == nil {
		data = map[string]string{}
	}
	_, err := tx.Exec(ctx, `INSERT INTO notifications (user_id, kind, data, dedupe_key)
		SELECT $1, $2, $3, $4 WHERE NOT (SELECT is_bot FROM users WHERE id = $1)
		ON CONFLICT (dedupe_key) DO NOTHING`, userID, kind, data, dedupeKey)
	return err
}

// Message è una notifica pronta per un dispositivo.
type Message struct {
	Token string
	Title string
	Body  string
	Kind  string
	Data  map[string]string
	// Tag raggruppa le notifiche sul telefono: una nuova sostituisce la precedente con lo
	// stesso tag (es. tutte quelle di un match).
	Tag string
}

// Pusher invia un messaggio a un dispositivo.
type Pusher interface {
	Send(ctx context.Context, m Message) error
}

var (
	// ErrUnregistered: il token non è più valido (app disinstallata): il dispositivo va tolto.
	ErrUnregistered = errors.New("notify: dispositivo non più registrato")
	// ErrPermanent: il messaggio non verrà mai accettato; non si riprova.
	ErrPermanent = errors.New("notify: messaggio rifiutato")
)

// LogPusher scrive le notifiche nel log invece di inviarle (sviluppo, o FCM non configurato).
type LogPusher struct{}

// Send implementa Pusher.
func (LogPusher) Send(ctx context.Context, m Message) error {
	slog.InfoContext(ctx, "notifica (non inviata: FCM non configurato)", "kind", m.Kind, "title", m.Title, "body", m.Body)
	return nil
}

// Service invia le notifiche in coda e gestisce dispositivi e preferenze.
type Service struct {
	pool   *pgxpool.Pool
	pusher Pusher
	now    func() time.Time

	Batch       int           // notifiche per giro
	Lease       time.Duration // una notifica presa da un worker non è visibile agli altri per questo tempo
	MaxAttempts int
	MaxAge      time.Duration // una notifica più vecchia non serve più (es. "tocca a te" di ieri)
}

// NewService crea il servizio. pusher nil = LogPusher.
func NewService(pool *pgxpool.Pool, pusher Pusher) *Service {
	if pusher == nil {
		pusher = LogPusher{}
	}
	return &Service{pool: pool, pusher: pusher, now: time.Now, Batch: 100, Lease: 2 * time.Minute, MaxAttempts: 5, MaxAge: 12 * time.Hour}
}

// SetClock sostituisce l'orologio (per i test).
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// SetPusher sostituisce il canale di invio (per i test).
func (s *Service) SetPusher(p Pusher) { s.pusher = p }

type pending struct {
	id       int64
	userID   string
	kind     string
	data     map[string]string
	attempts int
	created  time.Time
}

// Dispatch invia un giro di notifiche in coda e restituisce quante ne ha inviate. Più worker
// possono girare insieme: ogni notifica viene presa da uno solo (lease con SKIP LOCKED).
func (s *Service) Dispatch(ctx context.Context) (int, error) {
	now := s.now()
	rows, err := s.pool.Query(ctx, `UPDATE notifications SET next_at = $2, attempts = attempts + 1
		WHERE id IN (SELECT id FROM notifications WHERE sent_at IS NULL AND next_at <= $1
			ORDER BY next_at LIMIT $3 FOR UPDATE SKIP LOCKED)
		RETURNING id, user_id::text, kind, data, attempts, created_at`, now, now.Add(s.Lease), s.Batch)
	if err != nil {
		return 0, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (pending, error) {
		var (
			p   pending
			raw []byte
		)
		if err := r.Scan(&p.id, &p.userID, &p.kind, &raw, &p.attempts, &p.created); err != nil {
			return p, err
		}
		return p, json.Unmarshal(raw, &p.data)
	})
	if err != nil {
		return 0, err
	}
	sent := 0
	for _, p := range list {
		outcome, retry := s.deliver(ctx, p, now)
		if retry && p.attempts < s.MaxAttempts {
			// riprova più tardi: 1, 2, 4, 8 minuti
			next := now.Add(time.Duration(1<<(p.attempts-1)) * time.Minute)
			if _, err := s.pool.Exec(ctx, `UPDATE notifications SET next_at = $2 WHERE id = $1`, p.id, next); err != nil {
				return sent, err
			}
			continue
		}
		if retry {
			outcome = "failed"
		}
		if outcome == "sent" {
			sent++
		}
		if _, err := s.pool.Exec(ctx, `UPDATE notifications SET sent_at = $2, outcome = $3 WHERE id = $1`, p.id, now, outcome); err != nil {
			return sent, err
		}
	}
	return sent, nil
}

// deliver invia una notifica a tutti i dispositivi dell'utente. retry = errore temporaneo.
func (s *Service) deliver(ctx context.Context, p pending, now time.Time) (outcome string, retry bool) {
	if now.Sub(p.created) > s.MaxAge {
		return "stale", false
	}
	var (
		lang  string
		muted bool
	)
	col := pref[p.kind]
	if col == "" {
		col = "turns"
	}
	// col viene dalla tabella fissa pref, mai dall'input
	err := s.pool.QueryRow(ctx, `SELECT u.ui_lang, u.deleted_at IS NOT NULL OR NOT coalesce(np.`+col+`, true)
		FROM users u LEFT JOIN notify_prefs np ON np.user_id = u.id WHERE u.id = $1`, p.userID).Scan(&lang, &muted)
	if err != nil {
		slog.ErrorContext(ctx, "notifica: utente", "id", p.id, "err", err)
		return "", true
	}
	if muted {
		return "muted", false
	}
	rows, err := s.pool.Query(ctx, `SELECT token FROM devices WHERE user_id = $1`, p.userID)
	if err != nil {
		return "", true
	}
	tokens, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return "", true
	}
	if len(tokens) == 0 {
		return "no_device", false
	}
	title, body := compose(lang, p.kind, p.data)
	tag := p.data["match_id"]
	if tag == "" {
		tag = p.kind
	}
	ok, transient := 0, 0
	for _, tok := range tokens {
		err := s.pusher.Send(ctx, Message{Token: tok, Title: title, Body: body, Kind: p.kind, Data: p.data, Tag: tag})
		switch {
		case err == nil:
			ok++
		case errors.Is(err, ErrUnregistered):
			if _, err := s.pool.Exec(ctx, `DELETE FROM devices WHERE token = $1`, tok); err != nil {
				slog.ErrorContext(ctx, "notifica: rimozione dispositivo", "err", err)
			}
		case errors.Is(err, ErrPermanent):
			slog.WarnContext(ctx, "notifica rifiutata", "id", p.id, "kind", p.kind, "err", err)
		default:
			transient++
			slog.WarnContext(ctx, "notifica: invio non riuscito", "id", p.id, "err", err)
		}
	}
	switch {
	case ok > 0:
		return "sent", false
	case transient > 0:
		return "", true
	}
	return "no_device", false
}

// Reminders accoda i promemoria dei turni in scadenza: a 24 ore e a 2 ore dalla fine (spec §4.1).
// Restituisce quanti ne ha accodati.
func (s *Service) Reminders(ctx context.Context) (int, error) {
	n := 0
	now := s.now()
	for _, r := range []struct {
		kind, col string
		before    time.Duration
	}{
		{KindTurnLastCall, "last_call_at", 2 * time.Hour},
		{KindTurnReminder, "notified_at", 24 * time.Hour},
	} {
		err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
			// col viene dalla lista fissa qui sopra; il promemoria a 2 ore rende inutile quello a 24
			set := r.col + ` = $1`
			if r.col != "notified_at" {
				set += `, notified_at = coalesce(t.notified_at, $1)`
			}
			rows, err := tx.Query(ctx, `UPDATE turns t SET `+set+`
				FROM matches m WHERE m.id = t.match_id AND m.status IN ('pending', 'active')
				  AND t.`+r.col+` IS NULL AND t.due_at > $1 AND t.due_at <= $2
				RETURNING t.match_id::text, t.user_id::text, t.due_at,
					(SELECT u.nickname FROM users u WHERE u.id = CASE WHEN m.player_a = t.user_id THEN m.player_b ELSE m.player_a END)`,
				now, now.Add(r.before))
			if err != nil {
				return err
			}
			type due struct {
				match, user string
				at          time.Time
				opp         *string
			}
			list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (due, error) {
				var d due
				return d, row.Scan(&d.match, &d.user, &d.at, &d.opp)
			})
			if err != nil {
				return err
			}
			for _, d := range list {
				opp := ""
				if d.opp != nil {
					opp = *d.opp
				}
				if err := Enqueue(ctx, tx, d.user, r.kind, Data("match_id", d.match, "opponent", opp),
					r.kind+":"+d.match+":"+d.user+":"+d.at.UTC().Format(time.RFC3339)); err != nil {
					return err
				}
				n++
			}
			return nil
		})
		if err != nil {
			return n, err
		}
	}
	return n, nil
}

// ---------------------------------------------------------------- dispositivi e preferenze

// Register associa il token del dispositivo all'utente. Se il token era di un altro utente
// (stesso telefono, account diverso) passa al nuovo.
func (s *Service) Register(ctx context.Context, userID, token, platform string) error {
	if platform == "" {
		platform = "android"
	}
	_, err := s.pool.Exec(ctx, `INSERT INTO devices (token, user_id, platform) VALUES ($1, $2, $3)
		ON CONFLICT (token) DO UPDATE SET user_id = $2, platform = $3, last_seen_at = now()`, token, userID, platform)
	return err
}

// Unregister toglie il dispositivo (uscita dall'account).
func (s *Service) Unregister(ctx context.Context, userID, token string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM devices WHERE token = $1 AND user_id = $2`, token, userID)
	return err
}

// Prefs sono le preferenze di notifica.
type Prefs struct {
	Turns   bool `json:"turns"`
	Invites bool `json:"invites"`
	Results bool `json:"results"`
	Daily   bool `json:"daily"`
	Social  bool `json:"social"`
}

// PrefsPatch cambia solo i campi presenti.
type PrefsPatch struct {
	Turns   *bool `json:"turns"`
	Invites *bool `json:"invites"`
	Results *bool `json:"results"`
	Daily   *bool `json:"daily"`
	Social  *bool `json:"social"`
}

// GetPrefs restituisce le preferenze (tutte attive se mai cambiate).
func (s *Service) GetPrefs(ctx context.Context, userID string) (*Prefs, error) {
	p := &Prefs{true, true, true, true, true}
	err := s.pool.QueryRow(ctx, `SELECT turns, invites, results, daily, social FROM notify_prefs WHERE user_id = $1`, userID).
		Scan(&p.Turns, &p.Invites, &p.Results, &p.Daily, &p.Social)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, nil
	}
	return p, err
}

// UpdatePrefs cambia le preferenze.
func (s *Service) UpdatePrefs(ctx context.Context, userID string, p PrefsPatch) (*Prefs, error) {
	_, err := s.pool.Exec(ctx, `INSERT INTO notify_prefs (user_id, turns, invites, results, daily, social)
		VALUES ($1, coalesce($2, true), coalesce($3, true), coalesce($4, true), coalesce($5, true), coalesce($6, true))
		ON CONFLICT (user_id) DO UPDATE SET
			turns = coalesce($2, notify_prefs.turns), invites = coalesce($3, notify_prefs.invites),
			results = coalesce($4, notify_prefs.results), daily = coalesce($5, notify_prefs.daily),
			social = coalesce($6, notify_prefs.social)`,
		userID, p.Turns, p.Invites, p.Results, p.Daily, p.Social)
	if err != nil {
		return nil, err
	}
	return s.GetPrefs(ctx, userID)
}
