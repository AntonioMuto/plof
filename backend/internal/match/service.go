package match

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AntonioMuto/plof/backend/internal/dict"
	"github.com/AntonioMuto/plof/backend/internal/game"
	"github.com/AntonioMuto/plof/backend/internal/notify"
	"github.com/AntonioMuto/plof/backend/internal/play"
	"github.com/AntonioMuto/plof/backend/internal/progress"
	"github.com/AntonioMuto/plof/backend/internal/rating"
	"github.com/AntonioMuto/plof/backend/internal/wallet"
)

// Errori del servizio; gli handler li traducono in codici per il client.
var (
	ErrNotFound         = errors.New("match: non trovato")
	ErrLangUnavailable  = errors.New("match: lingua non disponibile")
	ErrModeUnavailable  = errors.New("match: modalità non ancora disponibile")
	ErrOpponentNotFound = errors.New("match: avversario non trovato")
	ErrOpponentInvalid  = errors.New("match: avversario non valido")
	ErrTooManyMatches   = errors.New("match: troppi match in corso")
	ErrNotYourTurn      = errors.New("match: non è il tuo turno")
	ErrRoundPlayed      = errors.New("match: round già giocato")
	ErrRoundInvalid     = errors.New("match: round inesistente")
	ErrClosed           = errors.New("match: il match è chiuso")
	ErrNotInvited       = errors.New("match: nessun invito da accettare")
	ErrRecapUnavailable = errors.New("match: resoconto non ancora disponibile")
	ErrNotCancellable   = errors.New("match: si annulla solo finché l'avversario non è entrato")
	ErrStakeInvalid     = errors.New("match: posta non valida")
	ErrNotEligible      = errors.New("match: requisiti per la Sfida a rubini non soddisfatti")
	ErrInsufficient     = errors.New("match: rubini insufficienti per la posta")
	ErrBotNotFound      = errors.New("match: personaggio inesistente")
	ErrBotLocked        = errors.New("match: personaggio ancora bloccato")
)

// RubiesRules sono le regole della Sfida a rubini (spec §6.3).
type RubiesRules struct {
	Stakes        []int64       // fasce di posta ammesse
	MinAccountAge time.Duration // anzianità minima dell'account
	MinRounds     int           // round giocati minimi
	MinAge        int           // età minima: sotto non si gioca (spec ACC-09)
	FeePercent    int64         // commissione sul piatto: i rubini escono dal sistema
	RepeatWindow  time.Duration // niente due Sfide a rubini tra gli stessi giocatori in questo periodo
}

// DefaultRubiesRules restituisce i valori della spec.
func DefaultRubiesRules() RubiesRules {
	return RubiesRules{
		Stakes: []int64{50, 100, 250, 500}, MinAccountAge: 7 * 24 * time.Hour, MinRounds: 20,
		MinAge: 18, FeePercent: 10, RepeatWindow: 24 * time.Hour,
	}
}

// Service gestisce i match.
type Service struct {
	pool    *pgxpool.Pool
	play    *play.Service
	configs map[game.Lang]*game.Config
	dicts   map[game.Lang]*dict.Trie
	now     func() time.Time

	TurnTimeout time.Duration // 48 h (spec §4.1)
	MaxActive   int           // match in corso per giocatore (spec §4.1: 20)
	StaleAfter  time.Duration // un round avviato e mai chiuso viene chiuso d'ufficio dopo questo tempo
	Rewards     wallet.Rewards
	Rubies      RubiesRules
	Rating      rating.Config
	Matchmaking Matchmaking
}

