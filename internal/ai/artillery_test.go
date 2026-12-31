package ai

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// gunsOf are the places of player 2's guns, those being built too, in the order they were begun.
func gunsOf(w *sim.World) (out []mathx.Vec3) {
	for _, u := range w.Units {
		if u.Owner == 2 && u.Def.ID == defs.Artillery {
			out = append(out, u.Pos)
		}
	}
	return out
}

// The guns of an artillery player come closer and closer, each covered by one before it,
// with a radar that finds them targets, and reach the enemy. Now and then the rest of the army
// gets him before the third gun stands, so it plays on three maps.
func TestGunsCreep(t *testing.T) {
	t.Parallel()
	crept := 0
	for _, seed := range []uint64{3, 5, 8} {
		if gunsCreep(t, seed) {
			crept++
		}
	}
	if crept < 2 {
		t.Errorf("three guns or more on %d of 3 maps", crept)
	}
}

// gunsCreep plays one match of TestGunsCreep and reports whether there were three guns.
func gunsCreep(t *testing.T, seed uint64) bool {
	w, d, _ := againstOn(seed, Artillery, 0, Absurd)
	var line []mathx.Vec3
	first := uint64(0)
	reach := defs.Get(defs.Artillery).Weapon.Range
	c := w.Unit(w.Players[0].Commander).Pos
	for w.Tick() < 14*1200 && w.Players[0].Alive {
		d.Step(nil)
		if w.Tick()%20 != 0 {
			continue
		}
		if g := gunsOf(w); len(g) > len(line) {
			if first == 0 {
				first = w.Tick()
			}
			at := g[len(g)-1]
			covered := len(line) == 0
			for _, o := range line {
				covered = covered || o.Sub(at).Len() <= reach
			}
			if !covered {
				t.Errorf("a gun %.0f from the enemy that no other covers", at.Sub(c).Len())
			}
			line = g
		}
	}
	if len(line) == 0 || first > 6*1200 {
		t.Fatalf("%d guns, the first at %.1f min", len(line), float64(first)/1200)
	}
	from, to := line[0].Sub(c).Len(), line[0].Sub(c).Len()
	for _, g := range line {
		to = min(to, g.Sub(c).Len())
	}
	t.Logf("%d guns from minute %.1f on, from %.0f to %.0f from the enemy", len(line), float64(first)/1200, from, to)
	if w.Players[0].Alive && (to > from-150 || to > 400) {
		t.Errorf("the guns got from %.0f to %.0f from the enemy", from, to)
	}
	return len(line) >= 3
}

// Before the first attack time no gun is close enough to be one, and an easy player never has
// many while the match is young.
func TestGunsWaitForTheirTime(t *testing.T) {
	t.Parallel()
	w, d, _ := against(Artillery, 9*1200, Absurd)
	c := w.Unit(w.Players[0].Commander).Pos
	for w.Tick() < 9*1200-20 {
		d.Step(nil)
	}
	for _, g := range gunsOf(w) {
		if r := g.Sub(c).Len(); r <= creepQuiet {
			t.Errorf("a gun %.0f from the enemy before the first attack", r)
		}
	}
	w, d, _ = against(Artillery, 0, Easy)
	for w.Tick() < 12*1200 && w.Players[0].Alive {
		d.Step(nil)
		if n := len(gunsOf(w)); n > easyGuns {
			t.Fatalf("an easy one has %d guns at minute %.1f", n, float64(w.Tick())/1200)
		}
	}
}

// Its army is mostly artillery with something in front of it.
func TestGunnersArmy(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td).Playing([]uint8{0, uint8(Artillery)}, nil)
	can := func(f protocol.DefID) (out []protocol.DefID) {
		for _, id := range defs.Get(f).Builds {
			if d := defs.Get(id); d.Weapon.Range > 0 && d.Kind == protocol.DefUnit && canHit(id, protocol.LayerLand) {
				out = append(out, id)
			}
		}
		return out
	}
	for f, long := range map[protocol.DefID]float64{defs.BotFactory: 130, defs.AdvBotFactory: 190, defs.AdvVehicleFactory: 250} {
		all, far := 0.0, 0.0
		for p.produced = 12; p.produced < 72; p.produced++ {
			d := defs.Get(p.pick(f, can(f)))
			all += d.Cost.Metal
			if d.Weapon.Range >= long {
				far += d.Cost.Metal
			}
		}
		if far < 0.6*all {
			t.Errorf("%s: only %.0f of %.0f metal shoots far", f, far, all)
		}
	}
	if id := p.pick(defs.AirFactory, can(defs.AirFactory)); id != "" {
		t.Errorf("it makes %s", id)
	}
}
