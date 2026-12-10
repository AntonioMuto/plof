package daily

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/AntonioMuto/plof/backend/internal/game"
	"github.com/AntonioMuto/plof/backend/internal/notify"
	"github.com/AntonioMuto/plof/backend/internal/play"
	"github.com/AntonioMuto/plof/backend/internal/progress"
	"github.com/AntonioMuto/plof/backend/internal/wallet"
)

// Row è una riga di classifica.
type Row struct {
	Rank     int    `json:"rank"`
	UserID   string `json:"user_id"`
	Nickname string `json:"nickname"`
	AvatarID string `json:"avatar_id"`
	Score    int    `json:"score"`
	Longest  int    `json:"longest_word"`
	Prize    *int64 `json:"prize,omitempty"` // a giornata chiusa
}

// Board è una pagina di classifica.
type Board struct {
	Day        string    `json:"day"`
	Lang       game.Lang `json:"lang"`
	Scope      string    `json:"scope"`
	Closed     bool      `json:"closed"`
	Rows       []Row     `json:"rows"`
	Me         *Row      `json:"me,omitempty"` // la mia riga, anche se non è nella pagina
	NextOffset *int      `json:"next_offset,omitempty"`
	Total      int       `json:"total"` // giocatori in classifica (con lo stesso filtro)
}

const pageSize = 50

// order è l'ordine di classifica: punti, parola più lunga, chi ha finito prima (spec §4.3).
const order = `e.score DESC, e.longest_word DESC, e.finished_at, e.user_id`

// Leaderboard restituisce una pagina della classifica del giorno; scope è "all" o "friends".
func (s *Service) Leaderboard(ctx context.Context, userID string, day time.Time, lang game.Lang, scope string, offset int) (*Board, error) {
	b := &Board{Day: dayString(day), Lang: lang, Scope: scope, Rows: []Row{}}
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		var closed *time.Time
		err := tx.QueryRow(ctx, `SELECT closed_at FROM daily_challenges WHERE day = $1 AND lang = $2`, day, lang).Scan(&closed)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // nessuno ha ancora giocato
		}
		if err != nil {
			return err
		}
		b.Closed = closed != nil
		filter := ""
		if scope == "friends" {
			filter = ` AND (e.user_id = $3 OR e.user_id IN (
				SELECT friend_id FROM friends WHERE user_id = $3 AND status = 'accepted'
				UNION SELECT user_id FROM friends WHERE friend_id = $3 AND status = 'accepted'))`
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM daily_entries e
			WHERE e.day = $1 AND e.lang = $2 AND $3::uuid IS NOT NULL AND NOT e.flagged`+filter, day, lang, userID).Scan(&b.Total); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT e.user_id::text, u.nickname, u.avatar_id, e.score, e.longest_word, e.prize
			FROM daily_entries e JOIN users u ON u.id = e.user_id
			WHERE e.day = $1 AND e.lang = $2 AND $3::uuid IS NOT NULL AND NOT e.flagged`+filter+`
			ORDER BY `+order+` LIMIT `+strconv.Itoa(pageSize+1)+` OFFSET $4`, day, lang, userID, offset)
		if err != nil {
			return err
		}
		i := 0
		for rows.Next() {
			var r Row
			if err := rows.Scan(&r.UserID, &r.Nickname, &r.AvatarID, &r.Score, &r.Longest, &r.Prize); err != nil {
				rows.Close()
				return err
			}
			r.Rank = offset + i + 1
			i++
			b.Rows = append(b.Rows, r)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		if len(b.Rows) > pageSize {
			b.Rows = b.Rows[:pageSize]
			next := offset + pageSize
			b.NextOffset = &next
		}

		// la mia riga, con la posizione nella classifica generale
		var (
			e    entry
			me   Row
			rank *int
		)
		err = tx.QueryRow(ctx, `SELECT e.score, e.longest_word, e.finished_at, e.flagged, e.rank, e.prize, u.nickname, u.avatar_id
			FROM daily_entries e JOIN users u ON u.id = e.user_id WHERE e.day = $1 AND e.lang = $2 AND e.user_id = $3`,
			day, lang, userID).Scan(&e.score, &e.longest, &e.finished, &e.flagged, &rank, &me.Prize, &me.Nickname, &me.AvatarID)
		if errors.Is(err, pgx.ErrNoRows) || e.flagged {
			return nil
		}
		if err != nil {
			return err
		}
		me.UserID, me.Score, me.Longest = userID, e.score, e.longest
		if rank != nil {
			me.Rank = *rank
		} else {
			if me.Rank, err = liveRank(ctx, tx, day, lang, e); err != nil {
				return err
			}
		}
		b.Me = &me
		return nil
	})
	return b, err
}

