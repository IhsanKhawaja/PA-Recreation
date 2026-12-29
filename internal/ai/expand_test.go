package ai

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// moonTerrain returns the moon's terrain for seed 1 (the scene's seed).
func moonTerrain(t *testing.T) protocol.TerrainData {
	t.Helper()
	cfg := sim.DefaultConfig()
	cfg.Moon = true
	cfg.Sun = true
	td, ok := sim.New(cfg).Terrain(sim.MoonID)
	if !ok {
		t.Fatal("no moon terrain")
	}
	return td
}

// transfers returns the CmdTransfer commands in cmds.
func transfers(cmds []protocol.Command) []protocol.Command {
	var out []protocol.Command
	for _, c := range cmds {
		if c.Kind == protocol.CmdTransfer {
			out = append(out, c)
		}
	}
	return out
}

// Moon expansion: with a launcher and an established economy, the launcher
// queues one lander (not before, and not while one is out); an idle lander
// is sent to a land cell next to a metal spot on the moon; a fabricator on
// the moon builds extractors there, on the moon's metal spots.
func TestAIExpandsToMoon(t *testing.T) {
	sc := newScene(t)
	moon := moonTerrain(t)
	p := New(2, sc.td)
	sc.add(2, 130, launcher, sc.at(60, 0), 0)
	if got := queued(p.Think(established(sc, 0))); slices.Contains(got, defs.OrbitalLander) {
		t.Fatalf("no other body known: queued %v", got)
	}
	p.AddTerrain(moon)
	p.AddTerrain(sc.td) // its own body: ignored
	if len(p.others) != 1 || p.others[0].td.Body != sim.MoonID {
		t.Fatalf("others = %d bodies, want the moon only", len(p.others))
	}
	if got := queued(p.Think(incomeSnap(sc, 20, orbitIncome/2))); slices.Contains(got, defs.OrbitalLander) {
		t.Fatalf("weak economy: queued %v", got)
	}
	if got := queued(p.Think(established(sc, 40))); !slices.Equal(got, []protocol.DefID{defs.OrbitalLander}) {
		t.Fatalf("established with a launcher: want a lander queued, got %v", got)
	}
	sc.unit(130).Queue = []protocol.DefID{defs.OrbitalLander}
	if got := queued(p.Think(established(sc, 60))); len(got) != 0 {
		t.Fatalf("lander in the queue: want nothing more, got %v", got)
	}
	// The lander is out: it gets sent to the moon.
	sc.unit(130).Queue = []protocol.DefID{defs.BotRaider}
	sc.addOrbital(2, 140, defs.OrbitalLander, sc.at(60, 0), 0)
	got := transfers(p.Think(established(sc, 80)))
	if len(got) != 1 || got[0].Body != sim.MoonID || !slices.Equal(got[0].Units, []protocol.EntityID{140}) {
		t.Fatalf("want lander 140 sent to the moon, got %+v", got)
	}
	cell := p.others[0].loc.Nearest(got[0].Pos.Norm())
	if moon.Water[cell] {
		t.Fatalf("landing site %v is water", got[0].Pos)
	}
	near := false
	for _, s := range moon.MetalSpots {
		if moon.Cells[s].AngleTo(moon.Cells[cell])*moon.Radius <= 20 {
			near = true
		}
	}
	if !near {
		t.Fatalf("landing site %v is not next to a metal spot", got[0].Pos)
	}
	// In transit (body 0): no second lander, though the launcher is free.
	sc.unit(140).Body = 0
	sc.unit(130).Queue = nil
	if got := queued(p.Think(established(sc, 100))); slices.Contains(got, defs.OrbitalLander) {
		t.Fatalf("lander in transit: queued %v", got)
	}
	// Landed as a fabricator on the moon: it builds an extractor there.
	sc.remove(140)
	sc.units = append(sc.units, protocol.UnitState{ID: 140, Def: defs.BotFabricator, Owner: 2, Layer: protocol.LayerLand,
		Body: sim.MoonID, Pos: got[0].Pos.Norm().Scale(moon.Radius), Health: 200, MaxHealth: 200, Built: 1})
	cmds := p.Think(established(sc, 120))
	var b []protocol.Command
	for _, c := range builds(cmds) {
		if c.Body != sc.td.Body {
			b = append(b, c)
		}
	}
	if len(b) != 1 || b[0].Body != sim.MoonID || b[0].Def != defs.MetalExtractor || !slices.Equal(b[0].Units, []protocol.EntityID{140}) {
		t.Fatalf("want fabricator 140 to build an extractor on the moon, got %+v", b)
	}
	if _, onSpot := slices.BinarySearch(moon.MetalSpots, p.others[0].loc.Nearest(b[0].Pos)); !onSpot {
		t.Fatalf("moon extractor at %v is not on a metal spot", b[0].Pos)
	}
	if got := queued(cmds); slices.Contains(got, defs.OrbitalLander) {
		t.Fatalf("fabricator on the moon: queued another lander %v", got)
	}
}

