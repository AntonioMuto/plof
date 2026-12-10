// Package daily gestisce la sfida giornaliera (spec §4.3, §13.4): stesse 25 tessere per tutti
// nella stessa lingua, un tentativo al giorno, classifica, premi dopo il controllo anti-cheat,
// serie di giorni consecutivi, archivio da rigiocare come allenamento.
package daily

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AntonioMuto/plof/backend/internal/anticheat"
	"github.com/AntonioMuto/plof/backend/internal/dict"
	"github.com/AntonioMuto/plof/backend/internal/game"
	"github.com/AntonioMuto/plof/backend/internal/play"
	"github.com/AntonioMuto/plof/backend/internal/progress"
	"github.com/AntonioMuto/plof/backend/internal/wallet"
)

// KindDaily è il tipo dei round della sfida giornaliera nel servizio play.
const KindDaily = "daily"

// Errori del servizio.
var (
	ErrLangUnavailable = errors.New("daily: lingua non disponibile")
	ErrAlreadyPlayed   = errors.New("daily: sfida di oggi già giocata")
	ErrNotPlayed       = errors.New("daily: sfida non ancora giocata")
	ErrDayInvalid      = errors.New("daily: giorno non valido")
	ErrNotArchived     = errors.New("daily: la sfida di questo giorno non è ancora in archivio")
)

// Prizes sono i premi della sfida giornaliera in rubini (spec §4.3, §6.2).
type Prizes struct {
	First, Second, Third int64
	Top10                int64 // primo 10% (escluso il podio)
	Participation        int64
	StreakPerDay         int64 // bonus serie: per ogni giorno consecutivo...
	StreakMax            int64 // ...fino a questo massimo
}

// DefaultPrizes restituisce i valori della spec.
func DefaultPrizes() Prizes {
	return Prizes{First: 1000, Second: 600, Third: 400, Top10: 100, Participation: 30, StreakPerDay: 10, StreakMax: 100}
}

// Service gestisce la sfida giornaliera.
type Service struct {
	pool    *pgxpool.Pool
	play    *play.Service
	configs map[game.Lang]*game.Config
	dicts   map[game.Lang]*dict.Trie
	now     func() time.Time

	// Loc è il fuso in cui cambia il giorno. La spec non ha ancora deciso (§19.2): UTC per ora.
	Loc *time.Location
	// CloseGrace: un giorno si chiude questo tempo dopo la mezzanotte, per lasciar finire i round
	// iniziati poco prima.
	CloseGrace time.Duration
	// TopCheck: quanti primi posti ricontrollare con l'anti-cheat prima dei premi (spec §13.4).
	TopCheck  int
	Prizes    Prizes
	AntiCheat anticheat.Rules
}

// NewService crea il servizio e si registra per la chiusura dei round giornalieri.
func NewService(pool *pgxpool.Pool, ps *play.Service, configs map[game.Lang]*game.Config, dicts map[game.Lang]*dict.Trie) *Service {
	s := &Service{
		pool: pool, play: ps, configs: configs, dicts: dicts, now: time.Now,
		Loc: time.UTC, CloseGrace: 10 * time.Minute, TopCheck: 50,
		Prizes: DefaultPrizes(), AntiCheat: anticheat.DefaultRules(),
	}
	ps.OnFinish(KindDaily, s.onFinish)
	return s
}

// SetClock sostituisce l'orologio (per i test).
func (s *Service) SetClock(now func() time.Time) { s.now = now }

func (s *Service) today() time.Time {
	n := s.now().In(s.Loc)
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

func dayString(d time.Time) string { return d.Format(time.DateOnly) }

// ParseDay legge un giorno AAAA-MM-GG.
func ParseDay(s string) (time.Time, error) {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return time.Time{}, ErrDayInvalid
	}
	return d, nil
}

