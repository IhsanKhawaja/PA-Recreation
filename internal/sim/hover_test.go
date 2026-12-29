package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/nav"
)

// shore finds a land cell and a water cell that are neighbors, and an open spot
// at sea reachable from there by hovering.
func shore(t *testing.T, b *Body) (land, sea mathx.Vec3) {
	t.Helper()
	for i, c := range b.Terrain.Cells {
		if !b.Nav.Passable(protocol.LayerLand, int32(i)) {
			continue
		}
		for _, n := range b.Terrain.Neighbors[i] {
			if !b.Terrain.Water[n] {
				continue
			}
			for _, far := range b.Terrain.Neighbors[n] {
				if b.Terrain.Water[far] && far != int32(i) {
					return c.Scale(b.Radius), b.Terrain.Cells[far].Scale(b.Radius)
				}
			}
		}
	}
	t.Skip("no shore")
	return
}

func TestHoverCrossesWater(t *testing.T) {
	w := New(DefaultConfig())
	clearUnits(w)
	b := w.Body(1)
	land, sea := shore(t, b)
	u := spawn(t, w, defs.VehicleHover, 1, land)
	tank := spawn(t, w, defs.VehicleTank, 1, land)
	if u.Layer != protocol.LayerLand {
		t.Fatalf("on land it is %v", u.Layer)
	}
	give(w, u, protocol.Command{Kind: protocol.CmdMove, Body: 1, Pos: sea})
	give(w, tank, protocol.Command{Kind: protocol.CmdMove, Body: 1, Pos: sea})
	for range 1200 {
		w.Step(nil)
		if len(u.Orders) == 0 {
			break
		}
		if low := u.Pos.Len() - b.Terrain.SeaLevel; low < -1e-6 && b.Terrain.Water[u.Cell] {
			t.Fatalf("%v under the water", -low)
		}
	}
	if u.Layer != protocol.LayerNaval || !b.Terrain.Water[u.Cell] {
		t.Errorf("the hover tank ended on %v, water %v", u.Layer, b.Terrain.Water[u.Cell])
	}
	if b.Terrain.Water[tank.Cell] {
		t.Error("the tank drove into the sea")
	}
	give(w, u, protocol.Command{Kind: protocol.CmdMove, Body: 1, Pos: land})
	for range 1200 {
		w.Step(nil)
	}
	if u.Layer != protocol.LayerLand || b.Terrain.Water[u.Cell] {
		t.Errorf("back on land it is %v, water %v", u.Layer, b.Terrain.Water[u.Cell])
	}
}

// Nothing that only drives gets anywhere by way of the hover graph, and cliffs
// stop hovering units as well.
func TestHoverGraph(t *testing.T) {
	w := New(DefaultConfig())
	clearUnits(w)
	b := w.Body(1)
	for i := range b.Terrain.Cells {
		c := int32(i)
		land, sea := b.Nav.Passable(protocol.LayerLand, c), b.Terrain.Water[c]
		if got := b.Nav.Passable(nav.Hover, c); got != (land || sea) {
			t.Fatalf("cell %d: hover %v, land %v, water %v", c, got, land, sea)
		}
	}
}

// A Warden makes its own interceptor, out of its owner's metal, and shoots down
// one missile with it.
func TestWardenArms(t *testing.T) {
	w, base, _ := transportWorld(t)
	u := spawn(t, w, defs.VehicleWard, 1, base)
	w.Step(nil)
	before := w.Player(1).Metal.Stored
	for range int(100 * TickRate) {
		w.Player(1).Metal.Stored = max(w.Player(1).Metal.Stored, 500)
		w.Step(nil)
	}
	if u.Ammo != 1 {
		t.Fatalf("%d missiles after 100 seconds, progress %v (metal was %v)", u.Ammo, u.build.progress, before)
	}
	for range 40 {
		w.Step(nil)
	}
	if u.Ammo != 1 || u.build.progress != 0 {
		t.Errorf("%d missiles, progress %v: it holds one", u.Ammo, u.build.progress)
	}
	silo := spawn(t, w, defs.NukeLauncher, 2, at(w, base, 0, 900))
	silo.Ammo, silo.Loaded = 1, defs.NukeMissile
	give(w, silo, protocol.Command{Kind: protocol.CmdSpecial, Body: u.Body, Pos: u.Pos})
	for range 60 * TickRate {
		w.Step(nil)
	}
	if u.Ammo != 0 || w.Unit(u.ID) == nil {
		t.Errorf("it holds %d missiles, alive %v", u.Ammo, w.Unit(u.ID) != nil)
	}
}