// With more bodies (MP-1) the AI settles them one after the other: the next
// lander goes to the next body once a builder is on the one before, and a body
// that ate maxLanders landers is given up.
func TestAIExpandsToEveryBody(t *testing.T) {
	sc := newScene(t)
	cfg := sim.DefaultConfig()
	cfg.Bodies = sim.UsualBodies
	w := sim.New(cfg)
	p := New(2, sc.td)
	for _, b := range w.Bodies {
		td, _ := w.Terrain(b.ID)
		p.AddTerrain(td)
	}
	sc.add(2, 130, launcher, sc.at(60, 0), 0)
	sc.unit(130).Queue = []protocol.DefID{defs.BotRaider}
	tick, lander := uint64(0), protocol.EntityID(140)
	send := func() protocol.BodyID {
		t.Helper()
		lander++
		sc.addOrbital(2, lander, defs.OrbitalLander, sc.at(60, 0), 0)
		tick += ThinkEvery
		got := transfers(p.Think(established(sc, tick)))
		sc.remove(lander)
		if len(got) != 1 {
			t.Fatalf("want lander %d sent somewhere, got %+v", lander, got)
		}
		return got[0].Body
	}
	for id := protocol.BodyID(2); int(id) <= sim.UsualBodies; id++ {
		if got := send(); got != id {
			t.Fatalf("lander sent to body %d, want %d", got, id)
		}
		if id == 3 { // it never arrives, nor do the next ones
			for range maxLanders - 1 {
				if got := send(); got != id {
					t.Fatalf("lander lost: the next one went to body %d, want %d again", got, id)
				}
			}
			continue
		}
		sc.units = append(sc.units, protocol.UnitState{ID: 200 + protocol.EntityID(id), Def: defs.BotFabricator, Owner: 2, Layer: protocol.LayerLand,
			Body: id, Pos: w.Body(id).Terrain.Cells[w.Body(id).Terrain.MetalSpots[0]].Scale(w.Body(id).Radius), Health: 200, MaxHealth: 200, Built: 1})
	}
	tick += ThinkEvery
	p.Think(established(sc, tick))
	if p.wantLander() {
		t.Error("builders on all bodies but the one given up: want no more landers")
	}
}

// The turret that killed the AI's builder is only remembered once the builder
// is gone: the next lander still keeps away from it, and a body with no spot
// left away from the enemy is passed over for the next one.
func TestAILandsAwayFromTurrets(t *testing.T) {
	sc := newScene(t)
	cfg := sim.DefaultConfig()
	cfg.Bodies = 3
	w := sim.New(cfg)
	p := New(2, sc.td)
	for _, b := range w.Bodies {
		td, _ := w.Terrain(b.ID)
		p.AddTerrain(td)
	}
	sc.add(2, 130, launcher, sc.at(60, 0), 0)
	sc.unit(130).Queue = []protocol.DefID{defs.BotRaider}
	sc.addOrbital(2, 140, defs.OrbitalLander, sc.at(60, 0), 0)
	moon := w.Body(sim.MoonID)
	var ghosts []protocol.GhostState
	turret := func(pos mathx.Vec3) {
		ghosts = append(ghosts, protocol.GhostState{ID: protocol.EntityID(500 + len(ghosts)), Def: defs.DefenseTurret, Owner: 1,
			Body: sim.MoonID, Pos: pos.Norm().Scale(moon.Radius), Built: 1})
	}
	tick := uint64(0)
	send := func() protocol.Command {
		t.Helper()
		tick += ThinkEvery
		s := established(sc, tick)
		s.Ghosts = ghosts
		got := transfers(p.Think(s))
		if len(got) != 1 {
			t.Fatalf("want the lander sent, got %+v", got)
		}
		return got[0]
	}
	for sites := 0; ; sites++ {
		c := send()
		if c.Body != sim.MoonID {
			if sites < 2 {
				t.Fatalf("only %d landing sites on the moon", sites)
			}
			if c.Body != 3 {
				t.Fatalf("no site left on the moon: lander sent to body %d, want 3", c.Body)
			}
			return
		}
		for _, g := range ghosts {
			if d := g.Pos.Norm().AngleTo(c.Pos.Norm()) * moon.Radius; d < outpostGuard-20 {
				t.Fatalf("landing site %.0f from a remembered turret", d)
			}
		}
		turret(c.Pos)
		p.others[0].sent = nil // this test is not about giving up
	}
}

// The Driver hands every body's terrain to its AIs when the sim can provide
// it (sim.World can), so the AI knows the moon without a new constructor.
func TestDriverReadsAllBodies(t *testing.T) {
	cfg := sim.DefaultConfig()
	cfg.Moon = true
	cfg.Sun = true
	w := sim.New(cfg)
	td, _ := w.Terrain(1)
	p := New(2, td)
	d := NewDriver(w, p)
	d.Step(nil)
	if len(p.others) != 1 || p.others[0].td.Body != sim.MoonID {
		t.Fatalf("others = %d bodies, want the moon", len(p.others))
	}
}

// AI vs AI with the moon (seed 3, where both reach orbit): an AI sends a
// lander and finishes an extractor on the moon.
func TestAIMoonExpansionEndToEnd(t *testing.T) {
	const limit = 30000
	cfg := sim.DefaultConfig()
	cfg.Seed = 3
	cfg.Moon = true
	cfg.Sun = true
	w := sim.New(cfg)
	td, _ := w.Terrain(1)
	d := NewDriver(w, New(1, td), New(2, td))
	transit := false
	for tick := 0; tick < limit; tick++ {
		d.Step(nil)
		if tick%20 != 0 {
			continue
		}
		if over, _, _ := w.GameOver(); over {
			break
		}
		for _, u := range w.Units {
			if u.Body == 0 {
				transit = true
			}
			if u.Body == sim.MoonID && u.Def.ID == defs.MetalExtractor && u.Built >= 1 {
				t.Logf("tick %d: p%d finished an extractor on the moon", w.Tick(), u.Owner)
				return
			}
		}
	}
	t.Fatalf("tick %d: no moon extractor finished (lander in transit seen: %v)", w.Tick(), transit)
}
