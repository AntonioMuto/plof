// Package profile espone il profilo pubblico dei giocatori (spec §7.5): intestazione,
// statistiche, vetrina, testa a testa e ultimi match. Mostra solo nickname e dati di gioco.
package profile

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AntonioMuto/plof/backend/internal/rating"
)

var (
	ErrNotFound = errors.New("profile: giocatore non trovato")
	ErrPrivate  = errors.New("profile: profilo visibile solo agli amici")
)

// Service legge i profili.
type Service struct {
	pool *pgxpool.Pool
	now  func() time.Time
}

// NewService crea il servizio.
func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool, now: time.Now} }

// Header è l'intestazione, visibile anche a chi non può vedere il resto del profilo.
type Header struct {
	ID       string  `json:"id"`
	Nickname string  `json:"nickname"`
	AvatarID string  `json:"avatar_id"`
	FrameID  *string `json:"frame_id"`
	TitleID  *string `json:"title_id"`
	Level    int     `json:"level"`
	GameLang string  `json:"game_lang"`
	Bot      bool    `json:"bot"`
	Private  bool    `json:"private"`
	// Relazione con chi guarda: self, friend, pending_out, pending_in, none.
	Relation string `json:"relation"`
}

// Record è un primato con il round in cui è stato fatto (griglia apribile).
type Record struct {
	Score  int        `json:"score"`
	PlayID string     `json:"play_id"`
	Grid   []string   `json:"grid"`
	At     *time.Time `json:"at"`
}

// Stats sono le statistiche di una lingua (o il totale).
type Stats struct {
	Matches        int     `json:"matches"`
	Wins           int     `json:"wins"`
	Losses         int     `json:"losses"`
	Draws          int     `json:"draws"`
	WinRate        float64 `json:"win_rate"` // 0..1
	BestRoundScore int     `json:"best_round_score"`
	BestMatchScore int     `json:"best_match_score"`
	LongestWord    *string `json:"longest_word"`
	BestWord       *string `json:"best_word"`
	BestWordPoints int     `json:"best_word_points"`
	AvgWords       float64 `json:"avg_words_per_round"`
	AvgPoints      float64 `json:"avg_points_per_round"`
}

// Period sono i risultati in un periodo (ultimi 30 giorni, contro amici).
type Period struct {
	Matches int     `json:"matches"`
	Wins    int     `json:"wins"`
	Losses  int     `json:"losses"`
	Draws   int     `json:"draws"`
	WinRate float64 `json:"win_rate"`
}

// Daily sono i numeri della sfida giornaliera.
type Daily struct {
	Played        int  `json:"played"`
	BestRank      *int `json:"best_rank"`
	Podiums       int  `json:"podiums"`
	StreakCurrent int  `json:"streak_current"`
	StreakBest    int  `json:"streak_best"`
}

// Profile è il profilo completo.
type Profile struct {
	Header
	Stats        map[string]Stats   `json:"stats,omitempty"`   // it, en, total
	Ratings      map[string]Rating  `json:"ratings,omitempty"` // per lingua
	Last30       *Period            `json:"last_30_days,omitempty"`
	VsFriends    *Period            `json:"vs_friends,omitempty"`
	BestRound    *Record            `json:"best_round,omitempty"`
	Daily        *Daily             `json:"daily,omitempty"`
	Showcase     map[string]*string `json:"showcase,omitempty"` // personalizzazioni equipaggiate
	Avatars      *Collection        `json:"avatars,omitempty"`
	Tiles        *Collection        `json:"tiles,omitempty"`
	FavLetter    *string            `json:"favourite_letter,omitempty"`
	Achievements []string           `json:"achievements,omitempty"`
	HeadToHead   *HeadToHead        `json:"head_to_head,omitempty"` // solo se lo guarda un altro
}

// Collection è una raccolta: "12 / 60 avatar".
type Collection struct {
	Owned int `json:"owned"`
	Total int `json:"total"`
}

type querier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

