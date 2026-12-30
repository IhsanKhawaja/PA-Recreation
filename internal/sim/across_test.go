package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// siloWorld is a dry world with a moon, a silo of player 1's holding missile at
// the returned point of body 1, and the point on the moon it will be aimed at.
func siloWorld(t testing.TB, missile protocol.DefID) (w *World, silo *Unit, base, moon mathx.Vec3) {
	t.Helper()
	w = New(moonConfig(1))
	allLand(w)
	base, moon = mathx.V3(0.3, 0.8, 0.5).Norm(), mathx.V3(0.2, 0.7, -0.4).Norm()
	silo = spawn(t, w, defs.NukeLauncher, 1, base)
	silo.load(defs.Get(missile))
	return w, silo, base, moon
}

func launchAt(w *World, silo *Unit, body protocol.BodyID, dir mathx.Vec3) {
	give(w, silo, protocol.Command{Kind: protocol.CmdSpecial, Body: body, Pos: dir.Scale(w.Body(body).Radius)})
}

// One silo makes both missiles, one at a time, and says which it has. Neither
// goes where the other is for.
func TestSiloMakesBothKinds(t *testing.T) {
	w, silo, base, moon := siloWorld(t, defs.NukeMissile)
	silo.spend()
	rich := *silo.Def
	rich.BuildRate = 30000
	silo.Def = &rich
	for _, id := range []protocol.DefID{defs.NukeAcross, defs.NukeMissile} {
		give(w, silo, protocol.Command{Kind: protocol.CmdQueueUnit, Def: id, Count: 1})
	}
	fill := func(done func() bool) bool {
		for range 60 * TickRate {
			w.Players[0].Metal.Stored, w.Players[0].Energy.Stored = 1e6, 1e8
			w.Step(nil)
			if done() {
				return true
			}
		}
		return false
	}
	loaded := func() protocol.DefID {
		for _, u := range w.SnapshotFor(1).Units {
			if u.ID == silo.ID {
				return u.Loaded
			}
		}
		return "?"
	}
	if !fill(func() bool { return silo.Ammo == 1 }) || loaded() != defs.NukeAcross || len(silo.Queue) != 1 {
		t.Fatalf("holds %d %q with %d queued, want the IPBM and the ICBM waiting", silo.Ammo, loaded(), len(silo.Queue))
	}
	launchAt(w, silo, 1, base.Neg())
	if len(w.Projectiles) != 0 || silo.Ammo != 1 {
		t.Fatal("the IPBM was launched at its own planet")
	}
	launchAt(w, silo, MoonID, moon)
	if len(w.Projectiles) != 1 || silo.Ammo != 0 || loaded() != "" {
		t.Fatalf("%d in flight, %d %q left after the launch", len(w.Projectiles), silo.Ammo, loaded())
	}
	if !fill(func() bool { return silo.Ammo == 1 }) || loaded() != defs.NukeMissile {
		t.Fatalf("then it holds %q, want the ICBM", loaded())
	}
	n := len(w.Projectiles)
	launchAt(w, silo, MoonID, moon)
	for range TickRate {
		w.Step(nil)
	}
	if silo.Ammo != 1 || len(silo.Orders) != 0 || len(w.Projectiles) > n {
		t.Error("the ICBM left its planet")
	}
}

