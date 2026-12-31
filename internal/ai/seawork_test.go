package ai

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// inlandScene is harborScene with the enemy where no gun reaches him from the harbor's
// sea, not even a Dreadnought's, and with n Sentinels in the harbor.
func inlandScene(t *testing.T, n int) (*scene, *Player, mathx.Vec3, func(d float64) mathx.Vec3) {
	sc, p, at := harborScene(t)
	sea := p.sea[p.loc.Nearest(at.Norm())]
	pos := func(c int) mathx.Vec3 { return sc.td.Cells[c].Scale(sc.td.Radius) }
	// from is the land about d from that sea.
	from := func(d float64) mathx.Vec3 {
		best, off := mathx.Vec3{}, 1e9
		for c := range sc.td.Cells {
			if sc.td.Water[c] {
				continue
			}
			if o := dist(pos(c), pos(int(p.shore(sea)[c]))) - d; o >= 0 && o < off {
				best, off = pos(c), o
			}
		}
		if best == (mathx.Vec3{}) {
			t.Fatalf("no land %.0f from the sea", d)
		}
		return best
	}
	far := from(defs.Get(defs.NavalBattleship).Weapon.Range + 1)
	sc.unit(1).Pos = far
	p = New(2, sc.td)
	p.starts = nil
	for i := range n {
		sc.add(2, protocol.EntityID(20+i), defs.NavalFrigate, at, 0)
	}
	p.Think(sc.rich(0, 200))
	return sc, p, at, from
}

// A naval factory makes ships only while there is something for them to shoot: an enemy
// inland once got a fleet of 60,000 metal that lay off the coast to the end, and no army.
func TestAIBuildsNoShipsForNothing(t *testing.T) {
	made := func(p *Player, sc *scene, def protocol.DefID, at mathx.Vec3) protocol.DefID {
		return p.pickShip(&protocol.UnitState{Def: def, Pos: at})
	}
	sc, p, at, from := inlandScene(t, seaWatch-1)
	if got := made(p, sc, defs.NavalFactory, at); got == "" {
		t.Errorf("only %d ships and it makes none: there have to be a few to keep watch", seaWatch-1)
	}
	sc, p, at, from = inlandScene(t, seaWatch)
	if got := made(p, sc, defs.NavalFactory, at); got != "" {
		t.Errorf("nothing within reach of the sea, and it makes a %s", got)
	}
	if got := made(p, sc, defs.AdvNavalFactory, at); got != defs.NavalHover {
		t.Errorf("the advanced factory makes %q, want a Corsair, which goes ashore", got)
	}

	sc.add(1, 50, defs.MetalExtractor, from(300), 0) // for a Dreadnought only
	p.Think(sc.rich(20, 200))
	if got := made(p, sc, defs.NavalFactory, at); got != "" {
		t.Errorf("a building 300 from the sea, and it makes a %s", got)
	}
	if got := made(p, sc, defs.AdvNavalFactory, at); got != defs.NavalBattleship {
		t.Errorf("a building 300 from the sea, and the advanced factory makes %q, want a Dreadnought", got)
	}

	sc.add(1, 51, defs.MetalExtractor, from(50), 0)
	p.Think(sc.rich(40, 200))
	if got := made(p, sc, defs.NavalFactory, at); got == "" {
		t.Error("a building on the coast, and it makes no ships")
	}
}

// Against an enemy fleet it makes ships whatever there is on land.
func TestAIBuildsShipsAgainstShips(t *testing.T) {
	sc, p, at, _ := inlandScene(t, seaWatch)
	for i := range seaWatch {
		sc.add(1, protocol.EntityID(50+i), defs.NavalDestroyer, at, 0)
	}
	p.Think(sc.rich(20, 200))
	if got := p.pickShip(&protocol.UnitState{Def: defs.NavalFactory, Pos: at}); got == "" {
		t.Error("three Cutlasses in the harbor, and it makes no ships")
	}
}