// NewService crea il servizio e si registra per la chiusura dei round dei match.
func NewService(pool *pgxpool.Pool, ps *play.Service, configs map[game.Lang]*game.Config, dicts map[game.Lang]*dict.Trie) *Service {
	s := &Service{
		pool: pool, play: ps, configs: configs, dicts: dicts, now: time.Now,
		TurnTimeout: 48 * time.Hour, MaxActive: 20, StaleAfter: 10 * time.Minute,
		Rewards: wallet.DefaultRewards(), Rubies: DefaultRubiesRules(),
		Rating: rating.DefaultConfig(), Matchmaking: DefaultMatchmaking(),
	}
	ps.OnFinish(play.KindMatch, s.onPlayFinished)
	return s
}

// CreateRequest è la richiesta di un nuovo match.
type CreateRequest struct {
	Lang             game.Lang `json:"lang"`
	Mode             string    `json:"mode"`    // friend, random, rubies, bot
	Variant          string    `json:"variant"` // classic (crazy in arrivo)
	Opponent         string    `json:"opponent"`
	OpponentNickname string    `json:"opponent_nickname"`
	Stake            int64     `json:"stake"`  // solo mode=rubies
	BotID            string    `json:"bot_id"` // solo mode=bot
}

// Create crea un match. Con mode=random si entra in un match in attesa di avversario, se ce
// n'è uno nella stessa lingua, altrimenti se ne crea uno nuovo. Chi crea gioca subito il round 1.
func (s *Service) Create(ctx context.Context, userID string, req CreateRequest) (*View, error) {
	if s.configs[req.Lang] == nil || s.dicts[req.Lang] == nil {
		return nil, ErrLangUnavailable
	}
	if req.Variant != "" && req.Variant != "classic" {
		return nil, ErrModeUnavailable
	}
	switch req.Mode {
	case "friend", "random", "bot":
		req.Stake = 0
	case "rubies":
		if !slices.Contains(s.Rubies.Stakes, req.Stake) {
			return nil, ErrStakeInvalid
		}
		if req.Opponent != "" || req.OpponentNickname != "" {
			return nil, ErrOpponentInvalid // solo avversari casuali, mai amici (spec §6.3)
		}
	default:
		return nil, ErrModeUnavailable
	}
	var id string
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// serializza le creazioni dello stesso utente, così il limite di match vale davvero
		if _, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE id = $1 FOR UPDATE`, userID); err != nil {
			return err
		}
		var active int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM matches
			WHERE (player_a = $1 OR player_b = $1) AND status IN ('pending', 'active')`, userID).Scan(&active); err != nil {
			return err
		}
		if active >= s.MaxActive {
			return ErrTooManyMatches
		}
		if req.Mode == "rubies" {
			if err := s.checkEligible(ctx, tx, userID); err != nil {
				return err
			}
		}
		if req.Mode == "random" || req.Mode == "rubies" {
			joined, err := s.joinRandom(ctx, tx, userID, req)
			if err != nil || joined != "" {
				id = joined
				return err
			}
			if err := s.insert(ctx, tx, &id, userID, nil, req); err != nil {
				return err
			}
			return s.lockStake(ctx, tx, id, userID, req.Stake)
		}
		if req.Mode == "bot" {
			opp, err := s.resolveBot(ctx, tx, userID, req)
			if err != nil {
				return err
			}
			// contro il computer non c'è invito: il match parte subito
			if err := s.insert(ctx, tx, &id, userID, &opp, req); err != nil {
				return err
			}
			_, err = tx.Exec(ctx, `UPDATE matches SET status = 'active' WHERE id = $1`, id)
			return err
		}
		opp, err := s.resolveOpponent(ctx, tx, userID, req)
		if err != nil {
			return err
		}
		return s.insert(ctx, tx, &id, userID, &opp, req)
	})
	if err != nil {
		return nil, err
	}
	return s.View(ctx, userID, id)
}

