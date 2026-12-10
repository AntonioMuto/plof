package bot

import (
	"math"
	"math/rand/v2"
	"slices"

	"github.com/AntonioMuto/plof/backend/internal/dict"
	"github.com/AntonioMuto/plof/backend/internal/game"
	"github.com/AntonioMuto/plof/backend/internal/play"
)

// Result è un round giocato dal bot.
type Result struct {
	Grid       []game.Tile
	Placements []game.Placement
	Words      []play.Word
	Score      int
	Possible   int // parole presenti nella griglia
}

// Play gioca un round: costruisce la griglia con la strategia del livello e poi "trova" una parte
// delle parole presenti. È deterministico per (seme, personaggio).
func Play(p Profile, seed game.Seed, c *game.Config, d *dict.Trie) (*Result, error) {
	var s [8]byte
	copy(s[:], seed[:8])
	rng := rand.New(rand.NewPCG(uint64(s[0])|uint64(s[1])<<8|uint64(s[2])<<16|uint64(s[3])<<24|
		uint64(s[4])<<32|uint64(s[5])<<40|uint64(s[6])<<48|uint64(s[7])<<56, uint64(p.Level)))

	b, err := game.NewBuild(seed, c)
	if err != nil {
		return nil, err
	}
	pl := &planner{level: p.Level, c: c, d: d, rng: rng}
	for i := 0; i < game.Cells; i++ {
		cur, _ := b.Current()
		next, _ := b.Preview()
		if _, err := b.Place(i, pl.column(b.Grid(), cur, next)); err != nil {
			return nil, err
		}
	}
	g := b.Grid()
	all := game.Solve(g, c, d)
	tiles := g.Tiles()
	res := &Result{Grid: tiles[:], Placements: b.Placements(), Possible: len(all)}
	res.Words = pickWords(p, all, c, rng)
	for _, w := range res.Words {
		res.Score += w.Points
	}
	return res, nil
}

// ---------------------------------------------------------------- costruzione

type planner struct {
	level int
	c     *game.Config
	d     *dict.Trie
	rng   *rand.Rand
}

// column sceglie la colonna per la tessera cur (next è l'anteprima, "" se è l'ultima).
//
//	1: colonne quasi casuali
//	2: alterna vocali e consonanti
//	3: valuta le colonne con un calcolo rapido (prefissi del dizionario attorno alla tessera)
//	4: come 3, pensando anche alla tessera successiva (anteprima)
//	5: come 4, pesando le parole per punti
//	6: valuta le colonne con il risolutore completo, con anteprima
func (p *planner) column(g game.Grid, cur, next game.Tile) int {
	free := g.FreeColumns()
	if len(free) == 1 || p.level <= 1 {
		return free[p.rng.IntN(len(free))]
	}
	if p.level == 2 {
		return p.alternate(g, free, cur)
	}
	best, bestScore := free[0], math.Inf(-1)
	for _, col := range free {
		g1 := g
		cell, _ := g1.Drop(col, cur)
		score := p.eval(g1, cell)
		if p.level >= 4 && next != "" {
			follow := math.Inf(-1)
			for _, col2 := range g1.FreeColumns() {
				g2 := g1
				cell2, _ := g2.Drop(col2, next)
				// quanto promette la successiva: sempre col calcolo rapido, per contenere i tempi
				follow = max(follow, p.local(&g2, cell2))
			}
			if !math.IsInf(follow, -1) {
				score += 0.7 * follow
			}
		}
		score += p.rng.Float64() * 0.5 // un po' di imprevedibilità, a parità di valutazione
		if score > bestScore {
			best, bestScore = col, score
		}
	}
	return best
}

// alternate mette una vocale su una consonante e viceversa, quando può.
func (p *planner) alternate(g game.Grid, free []int, cur game.Tile) int {
	v := p.isVowel(cur)
	var good []int
	for _, col := range free {
		h := g.Height(col)
		if h == 0 || p.isVowel(g.At(game.Cell(game.Size-h, col))) != v {
			good = append(good, col)
		}
	}
	if len(good) == 0 {
		good = free
	}
	return good[p.rng.IntN(len(good))]
}

func (p *planner) isVowel(t game.Tile) bool {
	return slices.ContainsFunc(p.c.Vowels, func(w game.Weight) bool { return w.Tile == t })
}