// seed crea (se serve) la sfida del giorno e ne restituisce il seme. Il seme di un giorno è
// casuale e salvato: non si può ricavare dalla data.
func (s *Service) seed(ctx context.Context, tx pgx.Tx, day time.Time, lang game.Lang) (game.Seed, error) {
	var seed game.Seed
	fresh, err := game.NewSeed()
	if err != nil {
		return seed, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO daily_challenges (day, lang, seed, config_version) VALUES ($1, $2, $3, 0)
		ON CONFLICT DO NOTHING`, day, lang, fresh[:]); err != nil {
		return seed, err
	}
	var b []byte
	if err := tx.QueryRow(ctx, `SELECT seed FROM daily_challenges WHERE day = $1 AND lang = $2`, day, lang).Scan(&b); err != nil {
		return seed, err
	}
	copy(seed[:], b)
	return seed, nil
}

// ---------------------------------------------------------------- stato del giorno

// Streak è la serie di giorni consecutivi giocati.
type Streak struct {
	Current int `json:"current"`
	Best    int `json:"best"`
}

// Status è lo stato della sfida di oggi per un giocatore.
type Status struct {
	Day          string    `json:"day"`
	Lang         game.Lang `json:"lang"`
	Played       bool      `json:"played"`
	InProgress   *string   `json:"in_progress,omitempty"` // id del round avviato e non chiuso
	Score        *int      `json:"score,omitempty"`
	Rank         *int      `json:"rank,omitempty"`
	Participants int       `json:"participants"`
	ClosesAt     time.Time `json:"closes_at"`
	Streak       Streak    `json:"streak"`
	Prizes       []Prize   `json:"prizes"`
}

// Prize è una riga della tabella premi mostrata al giocatore.
type Prize struct {
	Position string `json:"position"` // 1, 2, 3, top10, participation
	Rubies   int64  `json:"rubies"`
}

func (s *Service) prizeTable() []Prize {
	p := s.Prizes
	return []Prize{{"1", p.First}, {"2", p.Second}, {"3", p.Third}, {"top10", p.Top10}, {"participation", p.Participation}}
}

// Status restituisce lo stato di oggi.
func (s *Service) Status(ctx context.Context, userID string, lang game.Lang) (*Status, error) {
	if s.configs[lang] == nil || s.dicts[lang] == nil {
		return nil, ErrLangUnavailable
	}
	day := s.today()
	st := &Status{Day: dayString(day), Lang: lang, Prizes: s.prizeTable()}
	st.ClosesAt = time.Date(day.Year(), day.Month(), day.Day()+1, 0, 0, 0, 0, s.Loc)
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		var (
			id     string
			status string
		)
		err := tx.QueryRow(ctx, `SELECT id::text, status FROM round_plays WHERE daily_day = $1 AND daily_lang = $2 AND user_id = $3`,
			day, lang, userID).Scan(&id, &status)
		switch {
		case err == nil && status == "done":
			st.Played = true
		case err == nil:
			st.InProgress = &id
		case !errors.Is(err, pgx.ErrNoRows):
			return err
		}
		if st.Played {
			var e entry
			if err := tx.QueryRow(ctx, `SELECT score, longest_word, finished_at, flagged FROM daily_entries
				WHERE day = $1 AND lang = $2 AND user_id = $3`, day, lang, userID).Scan(&e.score, &e.longest, &e.finished, &e.flagged); err != nil {
				return err
			}
			st.Score = &e.score
			if !e.flagged {
				r, err := liveRank(ctx, tx, day, lang, e)
				if err != nil {
					return err
				}
				st.Rank = &r
			}
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM daily_entries WHERE day = $1 AND lang = $2 AND NOT flagged`,
			day, lang).Scan(&st.Participants); err != nil {
			return err
		}
		var last *time.Time
		err = tx.QueryRow(ctx, `SELECT current, best, last_day FROM streaks WHERE user_id = $1`, userID).
			Scan(&st.Streak.Current, &st.Streak.Best, &last)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		// la serie è viva se l'ultimo giorno giocato è oggi o ieri
		if err == nil && last != nil && day.Sub(*last) > 24*time.Hour {
			st.Streak.Current = 0
		}
		return err
	})
	return st, err
}

type entry struct {
	score, longest int
	finished       time.Time
	flagged        bool
}

// liveRank è la posizione in classifica: punti, poi parola più lunga, poi chi ha finito prima.
func liveRank(ctx context.Context, tx pgx.Tx, day time.Time, lang game.Lang, e entry) (int, error) {
	var better int
	err := tx.QueryRow(ctx, `SELECT count(*) FROM daily_entries WHERE day = $1 AND lang = $2 AND NOT flagged
		AND (score > $3 OR (score = $3 AND longest_word > $4) OR (score = $3 AND longest_word = $4 AND finished_at < $5))`,
		day, lang, e.score, e.longest, e.finished).Scan(&better)
	return better + 1, err
}

// ---------------------------------------------------------------- gioco

// Start avvia (o riprende) il round di oggi.
func (s *Service) Start(ctx context.Context, userID string, lang game.Lang) (*play.View, error) {
	if s.configs[lang] == nil || s.dicts[lang] == nil {
		return nil, ErrLangUnavailable
	}
	day := s.today()
	var (
		view   *play.View
		resume string
	)
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		seed, err := s.seed(ctx, tx, day, lang)
		if err != nil {
			return err
		}
		var id, status string
		err = tx.QueryRow(ctx, `INSERT INTO round_plays (user_id, status, daily_day, daily_lang) VALUES ($1, 'building', $2, $3)
			ON CONFLICT (daily_day, daily_lang, user_id) WHERE daily_day IS NOT NULL DO NOTHING RETURNING id::text`,
			userID, day, lang).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			if err := tx.QueryRow(ctx, `SELECT id::text, status FROM round_plays WHERE daily_day = $1 AND daily_lang = $2 AND user_id = $3`,
				day, lang, userID).Scan(&id, &status); err != nil {
				return err
			}
			if status == "done" {
				return ErrAlreadyPlayed
			}
			resume = id
			return nil
		}
		if err != nil {
			return err
		}
		view, err = s.play.StartRound(ctx, userID, lang, play.StartOptions{ID: id, Seed: seed, Kind: KindDaily})
		return err
	})
	if err != nil {
		return nil, err
	}
	if resume != "" {
		v, err := s.play.Get(ctx, userID, resume)
		if errors.Is(err, play.ErrNotFound) {
			// stato perso: il tentativo vale con quello che c'è (0 punti)
			if err := s.save(ctx, resume, nil, nil, 0); err != nil {
				return nil, err
			}
			return nil, ErrAlreadyPlayed
		}
		return v, err
	}
	return view, nil
}

