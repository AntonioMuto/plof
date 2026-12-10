// Package wallet gestisce i rubini (spec §6): saldo per utente e registro dei movimenti a sola
// aggiunta. Ogni movimento ha una chiave di idempotenza: ripetere un'operazione (un job rieseguito,
// una richiesta ripetuta dal client) non paga mai due volte.
//
// I rubini si guadagnano solo giocando e si spendono solo in oggetti estetici: non si comprano,
// non si convertono e non si scambiano (spec §6.1).
package wallet

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrInsufficient: saldo insufficiente per l'addebito.
var ErrInsufficient = errors.New("wallet: rubini insufficienti")

// Motivi dei movimenti (codici stabili, il client li traduce nello storico).
const (
	ReasonWelcome    = "welcome"
	ReasonDailyLogin = "daily_login"
	ReasonMatchWin   = "match_win"
	ReasonMatchLoss  = "match_loss"
	ReasonMatchDraw  = "match_draw"
	ReasonBotWin     = "bot_win"      // vittoria contro il computer
	ReasonStreak     = "daily_streak" // bonus serie di giorni consecutivi
	ReasonDailyPrize = "daily_prize"  // premio di fine giornata
)

// Rewards sono i premi in rubini (spec §6.2). Valori iniziali da tarare dopo la beta.
type Rewards struct {
	Welcome    int64
	DailyLogin int64
	MatchWin   int64
	MatchLoss  int64 // solo a match completato
	MatchDraw  int64
	// Tetto di match premiati al giorno contro lo stesso amico (anti-abuso, spec §6.2).
	FriendMatchesPerDay int
	// BotWin[l-1] è il premio per una vittoria contro il bot di livello l; BotWinsPerDay è il
	// tetto di vittorie premiate al giorno. Sconfitte e pareggi contro il bot non danno rubini.
	BotWin        []int64
	BotWinsPerDay int
}

// DefaultRewards restituisce i valori della spec. Il pareggio non è previsto dalla spec:
// si usa una via di mezzo tra vittoria e sconfitta. La spec dà 10/20/35/50 per i bot su 4 livelli:
// con 6 personaggi si interpola (valori provvisori).
func DefaultRewards() Rewards {
	return Rewards{
		Welcome: 300, DailyLogin: 50, MatchWin: 60, MatchLoss: 15, MatchDraw: 30, FriendMatchesPerDay: 5,
		BotWin: []int64{10, 15, 20, 35, 45, 50}, BotWinsPerDay: 10,
	}
}

// Tx registra un movimento. amount > 0 accredita, < 0 addebita. Va chiamata dentro la transazione
// dell'operazione che lo causa (es. la chiusura del match), così o succede tutto o niente.
// Restituisce false se un movimento con la stessa chiave esiste già (nessuna modifica).
func Tx(ctx context.Context, tx pgx.Tx, userID string, amount int64, reason, refType string, refID *string, key string) (bool, error) {
	if _, err := tx.Exec(ctx, `INSERT INTO wallets (user_id) VALUES ($1) ON CONFLICT DO NOTHING`, userID); err != nil {
		return false, err
	}
	var balance int64
	if err := tx.QueryRow(ctx, `SELECT coins FROM wallets WHERE user_id = $1 FOR UPDATE`, userID).Scan(&balance); err != nil {
		return false, err
	}
	next := balance + amount
	if next < 0 {
		return false, ErrInsufficient
	}
	var id int64
	err := tx.QueryRow(ctx, `INSERT INTO wallet_tx (user_id, amount, balance_after, reason, ref_type, ref_id, idempotency_key)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6, $7)
		ON CONFLICT (idempotency_key) DO NOTHING RETURNING id`,
		userID, amount, next, reason, refType, refID, key).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	_, err = tx.Exec(ctx, `UPDATE wallets SET coins = $2, updated_at = now() WHERE user_id = $1`, userID, next)
	return err == nil, err
}

// Balance è il saldo.
type Balance struct {
	Rubies int64 `json:"rubies"`
	Locked int64 `json:"locked"` // poste bloccate nelle Sfide a rubini in corso
}

