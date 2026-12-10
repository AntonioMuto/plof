package progress

import "testing"

func TestLevels(t *testing.T) {
	for xp, want := range map[int]int{0: 1, 99: 1, 100: 2, 299: 2, 300: 3, 1000: 5, 4500: 10} {
		if got := LevelFor(xp); got != want {
			t.Errorf("LevelFor(%d) = %d, voglio %d", xp, got, want)
		}
	}
}

func TestRoundXP(t *testing.T) {
	for score, want := range map[int]int{0: 10, 45: 14, 200: 30, 1000: 30} {
		if got := Default.RoundXP(score); got != want {
			t.Errorf("RoundXP(%d) = %d, voglio %d", score, got, want)
		}
	}
}
