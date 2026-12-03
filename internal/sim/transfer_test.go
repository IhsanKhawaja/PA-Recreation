package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func transfer(w *World, u *Unit, body protocol.BodyID, pos mathx.Vec3) {
	w.Step([]protocol.Command{{Player: u.Owner, Kind: protocol.CmdTransfer, Units: []protocol.EntityID{u.ID}, Body: body, Pos: pos}})
}

// moonSite returns a land cell direction on the moon; with metal it is a
// land metal spot.
func moonSite(t *testing.T, w *World, metal bool) mathx.Vec3 {
	t.Helper()
	m := w.Body(MoonID).Terrain
	if metal {
		for _, c := range m.MetalSpots {
			if !m.Water[c] {
				return m.Cells[c]
			}
		}
		t.Fatal("setup: no land metal spot on the moon")
	}
	for c := range m.Cells {
		if !m.Water[c] {
			return m.Cells[c]
		}
	}
	t.Fatal("setup: no land on the moon")
	return mathx.Vec3{}
}

// transferWorld is a moon world with no starting units except the commanders.
func transferWorld(t *testing.T) *World {
	t.Helper()
	w := New(moonConfig(1))
	allLand(w)
	return w
}

func TestLanderDefTransfers(t *testing.T) {
	d := defs.Get(defs.OrbitalLander)
	if d == nil || !d.CanTransfer || d.TransferSpeed <= 0 || d.LandsAs != defs.BotFabricator || d.Layer != protocol.LayerOrbital {
		t.Fatalf("lander def %+v", d)
	}
	if !defs.Info(d).CanTransfer {
		t.Fatal("DefInfo does not carry CanTransfer")
	}
	l := defs.Get(defs.OrbitalLauncher)
	found := false
	for _, b := range l.Builds {
		found = found || b == defs.OrbitalLander
	}
	if !found {
		t.Fatal("the orbital launcher does not build the lander")
	}
}

// CmdTransfer is only accepted from transfer units, to an existing other
// body, at a site the lander can land on.
func TestTransferRejected(t *testing.T) {
	w := transferWorld(t)
	start := mathx.V3(0.3, 0.8, 0.5).Norm()
	site := moonSite(t, w, false)
	fighter := spawn(t, w, defs.OrbitalFighter, 1, start)
	cmdr := commander(w, 0)
	lander := spawn(t, w, defs.OrbitalLander, 1, start)
	enemy := spawn(t, w, defs.OrbitalLander, 2, start)
	w.Step([]protocol.Command{
		{Player: 1, Kind: protocol.CmdTransfer, Units: []protocol.EntityID{fighter.ID, cmdr.ID, enemy.ID}, Body: MoonID, Pos: site},
		{Player: 1, Kind: protocol.CmdTransfer, Units: []protocol.EntityID{lander.ID}, Body: 1, Pos: start}, // own body
		{Player: 1, Kind: protocol.CmdTransfer, Units: []protocol.EntityID{lander.ID}, Body: 7, Pos: site},  // no such body
		{Player: 1, Kind: protocol.CmdTransfer, Units: []protocol.EntityID{lander.ID}, Body: MoonID},        // zero Pos
	})
	for _, u := range []*Unit{fighter, cmdr, lander, enemy} {
		if u.InTransit() || u.Body != 1 {
			t.Fatalf("%s %d accepted an invalid transfer (body %d)", u.Def.ID, u.ID, u.Body)
		}
	}
	// A water landing site is rejected for a lander that becomes a land unit.
	m := w.Body(MoonID).Terrain
	water := mathx.Vec3{}
	for c := range m.Cells {
		if m.Water[c] {
			water = m.Cells[c]
			break
		}
	}
	if water == (mathx.Vec3{}) {
		t.Fatal("setup: no water on the moon")
	}
	transfer(w, lander, MoonID, water)
	if lander.InTransit() {
		t.Fatal("lander accepted a water landing site")
	}
	// Positive control: the same lander takes a valid order.
	transfer(w, lander, MoonID, site)
	if !lander.InTransit() || lander.Body != 0 {
		t.Fatal("lander rejected a valid transfer")
	}
}

func TestTransferRejectedWithoutMoon(t *testing.T) {
	w := New(DefaultConfig())
	lander := spawn(t, w, defs.OrbitalLander, 1, mathx.V3(0, 1, 0))
	transfer(w, lander, MoonID, mathx.V3(0, 1, 0))
	if lander.InTransit() || lander.Body != 1 {
		t.Fatal("transfer to a missing body was accepted")
	}
}

