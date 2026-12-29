package sim

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

// playable is a first planet of kind k with a seed that everybody can start on.
func playable(t *testing.T, k planetspec.Kind, players int) planetspec.Spec {
	t.Helper()
	for seed := uint64(1); seed < 40; seed++ {
		s := planetspec.Default().Typical(k)
		s.Seed = seed
		cfg := designedConfig(1, s)
		cfg.Players = players
		if _, err := Preview(cfg); err == nil {
			return s
		}
	}
	t.Fatalf("no seed in 40 gives a %v planet to play on", k)
	return planetspec.Spec{}
}

// Every type of planet can be started on but the gas giant, looks like its
// type, and is the same twice.
func TestKindsAsHome(t *testing.T) {
	for k := planetspec.Kind(0); k < protocol.NumKinds; k++ {
		if k.Gas() {
			s := planetspec.Default().Typical(k)
			if _, err := Preview(designedConfig(1, s)); err == nil || !strings.Contains(err.Error(), "gas giant") {
				t.Errorf("a gas giant to start on: %v", err)
			}
			continue
		}
		s := playable(t, k, 2)
		w, again := New(designedConfig(1, s)), New(designedConfig(1, s))
		for range 100 {
			w.Step(nil)
			again.Step(nil)
		}
		if w.Hash() != again.Hash() {
			t.Errorf("%v: two copies differ", k)
		}
		td, _ := w.Terrain(1)
		if td.Look.Kind != k || td.Atmosphere.HasAir() != k.HasAir() {
			t.Errorf("%v: %+v, %+v", k, td.Look, td.Atmosphere)
		}
	}
}

// Nothing stands or sails on lava, and nothing is built there.
func TestLava(t *testing.T) {
	s := playable(t, planetspec.Volcano, 2)
	w := New(designedConfig(1, s))
	b := w.Bodies[0]
	if b.Terrain.WaterCount() == 0 {
		t.Fatal("no lava")
	}
	if b.Nav.NumComponents(protocol.LayerNaval) != 0 {
		t.Error("ships have a sea of lava")
	}
	for i, d := range b.Terrain.Cells {
		if !b.Terrain.Water[i] {
			continue
		}
		for _, id := range []protocol.DefID{defs.NavalFactory, defs.EnergyPlant} {
			if w.CanPlace(1, defs.Get(id), 1, d) {
				t.Fatalf("%s can be built on lava", id)
			}
		}
		if landable(b, defs.Get(defs.NavalFrigate), d) || landable(b, defs.Get(defs.BotFabricator), d) {
			t.Fatal("something can land on lava")
		}
	}
}

// A gas giant has nothing to stand on, only an orbit.
func TestGasGiant(t *testing.T) {
	s := planetspec.Default().System()
	g := s.NewMoon(5).Typical(planetspec.Gas).FitMoon()
	g.Radius = 800
	s.Add(g)
	if !s.SetParent(2, 0) || !s.SetParent(1, 2) {
		t.Fatal("the home planet can't circle a gas giant")
	}
	if err := s.Check(); err != nil {
		t.Fatal(err)
	}
	w := New(systemConfig(1, s))
	home, gas := w.Bodies[0], w.Bodies[1]
	if len(gas.Terrain.MetalSpots) != 0 || gas.Terrain.WaterCount() != len(gas.Terrain.Cells) || !gas.Atmosphere.HasAir() {
		t.Error("a gas giant has ground")
	}
	for range 50 {
		w.Step(nil)
	}
	if d := home.Pos.Sub(gas.Pos).Len(); math.Abs(d-s.OrbitOf(1)) > 1e-6 {
		t.Errorf("home is %v from the gas giant, want %v", d, s.OrbitOf(1))
	}
	if d := gas.Pos.Len(); math.Abs(d-s.OrbitOf(2)) > 1e-6 {
		t.Errorf("the gas giant is %v from the sun, want %v", d, s.OrbitOf(2))
	}
	l := w.SpawnUnit(defs.Get(defs.OrbitalLander), 1, 1, home.Terrain.Cells[0])
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdTransfer, Units: []protocol.EntityID{l.ID}, Body: 2, Pos: mathx.V3(800, 0, 0)}})
	if l.InTransit() {
		t.Error("a lander set out to land on a gas giant")
	}
}

