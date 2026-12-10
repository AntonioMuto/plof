// Package progress gestisce esperienza, livelli e obiettivi (spec §6.2, §7.2, ACC-06, ACC-07).
// Le funzioni si chiamano dentro la transazione dell'evento (fine round, fine match, chiusura
// della giornata...): premi, oggetti e notifiche succedono insieme all'evento o per niente, e
// sono idempotenti.
package progress

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/AntonioMuto/plof/backend/internal/notify"
	"github.com/AntonioMuto/plof/backend/internal/wallet"
)

// Ragioni nel registro dei rubini.
const (
	ReasonLevelUp     = "level_up"
	ReasonAchievement = "achievement"
)

// Rules sono i valori di esperienza e premi (provvisori, da tarare con la beta).
type Rules struct {
	RoundBase, RoundPerPoints, RoundMax int // XP di un round: base + punti/RoundPerPoints, al massimo RoundMax
	Win, Draw, Loss                     int // XP di fine match
	BotFactor                           int // contro il computer l'XP si divide per questo
	BotMatchesPerDay                    int // oltre, i match col computer non danno XP
	Daily                               int // XP per la sfida giornaliera
	LevelUpRubies                       int64
	ItemEvery                           int // un oggetto ogni N livelli
}

// Default sono i valori in uso.
var Default = Rules{
	RoundBase: 10, RoundPerPoints: 10, RoundMax: 30,
	Win: 40, Draw: 25, Loss: 15, BotFactor: 3, BotMatchesPerDay: 10,
	Daily: 30, LevelUpRubies: 100, ItemEvery: 5,
}

// LevelFor è il livello raggiunto con xp punti: servono 100 XP per il 2, 300 per il 3, 600 per
// il 4... (50·L·(L-1)): i primi livelli arrivano presto, poi rallentano.
func LevelFor(xp int) int {
	l := 1
	for XPFor(l+1) <= xp {
		l++
	}
	return l
}

// XPFor è l'esperienza totale che serve per il livello l.
func XPFor(l int) int { return 50 * l * (l - 1) }

// RoundXP è l'esperienza di un round giocato.
func (r Rules) RoundXP(score int) int {
	return min(r.RoundMax, r.RoundBase+score/r.RoundPerPoints)
}

// AddXP aggiunge esperienza e gestisce le salite di livello: 100 rubini per livello, un oggetto
// ogni 5, una notifica. key rende l'operazione idempotente (es. il round che la causa).
func AddXP(ctx context.Context, tx pgx.Tx, userID string, xp int, key string) error {
	if xp <= 0 {
		return nil
	}
	// idempotenza: la stessa causa non dà esperienza due volte
	tag, err := tx.Exec(ctx, `INSERT INTO xp_events (key, user_id, xp) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, key, userID, xp)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	var total, level int
	var bot bool
	if err := tx.QueryRow(ctx, `UPDATE users SET xp = xp + $2 WHERE id = $1 RETURNING xp, level, is_bot`, userID, xp).
		Scan(&total, &level, &bot); err != nil {
		return err
	}
	if bot {
		return nil
	}
	next := LevelFor(total)
	if next <= level {
		return nil
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET level = $2 WHERE id = $1`, userID, next); err != nil {
		return err
	}
	for l := level + 1; l <= next; l++ {
		ls := strconv.Itoa(l)
		if _, err := wallet.Tx(ctx, tx, userID, Default.LevelUpRubies, ReasonLevelUp, "", nil, "level:"+ls+":"+userID); err != nil {
			return err
		}
		item := ""
		if l%Default.ItemEvery == 0 {
			if err := tx.QueryRow(ctx, `SELECT id FROM items WHERE (unlock_rule->>'level')::int = $1 LIMIT 1`, l).Scan(&item); err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
			if err := Grant(ctx, tx, userID, item, "level"); err != nil {
				return err
			}
		}
		if err := notify.Enqueue(ctx, tx, userID, notify.KindLevelUp,
			notify.Data("level", l, "rubies", Default.LevelUpRubies, "item_id", item), "level:"+ls+":"+userID); err != nil {
			return err
		}
	}
	return nil
}