// header legge l'intestazione e controlla se viewer può vedere il resto. Un blocco in una delle
// due direzioni rende il profilo inesistente.
func header(ctx context.Context, q querier, viewer, id string) (*Header, bool, error) {
	h := &Header{ID: id}
	var blocked bool
	err := q.QueryRow(ctx, `SELECT u.nickname, u.avatar_id, e.frame, u.title_id, u.level, u.game_lang, u.is_bot, u.profile_private,
			CASE WHEN u.id = $2 THEN 'self'
			     WHEN f.status = 'accepted' THEN 'friend'
			     WHEN f.user_id = $2 THEN 'pending_out'
			     WHEN f.friend_id = $2 THEN 'pending_in'
			     ELSE 'none' END,
			EXISTS (SELECT 1 FROM blocks b WHERE (b.user_id = u.id AND b.blocked_id = $2) OR (b.user_id = $2 AND b.blocked_id = u.id))
		FROM users u
		LEFT JOIN equipped e ON e.user_id = u.id
		LEFT JOIN friends f ON (f.user_id = u.id AND f.friend_id = $2) OR (f.user_id = $2 AND f.friend_id = u.id)
		WHERE u.id::text = $1 AND u.deleted_at IS NULL`, id, viewer).
		Scan(&h.Nickname, &h.AvatarID, &h.FrameID, &h.TitleID, &h.Level, &h.GameLang, &h.Bot, &h.Private, &h.Relation, &blocked)
	if errors.Is(err, pgx.ErrNoRows) || blocked {
		return nil, false, ErrNotFound
	}
	if err != nil {
		return nil, false, err
	}
	visible := !h.Private || h.Relation == "self" || h.Relation == "friend"
	return h, visible, nil
}