// The lander flies from the far side of the home planet to the moving moon,
// never passing inside any orbit sphere, and arrives in the expected window.
// On arrival the same entity is a bot fabricator on the moon's surface at the
// ordered spot.
func TestLanderFliesToMovingMoon(t *testing.T) {
	w := transferWorld(t)
	moon := w.Body(MoonID)
	start := moon.Pos.Scale(-1).Norm() // the home planet is in the way
	lander := spawn(t, w, defs.OrbitalLander, 1, start)
	site := moonSite(t, w, false)
	id := lander.ID
	speed := lander.Def.TransferSpeed
	// Straight-line distance, plus half the home orbit's circumference to get
	// around the planet.
	home := w.Body(1)
	est := (moon.Pos.Len() + math.Pi*OrbitRadius(home)) / speed * TickRate
	moonStart := moon.Pos
	transfer(w, lander, MoonID, site)
	if !lander.InTransit() {
		t.Fatal("transfer rejected")
	}
	ticks := 1
	for ; lander.InTransit() && ticks < 3*int(est); ticks++ {
		if lander.Body != 0 {
			t.Fatalf("tick %d: in transit but on body %d", ticks, lander.Body)
		}
		for _, b := range w.Bodies {
			if d := lander.Pos.Sub(b.Pos).Len(); d < OrbitRadius(b)*(1-1e-9) {
				t.Fatalf("tick %d: %.1f from body %d, inside its orbit %.1f", ticks, d, b.ID, OrbitRadius(b))
			}
		}
		w.Step(nil)
	}
	if lander.InTransit() {
		t.Fatalf("still in transit after %d ticks (estimate %.0f)", ticks, est)
	}
	if lo, hi := 0.5*est, 1.3*est; float64(ticks) < lo || float64(ticks) > hi {
		t.Fatalf("arrived after %d ticks, want %.0f..%.0f", ticks, lo, hi)
	}
	t.Logf("arrived after %d ticks, estimate %.0f, moon moved %.0f", ticks, est, moon.Pos.Sub(moonStart).Len())
	if moved := moon.Pos.Sub(moonStart).Len(); moved < 100 {
		t.Fatalf("setup: the moon only moved %.0f during the flight", moved)
	}
	u := w.Unit(id)
	if u == nil || u != lander {
		t.Fatal("the lander entity is gone after landing")
	}
	if u.Body != MoonID || u.Def.ID != defs.BotFabricator || u.Layer != protocol.LayerLand {
		t.Fatalf("after landing: body %d def %s layer %v", u.Body, u.Def.ID, u.Layer)
	}
	if a := u.Pos.Norm().AngleTo(site) * moon.Radius; a > 1e-6 {
		t.Fatalf("landed %.3f from the ordered spot", a)
	}
	if want := moon.Terrain.HeightAtFrom(site, u.Cell); math.Abs(u.Pos.Len()-want) > 1e-9 {
		t.Fatalf("radius %v, want ground %v", u.Pos.Len(), want)
	}
	if u.Cell != moon.Terrain.CellAt(site) || u.Health != u.Def.MaxHealth {
		t.Fatalf("cell %d health %v", u.Cell, u.Health)
	}
}

// A transfer unit without LandsAs stays in the destination body's orbit.
func TestTransferWithoutLandingEntersOrbit(t *testing.T) {
	w := transferWorld(t)
	d := *defs.Get(defs.OrbitalLander)
	d.ID, d.LandsAs = "test_orbital_ferry", ""
	u := w.SpawnUnit(&d, 1, 1, mathx.V3(0, 1, 0))
	site := moonSite(t, w, false)
	transfer(w, u, MoonID, site)
	stepUntil(w, 60*TickRate, func() bool { return !u.InTransit() })
	if u.InTransit() || u.Body != MoonID || u.Layer != protocol.LayerOrbital {
		t.Fatalf("body %d layer %v in transit %v", u.Body, u.Layer, u.InTransit())
	}
	checkOrbit(t, w, u)
	if a := u.Pos.Norm().AngleTo(site); a > 1e-9 {
		t.Fatalf("arrived %.3g rad from the ordered spot", a)
	}
}

