package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// highSeas is a world and the middle of its widest water.
func highSeas(t *testing.T) (*World, mathx.Vec3) {
	t.Helper()
	w := New(DefaultConfig())
	clearUnits(w)
	b := w.Body(1)
	far := make([]int, len(b.Terrain.Cells))
	var queue []int32
	for i, wet := range b.Terrain.Water {
		if !wet {
			far[i] = 1
			queue = append(queue, int32(i))
		}
	}
	last := int32(0)
	for len(queue) > 0 {
		last, queue = queue[0], queue[1:]
		for _, n := range b.Terrain.Neighbors[last] {
			if far[n] == 0 {
				far[n] = far[last] + 1
				queue = append(queue, n)
			}
		}
	}
	return w, b.Terrain.Cells[last]
}

func TestSubmarineHides(t *testing.T) {
	w, sea := highSeas(t)
	sub := spawn(t, w, defs.NavalSub, 1, sea)
	plane := spawn(t, w, defs.AirScout, 2, at(w, sea, 20, 0))
	step := func(n int) {
		for range n {
			w.Step(nil)
		}
	}
	sub.fire = protocol.HoldFire
	step(20)
	if w.unitVisibleTo(2, sub) || w.spotted(plane, sub) {
		t.Fatal("a plane above it sees the submarine")
	}
	ship := spawn(t, w, defs.NavalDestroyer, 2, at(w, sea, 0, 60))
	step(20)
	if !w.unitVisibleTo(2, sub) {
		t.Fatal("a ship next to it doesn't find it")
	}
	step(200)
	if sub.Health != sub.Def.MaxHealth {
		t.Errorf("the destroyer's shells hit it: %v", sub.Health)
	}
	hunter := spawn(t, w, defs.NavalFrigate, 2, at(w, sea, 0, -60))
	step(50) // one torpedo on its way, or two
	if sub.Health >= sub.Def.MaxHealth {
		t.Error("the Sentinel's torpedoes don't hit it")
	}
	before := ship.Health + hunter.Health
	sub.fire, sub.Health = protocol.FireAtWill, sub.Def.MaxHealth
	step(200)
	if ship.Health+hunter.Health >= before {
		t.Error("its torpedoes hurt nobody")
	}
}

func TestTorpedoRunsAground(t *testing.T) {
	w := New(DefaultConfig())
	clearUnits(w)
	b := w.Body(1)
	_, sea := shore(t, b)
	land, _ := shore(t, b)
	sub := spawn(t, w, defs.NavalSub, 1, sea)
	w.Step(nil)
	dir := land.Sub(sea).Norm()
	wp := &sub.Def.Weapon
	w.shoot(sub, wp, nil, sea.Add(dir.Scale(140)))
	p := w.Projectiles[len(w.Projectiles)-1].ID
	for range int(150 / wp.ProjectileSpeed * TickRate) {
		w.Step(nil)
		for i := range w.Projectiles {
			if q := &w.Projectiles[i]; q.ID == p && !b.Terrain.WaterAt(q.Pos.Norm()) {
				t.Fatal("a torpedo ran over land")
			}
		}
	}
}

// Nukes reach submarines, other splash doesn't.
func TestDeepSplash(t *testing.T) {
	w, sea := highSeas(t)
	sub := spawn(t, w, defs.NavalNukeSub, 1, sea)
	w.buildCombatGrid()
	wp := defs.Get(defs.VehicleTitan).Weapon
	w.splash(&wp, 1, hitCenter(sub), nil, 2, 2, 0)
	if sub.Health != sub.Def.MaxHealth {
		t.Error("a shell on the surface hurt it")
	}
	nuke := defs.Get(defs.NukeLauncher).Special
	w.splash(&nuke, 1, hitCenter(sub), nil, 0, 2, 0)
	if sub.Health >= sub.Def.MaxHealth {
		t.Error("a nuke right above did nothing")
	}
}