// Landers get everywhere in the most tangled system there can be: moons of
// moons, and planets on the other side of the sun.
func TestFlyingBetweenAnyTwo(t *testing.T) {
	s := planetspec.Default().System()
	for i := range planetspec.MaxMoons {
		m := s.NewMoon(uint64(i + 1))
		m.Radius, m.Water = 150, 0
		s.Add(m)
	}
	for _, p := range [][2]int{{2, 1}, {3, 2}, {4, 3}, {5, 0}, {6, 5}} {
		if !s.SetParent(p[0], p[1]) {
			t.Fatalf("%d can't circle %d", p[0], p[1])
		}
	}
	s.Moon[3].Orbit = planetspec.SunOrbitRange.Max // planet 5
	if s = s.Settle(5); s.Check() != nil {
		t.Fatal(s.Check())
	}
	cfg := systemConfig(1, s)
	w := New(cfg)
	type trip struct {
		u    *Unit
		from protocol.BodyID
		to   protocol.BodyID
	}
	var trips []trip
	var cmds []protocol.Command
	for _, from := range w.Bodies {
		for _, to := range w.Bodies {
			if from == to {
				continue
			}
			i := slices.IndexFunc(to.Terrain.Cells, func(c mathx.Vec3) bool { return !to.Terrain.WaterAt(c) })
			u := w.SpawnUnit(defs.Get(defs.OrbitalLander), 1, from.ID, from.Terrain.Cells[0])
			trips = append(trips, trip{u, from.ID, to.ID})
			cmds = append(cmds, protocol.Command{Player: 1, Kind: protocol.CmdTransfer, Units: []protocol.EntityID{u.ID}, Body: to.ID, Pos: to.Terrain.Cells[i]})
		}
	}
	w.Step(cmds)
	left, tick := len(trips), 0
	for ; left > 0 && tick < 6*60*TickRate; tick++ {
		w.Step(nil)
		left = 0
		for _, t := range trips {
			if t.u.InTransit() {
				left++
			}
		}
		for _, c := range trips {
			if c.u.InTransit() && c.u.Pos.Len() < 2.5*s.Home.Radius {
				t.Fatal("a lander flew through the sun")
			}
		}
	}
	if left > 0 {
		t.Errorf("%d of %d landers are still on their way after 6 minutes", left, len(trips))
	}
	for _, c := range trips {
		if !c.u.InTransit() && c.u.Body != c.to {
			t.Errorf("the lander from %d to %d is on %d", c.from, c.to, c.u.Body)
		}
	}
	t.Logf("the last one landed after %d s", tick/TickRate)
}

// Each knob does what it says, both ways, and at 0 nothing.
func TestKnobs(t *testing.T) {
	type measure func(pl *planet.Planet) float64
	bumpy := func(pl *planet.Planet) float64 { // height differences between neighbors
		sum := 0.0
		for i, h := range pl.Heights {
			for _, n := range pl.Neighbors[i] {
				sum += math.Abs(h - pl.Heights[n])
			}
		}
		return sum
	}
	coast := func(pl *planet.Planet) float64 {
		n := 0
		for i, w := range pl.Water {
			for _, nb := range pl.Neighbors[i] {
				if w != pl.Water[nb] {
					n++
				}
			}
		}
		return float64(n)
	}
	cliffs := func(pl *planet.Planet) float64 { return float64(pl.CliffCount()) }
	fields := func(pl *planet.Planet) float64 { return -float64(len(pl.MetalClusters)) }
	usual := planetspec.Default()
	make1 := func(k planetspec.Knobs, seed uint64) *planet.Planet {
		s := usual
		s.Seed, s.Knobs = seed, k
		return New(designedConfig(1, s)).Bodies[0].Terrain
	}
	for name, c := range map[string]struct {
		set func(k *planetspec.Knobs, v float64)
		of  measure
	}{
		"rough":    {func(k *planetspec.Knobs, v float64) { k.Rough = v; k.Plateaus, k.Ravines = -1, -1 }, bumpy},
		"scale":    {func(k *planetspec.Knobs, v float64) { k.Scale = v }, coast},
		"plateaus": {func(k *planetspec.Knobs, v float64) { k.Plateaus = v; k.Ravines = -1 }, cliffs},
		"ravines":  {func(k *planetspec.Knobs, v float64) { k.Ravines = v; k.Plateaus = -1 }, cliffs},
		"clumps":   {func(k *planetspec.Knobs, v float64) { k.Clumps = v }, fields},
		"craters":  {func(k *planetspec.Knobs, v float64) { k.Craters = (v + 1) / 2 }, bumpy},
	} {
		var sum [3]float64
		for seed := uint64(1); seed <= 4; seed++ {
			for i, v := range []float64{-1, 0, 1} {
				var k planetspec.Knobs
				c.set(&k, v)
				sum[i] += c.of(make1(k, seed))
			}
		}
		if !(sum[0] < sum[1] && sum[1] < sum[2]) {
			t.Errorf("%s: %v at the low end, %v in the middle, %v at the high end", name, sum[0], sum[1], sum[2])
		}
	}
}
