package match

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/AntonioMuto/plof/backend/internal/game"
	"github.com/AntonioMuto/plof/backend/internal/play"
)

// Player è un giocatore come lo vede l'avversario.
type Player struct {
	ID       string  `json:"id"`
	Nickname string  `json:"nickname"`
	AvatarID string  `json:"avatar_id"`
	BotID    *string `json:"bot_id,omitempty"` // l'avversario è un personaggio del computer
}

// RoundView è un round visto da un giocatore: i punti dell'avversario compaiono solo dopo
// che il giocatore ha giocato quel round (spec §4.1).
type RoundView struct {
	Round          int  `json:"round"`
	YouPlayed      bool `json:"you_played"`
	OpponentPlayed bool `json:"opponent_played"`
	YourScore      *int `json:"your_score,omitempty"`
	OpponentScore  *int `json:"opponent_score,omitempty"`
}

// View è un match visto da un giocatore.
type View struct {
	ID       string      `json:"id"`
	Lang     string      `json:"lang"`
	Mode     string      `json:"mode"`
	Variant  string      `json:"variant"`
	Stake    int64       `json:"stake,omitempty"` // posta della Sfida a rubini
	Status   string      `json:"status"`
	You      Player      `json:"you"`
	Opponent *Player     `json:"opponent"` // nil: si cerca ancora un avversario
	Invited  bool        `json:"invited"`  // sei stato invitato e non hai ancora risposto
	Rounds   []RoundView `json:"rounds"`

	YourTurn  bool       `json:"your_turn"`
	NextRound *int       `json:"next_round,omitempty"` // round che puoi giocare adesso
	DueAt     *time.Time `json:"due_at,omitempty"`     // scadenza del tuo turno

	// Round vinti tra quelli che puoi vedere (es. 2-1), e esito a match chiuso.
	RoundsWon  int        `json:"rounds_won"`
	RoundsLost int        `json:"rounds_lost"`
	Result     *string    `json:"result,omitempty"` // win, loss, draw
	Rubies     *int64     `json:"rubies,omitempty"` // rubini guadagnati con il match (per l'animazione del resoconto)
	CreatedAt  time.Time  `json:"created_at"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
}

// View restituisce il match visto da userID.
func (s *Service) View(ctx context.Context, userID, matchID string) (*View, error) {
	var v *View
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		m, err := scanMatch(tx.QueryRow(ctx, `SELECT `+matchCols+` FROM matches WHERE id::text = $1`, matchID))
		if err != nil {
			return err
		}
		if m.PlayerA != userID && (m.PlayerB == nil || *m.PlayerB != userID) {
			return ErrNotFound
		}
		v, err = s.view(ctx, tx, m, userID)
		return err
	})
	return v, err
}

// ListFilter seleziona i match di List.
type ListFilter string

const (
	ListActive   ListFilter = "active"   // in attesa o in corso
	ListFinished ListFilter = "finished" // conclusi, scaduti, rifiutati
)

// List restituisce i match del giocatore: prima quelli in cui tocca a lui.
func (s *Service) List(ctx context.Context, userID string, f ListFilter) ([]*View, error) {
	statuses := []string{"pending", "active"}
	limit := s.MaxActive * 2
	if f == ListFinished {
		statuses, limit = []string{"finished", "expired", "declined", "void"}, 30
	}
	var out []*View
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+matchCols+` FROM matches
			WHERE (player_a = $1 OR player_b = $1) AND status = ANY($2)
			ORDER BY coalesce(finished_at, created_at) DESC LIMIT $3`, userID, statuses, limit)
		if err != nil {
			return err
		}
		ms, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (*matchRow, error) { return scanMatch(r) })
		if err != nil {
			return err
		}
		for _, m := range ms {
			v, err := s.view(ctx, tx, m, userID)
			if err != nil {
				return err
			}
			out = append(out, v)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	// prima i match in cui tocca a te
	sorted := make([]*View, 0, len(out))
	for _, v := range out {
		if v.YourTurn {
			sorted = append(sorted, v)
		}
	}
	for _, v := range out {
		if !v.YourTurn {
			sorted = append(sorted, v)
		}
	}
	return sorted, nil
}

func (s *Service) view(ctx context.Context, tx pgx.Tx, m *matchRow, userID string) (*View, error) {
	me := m.seat(userID)
	v := &View{
		ID: m.ID, Lang: m.Lang, Mode: m.Mode, Variant: m.Variant, Status: m.Status, Stake: m.Stake,
		CreatedAt: m.CreatedAt, FinishedAt: m.FinishedAt,
	}
	you, err := loadPlayer(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	v.You = *you
	if opp := m.player(me.Other()); opp != "" {
		if v.Opponent, err = loadPlayer(ctx, tx, opp); err != nil {
			return nil, err
		}
	}
	v.Invited = me == SeatB && m.Status == "pending"

	plays, err := loadPlays(ctx, tx, m.ID, m)
	if err != nil {
		return nil, err
	}
	var played Played
	var score [2][Rounds]int
	for _, p := range plays {
		if p.Done {
			played[p.Seat][p.Round-1] = true
			score[p.Seat][p.Round-1] = p.Score
		}
	}
	for n := 1; n <= Rounds; n++ {
		r := RoundView{Round: n, YouPlayed: played[me][n-1], OpponentPlayed: played[me.Other()][n-1]}
		if r.YouPlayed {
			ys := score[me][n-1]
			r.YourScore = &ys
			if r.OpponentPlayed { // visibile solo dopo aver giocato
				os := score[me.Other()][n-1]
				r.OpponentScore = &os
				switch {
				case ys > os:
					v.RoundsWon++
				case os > ys:
					v.RoundsLost++
				}
			}
		}
		v.Rounds = append(v.Rounds, r)
	}

	if m.Status == "pending" || m.Status == "active" {
		if next, ok := played.Next(); ok && next.Seat == me {
			v.YourTurn = true
			n := next.Round
			v.NextRound = &n
			var due time.Time
			err := tx.QueryRow(ctx, `SELECT due_at FROM turns WHERE match_id = $1 AND user_id = $2`, m.ID, userID).Scan(&due)
			if err == nil {
				v.DueAt = &due
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return nil, err
			}
		}
	}
	if m.Status == "finished" || m.Status == "expired" {
		r := "draw"
		if m.Winner != nil {
			if *m.Winner == userID {
				r = "win"
			} else {
				r = "loss"
			}
		}
		v.Result = &r
		if m.Stake > 0 {
			// Sfida a rubini: variazione netta rispetto alla posta
			var net int64
			switch r {
			case "win":
				net = m.potPayout(s.Rubies.FeePercent) - m.Stake
			case "loss":
				net = -m.Stake
			}
			v.Rubies = &net
		} else {
			var amount int64
			err := tx.QueryRow(ctx, `SELECT amount FROM wallet_tx WHERE idempotency_key = $1`, rewardKey(m.ID, userID)).Scan(&amount)
			if err == nil {
				v.Rubies = &amount
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return nil, err
			}
		}
	}
	return v, nil
}

func loadPlayer(ctx context.Context, tx pgx.Tx, id string) (*Player, error) {
	p := &Player{ID: id}
	err := tx.QueryRow(ctx, `SELECT u.nickname, u.avatar_id, b.id FROM users u LEFT JOIN bots b ON b.user_id = u.id
		WHERE u.id = $1`, id).Scan(&p.Nickname, &p.AvatarID, &p.BotID)
	return p, err
}

// ---------------------------------------------------------------- resoconto (spec §3.6)

// RecapSide è la metà del resoconto di un giocatore.
type RecapSide struct {
	Player         Player          `json:"player"`
	Score          int             `json:"score"`
	Grid           []game.Tile     `json:"grid"`
	Words          []play.Word     `json:"words"`
	BestMissed     *game.Solution  `json:"best_missed,omitempty"` // la parola migliore sfuggita su questa griglia
	Missed         []game.Solution `json:"missed"`                // le migliori sfuggite, al massimo 10
	Possible       int             `json:"possible_words"`
	PossiblePoints int             `json:"possible_points"`
}

// Recap è il resoconto affiancato di un round.
type Recap struct {
	Round        int       `json:"round"`
	You          RecapSide `json:"you"`
	Opponent     RecapSide `json:"opponent"`
	Common       []string  `json:"common"` // trovate da entrambi: si annullano
	OnlyYou      []string  `json:"only_you"`
	OnlyOpponent []string  `json:"only_opponent"`
	Winner       string    `json:"winner"` // you, opponent, draw
}

// Recap restituisce il resoconto del round n, disponibile quando entrambi l'hanno giocato.
func (s *Service) Recap(ctx context.Context, userID, matchID string, n int) (*Recap, error) {
	if n < 1 || n > Rounds {
		return nil, ErrRoundInvalid
	}
	var rc *Recap
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		m, err := scanMatch(tx.QueryRow(ctx, `SELECT `+matchCols+` FROM matches WHERE id::text = $1`, matchID))
		if err != nil {
			return err
		}
		if m.PlayerA != userID && (m.PlayerB == nil || *m.PlayerB != userID) {
			return ErrNotFound
		}
		me := m.seat(userID)
		plays, err := loadPlays(ctx, tx, matchID, m)
		if err != nil {
			return err
		}
		var sides [2]*playRow
		for i := range plays {
			if plays[i].Round == n && plays[i].Done {
				sides[plays[i].Seat] = &plays[i]
			}
		}
		if sides[me] == nil || sides[me.Other()] == nil {
			return ErrRecapUnavailable
		}
		rc = &Recap{Round: n}
		for seat, dst := range map[Seat]*RecapSide{me: &rc.You, me.Other(): &rc.Opponent} {
			p, err := loadPlayer(ctx, tx, m.player(seat))
			if err != nil {
				return err
			}
			*dst = s.side(*p, sides[seat], m.langCode)
		}
		var mine, theirs []string
		for _, w := range rc.You.Words {
			mine = append(mine, w.Word)
		}
		for _, w := range rc.Opponent.Words {
			theirs = append(theirs, w.Word)
		}
		cmp := game.CompareWords(mine, theirs)
		rc.Common, rc.OnlyYou, rc.OnlyOpponent = cmp.Common, cmp.OnlyA, cmp.OnlyB
		switch {
		case rc.You.Score > rc.Opponent.Score:
			rc.Winner = "you"
		case rc.Opponent.Score > rc.You.Score:
			rc.Winner = "opponent"
		default:
			rc.Winner = "draw"
		}
		return nil
	})
	return rc, err
}

func (s *Service) side(p Player, r *playRow, lang game.Lang) RecapSide {
	sd := RecapSide{Player: p, Score: r.Score, Words: r.Words, Missed: []game.Solution{}}
	if sd.Words == nil {
		sd.Words = []play.Word{}
	}
	if r.Grid == nil {
		return sd // round perso senza griglia (stato scaduto)
	}
	for _, t := range strings.Fields(*r.Grid) {
		sd.Grid = append(sd.Grid, game.Tile(t))
	}
	g, err := game.GridFromTiles(sd.Grid)
	if err != nil || s.dicts[lang] == nil {
		return sd
	}
	all := game.Solve(g, s.configs[lang], s.dicts[lang])
	sd.Possible = len(all)
	for _, sol := range all {
		sd.PossiblePoints += sol.Points
	}
	found := make([]game.Submission, len(r.Words))
	for i, w := range r.Words {
		found[i] = game.Submission{Word: w.Word, Verdict: game.Valid}
	}
	if missed := game.Missed(all, found); len(missed) > 0 {
		sd.BestMissed = &missed[0]
		sd.Missed = missed[:min(10, len(missed))]
	}
	return sd
}
