package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// flockWorld has a crowd of these around a point, much too close together, and a way to
// send them all with one order.
func flockWorld(t *testing.T, kinds []protocol.DefID, n int) (w *World, us []*Unit, base mathx.Vec3, send func(x, z float64)) {
	t.Helper()
	w, base, _ = transportWorld(t)
	for _, u := range w.Units { // the commanders don't shoot at them on their way
		calm := *u.Def
		calm.Weapon, calm.Second = defs.Weapon{}, defs.Weapon{}
		u.Def = &calm
	}
	var ids []protocol.EntityID
	for i := range n {
		a, r := float64(i)*2.4, 5*math.Sqrt(float64(i))
		u := spawn(t, w, kinds[i%len(kinds)], 1, at(w, base, r*math.Cos(a), r*math.Sin(a)))
		us, ids = append(us, u), append(ids, u.ID)
	}
	return w, us, base, func(x, z float64) {
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: ids, Body: 1, Pos: at(w, base, x, z), Pace: 40}})
	}
}

// tightest is the least distance between two of us, as a share of the room both want.
func tightest(us []*Unit) float64 {
	least := math.Inf(1)
	for i, a := range us {
		for _, b := range us[:i] {
			least = math.Min(least, a.Pos.Dist(b.Pos)/(a.Def.Room()+b.Def.Room()))
		}
	}
	return least
}

func play(w *World, seconds float64) {
	for range int(seconds * TickRate) {
		w.Step(nil)
	}
}

// Aircraft and satellites sent somewhere together arrive around that point with room for
// their wings, and stay as they are.
func TestFlockArrivesSpread(t *testing.T) {
	for name, kinds := range map[string][]protocol.DefID{
		"fighters": {defs.AirFighter}, "all aircraft": {defs.AirFighter, defs.AirBomber, defs.AdvAirBomber, defs.AirScout, defs.AirGunship},
		"satellites": {defs.OrbitalFighter, defs.OrbitalLaser, defs.OrbitalWarship, defs.OrbitalRailgun},
	} {
		t.Run(name, func(t *testing.T) {
			w, us, base, send := flockWorld(t, kinds, 40)
			send(260, 0)
			play(w, 45)
			mid := mathx.Vec3{}
			for _, u := range us {
				if len(u.Orders) > 0 {
					t.Fatalf("%s %d hasn't arrived", u.Def.ID, u.ID)
				}
				mid = mid.Add(u.Pos.Norm())
			}
			if off := mid.AngleTo(at(w, base, 260, 0)) * w.Bodies[0].Radius; off > 12 {
				t.Errorf("their middle is %.0f from where they were sent", off)
			}
			if k := tightest(us); k < 0.88 {
				t.Errorf("two have %.2f of the room they want", k)
			}
			was := make([]mathx.Vec3, len(us))
			for i, u := range us {
				was[i] = u.Pos
			}
			play(w, 5)
			for i, u := range us {
				if d := u.Pos.Dist(was[i]); d > 1 {
					t.Errorf("%s %d still moves: %.1f in five seconds", u.Def.ID, u.ID, d)
				}
			}
		})
	}
}

// A flock keeps its shape when it is sent on: everybody comes out beside those that were beside
// them, and no hulls touch on the way, though a bomber takes longer to get going than a fighter.
func TestFlockKeepsItsShape(t *testing.T) {
	w, us, _, send := flockWorld(t, []protocol.DefID{defs.AirBomber, defs.AirFighter}, 24)
	send(150, 0)
	play(w, 15)
	next := func() (out [][2]float64) {
		for i, a := range us {
			for j, b := range us[:i] {
				if d := a.Pos.Dist(b.Pos); d < 1.4*(a.Def.Room()+b.Def.Room()) {
					out = append(out, [2]float64{float64(i*100 + j), d})
				}
			}
		}
		return out
	}
	pairs := next()
	for _, to := range [][2]float64{{0, 200}, {-150, -50}} {
		send(to[0], to[1])
		for sec := range 15 {
			play(w, 1)
			least, most := 0.0, 10.0
			if sec == 14 {
				least, most = 0.9, 1.1
			}
			if k := tightest(us); k < 0.66 {
				t.Fatalf("second %d: two have %.2f of the room they want", sec+1, k)
			}
			for _, p := range pairs {
				a, b := us[int(p[0])/100], us[int(p[0])%100]
				if d := a.Pos.Dist(b.Pos); d < least*p[1] || d > most*p[1] {
					t.Fatalf("second %d: two that were %.0f apart are now %.0f apart", sec+1, p[1], d)
				}
			}
		}
	}
}

// Idle aircraft that sit on top of each other drift apart, one that passes leaves those that
// wait where they are, and one alone goes to the very spot.
func TestFlyersDriftApart(t *testing.T) {
	w, us, base, _ := flockWorld(t, []protocol.DefID{defs.AirFighter}, 12)
	play(w, 20)
	if k := tightest(us); k < 0.9 {
		t.Errorf("two have %.2f of the room they want", k)
	}
	if u := us[0]; u.Pos.Dist(us[11].Pos) > 60 {
		t.Error("they flew off")
	}
	lone := spawn(t, w, defs.AirFighter, 1, at(w, base, -120, 6))
	play(w, 1)
	was := us[0].Pos
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{lone.ID}, Body: 1, Pos: at(w, base, 120, 6)}})
	play(w, 6)
	if d := surfaceDist(w.Bodies[0], lone.Pos, at(w, base, 120, 6)); d > 1 {
		t.Errorf("one alone stops %.1f beside the spot", d)
	}
	if d := us[0].Pos.Dist(was); d > 12 {
		t.Errorf("one that waits was moved %.1f by one that passed", d)
	}
}

// Places are handed out within a tick for as many as anybody has.
func BenchmarkFlock(b *testing.B) {
	s := make([]flyer, 1000)
	for i := range s {
		s[i] = flyer{u: &Unit{ID: protocol.EntityID(i + 1)}, x: float64(i * 7 % 311), y: float64(i * 13 % 293), room: []float64{6, 9, 16}[i%3]}
	}
	for b.Loop() {
		roomy(s)
		form(s)
	}
}