// Get restituisce il profilo di id visto da viewer. Se il profilo è privato e viewer non è un
// amico, restituisce solo l'intestazione.
func (s *Service) Get(ctx context.Context, viewer, id string) (*Profile, error) {
	var p *Profile
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		h, visible, err := header(ctx, tx, viewer, id)
		if err != nil {
			return err
		}
		p = &Profile{Header: *h}
		if !visible {
			return nil
		}
		uid := id
		if p.Stats, err = stats(ctx, tx, uid); err != nil {
			return err
		}
		if p.Ratings, err = ratings(ctx, tx, uid); err != nil {
			return err
		}
		if p.Last30, err = period(ctx, tx, uid, `m.finished_at > $2`, s.now().AddDate(0, 0, -30)); err != nil {
			return err
		}
		if p.VsFriends, err = period(ctx, tx, uid, `m.mode = 'friend' AND $2::timestamptz IS NOT NULL`, s.now()); err != nil {
			return err
		}
		if p.BestRound, err = bestRound(ctx, tx, uid); err != nil {
			return err
		}
		if p.Daily, err = daily(ctx, tx, uid); err != nil {
			return err
		}
		if err := showcase(ctx, tx, p); err != nil {
			return err
		}
		if p.FavLetter, err = favourite(ctx, tx, uid); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT achievement_id FROM user_achievements WHERE user_id = $1 ORDER BY unlocked_at, achievement_id`, uid)
		if err != nil {
			return err
		}
		if p.Achievements, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
			return err
		}
		if viewer != uid {
			if p.HeadToHead, err = headToHead(ctx, tx, viewer, uid); err != nil {
				return err
			}
		}
		return nil
	})
	return p, err
}

// Rating è il rating di una lingua con la fascia (spec §7.5).
type Rating struct {
	Rating      int         `json:"rating"`
	RD          int         `json:"rating_dev"`
	Tier        rating.Tier `json:"tier"`
	Provisional bool        `json:"provisional"` // poche partite: il valore è ancora incerto
}

func ratingView(r, rd float64) Rating {
	return Rating{Rating: int(math.Round(r)), RD: int(math.Round(rd)), Tier: rating.TierOf(r), Provisional: rd > rating.ProvisionalRD}
}

func ratings(ctx context.Context, q querier, uid string) (map[string]Rating, error) {
	rows, err := q.Query(ctx, `SELECT lang, rating, rating_dev FROM ratings WHERE user_id = $1`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]Rating{}
	for rows.Next() {
		var (
			lang  string
			r, rd float64
		)
		if err := rows.Scan(&lang, &r, &rd); err != nil {
			return nil, err
		}
		out[lang] = ratingView(r, rd)
	}
	return out, rows.Err()
}

func rate(w, n int) float64 {
	if n == 0 {
		return 0
	}
	return float64(w) / float64(n)
}

func stats(ctx context.Context, q querier, uid string) (map[string]Stats, error) {
	rows, err := q.Query(ctx, `SELECT lang, matches, wins, losses, draws, best_round_score, best_match_score,
		longest_word, best_word, best_word_points, words_total, rounds_total, points_total
		FROM user_stats WHERE user_id = $1`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]Stats{}
	var total Stats
	var tw, tr, tp int64
	for rows.Next() {
		var (
			lang      string
			s         Stats
			w, r, pts int64
		)
		if err := rows.Scan(&lang, &s.Matches, &s.Wins, &s.Losses, &s.Draws, &s.BestRoundScore, &s.BestMatchScore,
			&s.LongestWord, &s.BestWord, &s.BestWordPoints, &w, &r, &pts); err != nil {
			return nil, err
		}
		s.WinRate = rate(s.Wins, s.Matches)
		if r > 0 {
			s.AvgWords, s.AvgPoints = float64(w)/float64(r), float64(pts)/float64(r)
		}
		out[lang] = s
		total.Matches += s.Matches
		total.Wins += s.Wins
		total.Losses += s.Losses
		total.Draws += s.Draws
		total.BestRoundScore = max(total.BestRoundScore, s.BestRoundScore)
		total.BestMatchScore = max(total.BestMatchScore, s.BestMatchScore)
		if s.LongestWord != nil && (total.LongestWord == nil || len(*s.LongestWord) > len(*total.LongestWord)) {
			total.LongestWord = s.LongestWord
		}
		if s.BestWordPoints > total.BestWordPoints {
			total.BestWord, total.BestWordPoints = s.BestWord, s.BestWordPoints
		}
		tw, tr, tp = tw+w, tr+r, tp+pts
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	total.WinRate = rate(total.Wins, total.Matches)
	if tr > 0 {
		total.AvgWords, total.AvgPoints = float64(tw)/float64(tr), float64(tp)/float64(tr)
	}
	out["total"] = total
	return out, nil
}

// period conta i match conclusi (non contro il computer) che soddisfano cond; $2 è il parametro di cond.
func period(ctx context.Context, q querier, uid, cond string, arg any) (*Period, error) {
	var p Period
	err := q.QueryRow(ctx, `SELECT count(*),
			count(*) FILTER (WHERE m.winner = $1),
			count(*) FILTER (WHERE m.winner IS NOT NULL AND m.winner <> $1),
			count(*) FILTER (WHERE m.winner IS NULL)
		FROM matches m WHERE (m.player_a = $1 OR m.player_b = $1) AND m.mode <> 'bot'
			AND (m.status = 'finished' OR (m.status = 'expired' AND m.winner IS NOT NULL)) AND `+cond, uid, arg).
		Scan(&p.Matches, &p.Wins, &p.Losses, &p.Draws)
	p.WinRate = rate(p.Wins, p.Matches)
	return &p, err
}

func splitGrid(g *string) []string {
	if g == nil {
		return nil
	}
	return strings.Fields(*g)
}

// bestRound è il round dei match con più punti.
func bestRound(ctx context.Context, q querier, uid string) (*Record, error) {
	var (
		r    Record
		grid *string
	)
	err := q.QueryRow(ctx, `SELECT p.id::text, p.score, p.grid, p.finished_at FROM round_plays p
		JOIN rounds r ON r.id = p.round_id JOIN matches m ON m.id = r.match_id
		WHERE p.user_id = $1 AND p.status = 'done' AND m.mode <> 'bot' AND p.score > 0
		ORDER BY p.score DESC, p.finished_at LIMIT 1`, uid).Scan(&r.PlayID, &r.Score, &grid, &r.At)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	r.Grid = splitGrid(grid)
	return &r, err
}

func daily(ctx context.Context, q querier, uid string) (*Daily, error) {
	var d Daily
	if err := q.QueryRow(ctx, `SELECT count(*), min(rank), count(*) FILTER (WHERE rank <= 3)
		FROM daily_entries WHERE user_id = $1 AND NOT flagged`, uid).Scan(&d.Played, &d.BestRank, &d.Podiums); err != nil {
		return nil, err
	}
	var last *time.Time
	err := q.QueryRow(ctx, `SELECT current, best, last_day FROM streaks WHERE user_id = $1`, uid).Scan(&d.StreakCurrent, &d.StreakBest, &last)
	if errors.Is(err, pgx.ErrNoRows) {
		return &d, nil
	}
	// la serie è viva solo se l'ultimo giorno giocato è oggi o ieri (UTC)
	today := time.Now().UTC().Truncate(24 * time.Hour)
	if last == nil || today.Sub(*last) > 24*time.Hour {
		d.StreakCurrent = 0
	}
	return &d, err
}

func showcase(ctx context.Context, q querier, p *Profile) error {
	var e [6]*string
	err := q.QueryRow(ctx, `SELECT tile, table_bg, trail, drop_anim, word_fx, frame FROM equipped WHERE user_id = $1`, p.ID).
		Scan(&e[0], &e[1], &e[2], &e[3], &e[4], &e[5])
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	// solo ciò che si vede dagli altri (spec §7.1): tessere, tavolo, scia, cornice, avatar, titolo
	avatar := p.AvatarID
	p.Showcase = map[string]*string{"tile": e[0], "table": e[1], "trail": e[2], "frame": e[5], "avatar": &avatar, "title": p.TitleID}
	p.Avatars, p.Tiles = &Collection{}, &Collection{}
	return q.QueryRow(ctx, `SELECT
			count(*) FILTER (WHERE i.category = 'avatar' AND (inv.item_id IS NOT NULL OR coalesce((i.unlock_rule->>'free')::boolean, false))),
			count(*) FILTER (WHERE i.category = 'avatar'),
			count(*) FILTER (WHERE i.category = 'tile' AND (inv.item_id IS NOT NULL OR coalesce((i.unlock_rule->>'free')::boolean, false))),
			count(*) FILTER (WHERE i.category = 'tile')
		FROM items i LEFT JOIN inventory inv ON inv.item_id = i.id AND inv.user_id = $1`, p.ID).
		Scan(&p.Avatars.Owned, &p.Avatars.Total, &p.Tiles.Owned, &p.Tiles.Total)
}

// favourite è la lettera più usata nelle parole degli ultimi 100 round (una curiosità).
func favourite(ctx context.Context, q querier, uid string) (*string, error) {
	rows, err := q.Query(ctx, `SELECT words FROM round_plays WHERE user_id = $1 AND status = 'done'
		ORDER BY started_at DESC LIMIT 100`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var count [26]int
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var ws []struct {
			Word string `json:"word"`
		}
		if json.Unmarshal(raw, &ws) != nil {
			continue
		}
		for _, w := range ws {
			for _, c := range w.Word {
				if c >= 'A' && c <= 'Z' {
					count[c-'A']++
				}
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	best := -1
	for i, n := range count {
		if n > 0 && (best < 0 || n > count[best]) {
			best = i
		}
	}
	if best < 0 {
		return nil, nil
	}
	l := string(rune('A' + best))
	return &l, nil
}

// ---------------------------------------------------------------- testa a testa

// HeadToHead è il bilancio tra chi guarda e il giocatore.
type HeadToHead struct {
	YourWins  int        `json:"your_wins"`
	TheirWins int        `json:"their_wins"`
	Draws     int        `json:"draws"`
	Last      *LastMatch `json:"last_match"`
}

// LastMatch è l'ultimo match tra i due, per il pulsante "rivincita".
type LastMatch struct {
	ID     string `json:"id"`
	Result string `json:"result"` // win, loss, draw (dal punto di vista di chi guarda)
}

func headToHead(ctx context.Context, q querier, viewer, uid string) (*HeadToHead, error) {
	a, b, mine := viewer, uid, true
	if a > b {
		a, b, mine = b, a, false
	}
	var (
		h        HeadToHead
		wa, wb   int
		last     *string
		lastWin  *string
		lastStat *string
	)
	err := q.QueryRow(ctx, `SELECT h.wins_a, h.wins_b, h.draws, h.last_match::text, m.winner::text, m.status
		FROM head_to_head h LEFT JOIN matches m ON m.id = h.last_match
		WHERE h.user_a::text = $1 AND h.user_b::text = $2`, a, b).Scan(&wa, &wb, &h.Draws, &last, &lastWin, &lastStat)
	if errors.Is(err, pgx.ErrNoRows) {
		return &h, nil
	}
	if err != nil {
		return nil, err
	}
	h.YourWins, h.TheirWins = wa, wb
	if !mine {
		h.YourWins, h.TheirWins = wb, wa
	}
	if last != nil {
		res := "draw"
		switch {
		case lastWin != nil && *lastWin == viewer:
			res = "win"
		case lastWin != nil:
			res = "loss"
		}
		h.Last = &LastMatch{ID: *last, Result: res}
	}
	return &h, nil
}

// HeadToHead restituisce il bilancio con il giocatore (spec §12).
func (s *Service) HeadToHead(ctx context.Context, viewer, id string) (*HeadToHead, error) {
	if _, _, err := header(ctx, s.pool, viewer, id); err != nil {
		return nil, err
	}
	return headToHead(ctx, s.pool, viewer, id)
}

// ---------------------------------------------------------------- ultimi match

// MatchSummary è un match concluso nella lista del profilo.
type MatchSummary struct {
	ID         string    `json:"id"`
	Lang       string    `json:"lang"`
	Mode       string    `json:"mode"`
	Opponent   *Opp      `json:"opponent"`
	Result     string    `json:"result"` // win, loss, draw (dal punto di vista del profilo)
	RoundsWon  int       `json:"rounds_won"`
	RoundsLost int       `json:"rounds_lost"`
	FinishedAt time.Time `json:"finished_at"`
}

// Opp è l'avversario in un match della lista.
type Opp struct {
	ID       string `json:"id"`
	Nickname string `json:"nickname"`
	AvatarID string `json:"avatar_id"`
}

// Matches restituisce gli ultimi match conclusi del giocatore (spec §7.5: ultimi 10).
func (s *Service) Matches(ctx context.Context, viewer, id string, limit int) ([]MatchSummary, error) {
	_, visible, err := header(ctx, s.pool, viewer, id)
	if err != nil {
		return nil, err
	}
	if !visible {
		return nil, ErrPrivate
	}
	rows, err := s.pool.Query(ctx, `SELECT m.id::text, m.lang, m.mode, m.winner::text, m.rounds_a, m.rounds_b, m.player_a::text = $1,
			o.id::text, o.nickname, o.avatar_id, m.finished_at
		FROM matches m JOIN users o ON o.id = CASE WHEN m.player_a::text = $1 THEN m.player_b ELSE m.player_a END
		WHERE (m.player_a::text = $1 OR m.player_b::text = $1) AND m.status IN ('finished', 'expired') AND m.player_b IS NOT NULL
		ORDER BY m.finished_at DESC LIMIT $2`, id, limit)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (MatchSummary, error) {
		var (
			ms     MatchSummary
			winner *string
			ra, rb int
			isA    bool
			o      Opp
		)
		if err := r.Scan(&ms.ID, &ms.Lang, &ms.Mode, &winner, &ra, &rb, &isA, &o.ID, &o.Nickname, &o.AvatarID, &ms.FinishedAt); err != nil {
			return ms, err
		}
		ms.Opponent = &o
		ms.RoundsWon, ms.RoundsLost = ra, rb
		if !isA {
			ms.RoundsWon, ms.RoundsLost = rb, ra
		}
		switch {
		case winner == nil:
			ms.Result = "draw"
		case *winner == id:
			ms.Result = "win"
		default:
			ms.Result = "loss"
		}
		return ms, nil
	})
	if out == nil {
		out = []MatchSummary{}
	}
	return out, err
}
