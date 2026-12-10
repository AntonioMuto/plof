package play

import (
	"time"

	"github.com/AntonioMuto/plof/backend/internal/game"
)

// Phase è la fase del round vista dal client.
type Phase string

const (
	PhaseBuilding  Phase = "building"
	PhaseCountdown Phase = "countdown"
	PhaseLinking   Phase = "linking"
	PhaseDone      Phase = "done"
)

// TileView è una tessera rivelata.
type TileView struct {
	Index int       `json:"index"`
	Tile  game.Tile `json:"tile"`
}

// View è lo stato del round inviato al client: solo ciò che il giocatore può sapere.
type View struct {
	ID    string    `json:"id"`
	Lang  game.Lang `json:"lang"`
	Phase Phase     `json:"phase"`

	Grid       []game.Tile      `json:"grid"`               // 25 celle, "" se vuota
	Placements []game.Placement `json:"placements"`         // per animare le pose automatiche
	Current    *TileView        `json:"current,omitempty"`  // tessera da posare
	Preview    *TileView        `json:"preview,omitempty"`  // anteprima di 1
	Deadline   *time.Time       `json:"deadline,omitempty"` // scadenza della tessera corrente (senza tolleranza)

	LinkStartsAt *time.Time `json:"link_starts_at,omitempty"`
	LinkEndsAt   *time.Time `json:"link_ends_at,omitempty"`
	Score        int        `json:"score"`
	WordsFound   int        `json:"words_found"`

	// Values è il valore di ogni tessera (in basso a destra sulla tessera); solo nelle risposte
	// complete (avvio e GET), non a ogni posa.
	Values map[game.Tile]int `json:"values,omitempty"`

	Late       bool      `json:"late,omitempty"` // la posa richiesta era già stata fatta in automatico
	ServerTime time.Time `json:"server_time"`    // per allineare i timer del client
}

// WordOut è l'esito di una parola nella risposta all'invio.
type WordOut struct {
	Word    string       `json:"word"`
	Verdict game.Verdict `json:"verdict"`
	Reason  game.Reason  `json:"reason,omitempty"`
	Points  int          `json:"points,omitempty"`
}

// PlayBrief è lo stato essenziale del round durante l'unione.
type PlayBrief struct {
	Phase      Phase      `json:"phase"`
	Score      int        `json:"score"`
	WordsFound int        `json:"words_found"`
	LinkEndsAt *time.Time `json:"link_ends_at,omitempty"`
	ServerTime time.Time  `json:"server_time"`
}

// SubmitOut è la risposta a POST /plays/{id}/words.
type SubmitOut struct {
	Results []WordOut `json:"results"`
	Play    PlayBrief `json:"play"`
}

// ts porta un istante in UTC al millisecondo: stringhe più corte e nessun fuso del server.
func ts(t time.Time) time.Time { return t.UTC().Truncate(time.Millisecond) }

func (s *Service) view(st *State, b *game.Build, cfg *game.Config, now time.Time) *View {
	g := b.Grid()
	tiles := g.Tiles()
	v := &View{
		ID: st.ID, Lang: st.Lang, Grid: tiles[:], Placements: st.Placements,
		WordsFound: len(st.Words), ServerTime: ts(now), Values: cfg.Values,
	}
	if v.Placements == nil {
		v.Placements = []game.Placement{}
	}
	for _, w := range st.Words {
		v.Score += w.Points
	}
	if !b.Done() {
		v.Phase = PhaseBuilding
		i := b.Next()
		t, _ := b.Current()
		v.Current = &TileView{Index: i, Tile: t}
		if p, ok := b.Preview(); ok {
			v.Preview = &TileView{Index: i + 1, Tile: p}
		}
		d := ts(st.CurrentSince[i].Add(ms(cfg.TileTimeoutMs)))
		v.Deadline = &d
		return v
	}
	start := st.BuildDoneAt.Add(s.Countdown)
	end := start.Add(ms(cfg.LinkDurationMs))
	vs, ve := ts(start), ts(end)
	v.LinkStartsAt, v.LinkEndsAt = &vs, &ve
	switch {
	case st.FinishedAt != nil, now.After(end.Add(ms(cfg.NetworkGraceMs) + s.BatchSlack)):
		v.Phase = PhaseDone
	case now.Before(start):
		v.Phase = PhaseCountdown
	default:
		v.Phase = PhaseLinking
	}
	return v
}