// A unit in transit can't be shot, attacked or ordered around.
func TestInTransitNotTargetable(t *testing.T) {
	w := transferWorld(t)
	start := mathx.V3(0.3, 0.8, 0.5).Norm()
	lander := spawn(t, w, defs.OrbitalLander, 1, start)
	hunter := spawn(t, w, defs.OrbitalFighter, 2, start)
	if !validTarget(hunter, lander) {
		t.Fatal("setup: the lander is not a valid target before launch")
	}
	transfer(w, lander, MoonID, moonSite(t, w, false))
	if !lander.InTransit() {
		t.Fatal("transfer rejected")
	}
	attack(w, hunter, lander, false)
	if len(hunter.Orders) != 0 {
		t.Fatal("attack order on a unit in transit was accepted")
	}
	move(w, lander, start, false) // ignored in transit
	hp := lander.Health
	for range 3 * TickRate {
		if validTarget(hunter, lander) || hunter.combat.target == lander.ID {
			t.Fatal("unit in transit was targeted")
		}
		w.Step(nil)
	}
	if lander.Health != hp || len(lander.Orders) != 0 {
		t.Fatalf("health %v (was %v), orders %d", lander.Health, hp, len(lander.Orders))
	}
}

// Expanding to the moon end to end, through commands only: the commander
// builds a launcher, it builds a lander, the lander transfers to a moon metal
// spot and lands as a fabricator, which builds an extractor there.
func TestExpandToMoon(t *testing.T) {
	w := transferWorld(t)
	c := commander(w, 0)
	build(w, c, defs.OrbitalLauncher, nearDir(w, c.Pos.Norm(), 40), false)
	if !stepUntil(w, 120*TickRate, func() bool {
		l := structuresOf(w, defs.OrbitalLauncher)
		return len(l) == 1 && l[0].Built >= 1
	}) {
		t.Fatal("launcher not built in 120 s")
	}
	queue(w, structuresOf(w, defs.OrbitalLauncher)[0], defs.OrbitalLander, 1, false)
	var lander *Unit
	if !stepUntil(w, 120*TickRate, func() bool {
		l := structuresOf(w, defs.OrbitalLander)
		if len(l) == 1 {
			lander = l[0]
		}
		return lander != nil
	}) {
		t.Fatal("lander not built in 120 s")
	}
	spot := moonSite(t, w, true)
	transfer(w, lander, MoonID, spot)
	if !stepUntil(w, 120*TickRate, func() bool { return lander.Body == MoonID }) {
		t.Fatal("lander did not reach the moon in 120 s")
	}
	t.Logf("lander on the moon at tick %d", w.Tick())
	income := w.Players[0].Metal.Income
	build(w, lander, defs.MetalExtractor, spot, false)
	if len(lander.Orders) == 0 {
		t.Fatal("fabricator on the moon rejected the extractor order")
	}
	if !stepUntil(w, 60*TickRate, func() bool {
		for _, e := range structuresOf(w, defs.MetalExtractor) {
			if e.Body == MoonID && e.Built >= 1 {
				return true
			}
		}
		return false
	}) {
		t.Fatal("no finished extractor on the moon after 60 s")
	}
	w.Step(nil)
	if got := w.Players[0].Metal.Income; got <= income {
		t.Fatalf("metal income %v, was %v before the moon extractor", got, income)
	}
}

// Two identical runs with a transfer stay identical tick by tick, and the
// transit state is part of Hash.
func TestTransferDeterminism(t *testing.T) {
	run := func() []uint64 {
		w := transferWorld(t)
		lander := spawn(t, w, defs.OrbitalLander, 1, mathx.V3(0.3, 0.8, 0.5).Norm())
		transfer(w, lander, MoonID, moonSite(t, w, true))
		var out []uint64
		for range 40 * TickRate {
			w.Step(nil)
			out = append(out, w.Hash())
		}
		if lander.InTransit() || lander.Body != MoonID {
			t.Fatal("setup: the lander did not land within the run")
		}
		return out
	}
	a, b := run(), run()
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("runs diverged at tick %d", i+1)
		}
	}
	w := transferWorld(t)
	lander := spawn(t, w, defs.OrbitalLander, 1, mathx.V3(0, 1, 0))
	transfer(w, lander, MoonID, moonSite(t, w, false))
	h := w.Hash()
	lander.transit.dest = lander.transit.dest.Scale(-1)
	if w.Hash() == h {
		t.Fatal("Hash ignores the transit destination")
	}
}