func (s *Service) insert(ctx context.Context, tx pgx.Tx, id *string, userID string, opponent *string, req CreateRequest) error {
	if err := tx.QueryRow(ctx, `INSERT INTO matches (lang, mode, variant, player_a, player_b, status, stake)
		VALUES ($1, $2, 'classic', $3, $4, 'pending', $5) RETURNING id::text`,
		req.Lang, req.Mode, userID, opponent, req.Stake).Scan(id); err != nil {
		return err
	}
	for n := 1; n <= Rounds; n++ {
		seed, err := game.NewSeed()
		if err != nil {
			return err
		}
		// config_version 0 = configurazione predefinita nel codice (game_config ancora vuota)
		if _, err := tx.Exec(ctx, `INSERT INTO rounds (match_id, round_no, seed, config_version) VALUES ($1, $2, $3, 0)`,
			*id, n, seed[:]); err != nil {
			return err
		}
	}
	return s.advance(ctx, tx, *id, userID)
}

func (s *Service) resolveOpponent(ctx context.Context, tx pgx.Tx, userID string, req CreateRequest) (string, error) {
	var opp string
	var err error
	switch {
	case req.Opponent != "":
		err = tx.QueryRow(ctx, `SELECT id::text FROM users WHERE id::text = $1 AND deleted_at IS NULL AND NOT is_bot`,
			req.Opponent).Scan(&opp)
	case req.OpponentNickname != "":
		err = tx.QueryRow(ctx, `SELECT id::text FROM users WHERE lower(nickname) = lower($1) AND deleted_at IS NULL AND NOT is_bot`,
			req.OpponentNickname).Scan(&opp)
	default:
		return "", ErrOpponentNotFound
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrOpponentNotFound
	}
	if err != nil {
		return "", err
	}
	if opp == userID {
		return "", ErrOpponentInvalid
	}
	var blocked bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM blocks
		WHERE (user_id = $1 AND blocked_id = $2) OR (user_id = $2 AND blocked_id = $1))`, userID, opp).Scan(&blocked); err != nil {
		return "", err
	}
	if blocked {
		return "", ErrOpponentNotFound // non si rivela il blocco
	}
	return opp, nil
}

// joinRandom cerca un match in attesa di avversario, con la stessa modalità, lingua e posta, in cui
// chi l'ha creato ha già giocato il round 1 (così chi entra può giocare subito), preferendo il
// rating più vicino entro la finestra di Matchmaking.
// Nella Sfida a rubini esclude anche gli amici e chi si è già sfidato nelle ultime 24 ore, e
// abbina solo giocatori della stessa fascia (spec §6.3).
// TODO: escludere stesso dispositivo e stessa rete quando ci saranno quei dati.
func (s *Service) joinRandom(ctx context.Context, tx pgx.Tx, userID string, req CreateRequest) (string, error) {
	me, err := myRating(ctx, tx, userID, req.Lang)
	if err != nil {
		return "", err
	}
	mm := s.Matchmaking
	var id string
	err = tx.QueryRow(ctx, `
		SELECT m.id::text FROM matches m
		LEFT JOIN ratings ra ON ra.user_id = m.player_a AND ra.lang = m.lang
		CROSS JOIN LATERAL (SELECT abs(coalesce(ra.rating, 1500) - $6) AS diff,
			extract(epoch FROM ($7 - m.created_at)) / 3600 AS hours) x
		WHERE m.mode = $3 AND m.lang = $1 AND m.stake = $4 AND m.status = 'pending' AND m.player_b IS NULL
		  AND (x.diff <= $8 + $9 * x.hours OR ($3 = 'random' AND x.hours >= $10))
		  AND ($3 <> 'rubies' OR `+rating.TierSQL("coalesce(ra.rating, 1500)")+` = `+rating.TierSQL("$6::float8")+`)
		  AND m.player_a <> $2
		  AND EXISTS (SELECT 1 FROM round_plays p JOIN rounds r ON r.id = p.round_id
		              WHERE r.match_id = m.id AND r.round_no = 1 AND p.user_id = m.player_a AND p.status = 'done')
		  AND NOT EXISTS (SELECT 1 FROM blocks b
		              WHERE (b.user_id = m.player_a AND b.blocked_id = $2) OR (b.user_id = $2 AND b.blocked_id = m.player_a))
		  AND ($3 <> 'rubies' OR (
		      NOT EXISTS (SELECT 1 FROM friends f
		              WHERE (f.user_id = m.player_a AND f.friend_id = $2) OR (f.user_id = $2 AND f.friend_id = m.player_a))
		      AND NOT EXISTS (SELECT 1 FROM matches x
		              WHERE x.mode = 'rubies' AND x.created_at > $5
		                AND ((x.player_a = m.player_a AND x.player_b = $2) OR (x.player_a = $2 AND x.player_b = m.player_a)))))
		ORDER BY x.diff, m.created_at
		LIMIT 1
		FOR UPDATE OF m SKIP LOCKED`, req.Lang, userID, req.Mode, req.Stake, s.now().Add(-s.Rubies.RepeatWindow),
		me, s.now(), mm.Window, mm.PerHour, mm.OpenAfter.Hours()).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `UPDATE matches SET player_b = $2, status = 'active' WHERE id = $1`, id, userID); err != nil {
		return "", err
	}
	if err := s.lockStake(ctx, tx, id, userID, req.Stake); err != nil {
		return "", err
	}
	return id, s.advance(ctx, tx, id, userID)
}

// checkEligible applica i requisiti della Sfida a rubini (spec §6.3, ACC-09).
func (s *Service) checkEligible(ctx context.Context, tx pgx.Tx, userID string) error {
	var (
		birth   *int
		created time.Time
		rounds  int
	)
	if err := tx.QueryRow(ctx, `SELECT birth_year, created_at,
		(SELECT count(*) FROM round_plays WHERE user_id = $1 AND status = 'done') FROM users WHERE id = $1`,
		userID).Scan(&birth, &created, &rounds); err != nil {
		return err
	}
	now := s.now()
	switch {
	case birth == nil:
		return fmt.Errorf("%w: età non dichiarata", ErrNotEligible)
	// prudente: senza la data esatta, si è certi della maggiore età solo dall'anno successivo
	case now.Year()-*birth-1 < s.Rubies.MinAge:
		return fmt.Errorf("%w: età", ErrNotEligible)
	case now.Sub(created) < s.Rubies.MinAccountAge:
		return fmt.Errorf("%w: account troppo recente", ErrNotEligible)
	case rounds < s.Rubies.MinRounds:
		return fmt.Errorf("%w: round giocati insufficienti", ErrNotEligible)
	}
	return nil
}

func (s *Service) lockStake(ctx context.Context, tx pgx.Tx, matchID, userID string, stake int64) error {
	if stake == 0 {
		return nil
	}
	_, err := wallet.Lock(ctx, tx, userID, stake, matchID, "stake:"+matchID+":"+userID)
	if errors.Is(err, wallet.ErrInsufficient) {
		return ErrInsufficient
	}
	return err
}

// Accept accetta l'invito di un amico.
func (s *Service) Accept(ctx context.Context, userID, matchID string) (*View, error) {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		m, err := lockMatch(ctx, tx, matchID, userID)
		if err != nil {
			return err
		}
		if m.seat(userID) != SeatB || m.Status != "pending" {
			return ErrNotInvited
		}
		_, err = tx.Exec(ctx, `UPDATE matches SET status = 'active' WHERE id = $1`, matchID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.View(ctx, userID, matchID)
}

// Decline rifiuta l'invito di un amico.
func (s *Service) Decline(ctx context.Context, userID, matchID string) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		m, err := lockMatch(ctx, tx, matchID, userID)
		if err != nil {
			return err
		}
		if m.seat(userID) != SeatB || m.Status != "pending" {
			return ErrNotInvited
		}
		if _, err := tx.Exec(ctx, `UPDATE matches SET status = 'declined', finished_at = now() WHERE id = $1`, matchID); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `DELETE FROM turns WHERE match_id = $1`, matchID)
		return err
	})
}

// Cancel annulla un match che si è creato e in cui l'avversario non è ancora entrato: ricerca
// di un avversario casuale (anche a rubini) o invito a un amico non ancora accettato. Nessun
// vincitore né statistica; la posta torna indietro.
func (s *Service) Cancel(ctx context.Context, userID, matchID string) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		m, err := lockMatch(ctx, tx, matchID, userID)
		if err != nil {
			return err
		}
		if m.seat(userID) != SeatA || m.Status != "pending" {
			return ErrNotCancellable
		}
		if _, err := tx.Exec(ctx, `UPDATE matches SET status = 'void', finished_at = now() WHERE id = $1`, matchID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM turns WHERE match_id = $1`, matchID); err != nil {
			return err
		}
		return s.settleStakes(ctx, tx, m, game.Draw)
	})
}

