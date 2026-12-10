package play

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"

	"github.com/AntonioMuto/plof/backend/internal/dict"
	"github.com/AntonioMuto/plof/backend/internal/game"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time      { return c.t }
func (c *clock) add(d time.Duration) { c.t = c.t.Add(d) }
func (c *clock) addMs(n int)         { c.add(time.Duration(n) * time.Millisecond) }
func newClock() *clock               { return &clock{t: time.Date(2027, 1, 15, 20, 0, 0, 0, time.UTC)} }

// Dizionario di prova ampio abbastanza da trovare qualche parola in quasi ogni griglia.
var testDict = dict.FromWords(strings.Fields(`
	are ora ore era tre re rete arte nota note ora oro ira ire ali ala alto alte
	rana rane lana lino letto sale sole sera pane cane cena dente denti ente enti
	anno onda donna mare more amore tana tane tona toni tono nero neri nera
	lento lenta lente lenti sana sano sani rosa rose rosso riso risa orto orti
	odio oda ode odi età ago ape api ara aria arie aio dna età ieri iena oasi
	asta aste asti este osti oste oca oche ottoni otto tetto toro tori tira tiro
	tre tra ria rio rii ria roe noi nei nel nella nelle notte notti seta sete
	setta sotto sopra satira ratto ratti latte lette letti lato lati ditta dito
	dita data date dati dado dadi andare andato entrare entrata ritorno ritorna`)...)

func newTestService(c *clock) *Service {
	s := NewService(NewMemoryStore(),
		map[game.Lang]*game.Config{game.Italian: game.ItalianConfig()},
		map[game.Lang]*dict.Trie{game.Italian: testDict})
	s.now = c.now
	return s
}

const user = "u-1"

func TestStartHidesSequence(t *testing.T) {
	c := newClock()
	s := newTestService(c)
	v, err := s.Start(context.Background(), user, game.Italian)
	if err != nil {
		t.Fatal(err)
	}
	if v.Phase != PhaseBuilding || v.Current == nil || v.Current.Index != 0 || v.Preview == nil || v.Preview.Index != 1 {
		t.Fatalf("vista iniziale errata: %+v", v)
	}
	if !v.Deadline.Equal(c.t.Add(3 * time.Second)) {
		t.Fatalf("scadenza %v", v.Deadline)
	}
	b, _ := json.Marshal(v)
	if strings.Contains(string(b), "seed") {
		t.Fatal("il seme non deve comparire nella risposta")
	}
	if _, err := s.Start(context.Background(), user, game.English); !errors.Is(err, ErrLangUnavailable) {
		t.Fatalf("attesa ErrLangUnavailable, ottenuto %v", err)
	}
}