// eval valuta la griglia dopo una posa nella cella cell.
func (p *planner) eval(g game.Grid, cell int) float64 {
	if p.level >= 6 {
		total := 0
		for _, s := range game.Solve(g, p.c, p.d) {
			total += s.Points
		}
		return float64(total)
	}
	return p.local(&g, cell)
}

// local conta i percorsi corti (fino a 4 tessere) che passano per cell e sono inizio di parola nel
// dizionario; le parole complete valgono di più.
func (p *planner) local(g *game.Grid, cell int) float64 {
	score := 0.0
	var used [game.Cells]bool
	var tiles []game.Tile
	var visit func(i int, n dict.Node, touched bool)
	visit = func(i int, n dict.Node, touched bool) {
		t := g.At(i)
		if t == "" {
			return
		}
		n, ok := p.d.Walk(n, string(t))
		if !ok {
			return
		}
		touched = touched || i == cell
		used[i] = true
		tiles = append(tiles, t)
		if touched && len(tiles) >= 2 {
			score += 1
			if p.d.Terminal(n) && game.Letters(tiles) >= p.c.MinWordLetters {
				w := 4.0
				if p.level >= 5 {
					w = float64(p.c.Score(tiles))
				}
				score += w
			}
		}
		if len(tiles) < 4 {
			for _, nb := range game.Neighbors(i) {
				if !used[nb] {
					visit(nb, n, touched)
				}
			}
		}
		used[i] = false
		tiles = tiles[:len(tiles)-1]
	}
	// i percorsi che toccano cell partono da cell o da una cella a distanza al massimo 3
	for start := 0; start < game.Cells; start++ {
		if dist(start, cell) <= 3 {
			visit(start, dict.Root, false)
		}
	}
	return score
}

func dist(a, b int) int {
	dr := a/game.Size - b/game.Size
	dc := a%game.Size - b%game.Size
	return max(abs(dr), abs(dc))
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// ---------------------------------------------------------------- parole

// pickWords sceglie le parole "trovate": una quota delle possibili secondo il livello. I livelli
// bassi preferiscono le parole corte, quelli alti le parole che valgono di più. I tempi sono
// distribuiti sul minuto e mezzo dell'unione, come farebbe una persona.
// TODO: preferire le parole frequenti quando il dizionario avrà l'indice di frequenza (spec §14).
func pickWords(p Profile, all []game.Solution, c *game.Config, rng *rand.Rand) []play.Word {
	if len(all) == 0 {
		return []play.Word{}
	}
	frac := p.Coverage[0] + rng.Float64()*(p.Coverage[1]-p.Coverage[0])
	k := max(1, int(math.Round(frac*float64(len(all)))))

	// estrazione pesata senza ripetizioni (Efraimidis-Spirakis): chiave u^(1/peso)
	type cand struct {
		s   game.Solution
		key float64
	}
	cands := make([]cand, len(all))
	for i, s := range all {
		var w float64
		switch {
		case p.Level <= 2:
			w = 1 / math.Pow(float64(len(s.Word)), 3) // corte
		case p.Level <= 4:
			w = 1
		default:
			w = float64(s.Points) * float64(len(s.Word)) // lunghe e di valore
		}
		cands[i] = cand{s, math.Pow(rng.Float64(), 1/w)}
	}
	slices.SortFunc(cands, func(a, b cand) int {
		switch {
		case a.key > b.key:
			return -1
		case a.key < b.key:
			return 1
		}
		return 0
	})

	// tempi: crescenti, distanziati di almeno 1,5 s, entro la durata dell'unione
	limit := c.LinkDurationMs - 1000
	k = min(k, (limit-2000)/1500)
	times := make([]int, k)
	for i := range times {
		times[i] = 2000 + rng.IntN(limit-2000)
	}
	slices.Sort(times)
	for i := 1; i < k; i++ {
		times[i] = max(times[i], times[i-1]+1500)
	}
	// se si sfora la durata, si ricompatta dalla fine
	for i := k - 1; i >= 0; i-- {
		times[i] = min(times[i], limit-(k-1-i)*1500)
	}

	words := make([]play.Word, k)
	for i := range words {
		s := cands[i].s
		words[i] = play.Word{Word: s.Word, Path: s.Path, TMs: times[i], Points: s.Points}
	}
	return words
}
