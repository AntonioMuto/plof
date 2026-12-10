package game

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	mrand "math/rand/v2"
)

// Seed è il seme di un round. Non lascia mai il server (spec §5.1).
type Seed [32]byte

// NewSeed genera un seme casuale crittograficamente sicuro.
func NewSeed() (Seed, error) {
	var s Seed
	if _, err := rand.Read(s[:]); err != nil {
		return s, fmt.Errorf("game: generazione seme: %w", err)
	}
	return s, nil
}

// ParseSeed legge un seme in esadecimale (64 caratteri).
func ParseSeed(h string) (Seed, error) {
	var s Seed
	b, err := hex.DecodeString(h)
	if err != nil {
		return s, fmt.Errorf("game: seme non valido: %w", err)
	}
	if len(b) != len(s) {
		return s, fmt.Errorf("game: il seme deve avere %d byte, ne ha %d", len(s), len(b))
	}
	copy(s[:], b)
	return s, nil
}

// Hex restituisce il seme in esadecimale, per salvarlo o per i test. Non va mai inviato al client.
func (s Seed) Hex() string { return hex.EncodeToString(s[:]) }

// stream è un generatore deterministico derivato dal seme. Ogni uso (sequenza, pose automatiche,
// eventi Crazy...) ha la propria etichetta, così aggiungerne uno non cambia gli altri.
//
// Il flusso di bit viene da ChaCha8 (algoritmo fissato); la riduzione a un intervallo è fatta
// qui e non con i metodi di math/rand, così i risultati restano identici tra versioni di Go
// e si possono scrivere test di regressione sui semi.
type stream struct{ src *mrand.ChaCha8 }

func (s Seed) stream(label string, n uint64) *stream {
	h := sha256.New()
	h.Write(s[:])
	h.Write([]byte(label))
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], n)
	h.Write(buf[:])
	var key [32]byte
	copy(key[:], h.Sum(nil))
	return &stream{src: mrand.NewChaCha8(key)}
}

// intn restituisce un intero uniforme in [0, n), senza distorsione (rifiuto).
func (r *stream) intn(n int) int {
	if n <= 0 {
		panic("game: intn con n <= 0")
	}
	un := uint64(n)
	limit := math.MaxUint64 - math.MaxUint64%un
	for {
		if v := r.src.Uint64(); v < limit {
			return int(v % un)
		}
	}
}
