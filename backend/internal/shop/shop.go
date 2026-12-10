// Package shop gestisce negozio, inventario ed equipaggiamento (spec §6.4, §7). Le
// personalizzazioni sono solo estetiche: nessun oggetto dà vantaggi di gioco.
package shop

import (
	"context"
	"encoding/json"
	"errors"
	"hash/fnv"
	"math/rand/v2"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AntonioMuto/plof/backend/internal/wallet"
)

var (
	ErrItemNotFound  = errors.New("shop: oggetto inesistente")
	ErrNotForSale    = errors.New("shop: oggetto non in vendita")
	ErrOwned         = errors.New("shop: oggetto già posseduto")
	ErrNotOwned      = errors.New("shop: oggetto non posseduto")
	ErrSlotInvalid   = errors.New("shop: slot non valido")
	ErrWrongCategory = errors.New("shop: l'oggetto non va in questo slot")
)

// ReasonShopBuy è la causale degli acquisti nel registro dei rubini.
const ReasonShopBuy = "shop_buy"

// Slot da equipaggiare: nome nell'API → categoria dell'oggetto e colonna di equipped.
var slots = map[string]struct{ category, column string }{
	"tile":   {"tile", "tile"},
	"table":  {"table", "table_bg"},
	"trail":  {"trail", "trail"},
	"drop":   {"drop", "drop_anim"},
	"effect": {"effect", "word_fx"},
	"avatar": {"avatar", "avatar"},
	"frame":  {"frame", "frame"},
	"title":  {"title", "title"},
}

// Rotation regola la rotazione settimanale (spec §6.4).
type Rotation struct {
	Featured  int   // oggetti in evidenza a settimana
	Discounts []int // sconti (in %) applicati ai primi oggetti in evidenza
}

// Service gestisce il negozio.
type Service struct {
	pool     *pgxpool.Pool
	now      func() time.Time
	Rotation Rotation
}

// NewService crea il servizio.
func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, now: time.Now, Rotation: Rotation{Featured: 6, Discounts: []int{30, 20}}}
}

// SetClock sostituisce l'orologio (per i test).
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// Item è un oggetto come lo vede il giocatore.
type Item struct {
	ID         string          `json:"id"`
	Category   string          `json:"category"`
	Rarity     string          `json:"rarity"`
	Price      *int64          `json:"price"`       // prezzo pieno; nil = non in vendita
	FinalPrice *int64          `json:"final_price"` // con lo sconto della settimana
	Discount   int             `json:"discount_pct,omitempty"`
	Featured   bool            `json:"featured,omitempty"`
	Owned      bool            `json:"owned"`
	Unlock     json.RawMessage `json:"unlock,omitempty"` // come si ottiene se non si compra
	AssetURL   *string         `json:"asset_url"`
	Version    int             `json:"version"`
}

// Catalog è il negozio della settimana.
type Catalog struct {
	Week   string `json:"week"`    // lunedì della settimana (UTC)
	EndsAt string `json:"ends_at"` // inizio della settimana successiva
	Rubies int64  `json:"rubies"`
	Items  []Item `json:"items"`
}

func (s *Service) week() time.Time {
	d := s.now().UTC()
	d = time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
	return d.AddDate(0, 0, -((int(d.Weekday()) + 6) % 7))
}

// rotate sceglie gli oggetti in evidenza della settimana, se non è già stato fatto. La scelta è
// pseudo-casuale ma riproducibile dalla data: tutti i server scelgono gli stessi.
func (s *Service) rotate(ctx context.Context, tx pgx.Tx, week time.Time) error {
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM shop_rotation WHERE week = $1)`, week).Scan(&exists); err != nil || exists {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT id FROM items WHERE price_coins IS NOT NULL ORDER BY id`)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	h := fnv.New64a()
	h.Write([]byte(week.Format(time.DateOnly)))
	rng := rand.New(rand.NewPCG(h.Sum64(), 0x706c6f66))
	rng.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
	for i, id := range ids[:min(s.Rotation.Featured, len(ids))] {
		discount := 0
		if i < len(s.Rotation.Discounts) {
			discount = s.Rotation.Discounts[i]
		}
		if _, err := tx.Exec(ctx, `INSERT INTO shop_rotation (week, item_id, discount_pct) VALUES ($1, $2, $3)
			ON CONFLICT DO NOTHING`, week, id, discount); err != nil {
			return err
		}
	}
	return nil
}