// An IPBM rises, crosses, and comes down on the spot it was sent to, moving body
// or not. It destroys what is there, friends too, and nothing on the way or at
// home. Everybody sees it all the way.
func TestIPBMCrosses(t *testing.T) {
	w, silo, base, moon := siloWorld(t, defs.NukeAcross)
	b2 := w.Body(MoonID)
	near := func(x float64) mathx.Vec3 {
		d, _ := advance(moon, defaultForward(moon), x/b2.Radius)
		return d
	}
	foe := spawnOn(t, w, defs.AdvBotFactory, 2, MoonID, near(60))
	friend := spawnOn(t, w, defs.EnergyPlant, 1, MoonID, near(-90)) // a tank would walk off to fight
	far := spawnOn(t, w, defs.VehicleTank, 2, MoonID, near(220))
	home := spawn(t, w, defs.VehicleTank, 2, at(w, base, 60, 0))
	home.Def = tough(home.Def)
	home.Health = home.Def.MaxHealth
	launchAt(w, silo, MoonID, moon)
	legs := map[protocol.BodyID]int{}
	var order []protocol.BodyID
	last := mathx.Vec3{}
	for i := 0; len(w.Projectiles) > 0 && w.Projectiles[0].To != 0; i++ { // it is the oldest
		if i > 90*TickRate {
			t.Fatal("it never arrived")
		}
		for v := protocol.PlayerID(1); v <= 2; v++ {
			seen := false
			for _, p := range w.SnapshotFor(v).Projectiles {
				seen = seen || p.Special && p.To == MoonID
			}
			if !seen {
				t.Fatalf("player %d lost sight of it on body %d", v, w.Projectiles[0].Body)
			}
		}
		p := w.Projectiles[0]
		if legs[p.Body]++; legs[p.Body] == 1 {
			order = append(order, p.Body)
		}
		pos := p.Pos
		if p.Body != 0 {
			pos = w.Body(p.Body).Pos.Add(p.Pos)
		}
		if last != (mathx.Vec3{}) && pos.Sub(last).Len() > 30 {
			t.Fatalf("it jumped %.0f on body %d", pos.Sub(last).Len(), p.Body)
		}
		last = pos
		w.Step(nil)
	}
	ride(w)
	if len(order) != 3 || order[0] != 1 || order[1] != 0 || order[2] != MoonID {
		t.Errorf("it passed bodies %v, want 1, 0 (space), %d", order, MoonID)
	}
	if !gone(w, foe)() || !gone(w, friend)() {
		t.Errorf("something near the spot survived: enemy %.0f, own %.0f", foe.Health, friend.Health)
	}
	if gone(w, far)() || home.Health < home.Def.MaxHealth {
		t.Error("it hurt what was out of reach, or something at home")
	}
	if s := float64(legs[0]) * TickDT; s < 5 || s > 40 {
		t.Errorf("%.0f seconds in space", s)
	}
}

// Batteries shoot it down over either planet, and nowhere else.
func TestIPBMIntercepted(t *testing.T) {
	for _, c := range []struct {
		name string
		body protocol.BodyID
		x    float64 // battery to silo, or to the spot
		dies protocol.BodyID
	}{
		{"at the launch", 1, 120, 1},
		{"on arrival", MoonID, 120, MoonID},
		{"out of reach", MoonID, 420, 99},
	} {
		w, silo, base, moon := siloWorld(t, defs.NukeAcross)
		dir := base
		if c.body != 1 {
			dir = moon
		}
		dir, _ = advance(dir, defaultForward(dir), c.x/w.Body(c.body).Radius)
		foe := spawnOn(t, w, defs.EnergyPlant, 2, MoonID, moon)
		bat := spawnOn(t, w, defs.AntiNuke, 2, c.body, dir)
		bat.load(defs.Get(defs.Interceptor))
		launchAt(w, silo, MoonID, moon)
		last := protocol.BodyID(99)
		for i := 0; len(w.Projectiles) > 0 && i < 90*TickRate; i++ {
			last = w.Projectiles[0].Body
			w.Step(nil)
		}
		w.Step(nil)
		if stopped := c.dies != 99; gone(w, foe)() == stopped || stopped && (last != c.dies || bat.Ammo != 0) {
			t.Errorf("%s: target gone %v, last seen on body %d, %d interceptors left", c.name, gone(w, foe)(), last, bat.Ammo)
		}
	}
}

// Without another planet there is nowhere to send one, so it isn't made.
func TestNoIPBMOnOnePlanet(t *testing.T) {
	w, base := flatWorld()
	silo := spawn(t, w, defs.NukeLauncher, 1, base)
	give(w, silo, protocol.Command{Kind: protocol.CmdQueueUnit, Def: defs.NukeAcross, Count: 1})
	if len(silo.Queue) != 0 {
		t.Error("queued an IPBM in a world of one planet")
	}
}