// StartRound avvia (o riprende) il round n del match per il giocatore.
func (s *Service) StartRound(ctx context.Context, userID, matchID string, n int) (*play.View, error) {
	if n < 1 || n > Rounds {
		return nil, ErrRoundInvalid
	}
	var (
		resumeID string
		view     *play.View
	)
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		m, err := lockMatch(ctx, tx, matchID, userID)
		if err != nil {
			return err
		}
		if m.Status != "pending" && m.Status != "active" {
			return ErrClosed
		}
		seat := m.seat(userID)
		var (
			playID string
			status string
		)
		err = tx.QueryRow(ctx, `SELECT p.id::text, p.status FROM round_plays p JOIN rounds r ON r.id = p.round_id
			WHERE r.match_id = $1 AND r.round_no = $2 AND p.user_id = $3`, matchID, n, userID).Scan(&playID, &status)
		switch {
		case err == nil && status == "done":
			return ErrRoundPlayed
		case err == nil:
			resumeID = playID // round già avviato: si riprende, non si ricomincia
			return nil
		case !errors.Is(err, pgx.ErrNoRows):
			return err
		}
		played, err := loadPlayed(ctx, tx, matchID, m)
		if err != nil {
			return err
		}
		if !played.CanPlay(seat, n) {
			return ErrNotYourTurn
		}
		if seat == SeatB && m.Status == "pending" {
			// giocare il proprio turno vale come accettazione dell'invito
			if _, err := tx.Exec(ctx, `UPDATE matches SET status = 'active' WHERE id = $1`, matchID); err != nil {
				return err
			}
		}
		var (
			roundID string
			seedB   []byte
		)
		if err := tx.QueryRow(ctx, `SELECT id::text, seed FROM rounds WHERE match_id = $1 AND round_no = $2`,
			matchID, n).Scan(&roundID, &seedB); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO round_plays (round_id, user_id, status) VALUES ($1, $2, 'building')
			RETURNING id::text`, roundID, userID).Scan(&playID); err != nil {
			return err
		}
		var seed game.Seed
		copy(seed[:], seedB)
		// lo stato del round va in Redis prima del commit: se la transazione fallisce resta
		// solo uno stato orfano che scade da solo
		view, err = s.play.StartRound(ctx, userID, m.langCode, play.StartOptions{ID: playID, Seed: seed, Kind: play.KindMatch})
		return err
	})
	if err != nil {
		return nil, err
	}
	if resumeID != "" {
		v, err := s.play.Get(ctx, userID, resumeID)
		if errors.Is(err, play.ErrNotFound) {
			// stato perso (scaduto): il round si chiude con quello che c'è
			if err := s.settleLost(ctx, resumeID); err != nil {
				return nil, err
			}
			return nil, ErrRoundPlayed
		}
		return v, err
	}
	return view, nil
}

// onPlayFinished salva il risultato di un round e fa avanzare il match. È idempotente.
func (s *Service) onPlayFinished(ctx context.Context, st *play.State, res *play.Result) error {
	return s.saveResult(ctx, st.ID, res.Grid, res.Words, res.Score)
}

func (s *Service) settleLost(ctx context.Context, playID string) error {
	return s.saveResult(ctx, playID, nil, nil, 0)
}

func (s *Service) saveResult(ctx context.Context, playID string, grid []game.Tile, words []play.Word, score int) error {
	if words == nil {
		words = []play.Word{}
	}
	wj, err := json.Marshal(words)
	if err != nil {
		return err
	}
	var gridText *string
	if len(grid) > 0 {
		g := make([]string, len(grid))
		for i, t := range grid {
			g[i] = string(t)
		}
		s := strings.Join(g, " ")
		gridText = &s
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var matchID, player, mode string
		var bot bool
		err := tx.QueryRow(ctx, `
			UPDATE round_plays p SET status = 'done', grid = $2, words = $3, score = $4, finished_at = now()
			FROM rounds r, matches m, users u WHERE p.id = $1 AND r.id = p.round_id AND m.id = r.match_id
			  AND u.id = p.user_id AND p.status <> 'done'
			RETURNING r.match_id::text, p.user_id::text, m.mode, u.is_bot`, playID, gridText, wj, score).Scan(&matchID, &player, &mode, &bot)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // già salvato
		}
		if err != nil {
			return err
		}
		if !bot {
			// contro il computer l'esperienza arriva solo a fine match, con un tetto giornaliero
			if err := progress.Round(ctx, tx, player, playID, wordList(words), score, mode != "bot"); err != nil {
				return err
			}
		}
		return s.advance(ctx, tx, matchID, player)
	})
}

// advance aggiorna il turno dopo una giocata, o chiude il match se è completo. actor è chi ha
// appena agito: non riceve notifiche per ciò che ha fatto lui.
func (s *Service) advance(ctx context.Context, tx pgx.Tx, matchID, actor string) error {
	m, err := lockMatch(ctx, tx, matchID, "")
	if err != nil {
		return err
	}
	if m.Status != "pending" && m.Status != "active" {
		return nil
	}
	played, err := loadPlayed(ctx, tx, matchID, m)
	if err != nil {
		return err
	}
	next, ok := played.Next()
	if !ok {
		return s.finalize(ctx, tx, m, actor)
	}
	holder := m.player(next.Seat)
	if m.Mode == "bot" && next.Seat == SeatB {
		// il bot gioca subito i suoi round, poi si ricontrolla il turno
		if err := s.playBot(ctx, tx, m, next.Round); err != nil {
			return err
		}
		return s.advance(ctx, tx, matchID, actor)
	}
	if holder == "" { // tocca a B ma l'avversario casuale non c'è ancora: nessuna scadenza
		_, err := tx.Exec(ctx, `DELETE FROM turns WHERE match_id = $1`, matchID)
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM turns WHERE match_id = $1 AND user_id <> $2`, matchID, holder); err != nil {
		return err
	}
	// se il turno resta allo stesso giocatore (es. B gioca round 1 e poi 2) la scadenza non cambia
	tag, err := tx.Exec(ctx, `INSERT INTO turns (match_id, user_id, due_at) VALUES ($1, $2, $3)
		ON CONFLICT (match_id, user_id) DO NOTHING`, matchID, holder, s.now().Add(s.TurnTimeout))
	if err != nil || tag.RowsAffected() == 0 || holder == actor || played == (Played{}) {
		return err // turno invariato, o tocca a chi ha appena agito, o match appena creato
	}
	// il turno passa all'altro: "tocca a te", o l'invito se un amico non ha ancora accettato
	kind := notify.KindTurn
	if m.Mode == "friend" && m.Status == "pending" {
		kind = notify.KindInvite
	}
	opp, err := nickname(ctx, tx, m.player(next.Seat.Other()))
	if err != nil {
		return err
	}
	return notify.Enqueue(ctx, tx, holder, kind, notify.Data("match_id", m.ID, "opponent", opp, "round", next.Round),
		fmt.Sprintf("turn:%s:%s:%d%d", m.ID, holder, next.Seat, next.Round))
}

