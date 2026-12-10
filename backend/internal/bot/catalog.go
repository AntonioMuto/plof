// Package bot contiene i personaggi contro cui si gioca (spec §4.2): il catalogo, le strategie di
// costruzione per livello e la scelta delle parole. Un bot gioca con lo stesso motore dei giocatori:
// stessa sequenza dal seme, stesse pose a gravità, stesso dizionario.
package bot

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AntonioMuto/plof/backend/internal/game"
)

// Profile è un personaggio.
type Profile struct {
	ID      string              `json:"id"`
	Lang    game.Lang           `json:"lang"`
	Name    string              `json:"name"`
	Level   int                 `json:"level"` // 1..6
	Rive    string              `json:"rive_asset"`
	Phrases map[string][]string `json:"phrases"` // win, lose, word: frasi per il resoconto
	// Coverage è la frazione delle parole possibili che il bot trova, estratta a ogni round.
	Coverage [2]float64 `json:"-"`
}

// MaxLevel è il livello più alto.
const MaxLevel = 6

// coverage per livello (spec §4.2).
var coverage = [MaxLevel + 1][2]float64{
	{}, {0.05, 0.08}, {0.10, 0.14}, {0.15, 0.20}, {0.20, 0.26}, {0.26, 0.32}, {0.32, 0.38},
}

func profile(id string, lang game.Lang, name string, level int, win, lose, word string) Profile {
	return Profile{
		ID: id, Lang: lang, Name: name, Level: level, Rive: "bots/" + id + ".riv",
		Phrases:  map[string][]string{"win": {win}, "lose": {lose}, "word": {word}},
		Coverage: coverage[level],
	}
}

// Catalog è l'elenco dei personaggi: nomi e frasi sono una proposta (spec §4.2) e se ne possono
// aggiungere altri, anche stagionali. L'id è stabile: è la chiave nel database.
var Catalog = []Profile{
	profile("pino", game.Italian, "Pino il Pulcino", 1, "Pio pio! Ho vinto!", "Pio... la prossima volta!", "Pio!"),
	profile("nonna-rina", game.Italian, "Nonna Rina", 2, "Brava la nonna!", "Brava, cara!", "Questa la so dai cruciverba"),
	profile("dottor-quark", game.Italian, "Dottor Quark", 3, "Esperimento riuscito!", "Calcoli da rifare...", "Eureka!"),
	profile("vera-scaccomatto", game.Italian, "Vera Scaccomatto", 4, "Scacco matto.", "Partita interessante.", "Mossa prevista."),
	profile("capitan-lessico", game.Italian, "Capitan Lessico", 5, "Il tesoro è mio!", "Mi hai affondato!", "Un tesoro!"),
	profile("professore", game.Italian, "Il Professore", 6, "Lezione conclusa.", "Allieva o allievo promosso.", "Da manuale."),

	profile("pip", game.English, "Pip the Chick", 1, "Cheep cheep! I won!", "Cheep... next time!", "Cheep!"),
	profile("granny-rose", game.English, "Granny Rose", 2, "Granny still has it!", "Well done, dear!", "I know that one from crosswords"),
	profile("doctor-quark", game.English, "Doctor Quark", 3, "Experiment successful!", "Back to the lab...", "Eureka!"),
	profile("vera-checkmate", game.English, "Vera Checkmate", 4, "Checkmate.", "An interesting game.", "As foreseen."),
	profile("captain-lexicon", game.English, "Captain Lexicon", 5, "The treasure is mine!", "You sank me!", "Treasure!"),
	profile("professor", game.English, "The Professor", 6, "Class dismissed.", "You pass with honours.", "Textbook."),
}

// ByID restituisce un personaggio.
func ByID(id string) (Profile, bool) {
	for _, p := range Catalog {
		if p.ID == id {
			return p, true
		}
	}
	return Profile{}, false
}

// Sync scrive il catalogo nel database: ogni bot è un utente con is_bot = true, così il match
// contro il computer usa le stesse tabelle degli altri. È idempotente e va chiamata all'avvio.
func Sync(ctx context.Context, pool *pgxpool.Pool) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		// un solo processo alla volta (api e worker partono insieme)
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('plof-bot-sync'))`); err != nil {
			return err
		}
		for _, p := range Catalog {
			var userID string
			err := tx.QueryRow(ctx, `SELECT user_id::text FROM bots WHERE id = $1`, p.ID).Scan(&userID)
			switch {
			case errors.Is(err, pgx.ErrNoRows):
				// i nickname umani non hanno spazi (auth): i nomi dei bot non collidono
				if err := tx.QueryRow(ctx, `INSERT INTO users (nickname, avatar_id, ui_lang, game_lang, is_bot, bot_level)
					VALUES ($1, $2, $3, $3, true, $4) RETURNING id::text`,
					p.Name, "bot-"+p.ID, p.Lang, p.Level).Scan(&userID); err != nil {
					return fmt.Errorf("bot %s: %w", p.ID, err)
				}
			case err != nil:
				return err
			default:
				if _, err := tx.Exec(ctx, `UPDATE users SET nickname = $2, bot_level = $3 WHERE id = $1`,
					userID, p.Name, p.Level); err != nil {
					return fmt.Errorf("bot %s: %w", p.ID, err)
				}
			}
			if _, err := tx.Exec(ctx, `INSERT INTO bots (id, user_id, lang, name, level, rive_asset, phrases, params)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
				ON CONFLICT (id) DO UPDATE SET name = $4, level = $5, rive_asset = $6, phrases = $7, params = $8`,
				p.ID, userID, p.Lang, p.Name, p.Level, p.Rive, p.Phrases,
				map[string]any{"coverage": p.Coverage}); err != nil {
				return fmt.Errorf("bot %s: %w", p.ID, err)
			}
		}
		return nil
	})
}
