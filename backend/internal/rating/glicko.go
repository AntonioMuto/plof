// Package rating implementa Glicko-2 (Mark Glickman, "Example of the Glicko-2 system", 2013) e
// le fasce mostrate ai giocatori. Il pacchetto è puro: niente database.
package rating

import (
	"math"
	"time"
)

// scale converte tra la scala Glicko (1500 ± ...) e quella interna di Glicko-2.
const scale = 173.7178

// Rating è il livello di un giocatore.
type Rating struct {
	R   float64 `json:"rating"`     // stima del livello
	RD  float64 `json:"rating_dev"` // incertezza (deviazione)
	Vol float64 `json:"-"`          // volatilità
}

// Default è il rating di chi non ha ancora giocato.
func Default() Rating { return Rating{R: 1500, RD: 350, Vol: 0.06} }

// Result è l'esito di un confronto: Score 1 vittoria, 0.5 pareggio, 0 sconfitta.
type Result struct {
	Opp   Rating
	Score float64
}

// Config sono i parametri del sistema.
type Config struct {
	Tau    float64       // vincola le variazioni di volatilità (0.3-1.2)
	Period time.Duration // un periodo senza partite fa crescere l'incertezza
	MaxRD  float64
}

// DefaultConfig: valori consigliati da Glickman; un periodo di inattività è una settimana.
func DefaultConfig() Config { return Config{Tau: 0.5, Period: 7 * 24 * time.Hour, MaxRD: 350} }

func g(phi float64) float64 { return 1 / math.Sqrt(1+3*phi*phi/(math.Pi*math.Pi)) }

func e(mu, muj, phij float64) float64 { return 1 / (1 + math.Exp(-g(phij)*(mu-muj))) }

// Idle fa crescere l'incertezza per i periodi passati senza giocare (passo 6 senza partite).
func (c Config) Idle(p Rating, elapsed time.Duration) Rating {
	if c.Period <= 0 || elapsed < c.Period {
		return p
	}
	n := float64(elapsed / c.Period)
	phi := p.RD / scale
	phi = math.Sqrt(phi*phi + n*p.Vol*p.Vol)
	p.RD = math.Min(phi*scale, c.MaxRD)
	return p
}

// Update calcola il nuovo rating dopo un periodo con i risultati indicati.
func (c Config) Update(p Rating, results []Result) Rating {
	mu := (p.R - 1500) / scale
	phi := p.RD / scale
	if len(results) == 0 {
		p.RD = math.Min(math.Sqrt(phi*phi+p.Vol*p.Vol)*scale, c.MaxRD)
		return p
	}

	// passi 3 e 4: varianza stimata e miglioramento
	var invV, sum float64
	for _, r := range results {
		muj := (r.Opp.R - 1500) / scale
		phij := r.Opp.RD / scale
		gj := g(phij)
		ej := e(mu, muj, phij)
		invV += gj * gj * ej * (1 - ej)
		sum += gj * (r.Score - ej)
	}
	v := 1 / invV
	delta := v * sum

	// passo 5: nuova volatilità (algoritmo di Illinois)
	a := math.Log(p.Vol * p.Vol)
	tau2 := c.Tau * c.Tau
	f := func(x float64) float64 {
		ex := math.Exp(x)
		d := phi*phi + v + ex
		return ex*(delta*delta-phi*phi-v-ex)/(2*d*d) - (x-a)/tau2
	}
	A := a
	var B float64
	if delta*delta > phi*phi+v {
		B = math.Log(delta*delta - phi*phi - v)
	} else {
		k := 1.0
		for f(a-k*c.Tau) < 0 {
			k++
		}
		B = a - k*c.Tau
	}
	fA, fB := f(A), f(B)
	for i := 0; math.Abs(B-A) > 1e-6 && i < 100; i++ {
		C := A + (A-B)*fA/(fB-fA)
		fC := f(C)
		if fC*fB <= 0 {
			A, fA = B, fB
		} else {
			fA /= 2
		}
		B, fB = C, fC
	}
	vol := math.Exp(A / 2)

	// passi 6-8
	phiStar := math.Sqrt(phi*phi + vol*vol)
	phiNew := 1 / math.Sqrt(1/(phiStar*phiStar)+1/v)
	muNew := mu + phiNew*phiNew*sum
	return Rating{R: muNew*scale + 1500, RD: math.Min(phiNew*scale, c.MaxRD), Vol: vol}
}

// ---------------------------------------------------------------- fasce

// Tier è una fascia (spec §7.5): bronze, silver, gold, diamond.
type Tier string

const (
	Bronze  Tier = "bronze"
	Silver  Tier = "silver"
	Gold    Tier = "gold"
	Diamond Tier = "diamond"
)

// Soglie delle fasce sul rating (provvisorie, da tarare con la beta).
const (
	SilverFrom  = 1450
	GoldFrom    = 1650
	DiamondFrom = 1850
)

// TierOf restituisce la fascia di un rating.
func TierOf(r float64) Tier {
	switch {
	case r >= DiamondFrom:
		return Diamond
	case r >= GoldFrom:
		return Gold
	case r >= SilverFrom:
		return Silver
	}
	return Bronze
}

// TierSQL è la stessa funzione in SQL, per l'abbinamento (x è un'espressione numerica).
func TierSQL(x string) string {
	return `(CASE WHEN ` + x + ` >= 1850 THEN 3 WHEN ` + x + ` >= 1650 THEN 2 WHEN ` + x + ` >= 1450 THEN 1 ELSE 0 END)`
}

// ProvisionalRD: sopra questa incertezza il rating è ancora provvisorio (poche partite) e il
// giocatore non entra nella classifica generale.
const ProvisionalRD = 150