// Catalog restituisce tutti gli oggetti con prezzi e sconti della settimana e cosa possiede il
// giocatore. Gli oggetti in evidenza vengono per primi.
func (s *Service) Catalog(ctx context.Context, userID string) (*Catalog, error) {
	week := s.week()
	c := &Catalog{Week: week.Format(time.DateOnly), EndsAt: week.AddDate(0, 0, 7).Format(time.RFC3339)}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := s.rotate(ctx, tx, week); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT i.id, i.category, i.rarity, i.price_coins, i.unlock_rule, i.asset_url, i.version,
				r.item_id IS NOT NULL, coalesce(r.discount_pct, 0),
				coalesce((i.unlock_rule->>'free')::boolean, false) OR inv.item_id IS NOT NULL
			FROM items i
			LEFT JOIN shop_rotation r ON r.item_id = i.id AND r.week = $2
			LEFT JOIN inventory inv ON inv.item_id = i.id AND inv.user_id = $1
			ORDER BY r.item_id IS NULL, coalesce(r.discount_pct, 0) DESC, i.category, i.price_coins NULLS LAST, i.id`, userID, week)
		if err != nil {
			return err
		}
		c.Items, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Item, error) {
			var (
				it    Item
				price *int32
				rule  []byte
			)
			if err := r.Scan(&it.ID, &it.Category, &it.Rarity, &price, &rule, &it.AssetURL, &it.Version,
				&it.Featured, &it.Discount, &it.Owned); err != nil {
				return it, err
			}
			if price != nil {
				p := int64(*price)
				f := p - p*int64(it.Discount)/100
				it.Price, it.FinalPrice = &p, &f
			}
			if len(rule) > 0 {
				it.Unlock = rule
			}
			return it, nil
		})
		if err != nil {
			return err
		}
		c.Rubies, err = balance(ctx, tx, userID)
		return err
	})
	return c, err
}

func balance(ctx context.Context, tx pgx.Tx, userID string) (int64, error) {
	var b int64
	err := tx.QueryRow(ctx, `SELECT coalesce((SELECT coins FROM wallets WHERE user_id = $1), 0)`, userID).Scan(&b)
	return b, err
}

// Purchase è l'esito di un acquisto.
type Purchase struct {
	ItemID string `json:"item_id"`
	Paid   int64  `json:"paid"`
	Rubies int64  `json:"rubies"` // saldo dopo l'acquisto
}

// Buy compra un oggetto con i rubini, allo sconto della settimana se c'è.
func (s *Service) Buy(ctx context.Context, userID, itemID string) (*Purchase, error) {
	week := s.week()
	var p *Purchase
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := s.rotate(ctx, tx, week); err != nil {
			return err
		}
		var (
			price    *int32
			discount int
			free     bool
		)
		err := tx.QueryRow(ctx, `SELECT i.price_coins, coalesce(r.discount_pct, 0), coalesce((i.unlock_rule->>'free')::boolean, false)
			FROM items i LEFT JOIN shop_rotation r ON r.item_id = i.id AND r.week = $2 WHERE i.id = $1`,
			itemID, week).Scan(&price, &discount, &free)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrItemNotFound
		}
		if err != nil {
			return err
		}
		if free {
			return ErrOwned
		}
		if price == nil {
			return ErrNotForSale
		}
		tag, err := tx.Exec(ctx, `INSERT INTO inventory (user_id, item_id, source) VALUES ($1, $2, 'shop')
			ON CONFLICT DO NOTHING`, userID, itemID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrOwned
		}
		paid := int64(*price) - int64(*price)*int64(discount)/100
		if _, err := wallet.Tx(ctx, tx, userID, -paid, ReasonShopBuy, "", nil, "shop:"+userID+":"+itemID); err != nil {
			return err
		}
		b, err := balance(ctx, tx, userID)
		p = &Purchase{ItemID: itemID, Paid: paid, Rubies: b}
		return err
	})
	return p, err
}

// Inventory è ciò che il giocatore possiede e ha equipaggiato.
type Inventory struct {
	Items    []Item             `json:"items"`
	Equipped map[string]*string `json:"equipped"` // slot → oggetto (nil = predefinito)
	// Avatar sbloccati sul totale, per la raccolta nel profilo ("12 / 60", spec §7.4).
	Avatars struct {
		Owned int `json:"owned"`
		Total int `json:"total"`
	} `json:"avatars"`
}

// Inventory restituisce gli oggetti posseduti (compresi quelli gratuiti) e l'equipaggiamento.
func (s *Service) Inventory(ctx context.Context, userID string) (*Inventory, error) {
	inv := &Inventory{Equipped: map[string]*string{}}
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT i.id, i.category, i.rarity, i.asset_url, i.version FROM items i
			LEFT JOIN inventory inv ON inv.item_id = i.id AND inv.user_id = $1
			WHERE inv.item_id IS NOT NULL OR coalesce((i.unlock_rule->>'free')::boolean, false)
			ORDER BY i.category, i.id`, userID)
		if err != nil {
			return err
		}
		inv.Items, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Item, error) {
			it := Item{Owned: true}
			return it, r.Scan(&it.ID, &it.Category, &it.Rarity, &it.AssetURL, &it.Version)
		})
		if err != nil {
			return err
		}
		for _, it := range inv.Items {
			if it.Category == "avatar" {
				inv.Avatars.Owned++
			}
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM items WHERE category = 'avatar'`).Scan(&inv.Avatars.Total); err != nil {
			return err
		}
		for name := range slots {
			inv.Equipped[name] = nil
		}
		var e [6]*string
		err = tx.QueryRow(ctx, `SELECT tile, table_bg, trail, drop_anim, word_fx, frame FROM equipped WHERE user_id = $1`, userID).
			Scan(&e[0], &e[1], &e[2], &e[3], &e[4], &e[5])
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		for i, name := range []string{"tile", "table", "trail", "drop", "effect", "frame"} {
			inv.Equipped[name] = e[i]
		}
		// avatar e titolo stanno sull'utente, che è ciò che vedono gli altri
		var avatar string
		var title *string
		if err := tx.QueryRow(ctx, `SELECT avatar_id, title_id FROM users WHERE id = $1`, userID).Scan(&avatar, &title); err != nil {
			return err
		}
		inv.Equipped["avatar"], inv.Equipped["title"] = &avatar, title
		return nil
	})
	return inv, err
}

// Owns dice se il giocatore possiede l'oggetto (o se è gratuito).
func Owns(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, userID, itemID string) (category string, owned bool, err error) {
	err = q.QueryRow(ctx, `SELECT i.category, coalesce((i.unlock_rule->>'free')::boolean, false)
			OR EXISTS (SELECT 1 FROM inventory WHERE user_id = $1 AND item_id = i.id)
		FROM items i WHERE i.id = $2`, userID, itemID).Scan(&category, &owned)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, ErrItemNotFound
	}
	return category, owned, err
}

// AvatarAllowed dice se il giocatore può usare l'avatar (per PATCH /me).
func (s *Service) AvatarAllowed(ctx context.Context, userID, avatarID string) (bool, error) {
	cat, owned, err := Owns(ctx, s.pool, userID, avatarID)
	if errors.Is(err, ErrItemNotFound) {
		return false, nil
	}
	return err == nil && owned && cat == "avatar", err
}

// Equip equipaggia un oggetto posseduto in uno slot; itemID vuoto torna al predefinito
// (per l'avatar: il primo avatar gratuito).
func (s *Service) Equip(ctx context.Context, userID, slot, itemID string) (*Inventory, error) {
	sl, ok := slots[slot]
	if !ok {
		return nil, ErrSlotInvalid
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var item *string
		if itemID != "" {
			cat, owned, err := Owns(ctx, tx, userID, itemID)
			if err != nil {
				return err
			}
			if cat != sl.category {
				return ErrWrongCategory
			}
			if !owned {
				return ErrNotOwned
			}
			item = &itemID
		}
		switch slot {
		case "avatar":
			avatar := "avatar-01"
			if item != nil {
				avatar = *item
			}
			_, err := tx.Exec(ctx, `UPDATE users SET avatar_id = $2 WHERE id = $1`, userID, avatar)
			return err
		case "title":
			_, err := tx.Exec(ctx, `UPDATE users SET title_id = $2 WHERE id = $1`, userID, item)
			return err
		}
		// la colonna viene dalla tabella fissa slots, mai dall'input
		_, err := tx.Exec(ctx, `INSERT INTO equipped (user_id, `+sl.column+`) VALUES ($1, $2)
			ON CONFLICT (user_id) DO UPDATE SET `+sl.column+` = $2`, userID, item)
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.Inventory(ctx, userID)
}
