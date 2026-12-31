package client

import (
	"reflect"
	"runtime"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/horde"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// crowd is two ticks, one after the other, of 10,000 bomb bots running into each
// other: some 60 of them have died in between.
func crowd(b testing.TB) (prev, curr protocol.Snapshot, catalog map[protocol.DefID]protocol.DefInfo) {
	battle := crowdBattle(b)
	prev = battle.SnapshotFor(1)
	battle.Step(nil)
	catalog = map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		catalog[d.ID] = d
	}
	return prev, battle.SnapshotFor(1), catalog
}

func crowdBattle(b testing.TB) *horde.Battle {
	cfg := sim.DefaultConfig()
	k, err := horde.Find("bombs")
	if err != nil {
		b.Fatal(err)
	}
	battle, err := horde.Stage(sim.New(cfg), k, 5000)
	if err != nil {
		b.Fatal(err)
	}
	for range 40 {
		battle.Step(nil)
	}
	return battle
}

// A frame's work on a crowd comes out the same however many cores share it.
func TestCrowdFrame(t *testing.T) {
	battle := crowdBattle(t)
	td, _ := battle.Terrain(1)
	var a [2]*App
	for i := range a {
		a[i] = &App{catalog: map[protocol.DefID]protocol.DefInfo{}, planets: []*planetMesh{buildPlanetMesh(td)}}
		a[i].cfg.TickRate = sim.TickRate
		for _, d := range defs.Catalog() {
			a[i].catalog[d.ID] = d
		}
		a[i].anim.ground = func(protocol.BodyID) surfaceNearFunc { return hills }
	}
	cores := runtime.GOMAXPROCS(0)
	defer runtime.GOMAXPROCS(cores)
	prev := battle.SnapshotFor(1)
	for range 3 {
		battle.Step(nil)
		curr := battle.SnapshotFor(1)
		var seen [2][]projectedUnit
		for i, n := range []int{1, max(cores, 4)} {
			runtime.GOMAXPROCS(n)
			a := a[i]
			a.prev, a.curr = prev, curr
			a.units = a.interpolateUnits(0.3, a.units[:0])
			a.anim.cam = a.units[0].center.Scale(1.05)
			a.anim.update(a.units, 0.016)
			eye := a.units[0].center.Scale(1.2)
			cam := camView{Pos: eye, Forward: eye.Norm().Scale(-1)}
			seen[i] = projectUnits(a.units, cam, lens{eye: eye, front: cam.Forward, right: cam.Forward.Cross(mathx.V3(0, 1, 0)).Norm(), up: mathx.V3(0, 1, 0), w: 800, h: 600, px: 0.001}.toScreen,
				func(protocol.BodyID) (mathx.Vec3, float64) { return mathx.Vec3{}, 500 }, nil)
		}
		if len(a[0].units) < crowdMin {
			t.Fatalf("only %d units", len(a[0].units))
		}
		moving := 0
		for i := range a[0].units {
			u, v := a[0].units[i], a[1].units[i]
			if u.animated != v.animated || u.animated && !reflect.DeepEqual(*u.pose, *v.pose) {
				t.Fatalf("unit %d stands differently", u.state.ID)
			}
			if u.animated {
				moving++
			}
			u.pose, v.pose = nil, nil
			if !reflect.DeepEqual(u, v) {
				t.Fatalf("unit %d is not the same:\n%+v\n%+v", u.state.ID, u, v)
			}
		}
		if moving == 0 {
			t.Error("nobody is moving")
		}
		if !slices.Equal(seen[0], seen[1]) {
			t.Fatal("some are elsewhere on the screen")
		}
		prev = curr
	}
}

// What the client works out once for every tick, on the thread that draws.
func BenchmarkCrowdTick(b *testing.B) {
	prev, curr, catalog := crowd(b)
	a := &App{catalog: catalog, curr: curr, prev: prev}
	b.Run("alerts", func(b *testing.B) {
		for range b.N {
			var t alertTracker
			t.note(prev, curr, 1, catalog)
		}
	})
	b.Run("effects", func(b *testing.B) {
		for range b.N {
			spawnEffects(prev, curr, catalog, flatGround, nil)
		}
	})
	b.Run("leaving", func(b *testing.B) {
		for range b.N {
			a.leavers = nil
			a.noteLeaving(prev, curr)
		}
	})
	b.Run("liftoffs", func(b *testing.B) {
		for range b.N {
			a.noteLiftoffs(prev, curr)
		}
	})
	b.Run("gates", func(b *testing.B) {
		for range b.N {
			gatePasses(prev.Units, curr.Units, catalog, nil)
		}
	})
	b.Run("loading", func(b *testing.B) {
		for range b.N {
			a.noteLoading(prev, curr)
		}
	})
}