func nickname(ctx context.Context, tx pgx.Tx, userID string) (string, error) {
	if userID == "" {
		return "", nil
	}
	var n string
	err := tx.QueryRow(ctx, `SELECT nickname FROM users WHERE id = $1`, userID).Scan(&n)
	return n, err
}

// ---------------------------------------------------------------- dati del match

type matchRow struct {
	ID, Lang, Mode, Variant, Status string
	Stake                           int64
	PlayerA                         string
	PlayerB                         *string
	Winner                          *string
	RoundsA, RoundsB                int
	CreatedAt                       time.Time
	FinishedAt                      *time.Time
	langCode                        game.Lang
}

func (m *matchRow) seat(userID string) Seat {
	if m.PlayerB != nil && *m.PlayerB == userID {
		return SeatB
	}
	return SeatA
}

func (m *matchRow) player(s Seat) string {
	if s == SeatA {
		return m.PlayerA
	}
	if m.PlayerB == nil {
		return ""
	}
	return *m.PlayerB
}

const matchCols = `id::text, lang, mode, variant, status, stake, player_a::text, player_b::text, winner::text,
	rounds_a, rounds_b, created_at, finished_at`

func scanMatch(row pgx.Row) (*matchRow, error) {
	var m matchRow
	err := row.Scan(&m.ID, &m.Lang, &m.Mode, &m.Variant, &m.Status, &m.Stake, &m.PlayerA, &m.PlayerB, &m.Winner,
		&m.RoundsA, &m.RoundsB, &m.CreatedAt, &m.FinishedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	m.langCode = game.Lang(m.Lang)
	return &m, err
}

// lockMatch blocca la riga del match. Se userID non è vuoto, il match deve essere suo.
func lockMatch(ctx context.Context, tx pgx.Tx, matchID, userID string) (*matchRow, error) {
	m, err := scanMatch(tx.QueryRow(ctx, `SELECT `+matchCols+` FROM matches WHERE id::text = $1 FOR UPDATE`, matchID))
	if err != nil {
		return nil, err
	}
	if userID != "" && m.PlayerA != userID && (m.PlayerB == nil || *m.PlayerB != userID) {
		return nil, ErrNotFound
	}
	return m, nil
}

type playRow struct {
	Seat   Seat
	Round  int
	Done   bool
	Score  int
	Grid   *string
	Words  []play.Word
	PlayID string
}

func loadPlays(ctx context.Context, q pgx.Tx, matchID string, m *matchRow) ([]playRow, error) {
	rows, err := q.Query(ctx, `SELECT p.id::text, p.user_id::text, r.round_no, p.status = 'done', p.score, p.grid, p.words
		FROM round_plays p JOIN rounds r ON r.id = p.round_id WHERE r.match_id = $1`, matchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []playRow
	for rows.Next() {
		var (
			p   playRow
			uid string
			wj  []byte
		)
		if err := rows.Scan(&p.PlayID, &uid, &p.Round, &p.Done, &p.Score, &p.Grid, &wj); err != nil {
			return nil, err
		}
		p.Seat = m.seat(uid)
		if err := json.Unmarshal(wj, &p.Words); err != nil {
			return nil, fmt.Errorf("match: parole del round %s: %w", p.PlayID, err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func loadPlayed(ctx context.Context, tx pgx.Tx, matchID string, m *matchRow) (Played, error) {
	var p Played
	plays, err := loadPlays(ctx, tx, matchID, m)
	for _, r := range plays {
		if r.Done {
			p[r.Seat][r.Round-1] = true
		}
	}
	return p, err
}

// wordList sono le parole trovate, per gli obiettivi.
func wordList(words []play.Word) []string {
	out := make([]string, len(words))
	for i, w := range words {
		out[i] = w.Word
	}
	return out
}
