package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Everybody moving side by side ends up exactly where they do one after the other: tanks around
// a rocket that lets go, which falls where it finds room among them, and bombers after tanks that
// drive on.
func TestSideBySide(t *testing.T) {
	stage := func(from float64, oneByOne bool) *World {
		w, pad, _, _, _ := launched(t, defs.OrbitalProbe)
		w.oneByOne = oneByOne
		away(w, pad.Pos)
		east := mathx.V3(0, 1, 0).Cross(pad.Pos).Norm()
		north := pad.Pos.Norm().Cross(east)
		at := func(x, y float64) mathx.Vec3 { return pad.Pos.Add(east.Scale(x)).Add(north.Scale(y)) }
		var mine, foes, bombers []protocol.EntityID
		for i := range 12 {
			bombers = append(bombers, spawn(t, w, defs.AirBomber, 1, at(from, float64(i*8-50))).ID)
		}
		for i := range 300 {
			if x, y := float64(i%20)*16-150, float64(i/20)*20-150; math.Hypot(x, y) > 30 {
				mine = append(mine, spawn(t, w, defs.VehicleTank, 1, at(x, y)).ID)
			}
		}
		for i := range 30 {
			foes = append(foes, spawn(t, w, defs.VehicleTank, 2, at(float64(i%6)*14+190, float64(i/6)*14)).ID)
		}
		w.Step([]protocol.Command{
			{Player: 1, Kind: protocol.CmdMove, Units: mine, Body: 1, Pos: at(55, 0)},
			{Player: 2, Kind: protocol.CmdMove, Units: foes, Body: 1, Pos: at(-100, -200)},
			{Player: 1, Kind: protocol.CmdAttack, Units: bombers, Body: 1, Target: foes[7]},
		})
		return w
	}
	fell, passes := 0, 0
	for _, from := range []float64{-200, 60} { // where the rocket falls hangs on every tank in the first, and the bombers get there in the second
		a, b := stage(from, false), stage(from, true)
		for range protocol.LiftTicks + 40 {
			a.Step(nil)
			b.Step(nil)
			if a.Hash() != b.Hash() {
				t.Fatalf("bombers from %.0f, tick %d: not the same", from, a.Tick())
			}
			for _, u := range a.Units {
				if u.passing() {
					passes++
				}
			}
		}
		fell += len(a.falls)
	}
	if fell == 0 || passes == 0 {
		t.Errorf("%d rockets fell; bombers were on a pass for %d ticks", fell, passes)
	}
}
