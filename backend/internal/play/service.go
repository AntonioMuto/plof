// Package play gestisce un round giocato online: costruzione con tessere rivelate dal server
// e timer lato server, poi unione con parole verificate dal server (spec §5.1, §13.1, §13.2).
//
// Per ora serve l'allenamento online; match, sfida giornaliera e bot useranno lo stesso servizio.
package play

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"time"

	"github.com/AntonioMuto/plof/backend/internal/dict"
	"github.com/AntonioMuto/plof/backend/internal/game"
)

// Errori del servizio; gli handler li traducono in codici per il client.
var (
	ErrLangUnavailable = errors.New("play: lingua non disponibile")
	ErrWrongIndex      = errors.New("play: indice della tessera non atteso")
	ErrColumnFull      = errors.New("play: colonna piena")
	ErrColumnInvalid   = errors.New("play: colonna non valida")
	ErrNotBuilding     = errors.New("play: la costruzione è finita")
	ErrNotLinking      = errors.New("play: l'unione non è in corso")
	ErrRoundOver       = errors.New("play: il round è finito")
	ErrTooManyWords    = errors.New("play: troppe parole in un invio")
)

// State è lo stato di un round, salvato nello Store. Contiene il seme: non va mai inviato.
type State struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Kind      string    `json:"kind"`
	Lang      game.Lang `json:"lang"`
	Seed      string    `json:"seed"`
	StartedAt time.Time `json:"started_at"`

	// CurrentSince[i] è il momento in cui la tessera i è diventata quella da posare:
	// da lì parte il suo timer.
	CurrentSince []time.Time      `json:"current_since"`
	Placements   []game.Placement `json:"placements"`
	BuildDoneAt  *time.Time       `json:"build_done_at,omitempty"`

	Words      []Word     `json:"words"` // parole valide, nell'ordine
	Submitted  int        `json:"submitted"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
}

// Word è una parola valida accettata dal server.
type Word struct {
	Word   string `json:"word"`
	Path   []int  `json:"path"`
	TMs    int    `json:"t_ms"`
	Points int    `json:"points"`
}

// Service gestisce i round.
type Service struct {
	store   Store
	configs map[game.Lang]*game.Config
	dicts   map[game.Lang]*dict.Trie
	now     func() time.Time
	hooks   map[string]FinishHook

	// Countdown tra l'ultima tessera e l'inizio dell'unione (spec §3.2).
	Countdown time.Duration
	// BatchSlack: le parole arrivano a lotti ogni 2-3 s; dopo la fine del round si accetta
	// ancora l'ultimo lotto per questo tempo (le parole oltre il limite restano "late").
	BatchSlack time.Duration
	// ClockSkew: quanto il t_ms dichiarato dal client può superare il tempo misurato dal server.
	ClockSkew time.Duration
	// MaxWordsPerBatch limita la dimensione di un invio.
	MaxWordsPerBatch int
}

// NewService crea il servizio. Una lingua è giocabile solo se ha sia configurazione sia dizionario.
func NewService(store Store, configs map[game.Lang]*game.Config, dicts map[game.Lang]*dict.Trie) *Service {
	return &Service{
		store: store, configs: configs, dicts: dicts, now: time.Now,
		Countdown: 3 * time.Second, BatchSlack: 3 * time.Second, ClockSkew: 2 * time.Second,
		MaxWordsPerBatch: 100,
	}
}

// Tipi di round.
const (
	KindPractice = "practice"
	KindMatch    = "match"
)

// FinishHook viene chiamato quando un round si chiude. Può essere chiamato più volte per lo
// stesso round (Finish è ripetibile): deve essere idempotente.
type FinishHook func(ctx context.Context, st *State, res *Result) error

// OnFinish registra l'azione da eseguire alla chiusura dei round di un certo tipo.
func (s *Service) OnFinish(kind string, h FinishHook) {
	if s.hooks == nil {
		s.hooks = map[string]FinishHook{}
	}
	s.hooks[kind] = h
}

// Start avvia un round di allenamento online.
func (s *Service) Start(ctx context.Context, userID string, lang game.Lang) (*View, error) {
	seed, err := game.NewSeed()
	if err != nil {
		return nil, err
	}
	return s.StartRound(ctx, userID, lang, StartOptions{ID: newID(), Seed: seed, Kind: KindPractice})
}

// StartOptions descrive un round avviato da un altro modulo (match, sfida giornaliera).
type StartOptions struct {
	ID   string    // identificativo del round giocato (round_plays.id per i match)
	Seed game.Seed // seme del round: uguale per i due sfidanti
	Kind string
}

// StartRound avvia un round con seme e identificativo dati.
func (s *Service) StartRound(ctx context.Context, userID string, lang game.Lang, opt StartOptions) (*View, error) {
	cfg, d := s.configs[lang], s.dicts[lang]
	if cfg == nil || d == nil {
		return nil, ErrLangUnavailable
	}
	seed := opt.Seed
	now := s.now()
	st := &State{
		ID: opt.ID, UserID: userID, Kind: opt.Kind, Lang: lang, Seed: seed.Hex(), StartedAt: now,
		CurrentSince: []time.Time{now},
	}
	b, err := game.NewBuild(seed, cfg)
	if err != nil {
		return nil, err
	}
	if err := s.store.Create(ctx, st); err != nil {
		return nil, err
	}
	return s.view(st, b, cfg, now), nil
}

// Get restituisce lo stato del round visto dal giocatore (applicando le pose scadute).
func (s *Service) Get(ctx context.Context, userID, id string) (*View, error) {
	var v *View
	_, err := s.update(ctx, userID, id, func(st *State, b *game.Build, cfg *game.Config, now time.Time) error {
		v = s.view(st, b, cfg, now)
		return nil
	})
	return v, err
}

// Place posa la tessera index nella colonna col, oppure in automatico se auto è vero
// (il client lo chiede quando scade il suo timer locale). Se il server aveva già posato la
// tessera per tempo scaduto, la risposta ha Late = true e lo stato aggiornato.
func (s *Service) Place(ctx context.Context, userID, id string, index, col int, auto bool) (*View, error) {
	var v *View
	_, err := s.update(ctx, userID, id, func(st *State, b *game.Build, cfg *game.Config, now time.Time) error {
		next := b.Next()
		switch {
		case index < next:
			v = s.view(st, b, cfg, now)
			v.Late = true
			return nil
		case b.Done():
			return ErrNotBuilding
		case index > next:
			return ErrWrongIndex
		}
		var (
			p   game.Placement
			err error
		)
		if auto {
			p, err = b.PlaceAuto(index)
		} else {
			p, err = b.Place(index, col)
		}
		switch {
		case errors.Is(err, game.ErrColumnFull):
			return ErrColumnFull
		case errors.Is(err, game.ErrColumnOutOfRange):
			return ErrColumnInvalid
		case err != nil:
			return err
		}
		s.record(st, b, p, now)
		v = s.view(st, b, cfg, now)
		return nil
	})
	return v, err
}

// WordIn è una parola inviata dal client.
type WordIn struct {
	Word string `json:"word"`
	Path []int  `json:"path"`
	TMs  int    `json:"t_ms"`
}

// Submit valuta un lotto di parole.
func (s *Service) Submit(ctx context.Context, userID, id string, words []WordIn) ([]game.Submission, *View, error) {
	if len(words) > s.MaxWordsPerBatch {
		return nil, nil, ErrTooManyWords
	}
	var (
		out []game.Submission
		v   *View
	)
	_, err := s.update(ctx, userID, id, func(st *State, b *game.Build, cfg *game.Config, now time.Time) error {
		if st.FinishedAt != nil {
			return ErrRoundOver
		}
		if !b.Done() {
			return ErrNotLinking
		}
		start := st.BuildDoneAt.Add(s.Countdown)
		elapsed := now.Sub(start)
		switch {
		case elapsed < -s.ClockSkew:
			return ErrNotLinking
		case elapsed > ms(cfg.LinkDurationMs+cfg.NetworkGraceMs)+s.BatchSlack:
			return ErrRoundOver
		}
		link, err := s.link(st, b, cfg)
		if err != nil {
			return err
		}
		for _, w := range words {
			t := w.TMs
			// un orologio del client "avanti" non deve regalare tempo: si usa quello del server
			if limit := int((elapsed + s.ClockSkew).Milliseconds()); t > limit {
				t = int(elapsed.Milliseconds())
			}
			res := link.Submit(w.Word, w.Path, t)
			st.Submitted++
			if res.Verdict == game.Valid {
				st.Words = append(st.Words, Word{Word: res.Word, Path: res.Path, TMs: res.TMs, Points: res.Points})
			}
			out = append(out, res)
		}
		v = s.view(st, b, cfg, now)
		return nil
	})
	return out, v, err
}

// Result è il riepilogo di fine round (spec §3.5).
type Result struct {
	Score          int             `json:"score"`
	Words          []Word          `json:"words"`
	Possible       int             `json:"possible_words"`
	PossiblePoints int             `json:"possible_points"`
	Missed         []game.Solution `json:"missed"` // le migliori parole non trovate
	Grid           []game.Tile     `json:"grid"`
}

// Finish chiude il round (anche prima dei 90 s) e restituisce il riepilogo. Si può chiamare
// più volte: dopo la prima restituisce lo stesso risultato.
func (s *Service) Finish(ctx context.Context, userID, id string) (*Result, error) {
	var res *Result
	st, err := s.update(ctx, userID, id, func(st *State, b *game.Build, cfg *game.Config, now time.Time) error {
		if !b.Done() {
			return ErrNotLinking
		}
		if st.FinishedAt == nil {
			st.FinishedAt = &now
		}
		g := b.Grid()
		all := game.Solve(g, cfg, s.dicts[st.Lang])
		// liste sempre presenti nel JSON ([] e non null), anche a zero parole
		res = &Result{Words: append([]Word{}, st.Words...), Possible: len(all)}
		found := make([]game.Submission, 0, len(st.Words))
		for _, w := range st.Words {
			res.Score += w.Points
			found = append(found, game.Submission{Word: w.Word, Verdict: game.Valid})
		}
		for _, sol := range all {
			res.PossiblePoints += sol.Points
		}
		missed := game.Missed(all, found)
		res.Missed = missed[:min(10, len(missed))]
		tiles := g.Tiles()
		res.Grid = tiles[:]
		return nil
	})
	if err != nil {
		return nil, err
	}
	if h := s.hooks[st.Kind]; h != nil {
		if err := h(ctx, st, res); err != nil {
			return nil, fmt.Errorf("play: chiusura del round %s: %w", st.ID, err)
		}
	}
	return res, nil
}

// ---------------------------------------------------------------- interni

type updateFn func(st *State, b *game.Build, cfg *game.Config, now time.Time) error

// update carica il round, ricostruisce la costruzione, applica le pose scadute e poi fn.
func (s *Service) update(ctx context.Context, userID, id string, fn updateFn) (*State, error) {
	return s.store.Update(ctx, id, func(st *State) error {
		if st.UserID != userID {
			return ErrNotFound // non si rivela l'esistenza dei round altrui
		}
		cfg := s.configs[st.Lang]
		if cfg == nil || s.dicts[st.Lang] == nil {
			return ErrLangUnavailable
		}
		seed, err := game.ParseSeed(st.Seed)
		if err != nil {
			return err
		}
		b, err := game.ReplayBuild(seed, cfg, st.Placements)
		if err != nil {
			return fmt.Errorf("play: round %s corrotto: %w", st.ID, err)
		}
		now := s.now()
		s.catchUp(st, b, cfg, now)
		return fn(st, b, cfg, now)
	})
}

// catchUp posa in automatico le tessere il cui tempo (3 s + tolleranza) è scaduto. Ogni posa
// automatica avviene alla scadenza, e da lì parte il timer della tessera successiva: così lo
// stato è lo stesso che si avrebbe con un client che ha mandato ogni posa in tempo reale.
func (s *Service) catchUp(st *State, b *game.Build, cfg *game.Config, now time.Time) {
	limit := ms(cfg.TileTimeoutMs + cfg.NetworkGraceMs)
	for !b.Done() {
		deadline := st.CurrentSince[b.Next()].Add(limit)
		if !now.After(deadline) {
			return
		}
		p, err := b.PlaceAuto(b.Next())
		if err != nil {
			return // impossibile con una griglia non piena
		}
		s.record(st, b, p, deadline)
	}
}

func (s *Service) record(st *State, b *game.Build, p game.Placement, at time.Time) {
	st.Placements = append(st.Placements, p)
	if b.Done() {
		st.BuildDoneAt = &at
	} else {
		st.CurrentSince = append(st.CurrentSince, at)
	}
}

func (s *Service) link(st *State, b *game.Build, cfg *game.Config) (*game.Link, error) {
	l, err := game.NewLink(b.Grid(), cfg, s.dicts[st.Lang])
	if err != nil {
		return nil, err
	}
	for _, w := range st.Words {
		l.Submit(w.Word, w.Path, w.TMs)
	}
	return l, nil
}

func ms(n int) time.Duration { return time.Duration(n) * time.Millisecond }

func newID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40 // UUID v4
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