// ---------------------------------------------------------------- chiusura della giornata

// Close chiude le giornate finite: anti-cheat sui primi posti, posizioni definitive e premi
// (spec §13.4). È idempotente: una giornata già chiusa non viene toccata e i premi hanno chiavi
// di idempotenza. Restituisce quante giornate (per lingua) ha chiuso.
func (s *Service) Close(ctx context.Context) (int, error) {
	rows, err := s.pool.Query(ctx, `SELECT day, lang FROM daily_challenges WHERE closed_at IS NULL AND day < $1 ORDER BY day`, s.today())
	if err != nil {
		return 0, err
	}
	type key struct {
		day  time.Time
		lang string
	}
	keys, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (key, error) {
		var k key
		return k, r.Scan(&k.day, &k.lang)
	})
	if err != nil {
		return 0, err
	}
	n := 0
	for _, k := range keys {
		end := time.Date(k.day.Year(), k.day.Month(), k.day.Day()+1, 0, 0, 0, 0, s.Loc)
		if s.now().Before(end.Add(s.CloseGrace)) {
			continue // lascia finire i round iniziati prima di mezzanotte
		}
		if err := s.settleOpen(ctx, k.day, game.Lang(k.lang)); err != nil {
			return n, err
		}
		closed, err := s.closeDay(ctx, k.day, game.Lang(k.lang))
		if err != nil {
			return n, err
		}
		if closed {
			n++
		}
	}
	return n, nil
}

// settleOpen chiude i round del giorno rimasti aperti (app chiusa a metà).
func (s *Service) settleOpen(ctx context.Context, day time.Time, lang game.Lang) error {
	rows, err := s.pool.Query(ctx, `SELECT id::text, user_id::text FROM round_plays
		WHERE daily_day = $1 AND daily_lang = $2 AND status <> 'done'`, day, lang)
	if err != nil {
		return err
	}
	type open struct{ id, user string }
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (open, error) {
		var o open
		return o, r.Scan(&o.id, &o.user)
	})
	if err != nil {
		return err
	}
	for _, o := range list {
		_, err := s.play.Finish(ctx, o.user, o.id)
		if errors.Is(err, play.ErrNotFound) || errors.Is(err, play.ErrNotLinking) {
			err = s.save(ctx, o.id, nil, nil, 0)
		}
		if err != nil {
			slog.ErrorContext(ctx, "chiusura round giornaliero aperto", "play", o.id, "err", err)
		}
	}
	return nil
}