func (s *Service) onFinish(ctx context.Context, st *play.State, res *play.Result) error {
	return s.save(ctx, st.ID, res.Grid, res.Words, res.Score)
}

// save registra il risultato: round, voce di classifica, serie e bonus serie. Idempotente.
func (s *Service) save(ctx context.Context, playID string, grid []game.Tile, words []play.Word, score int) error {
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
		x := strings.Join(g, " ")
		gridText = &x
	}
	longest := 0
	for _, w := range words {
		longest = max(longest, len(w.Word))
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var (
			day    time.Time
			lang   string
			userID string
		)
		err := tx.QueryRow(ctx, `UPDATE round_plays SET status = 'done', grid = $2, words = $3, score = $4, finished_at = now()
			WHERE id = $1 AND status <> 'done' AND daily_day IS NOT NULL
			RETURNING daily_day, daily_lang, user_id::text`, playID, gridText, wj, score).Scan(&day, &lang, &userID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // già salvato
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO daily_entries (day, lang, user_id, play_id, score, longest_word, finished_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`, day, lang, userID, playID, score, longest, s.now()); err != nil {
			return err
		}
		if err := s.bumpStreak(ctx, tx, userID, day); err != nil {
			return err
		}
		list := make([]string, len(words))
		for i, w := range words {
			list[i] = w.Word
		}
		if err := progress.Round(ctx, tx, userID, playID, list, score, false); err != nil {
			return err
		}
		var streak int
		if err := tx.QueryRow(ctx, `SELECT current FROM streaks WHERE user_id = $1`, userID).Scan(&streak); err != nil {
			return err
		}
		// esperienza una volta al giorno, anche giocando in due lingue
		return progress.DailyPlayed(ctx, tx, userID, dayString(day), streak)
	})
}

// bumpStreak aggiorna la serie (una sola volta al giorno, anche giocando in due lingue) e
// accredita il bonus serie: +10 rubini per giorno consecutivo, fino a +100 (spec §6.2).
func (s *Service) bumpStreak(ctx context.Context, tx pgx.Tx, userID string, day time.Time) error {
	var (
		current, best int
		last          *time.Time
	)
	err := tx.QueryRow(ctx, `SELECT current, best, last_day FROM streaks WHERE user_id = $1 FOR UPDATE`, userID).Scan(&current, &best, &last)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	switch {
	case last != nil && last.Equal(day):
		return nil // già contato oggi
	case last != nil && day.Sub(*last) == 24*time.Hour:
		current++
	default:
		current = 1
	}
	best = max(best, current)
	if _, err := tx.Exec(ctx, `INSERT INTO streaks (user_id, current, best, last_day) VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id) DO UPDATE SET current = $2, best = $3, last_day = $4`, userID, current, best, day); err != nil {
		return err
	}
	bonus := min(int64(current)*s.Prizes.StreakPerDay, s.Prizes.StreakMax)
	_, err = wallet.Tx(ctx, tx, userID, bonus, wallet.ReasonStreak, "", nil, "streak:"+dayString(day)+":"+userID)
	return err
}

// Replay avvia come allenamento la sfida di un giorno passato (archivio, spec §4.3): niente
// classifica né premi.
func (s *Service) Replay(ctx context.Context, userID string, day time.Time, lang game.Lang) (*play.View, error) {
	if s.configs[lang] == nil || s.dicts[lang] == nil {
		return nil, ErrLangUnavailable
	}
	if !day.Before(s.today()) {
		return nil, ErrNotArchived // la sfida di oggi non si può provare prima di giocarla
	}
	var b []byte
	err := s.pool.QueryRow(ctx, `SELECT seed FROM daily_challenges WHERE day = $1 AND lang = $2`, day, lang).Scan(&b)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotArchived
	}
	if err != nil {
		return nil, err
	}
	var seed game.Seed
	copy(seed[:], b)
	return s.play.StartRound(ctx, userID, lang, play.StartOptions{ID: newID(), Seed: seed, Kind: play.KindPractice})
}

func newID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Sprintf("daily: id casuale: %v", err))
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
