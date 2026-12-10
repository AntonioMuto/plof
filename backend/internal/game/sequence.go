package game

import "fmt"

// Sequence genera le 25 tessere di un round dal seme (spec §3.3): VowelsPerSequence vocali e
// il resto consonanti, estratte con i pesi della configurazione e poi mescolate.
// A parità di seme e configurazione il risultato è sempre lo stesso: nel 1v1 e nella sfida
// giornaliera tutti ricevono la stessa sequenza.
func Sequence(seed Seed, c *Config) ([]Tile, error) {
	r := seed.stream("tiles", 0)
	counts := make(map[Tile]int, len(c.Vowels)+len(c.Consonants))
	out := make([]Tile, 0, Cells)

	draw := func(pool []Weight, n int) error {
		avail := make([]Weight, 0, len(pool))
		for i := 0; i < n; i++ {
			avail, total := avail[:0], 0
			for _, w := range pool {
				if counts[w.Tile] < c.maxFor(w, Cells) {
					avail = append(avail, w)
					total += w.Weight
				}
			}
			if total == 0 {
				return fmt.Errorf("game: tessere esaurite dopo %d estrazioni: rivedere i limiti di ripetizione", len(out))
			}
			x := r.intn(total)
			for _, w := range avail {
				if x < w.Weight {
					out = append(out, w.Tile)
					counts[w.Tile]++
					break
				}
				x -= w.Weight
			}
		}
		return nil
	}
	if err := draw(c.Vowels, c.VowelsPerSequence); err != nil {
		return nil, err
	}
	if err := draw(c.Consonants, Cells-c.VowelsPerSequence); err != nil {
		return nil, err
	}
	// Fisher-Yates
	for i := len(out) - 1; i > 0; i-- {
		j := r.intn(i + 1)
		out[i], out[j] = out[j], out[i]
	}
	return out, nil
}