// Grant dà un oggetto (premio di obiettivo, livello, podio). Già posseduto: nessun effetto.
func Grant(ctx context.Context, tx pgx.Tx, userID, itemID, source string) error {
	if itemID == "" {
		return nil
	}
	_, err := tx.Exec(ctx, `INSERT INTO inventory (user_id, item_id, source) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
		userID, itemID, source)
	return err
}

// unlock sblocca un obiettivo, una volta sola: rubini, oggetto e notifica.
func unlock(ctx context.Context, tx pgx.Tx, userID, id string) error {
	tag, err := tx.Exec(ctx, `INSERT INTO user_achievements (user_id, achievement_id)
		SELECT $1, id FROM achievements WHERE id = $2 ON CONFLICT DO NOTHING`, userID, id)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	var (
		item  *string
		coins int64
	)
	if err := tx.QueryRow(ctx, `SELECT reward_item, reward_coins FROM achievements WHERE id = $1`, id).Scan(&item, &coins); err != nil {
		return err
	}
	if coins > 0 {
		if _, err := wallet.Tx(ctx, tx, userID, coins, ReasonAchievement, "", nil, "ach:"+id+":"+userID); err != nil {
			return err
		}
	}
	itemID := ""
	if item != nil {
		itemID = *item
		if err := Grant(ctx, tx, userID, itemID, "achievement"); err != nil {
			return err
		}
	}
	return notify.Enqueue(ctx, tx, userID, notify.KindAchievement,
		notify.Data("achievement", id, "rubies", coins, "item_id", itemID), "ach:"+id+":"+userID)
}

// ---------------------------------------------------------------- eventi

// vowels vale per italiano e inglese (le parole sono normalizzate senza accenti).
func vowels(w string) int {
	n := 0
	for _, c := range w {
		if strings.ContainsRune("AEIOU", c) {
			n++
		}
	}
	return n
}

// Round registra un round concluso (match o sfida giornaliera; l'allenamento no): esperienza se
// xp è vero, e obiettivi legati alle parole e ai punti.
func Round(ctx context.Context, tx pgx.Tx, userID, playID string, words []string, score int, xp bool) error {
	if xp {
		if err := AddXP(ctx, tx, userID, Default.RoundXP(score), "round:"+playID); err != nil {
			return err
		}
	}
	long, vow, zed := false, false, false
	for _, w := range words {
		long = long || len(w) >= 8
		vow = vow || vowels(w) >= 5
		zed = zed || strings.ContainsRune(w, 'Z')
	}
	if long {
		if err := unlock(ctx, tx, userID, "word-8"); err != nil {
			return err
		}
	}
	if vow {
		if err := unlock(ctx, tx, userID, "vowels"); err != nil {
			return err
		}
	}
	if score >= 100 {
		if err := unlock(ctx, tx, userID, "round-100"); err != nil {
			return err
		}
	}
	if zed {
		if err := zWords(ctx, tx, userID); err != nil {
			return err
		}
	}
	return nil
}

// zWords sblocca "Cacciatore di Z" alla venticinquesima parola con la Z (match e sfide giornaliere).
func zWords(ctx context.Context, tx pgx.Tx, userID string) error {
	var n int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM round_plays p, jsonb_array_elements(p.words) w
		WHERE p.user_id = $1 AND p.status = 'done' AND (p.round_id IS NOT NULL OR p.daily_day IS NOT NULL)
		  AND w->>'word' LIKE '%Z%'`, userID).Scan(&n); err != nil {
		return err
	}
	if n >= 25 {
		return unlock(ctx, tx, userID, "z-words")
	}
	return nil
}

// Outcome è l'esito di un match per un giocatore.
type Outcome int

const (
	Loss Outcome = iota
	Draw
	Win
)

// Match registra la fine di un match per un giocatore umano. botLevel > 0 se l'avversario è
// il computer.
func Match(ctx context.Context, tx pgx.Tx, userID, matchID string, o Outcome, botLevel int, now time.Time) error {
	xp := [...]int{Default.Loss, Default.Draw, Default.Win}[o]
	if botLevel > 0 {
		xp /= Default.BotFactor
		var today int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM xp_events WHERE user_id = $1 AND key LIKE 'botmatch:%'
			AND created_at >= $2`, userID, now.UTC().Truncate(24*time.Hour)).Scan(&today); err != nil {
			return err
		}
		if today >= Default.BotMatchesPerDay {
			xp = 0
		}
		if err := AddXP(ctx, tx, userID, xp, "botmatch:"+matchID+":"+userID); err != nil {
			return err
		}
		if o == Win && botLevel >= 6 {
			return unlock(ctx, tx, userID, "bot-6")
		}
		return nil
	}
	if err := AddXP(ctx, tx, userID, xp, "match:"+matchID+":"+userID); err != nil {
		return err
	}
	if o != Win {
		return nil
	}
	var wins int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM matches WHERE winner = $1 AND mode <> 'bot'`, userID).Scan(&wins); err != nil {
		return err
	}
	for _, a := range []struct {
		id string
		n  int
	}{{"first-win", 1}, {"win-10", 10}, {"win-50", 50}} {
		if wins >= a.n {
			if err := unlock(ctx, tx, userID, a.id); err != nil {
				return err
			}
		}
	}
	return nil
}

// DailyPlayed registra la partecipazione alla sfida giornaliera.
func DailyPlayed(ctx context.Context, tx pgx.Tx, userID, day string, streak int) error {
	if err := AddXP(ctx, tx, userID, Default.Daily, "daily:"+day+":"+userID); err != nil {
		return err
	}
	if streak >= 7 {
		return unlock(ctx, tx, userID, "streak-7")
	}
	return nil
}

// DailyRank registra la posizione finale nella sfida giornaliera: podio, e cornice
// "Campione del giorno" al primo (spec §4.3).
func DailyRank(ctx context.Context, tx pgx.Tx, userID string, rank int) error {
	if rank > 3 {
		return nil
	}
	if rank == 1 {
		if err := Grant(ctx, tx, userID, "frame-daily-champion", "daily"); err != nil {
			return err
		}
	}
	return unlock(ctx, tx, userID, "daily-podium")
}

// Friends controlla l'obiettivo sugli amici dopo una nuova amicizia.
func Friends(ctx context.Context, tx pgx.Tx, userIDs ...string) error {
	for _, id := range userIDs {
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM friends WHERE (user_id = $1 OR friend_id = $1) AND status = 'accepted'`,
			id).Scan(&n); err != nil {
			return err
		}
		if n >= 5 {
			if err := unlock(ctx, tx, id, "friends-5"); err != nil {
				return err
			}
		}
	}
	return nil
}
