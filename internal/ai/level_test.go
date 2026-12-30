package ai

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Only a player with less than the usual income is an easy one, and only its
// factories pause between two units: 8 to 15 seconds, not before the first.
func TestEasyFactoriesPause(t *testing.T) {
	for _, tc := range []struct {
		incomes []float64
		easy    bool
	}{{nil, false}, {[]float64{1, 1}, false}, {[]float64{1, 1.5}, false}, {[]float64{0.5, 1}, false}, {[]float64{1, 0.5}, true}, {[]float64{0.5}, false}} {
		p := (&Player{id: 2}).ForIncomes(tc.incomes)
		for f := protocol.EntityID(10); f < 40; f++ {
			p.tick = 1000 + uint64(f)*ThinkEvery
			if p.resting(f) {
				t.Fatalf("incomes %v: a new factory rests", tc.incomes)
			}
			p.works(f)
			from := p.tick
			for p.resting(f) {
				p.tick++
			}
			if d := p.tick - from; tc.easy != (d > 0) || d > 0 && (d < 8*20 || d >= 15*20) {
				t.Errorf("incomes %v: factory %d rests %d ticks", tc.incomes, f, d)
			}
		}
	}
}
