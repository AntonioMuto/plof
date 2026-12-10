package rating

import (
	"math"
	"strconv"
	"testing"
	"time"
)

func near(a, b, eps float64) bool { return math.Abs(a-b) <= eps }

// L'esempio del documento di Glickman: 1500/200 contro 1400/30 (vinta), 1550/100 e 1700/300 (perse).
func TestGlickmanExample(t *testing.T) {
	c := DefaultConfig()
	got := c.Update(Rating{R: 1500, RD: 200, Vol: 0.06}, []Result{
		{Rating{1400, 30, 0.06}, 1},
		{Rating{1550, 100, 0.06}, 0},
		{Rating{1700, 300, 0.06}, 0},
	})
	if !near(got.R, 1464.06, 0.01) || !near(got.RD, 151.52, 0.01) || !near(got.Vol, 0.05999, 0.00001) {
		t.Fatalf("ottenuto %+v, atteso 1464.06 / 151.52 / 0.05999", got)
	}
}

func TestUpdateDirections(t *testing.T) {
	c := DefaultConfig()
	a, b := Default(), Default()
	win := c.Update(a, []Result{{b, 1}})
	loss := c.Update(b, []Result{{a, 0}})
	draw := c.Update(a, []Result{{b, 0.5}})
	if win.R <= 1500 || loss.R >= 1500 || !near(win.R-1500, 1500-loss.R, 1e-9) || !near(draw.R, 1500, 1e-9) {
		t.Fatalf("vittoria %v, sconfitta %v, pareggio %v", win, loss, draw)
	}
	if win.RD >= 350 {
		t.Fatalf("giocare deve ridurre l'incertezza: %v", win.RD)
	}
	// battere un avversario molto più forte vale di più che batterne uno più debole
	strong := c.Update(a, []Result{{Rating{1900, 80, 0.06}, 1}})
	weak := c.Update(a, []Result{{Rating{1100, 80, 0.06}, 1}})
	if strong.R <= weak.R {
		t.Fatalf("forte %v, debole %v", strong.R, weak.R)
	}
	// nessuna partita: cresce solo l'incertezza
	if idle := c.Update(Rating{1600, 100, 0.06}, nil); idle.R != 1600 || idle.RD <= 100 {
		t.Fatalf("periodo senza partite: %+v", idle)
	}
}

func TestIdle(t *testing.T) {
	c := DefaultConfig()
	p := Rating{1700, 60, 0.06}
	if got := c.Idle(p, 3*24*time.Hour); got != p {
		t.Fatalf("meno di un periodo: %+v", got)
	}
	month := c.Idle(p, 30*24*time.Hour)
	years := c.Idle(p, 10*365*24*time.Hour)
	forever := c.Idle(p, 100*365*24*time.Hour)
	if month.RD <= 60 || month.R != 1700 || years.RD <= month.RD || forever.RD != 350 {
		t.Fatalf("inattività: mese %+v, dieci anni %+v, cento anni %+v", month, years, forever)
	}
}

// Un giocatore più forte, a forza di partite, sale sopra uno più debole e l'incertezza scende.
func TestConvergence(t *testing.T) {
	c := DefaultConfig()
	strong, weak := Default(), Default()
	for i := range 60 {
		sw := 1.0
		if i%5 == 0 {
			sw = 0 // vince 4 volte su 5
		}
		strong, weak = c.Update(strong, []Result{{weak, sw}}), c.Update(weak, []Result{{strong, 1 - sw}})
	}
	if strong.R-weak.R < 150 || strong.RD > 100 {
		t.Fatalf("forte %+v, debole %+v", strong, weak)
	}
}

func TestTiers(t *testing.T) {
	for r, want := range map[float64]Tier{1200: Bronze, 1449.9: Bronze, 1450: Silver, 1700: Gold, 1850: Diamond, 2400: Diamond} {
		if got := TierOf(r); got != want {
			t.Errorf("%v: %s, atteso %s", r, got, want)
		}
	}
	if s := TierSQL("x"); s == "" || !containsAll(s, strconv.Itoa(SilverFrom), strconv.Itoa(GoldFrom), strconv.Itoa(DiamondFrom)) {
		t.Fatalf("soglie SQL non allineate: %s", s)
	}
}

func containsAll(s string, subs ...string) bool {
	for _, x := range subs {
		found := false
		for i := 0; i+len(x) <= len(s); i++ {
			if s[i:i+len(x)] == x {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