// Same launch, same flight; and Hash tells two spots apart.
func TestIPBMDeterminism(t *testing.T) {
	run := func(x float64) (out []uint64) {
		w, silo, _, moon := siloWorld(t, defs.NukeAcross)
		dir, _ := advance(moon, defaultForward(moon), x)
		launchAt(w, silo, MoonID, dir)
		for range 30 * TickRate {
			w.Step(nil)
			out = append(out, w.Hash())
		}
		return out
	}
	a, b, c := run(0), run(0), run(0.01)
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("runs diverged at tick %d", i+1)
		}
	}
	if a[0] == c[0] {
		t.Error("Hash ignores where it is going")
	}
}

// From a small moon it rises high enough for a battery there to stop it, and for
// everybody to see it first.
func TestIPBMRisesFromMoons(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Bodies = 4
	for id := protocol.BodyID(2); id <= 4; id++ {
		for _, armed := range []bool{false, true} {
			w := New(cfg)
			b := w.Body(id)
			c := 0
			for b.Terrain.Water[c] {
				c++
			}
			up := b.Terrain.Cells[c].Norm()
			silo := spawnOn(t, w, defs.NukeLauncher, 1, id, up)
			silo.load(defs.Get(defs.NukeAcross))
			d, _ := advance(up, defaultForward(up), 100/b.Radius)
			bat := spawnOn(t, w, defs.AntiNuke, 2, id, d)
			if armed {
				bat.load(defs.Get(defs.Interceptor))
			}
			launchAt(w, silo, 1, mathx.V3(0, 1, 0))
			rise, low, was := 0, 0, 0.0
			for len(w.Projectiles) > 0 && w.Projectiles[0].Body == id && w.Projectiles[0].Special {
				if r := w.Projectiles[0].Pos.Len(); r < was {
					low++
				} else {
					was = r
				}
				rise++
				w.Step(nil)
			}
			if low > 0 || !armed && rise < TickRate || armed && (rise < 3 || bat.Ammo != 0) {
				t.Errorf("body %d, armed %v: on its way up for %d ticks, down for %d, %d interceptors left", id, armed, rise, low, bat.Ammo)
			}
		}
	}
}

// The side that launched a missile knows where it comes down and when. The other side
// knows when.
func TestMissileTellsWhereAndWhen(t *testing.T) {
	for _, body := range []protocol.BodyID{1, MoonID} {
		id := defs.NukeMissile
		if body == MoonID {
			id = defs.NukeAcross
		}
		w, silo, base, moon := siloWorld(t, id)
		spot := moon
		if body == 1 {
			spot = at(w, base, 900, 0).Norm()
		}
		launchAt(w, silo, body, spot)
		type look struct{ tick, eta int }
		var looks []look
		tick := 0
		for ; len(w.Projectiles) > 0 && w.Projectiles[0].nuke(); tick++ {
			if tick > 90*TickRate {
				t.Fatal("it never arrived")
			}
			own, foe := w.SnapshotFor(1).Projectiles[0], w.SnapshotFor(2).Projectiles[0]
			if own.Dest.Norm().Dist(spot) > 0.01 {
				t.Fatalf("body %d, tick %d: it is said to land at %v, want %v", body, tick, own.Dest.Norm(), spot)
			}
			if foe.Dest != (mathx.Vec3{}) || foe.Eta != own.Eta {
				t.Fatalf("body %d, tick %d: the enemy sees where, %v, and in %d ticks, not %d", body, tick, foe.Dest, foe.Eta, own.Eta)
			}
			looks = append(looks, look{tick, own.Eta})
			w.Step(nil)
		}
		for _, l := range looks[:len(looks)-1] {
			if off := l.tick + l.eta - tick; off < -3*TickRate || off > 3*TickRate {
				t.Fatalf("body %d: at tick %d it said %d more, and it landed at %d", body, l.tick, l.eta, tick)
			}
		}
		if last := looks[len(looks)-1].eta; last > 30 { // client/nuke.go takes it for shot down
			t.Errorf("body %d: just before it landed it said %d more", body, last)
		}
		t.Logf("body %d: said %d ticks at the launch, took %d", body, looks[0].eta, tick)
	}
}