func (s *Service) closeDay(ctx context.Context, day time.Time, lang game.Lang) (bool, error) {
	closed := false
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var already *time.Time
		if err := tx.QueryRow(ctx, `SELECT closed_at FROM daily_challenges WHERE day = $1 AND lang = $2 FOR UPDATE`,
			day, lang).Scan(&already); err != nil {
			return err
		}
		if already != nil {
			return nil
		}
		rows, err := tx.Query(ctx, `SELECT e.user_id::text, p.grid, p.words FROM daily_entries e
			JOIN round_plays p ON p.id = e.play_id
			WHERE e.day = $1 AND e.lang = $2 AND NOT e.flagged ORDER BY `+order, day, lang)
		if err != nil {
			return err
		}
		type ent struct {
			user  string
			grid  *string
			words []play.Word
		}
		list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (ent, error) {
			var (
				e  ent
				wj []byte
			)
			if err := r.Scan(&e.user, &e.grid, &wj); err != nil {
				return e, err
			}
			return e, json.Unmarshal(wj, &e.words)
		})
		if err != nil {
			return err
		}

		// anti-cheat sui primi posti: chi è sospetto esce dalla classifica e la classifica scala
		var valid []ent
		for i, e := range list {
			if i < s.TopCheck && s.suspicious(e.grid, e.words, lang) {
				if _, err := tx.Exec(ctx, `UPDATE daily_entries SET flagged = true WHERE day = $1 AND lang = $2 AND user_id = $3`,
					day, lang, e.user); err != nil {
					return err
				}
				continue
			}
			valid = append(valid, e)
		}

		cut := (len(valid) + 9) / 10 // primo 10%, arrotondato per eccesso
		for i, e := range valid {
			rank := i + 1
			prize := s.Prizes.Participation
			switch {
			case rank == 1:
				prize = s.Prizes.First
			case rank == 2:
				prize = s.Prizes.Second
			case rank == 3:
				prize = s.Prizes.Third
			case rank <= cut:
				prize = s.Prizes.Top10
			}
			if _, err := tx.Exec(ctx, `UPDATE daily_entries SET rank = $4, prize = $5 WHERE day = $1 AND lang = $2 AND user_id = $3`,
				day, lang, e.user, rank, prize); err != nil {
				return err
			}
			if _, err := wallet.Tx(ctx, tx, e.user, prize, wallet.ReasonDailyPrize, "", nil,
				"daily:"+dayString(day)+":"+string(lang)+":"+e.user); err != nil {
				return err
			}
			if rank <= cut || rank <= 3 { // notifica ai premiati (spec §13.4), non a chi partecipa e basta
				if err := notify.Enqueue(ctx, tx, e.user, notify.KindDailyPrize,
					notify.Data("day", dayString(day), "lang", lang, "rank", rank, "rubies", prize),
					"daily:"+dayString(day)+":"+string(lang)+":"+e.user); err != nil {
					return err
				}
			}
			// podio: obiettivo, e cornice "Campione del giorno" al primo (spec §4.3)
			if err := progress.DailyRank(ctx, tx, e.user, rank); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE daily_challenges SET closed_at = now(), prizes_paid_at = now() WHERE day = $1 AND lang = $2`,
			day, lang); err != nil {
			return err
		}
		closed = true
		return nil
	})
	return closed, err
}

func (s *Service) suspicious(grid *string, words []play.Word, lang game.Lang) bool {
	possible := 0
	if g, err := parseGrid(grid); err == nil && s.dicts[lang] != nil {
		possible = len(game.Solve(g, s.configs[lang], s.dicts[lang]))
	}
	return s.AntiCheat.Check(words, possible).Suspicious
}

func parseGrid(grid *string) (game.Grid, error) {
	if grid == nil {
		return game.Grid{}, errors.New("daily: griglia mancante")
	}
	return game.ParseGrid(*grid)
}

// ---------------------------------------------------------------- tu contro il primo

// Side è un giocatore nel confronto "tu contro il 1°".
type Side struct {
	Nickname string      `json:"nickname"`
	AvatarID string      `json:"avatar_id"`
	Score    int         `json:"score"`
	Grid     []game.Tile `json:"grid"`
	Words    []play.Word `json:"words"`
}

// VsTop è il confronto affiancato con il primo in classifica (spec §4.3).
type VsTop struct {
	You  Side `json:"you"`
	Top  Side `json:"top"`
	Same bool `json:"same"` // sei tu il primo
}

// VsTop è disponibile solo dopo aver giocato la sfida del giorno.
func (s *Service) VsTop(ctx context.Context, userID string, day time.Time, lang game.Lang) (*VsTop, error) {
	var out *VsTop
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		load := func(where string, args ...any) (Side, string, error) {
			var (
				sd   Side
				uid  string
				grid *string
				wj   []byte
			)
			err := tx.QueryRow(ctx, `SELECT e.user_id::text, u.nickname, u.avatar_id, e.score, p.grid, p.words
				FROM daily_entries e JOIN users u ON u.id = e.user_id JOIN round_plays p ON p.id = e.play_id
				WHERE e.day = $1 AND e.lang = $2 AND `+where+` ORDER BY `+order+` LIMIT 1`, args...).
				Scan(&uid, &sd.Nickname, &sd.AvatarID, &sd.Score, &grid, &wj)
			if err != nil {
				return sd, "", err
			}
			if grid != nil {
				for _, t := range strings.Fields(*grid) {
					sd.Grid = append(sd.Grid, game.Tile(t))
				}
			}
			return sd, uid, json.Unmarshal(wj, &sd.Words)
		}
		you, _, err := load(`e.user_id = $3`, day, lang, userID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotPlayed
		}
		if err != nil {
			return err
		}
		top, topID, err := load(`NOT e.flagged`, day, lang)
		if err != nil {
			return err
		}
		out = &VsTop{You: you, Top: top, Same: topID == userID}
		return nil
	})
	return out, err
}
