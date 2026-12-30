package sim

import (
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/nav"
)

// wall makes a cliff across flat ground, width long, y world units ahead of base
// (at's axes), with a gap wide open in the middle (0 = none).
func wall(w *World, base mathx.Vec3, y, width, gap float64) {
	b := w.Bodies[0]
	for x := -width / 2; x <= width/2; x += 3 {
		if math.Abs(x) < gap/2 {
			continue
		}
		for d := -8.0; d <= 8; d += 4 {
			b.Terrain.Cliff[b.Terrain.CellAt(at(w, base, y+d, x))] = true
		}
	}
	b.Nav = nav.FromPlanet(b.Terrain)
}

func flatCliffs() (*World, mathx.Vec3) {
	w, base := flatWorld()
	if w.Bodies[0].Terrain.Cliff == nil {
		w.Bodies[0].Terrain.Cliff = make([]bool, len(w.Bodies[0].Terrain.Cells))
	}
	return w, base
}

// send gives sixty tanks and bots in front of a cliff with one narrow way
// through it an attack-move to the other side and returns how many are within 150
// of the first one when that has 100 left to go.
func send(t *testing.T, pace float64) int {
	w, base := flatCliffs()
	wall(w, base, 200, 900, 45)
	var ids []protocol.EntityID
	var army []*Unit
	kinds := []protocol.DefID{defs.VehicleTank, defs.BotRaider, defs.BotHeavy}
	for i := range 60 {
		u := spawn(t, w, kinds[i%3], 1, at(w, base, float64(i/10)*14, float64(i%10)*14-63))
		army, ids = append(army, u), append(ids, u.ID)
	}
	goal := at(w, base, 700, 0)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAttackMove, Units: ids, Body: 1, Pos: goal, Pace: pace}})
	left := func(u *Unit) float64 { return surfaceDist(w.Bodies[0], u.Pos, goal) }
	for range 200 * TickRate {
		w.Step(nil)
		first := math.Inf(1)
		for _, u := range army {
			first = min(first, left(u))
		}
		if first > 100 {
			continue
		}
		n := 0
		for _, u := range army {
			if left(u) < first+150 {
				n++
			}
		}
		// Everybody gets there in the end.
		if !stepUntil(w, 120*TickRate, func() bool { return !slices.ContainsFunc(army, func(u *Unit) bool { return len(u.Orders) > 0 }) }) {
			t.Errorf("pace %v: some never arrive", pace)
		}
		return n
	}
	t.Fatalf("pace %v: nobody arrives", pace)
	return 0
}

// An army that keeps a pace comes out of a narrow way together; without one (the
// player holds Control) everybody goes as fast as they can.
func TestArmyArrivesTogether(t *testing.T) {
	with, without := send(t, defs.Get(defs.VehicleTank).Speed), send(t, 0)
	t.Logf("together: %d of 60 with a pace, %d without", with, without)
	if with < 50 || without > 45 {
		t.Errorf("%d of 60 arrive together with a pace, %d without", with, without)
	}
}

// Nobody waits for the rest of an army that is in a fight.
func TestArmyDoesntWaitInAFight(t *testing.T) {
	w, base := flatWorld()
	var ids []protocol.EntityID
	var army []*Unit
	for i := range 20 {
		u := spawn(t, w, defs.VehicleTank, 1, at(w, base, float64(-20*i), 0))
		army, ids = append(army, u), append(ids, u.ID)
	}
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAttackMove, Units: ids, Body: 1, Pos: at(w, base, 600, 0), Pace: 10}})
	w.Step(nil)
	if army[0].ahead <= 0 {
		t.Fatal("setup: the first of a long column doesn't wait")
	}
	foe := spawn(t, w, defs.VehicleTank, 2, at(w, base, -200, 60))
	foe.Health = 1e6
	for range 2 * ScanInterval {
		w.Step(nil)
	}
	if army[0].ahead > 0 {
		t.Error("the first still waits while others fight")
	}
}

// An army walks side by side around a corner, not in single file.
func TestArmyUsesTheWidth(t *testing.T) {
	w, base := flatCliffs()
	wall(w, base, 150, 300, 0)
	var ids []protocol.EntityID
	var army []*Unit
	for i := range 40 {
		u := spawn(t, w, defs.VehicleTank, 1, at(w, base, float64(i/8)*14, float64(i%8)*14-49))
		army, ids = append(army, u), append(ids, u.ID)
	}
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAttackMove, Units: ids, Body: 1, Pos: at(w, base, 400, 0)}})
	corners := map[mathx.Vec3]bool{}
	for _, u := range army {
		if len(u.move.path) < 2 {
			t.Fatal("setup: the way isn't around the wall")
		}
		corners[u.move.path[0]] = true
	}
	if len(corners) < 4 {
		t.Errorf("%d ways around the corner", len(corners))
	}
}

// A builder right under a ledge works on what stands on it from there.
func TestBuilderDoesntWalkRoundALedge(t *testing.T) {
	w, base := flatCliffs()
	wall(w, base, 60, 700, 0)
	f := spawn(t, w, defs.BotFactory, 1, at(w, base, 95, 0))
	u := spawn(t, w, defs.BotFabricator, 1, at(w, base, -60, 0))
	give(w, u, protocol.Command{Kind: protocol.CmdAssist, Target: f.ID})
	if !stepUntil(w, 15*TickRate, func() bool { return w.inBuildRange(u, f.Def, f.Pos) }) {
		t.Errorf("not in reach after 15 s, %.0f away, orders %+v", surfaceDist(w.Bodies[0], u.Pos, f.Pos), u.Orders)
	}
}

// Told to fire at something behind a crowd of enemies, the commander fires at the
// crowd as soon as that is in range instead of walking through it.
func TestSpecialDoesntWalkIntoACrowd(t *testing.T) {
	w, cmd, plant := duel(t, 25000)
	base := cmd.Pos.Norm()
	moveTo(w, plant, at(w, base, 145, 0))
	for i := range 8 {
		foe := spawn(t, w, defs.VehicleTank, 2, at(w, base, 85+float64(i%2)*14, float64(i)*14-49))
		foe.Health = 1e6
	}
	for range 10 {
		w.Step(nil)
	}
	was := cmd.Pos
	special(w, cmd, plant, mathx.Vec3{})
	if !stepUntil(w, 5*TickRate, func() bool { return specials(w) == 1 }) {
		t.Fatalf("no shot: orders %+v", cmd.Orders)
	}
	if d := surfaceDist(w.Bodies[0], was, cmd.Pos); d > 25 {
		t.Errorf("the commander walked %.0f toward them", d)
	}
}