// Entry è un movimento dello storico.
type Entry struct {
	ID           int64     `json:"id"`
	Amount       int64     `json:"amount"`
	BalanceAfter int64     `json:"balance_after"`
	Reason       string    `json:"reason"`
	RefType      *string   `json:"ref_type,omitempty"`
	RefID        *string   `json:"ref_id,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

// Service espone saldo, storico e bonus giornaliero.
type Service struct {
	pool    *pgxpool.Pool
	Rewards Rewards
	now     func() time.Time
}

// NewService crea il servizio con i premi predefiniti.
func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, Rewards: DefaultRewards(), now: time.Now}
}

// Balance restituisce il saldo (0 se l'utente non ha ancora un portafoglio).
func (s *Service) Balance(ctx context.Context, userID string) (Balance, error) {
	var b Balance
	err := s.pool.QueryRow(ctx, `SELECT coins, locked FROM wallets WHERE user_id = $1`, userID).Scan(&b.Rubies, &b.Locked)
	if errors.Is(err, pgx.ErrNoRows) {
		return Balance{}, nil
	}
	return b, err
}

// History restituisce i movimenti più recenti; before è l'id da cui continuare (0 = dall'inizio).
func (s *Service) History(ctx context.Context, userID string, before int64, limit int) ([]Entry, error) {
	if before <= 0 {
		before = 1<<62 - 1
	}
	rows, err := s.pool.Query(ctx, `SELECT id, amount, balance_after, reason, ref_type, ref_id::text, created_at
		FROM wallet_tx WHERE user_id = $1 AND id < $2 ORDER BY id DESC LIMIT $3`, userID, before, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Entry, error) {
		var e Entry
		err := r.Scan(&e.ID, &e.Amount, &e.BalanceAfter, &e.Reason, &e.RefType, &e.RefID, &e.CreatedAt)
		return e, err
	})
}

// LoginBonus è l'esito del riscatto del bonus giornaliero.
type LoginBonus struct {
	Granted bool      `json:"granted"` // false: già riscattato oggi
	Amount  int64     `json:"amount"`
	Rubies  int64     `json:"rubies"`
	NextAt  time.Time `json:"next_at"` // da quando si può riscattare il prossimo
}

// ClaimDailyLogin accredita il bonus giornaliero di accesso, una volta per giorno UTC.
// TODO: allineare il giorno a quello della sfida giornaliera quando sarà deciso (spec §19.2).
func (s *Service) ClaimDailyLogin(ctx context.Context, userID string) (*LoginBonus, error) {
	now := s.now().UTC()
	day := now.Format(time.DateOnly)
	next := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC)
	res := &LoginBonus{NextAt: next}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		ok, err := Tx(ctx, tx, userID, s.Rewards.DailyLogin, ReasonDailyLogin, "", nil, "login:"+day+":"+userID)
		if err != nil {
			return err
		}
		res.Granted = ok
		if ok {
			res.Amount = s.Rewards.DailyLogin
		}
		return tx.QueryRow(ctx, `SELECT coins FROM wallets WHERE user_id = $1`, userID).Scan(&res.Rubies)
	})
	return res, err
}

// Motivi dei movimenti della Sfida a rubini (spec §6.3).
const (
	ReasonStakeLock   = "stake_lock"   // posta bloccata all'ingresso nel match
	ReasonStakeWin    = "stake_win"    // piatto vinto, meno la commissione
	ReasonStakeRefund = "stake_refund" // pareggio o match annullato: posta restituita
)

// Lock blocca una posta: i rubini escono dal saldo disponibile e restano in escrow fino alla
// chiusura del match. Restituisce false se la chiave era già stata usata.
func Lock(ctx context.Context, tx pgx.Tx, userID string, amount int64, matchID, key string) (bool, error) {
	ok, err := Tx(ctx, tx, userID, -amount, ReasonStakeLock, "match", &matchID, key)
	if err != nil || !ok {
		return ok, err
	}
	_, err = tx.Exec(ctx, `UPDATE wallets SET locked = locked + $2 WHERE user_id = $1`, userID, amount)
	return true, err
}

// Unlock toglie una posta dall'escrow alla chiusura del match. I rubini vinti o restituiti si
// accreditano a parte con Tx; quelli persi restano semplicemente fuori dal saldo.
func Unlock(ctx context.Context, tx pgx.Tx, userID string, amount int64) error {
	tag, err := tx.Exec(ctx, `UPDATE wallets SET locked = locked - $2 WHERE user_id = $1 AND locked >= $2`, userID, amount)
	if err == nil && tag.RowsAffected() == 0 {
		err = errors.New("wallet: posta bloccata inferiore all'importo da sbloccare")
	}
	return err
}
