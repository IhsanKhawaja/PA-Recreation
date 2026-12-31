package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// launched is a world in which a launcher of player 1's has just sent up a unit of def.
func launched(t *testing.T, def protocol.DefID) (w *World, pad, u *Unit, base, moon mathx.Vec3) {
	t.Helper()
	w, base, moon = transportWorld(t)
	pad = spawn(t, w, defs.OrbitalLauncher, 1, at(w, base, 60, 0))
	queue(w, pad, def, 1, false)
	if !stepUntil(w, 300*TickRate, func() bool { rich(w); u = built(w, def, 1); return u != nil }) {
		t.Fatal("nothing was launched")
	}
	return w, pad, u, base, moon
}

// A new satellite rides straight up from its pad, puts itself together in orbit, and only then
// goes where it was sent.
func TestRideToOrbit(t *testing.T) {
	w, pad, u, base, _ := launched(t, defs.OrbitalFighter)
	b := w.Body(1)
	if up := u.Pos.Len() - pad.Pos.Len(); up < 5 || up > 40 {
		t.Fatalf("it begins %.0f over the ground", up)
	}
	goal := at(w, base, -120, 0)
	give(w, u, protocol.Command{Kind: protocol.CmdMove, Body: 1, Pos: goal})
	last, share := u.Pos.Len(), 0.0
	seen := func() protocol.UnitState {
		for _, s := range w.Snapshot().Units {
			if s.ID == u.ID {
				return s
			}
		}
		t.Fatal("not in the snapshot")
		return protocol.UnitState{}
	}
	ticks := 0
	for ; u.launching(); ticks++ {
		s := seen()
		if s.Launch <= share || s.Launch >= 2 || s.Orders != 1 || len(s.OrderQueue) != 1 {
			t.Fatalf("tick %d: launch %.3f after %.3f, %d orders", ticks, s.Launch, share, s.Orders)
		}
		share = s.Launch
		if r := u.Pos.Len(); r < last || r > OrbitRadius(b)+1e-6 || r-last > 6 {
			t.Fatalf("tick %d: from %.1f to %.1f", ticks, last, r)
		} else {
			last = r
		}
		if off := u.Pos.Norm().AngleTo(pad.Pos.Norm()) * b.Radius; off > 1e-6 {
			t.Fatalf("tick %d: %.2f off the pad's axis", ticks, off)
		}
		w.Step(nil)
	}
	if ticks < protocol.LiftTicks+protocol.UnfoldTicks-5 || ticks > protocol.LiftTicks+protocol.UnfoldTicks {
		t.Errorf("it took %d ticks", ticks)
	}
	checkOrbit(t, w, u)
	if s := seen(); s.Launch != 0 {
		t.Errorf("launch %.2f after all", s.Launch)
	}
	if !stepUntil(w, 60*TickRate, func() bool { return len(u.Orders) == 0 }) || surfaceDist(b, u.Pos, goal) > 10 {
		t.Errorf("ends %.0f from where it was sent", surfaceDist(b, u.Pos, goal))
	}
}

// Told to leave for another planet while it goes up, it does so once it is ready, and then what
// was queued behind that.
func TestTransferFromRocket(t *testing.T) {
	w, _, u, _, moon := launched(t, defs.OrbitalFighter)
	give(w, u, protocol.Command{Kind: protocol.CmdTransfer, Body: MoonID, Pos: moon})
	give(w, u, protocol.Command{Kind: protocol.CmdMove, Body: MoonID, Pos: at(w, moon, 60, 0), Append: true})
	if len(u.launch.then) != 2 || u.InTransit() {
		t.Fatalf("it waits with %+v", u.launch.then)
	}
	if !stepUntil(w, protocol.LiftTicks+protocol.UnfoldTicks+5, u.InTransit) {
		t.Fatal("it didn't leave")
	}
	if !stepUntil(w, 120*TickRate, func() bool { return u.Body == MoonID && len(u.Orders) == 0 }) {
		t.Fatalf("on %d with %+v", u.Body, u.Orders)
	}
}

// It can be shot down on its rocket, and doesn't shoot back from there.
func TestShotOnRocket(t *testing.T) {
	w, _, u, base, _ := launched(t, defs.OrbitalFighter)
	foe := spawn(t, w, defs.OrbitalFighter, 2, at(w, base, 60, 20))
	fired := false
	gone := stepUntil(w, protocol.LiftTicks+protocol.UnfoldTicks, func() bool {
		for i := range w.Projectiles {
			fired = fired || w.Projectiles[i].Shooter == u.ID
		}
		return w.Unit(u.ID) == nil
	})
	if !gone || w.Unit(foe.ID) == nil {
		t.Errorf("shot down: %v", gone)
	}
	if fired {
		t.Error("it fired from its rocket")
	}
}

// The next rocket waits until the pad is clear.
func TestPadClears(t *testing.T) {
	w, _, u, base, _ := launched(t, defs.OrbitalProbe)
	pad := spawn(t, w, defs.OrbitalLauncher, 1, at(w, base, -60, 0))
	queue(w, pad, defs.OrbitalProbe, 2, false)
	var at []uint64
	was := u.ID
	for range 60 * TickRate {
		rich(w)
		if pad.build.def != "" {
			pad.build.progress = 1 // at once
		}
		w.Step(nil)
		if l := w.Units[len(w.Units)-1]; l.ID != was && l.Def.ID == defs.OrbitalProbe {
			was, at = l.ID, append(at, w.Tick())
		}
	}
	if len(at) != 2 || at[1]-at[0] < padClear || at[1]-at[0] > padClear+3 {
		t.Errorf("rockets left in ticks %v", at)
	}
}
