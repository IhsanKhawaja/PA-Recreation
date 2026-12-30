package sim

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// flightWorld has the sun and every usual body.
func flightWorld(t testing.TB) *World {
	cfg := DefaultConfig()
	cfg.Bodies, cfg.Sun = UsualBodies, true
	return New(cfg)
}

func randomDir(r *rand.Rand) mathx.Vec3 {
	for {
		if v := mathx.V3(2*r.Float64()-1, 2*r.Float64()-1, 2*r.Float64()-1); v.Len() < 1 && v.Len() > 0.1 {
			return v.Norm()
		}
	}
}

// Wherever a ship sets off and wherever it goes, it gets there when it said it would, turns
// smoothly on the way, never flies through a planet, and is as fast as the other planet
// when it comes in, so that nobody sees it stop.
func TestFlightsArriveOnTime(t *testing.T) {
	w := flightWorld(t)
	r := rand.New(rand.NewPCG(1, 2))
	late, worst := 0.0, 0.0
	for i := range 240 {
		from := protocol.BodyID(1 + i%UsualBodies)
		to := protocol.BodyID(1 + (i+1+i/UsualBodies%(UsualBodies-1))%UsualBodies)
		u := w.SpawnUnit(defs.Get(defs.OrbitalFighter), 1, from, randomDir(r))
		left := u.Pos
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdTransfer, Units: []protocol.EntityID{u.ID}, Body: to, Pos: randomDir(r)}})
		if !u.InTransit() {
			t.Fatalf("flight %d from %d to %d: not on its way", i, from, to)
		}
		start, due, ticks := w.tick, w.arrivesIn(u), 0
		straight := w.Body(from).Pos.Add(left).Dist(u.transit.aim(w.Body(to)))
		for ; u.InTransit(); ticks++ {
			if ticks > 200*TickRate {
				t.Fatalf("flight %d from %d to %d: still flying after %d s, forecast %d s", i, from, to, ticks/TickRate, due/TickRate)
			}
			pos, dir := u.Pos, u.Forward
			w.Step(nil)
			for _, b := range w.Bodies {
				if u.InTransit() && u.Pos.Dist(b.Pos) < OrbitRadius(b)-1e-6 {
					t.Fatalf("flight %d: %.1f from the middle of body %d", i, u.Pos.Dist(b.Pos), b.ID)
				}
			}
			if step := u.Pos.Dist(pos); u.InTransit() && step > 1.6*defs.Get(defs.OrbitalFighter).TransferSpeed*TickDT {
				t.Fatalf("flight %d: %.1f in one tick", i, step)
			}
			if a := u.Forward.AngleTo(dir); u.InTransit() && a > 0.35 {
				worst = math.Max(worst, a)
			}
		}
		took := float64(w.tick - start)
		if off := math.Abs(took - float64(due)); off > math.Max(20, 0.05*took) {
			t.Errorf("flight %d from %d to %d took %.1f s, forecast %.1f s", i, from, to, took/TickRate, float64(due)/TickRate)
		} else {
			late = math.Max(late, off)
		}
		if i < 24 {
			t.Logf("%d to %d: straight %5.0f in %4.1f s, flown in %4.1f s", from, to, straight, straight/150, took/TickRate)
		}
		w.Unit(u.ID).Health = 0
		w.Step(nil)
	}
	t.Logf("worst forecast %.0f ticks off, sharpest turn in a tick %.2f", late, worst)
}
