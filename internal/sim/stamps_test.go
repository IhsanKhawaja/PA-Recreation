package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// stampedConfig is a match on a planet with a platform, a start, metal and
// trees at two opposite places, the same for both players.
func stampedConfig(t *testing.T, more ...planetspec.Stamp) (Config, mathx.Vec3) {
	t.Helper()
	cfg := DefaultConfig()
	cfg.Cliffs = true
	s := planetspec.Default()
	s.Seed = 2
	cfg.Planet = &s
	at := New(cfg).StartPositions()[0].Norm()
	north := mathx.V3(0, 1, 0).ProjectOnPlane(at).Norm()
	side := at.Add(north.Scale(0.045)).Norm()
	for _, x := range append([]planetspec.Stamp{
		{Tool: planetspec.Platform, Style: planetspec.Ramps4, At: at, Size: 80, Level: -0.4},
		{Tool: planetspec.Landing, At: at, Size: 40},
		{Tool: planetspec.Deposit, At: side, Size: 20},
		{Tool: planetspec.Deposit, At: at.Add(side.Sub(at).Scale(-1)).Norm(), Size: 20},
		{Tool: planetspec.Trees, At: side, Size: 90, Level: 1},
	}, more...) {
		for _, p := range planetspec.Around(x.At, 2) {
			x.At = p
			s.Stamps = s.Stamps.With(x)
		}
	}
	if _, err := Preview(cfg); err != nil {
		t.Fatal(err)
	}
	return cfg, at
}

// Players start where the designer put them, on platforms that can be built on
// and left, and the match is the same twice.
func TestMatchOnStamps(t *testing.T) {
	cfg, at := stampedConfig(t)
	drawn := map[bool]int{}
	for seed := range uint64(6) {
		cfg.Seed = seed + 1
		w := New(cfg)
		for i, p := range w.StartPositions() {
			if far := math.Min(p.Norm().AngleTo(planetspec.Around(at, 2)[0]), p.Norm().AngleTo(planetspec.Around(at, 2)[1])) * 500; far > 20 {
				t.Errorf("seed %d: player %d starts %.0f from the closest start", seed, i+1, far)
			}
		}
		drawn[w.StartPositions()[0].Norm().AngleTo(at) < 0.1]++
	}
	if len(drawn) != 2 {
		t.Error("the same player always gets the same start")
	}

	cfg.Seed = 1
	run := func() (*World, uint64) {
		w := New(cfg)
		top := w.Bodies[0].Terrain.Plates[0].Top
		c := w.Unit(w.Players[0].Commander)
		home := c.Pos.Norm()
		if got := c.Pos.Len(); math.Abs(got-top) > 0.01 {
			t.Errorf("the commander stands at %v, the platform is at %v", got, top)
		}
		north := mathx.V3(0, 1, 0).ProjectOnPlane(home).Norm()
		east := north.Cross(home)
		site := home.Add(east.Scale(0.06)).Norm()
		if !w.CanPlace(1, defs.Get(defs.BotFactory), 1, site) {
			t.Error("a factory doesn't fit on the platform")
		}
		// Down one ramp to the open country and up another.
		far := home.Add(north.Scale(0.42)).Norm()
		tank := w.SpawnUnit(defs.Get(defs.BotRaider), 1, 1, home.Add(east.Scale(-0.04)).Norm().Scale(top))
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{tank.ID}, Body: 1, Pos: far.Scale(500)}})
		least := math.Inf(1)
		for range 60 * TickRate {
			w.Step(nil)
			least = math.Min(least, tank.Pos.Norm().AngleTo(far)*500)
		}
		if least > 60 {
			t.Errorf("a tank came no closer than %.0f to a place beyond the platform", least)
		}
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{tank.ID}, Body: 1, Pos: home.Scale(500)}})
		for range 60 * TickRate {
			w.Step(nil)
		}
		if far := tank.Pos.Norm().AngleTo(home) * 500; far > 40 || math.Abs(tank.Pos.Len()-top) > 0.01 {
			t.Errorf("it came back to %.0f from the middle, at height %v of %v", far, tank.Pos.Len(), top)
		}
		return w, w.Hash()
	}
	_, a := run()
	_, b := run()
	if a != b {
		t.Error("the same match twice went differently")
	}
	plain := cfg
	s := *cfg.Planet
	s.Stamps = s.Stamps[:len(s.Stamps)-8] // one grove fewer: only scenery, yet another planet
	plain.Planet = &s
	if New(plain).Hash() == New(cfg).Hash() {
		t.Error("the state hash misses what was placed")
	}
}

// More starts than players are fewer places to draw from; fewer count for nothing.
func TestStampedStarts(t *testing.T) {
	cfg, at := stampedConfig(t)
	cfg.Players = 3
	near := 0
	for _, p := range New(cfg).StartPositions() {
		for _, q := range planetspec.Around(at, 2) {
			if p.Norm().AngleTo(q)*500 < 20 {
				near++
			}
		}
	}
	if near == 2 {
		t.Error("two starts for three players: the third one got a worse place than a fair draw")
	}
	// In the sea nobody can start: the ordinary draw takes over.
	cfg.Players = 2
	pl := New(cfg).Bodies[0].Terrain
	deep := int32(0)
	for i, h := range pl.Heights {
		if h < pl.Heights[deep] {
			deep = int32(i)
		}
	}
	s := planetspec.Default()
	s.Seed = 2
	for range 2 {
		s.Stamps = s.Stamps.With(planetspec.Stamp{Tool: planetspec.Landing, At: pl.Cells[deep], Size: 40})
	}
	cfg.Planet = &s
	if _, err := Preview(cfg); err != nil {
		t.Errorf("starts in the sea: %v", err)
	}
}
