package netmatch

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/horde"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

// BenchmarkHash1000 is what comparing the state costs, once every five
// seconds, in the largest battle of small units.
func BenchmarkHash1000(b *testing.B) {
	k, err := horde.Find("tiny")
	if err != nil {
		b.Fatal(err)
	}
	cfg := sim.DefaultConfig()
	k.Adjust(&cfg)
	g, err := horde.Stage(sim.New(cfg), k, 0)
	if err != nil {
		b.Fatal(err)
	}
	for range 100 {
		g.Step(nil)
	}
	for b.Loop() {
		g.Hash()
	}
}