func TestPlaceAndErrors(t *testing.T) {
	ctx := context.Background()
	c := newClock()
	s := newTestService(c)
	v, _ := s.Start(ctx, user, game.Italian)
	id := v.ID

	first := v.Current.Tile
	v, err := s.Place(ctx, user, id, 0, 2, false)
	if err != nil {
		t.Fatal(err)
	}
	if v.Grid[game.Cell(4, 2)] != first || v.Current.Index != 1 {
		t.Fatalf("posa non registrata: %+v", v)
	}
	if _, err := s.Place(ctx, user, id, 5, 0, false); !errors.Is(err, ErrWrongIndex) {
		t.Fatalf("attesa ErrWrongIndex, ottenuto %v", err)
	}
	if _, err := s.Place(ctx, user, id, 1, 9, false); !errors.Is(err, ErrColumnInvalid) {
		t.Fatalf("attesa ErrColumnInvalid, ottenuto %v", err)
	}
	for i := 1; i < 5; i++ {
		if _, err := s.Place(ctx, user, id, i, 2, false); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Place(ctx, user, id, 5, 2, false); !errors.Is(err, ErrColumnFull) {
		t.Fatalf("attesa ErrColumnFull, ottenuto %v", err)
	}
	if _, err := s.Get(ctx, "altro-utente", id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("un altro utente non deve vedere il round: %v", err)
	}
	if _, _, err := s.Submit(ctx, user, id, []WordIn{{Word: "ORA", Path: []int{0, 1, 2}}}); !errors.Is(err, ErrNotLinking) {
		t.Fatalf("attesa ErrNotLinking durante la costruzione, ottenuto %v", err)
	}
}

func TestServerTimer(t *testing.T) {
	ctx := context.Background()
	c := newClock()
	s := newTestService(c)
	v, _ := s.Start(ctx, user, game.Italian)
	id := v.ID

	// entro 3 s + 1,5 s di tolleranza la posa è accettata
	c.addMs(4500)
	if v, err := s.Place(ctx, user, id, 0, 0, false); err != nil || v.Late {
		t.Fatalf("posa entro la tolleranza rifiutata: %v %+v", err, v)
	}
	// oltre: il server ha già posato in automatico
	c.addMs(4501)
	v, err := s.Place(ctx, user, id, 1, 0, false)
	if err != nil || !v.Late || v.Current.Index != 2 || !v.Placements[1].Auto {
		t.Fatalf("attesa posa automatica: %v %+v", err, v)
	}
	// il giocatore sparisce per 20 s: le pose scadute vengono recuperate in ordine,
	// una ogni 4,5 s a partire dalla scadenza della precedente
	c.add(20 * time.Second)
	v, _ = s.Get(ctx, user, id)
	if got := len(v.Placements); got != 2+4 {
		t.Fatalf("dopo 20 s attese 6 pose, sono %d", got)
	}
	// e se non torna più, la griglia si completa da sola
	c.add(5 * time.Minute)
	v, _ = s.Get(ctx, user, id)
	if v.Phase != PhaseDone || len(v.Placements) != game.Cells {
		t.Fatalf("griglia non completata: fase %s, %d pose", v.Phase, len(v.Placements))
	}
}

func TestFullRound(t *testing.T) {
	ctx := context.Background()
	c := newClock()
	s := newTestService(c)
	v, _ := s.Start(ctx, user, game.Italian)
	id := v.ID
	for i := 0; i < game.Cells; i++ {
		c.addMs(800)
		col := i % game.Size
		for v.Grid[game.Cell(0, col)] != "" { // colonna piena (per una posa automatica): la prossima libera
			col = (col + 1) % game.Size
		}
		var err error
		if v, err = s.Place(ctx, user, id, i, col, i%7 == 0); err != nil { // alcune automatiche chieste dal client
			t.Fatalf("posa %d: %v", i, err)
		}
	}
	if v.Phase != PhaseCountdown || v.LinkStartsAt == nil {
		t.Fatalf("attesa fase countdown: %+v", v)
	}

	// le parole possibili, calcolate qui come farebbe un giocatore perfetto
	grid, _ := game.GridFromTiles(v.Grid)
	sol := game.Solve(grid, game.ItalianConfig(), testDict)
	if len(sol) < 2 {
		t.Skip("griglia con meno di due parole nel dizionario di prova")
	}

	if _, _, err := s.Submit(ctx, user, id, []WordIn{{Word: sol[0].Word, Path: sol[0].Path}}); !errors.Is(err, ErrNotLinking) {
		t.Fatalf("parole prima del via: attesa ErrNotLinking, ottenuto %v", err)
	}
	c.add(3 * time.Second)
	res, v, err := s.Submit(ctx, user, id, []WordIn{
		{Word: sol[0].Word, Path: sol[0].Path, TMs: 1000},
		{Word: sol[0].Word, Path: sol[0].Path, TMs: 1100},
		{Word: "XYZ", Path: []int{0, 6, 12}, TMs: 1200},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res[0].Verdict != game.Valid || res[1].Verdict != game.Duplicate || res[2].Verdict != game.Invalid {
		t.Fatalf("esiti errati: %+v", res)
	}
	if v.Phase != PhaseLinking || v.Score != sol[0].Points {
		t.Fatalf("vista dopo le parole: %+v", v)
	}

	// un client con l'orologio avanti non guadagna tempo: t_ms viene riportato al tempo del server
	c.add(10 * time.Second)
	res, _, _ = s.Submit(ctx, user, id, []WordIn{{Word: sol[1].Word, Path: sol[1].Path, TMs: 999_999}})
	if res[0].Verdict != game.Valid || res[0].TMs != 10_000 {
		t.Fatalf("t_ms non corretto: %+v", res[0])
	}

	r, err := s.Finish(ctx, user, id)
	if err != nil {
		t.Fatal(err)
	}
	if r.Score != sol[0].Points+sol[1].Points || r.Possible != len(sol) || len(r.Words) != 2 {
		t.Fatalf("risultato errato: %+v", r)
	}
	for _, m := range r.Missed {
		if m.Word == sol[0].Word || m.Word == sol[1].Word {
			t.Fatalf("%s risulta mancata ma è stata trovata", m.Word)
		}
	}
	if _, _, err := s.Submit(ctx, user, id, []WordIn{{Word: sol[0].Word, Path: sol[0].Path}}); !errors.Is(err, ErrRoundOver) {
		t.Fatalf("parole dopo la chiusura: attesa ErrRoundOver, ottenuto %v", err)
	}
	r2, _ := s.Finish(ctx, user, id)
	if r2.Score != r.Score {
		t.Fatal("Finish non è idempotente")
	}
}

func TestRoundOverByTime(t *testing.T) {
	ctx := context.Background()
	c := newClock()
	s := newTestService(c)
	v, _ := s.Start(ctx, user, game.Italian)
	c.add(10 * time.Minute) // costruzione completata in automatico e unione scaduta
	if _, _, err := s.Submit(ctx, user, v.ID, []WordIn{{Word: "ORA", Path: []int{0, 1, 2}}}); !errors.Is(err, ErrRoundOver) {
		t.Fatalf("attesa ErrRoundOver, ottenuto %v", err)
	}
	if _, err := s.Finish(ctx, user, v.ID); err != nil {
		t.Fatalf("il riepilogo deve restare disponibile: %v", err)
	}
}

func TestRedisStore(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	st := NewRedisStore(rdb, time.Hour)
	ctx := context.Background()

	if err := st.Create(ctx, &State{ID: "p1", UserID: user}); err != nil {
		t.Fatal(err)
	}
	if err := st.Create(ctx, &State{ID: "p1"}); err == nil {
		t.Fatal("creazione doppia accettata")
	}
	if _, err := st.Update(ctx, "manca", func(*State) error { return nil }); !errors.Is(err, ErrNotFound) {
		t.Fatalf("attesa ErrNotFound, ottenuto %v", err)
	}
	boom := errors.New("boom")
	if _, err := st.Update(ctx, "p1", func(s *State) error { s.Submitted = 99; return boom }); !errors.Is(err, boom) {
		t.Fatal("l'errore di fn deve tornare indietro")
	}

	// aggiornamenti concorrenti: nessuno va perso
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := st.Update(ctx, "p1", func(s *State) error { s.Submitted++; return nil }); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	got, _ := st.Update(ctx, "p1", func(*State) error { return nil })
	if got.Submitted != 20 {
		t.Fatalf("Submitted = %d, attesi 20", got.Submitted)
	}
	if ttl := mr.TTL(key("p1")); ttl <= 0 {
		t.Fatal("la chiave deve avere una scadenza")
	}
}
