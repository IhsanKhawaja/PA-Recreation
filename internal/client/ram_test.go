package client

import (
	"math"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// premadeWorld is a match in the system of that name.
func premadeWorld(t *testing.T, name string) *sim.World {
	t.Helper()
	for _, s := range planetspec.Premade() {
		if s.Home.Name == name {
			cfg := sim.DefaultConfig()
			cfg.Sun = true
			cfg.SetSystem(&s)
			return sim.New(cfg)
		}
	}
	t.Fatalf("no system is called %s", name)
	return nil
}

func ramCatalog() map[protocol.DefID]protocol.DefInfo {
	return map[protocol.DefID]protocol.DefInfo{defs.PlanetEngine: {ID: defs.PlanetEngine, Name: "Planet Engine", Engine: true, Announced: true}}
}

// Before a moon or a planet is sent off the player sees where it will go and when it hits; and while it is
// on its way too: as the match then has it.
func TestRamIsForeseen(t *testing.T) {
	for _, c := range []struct {
		body, to protocol.BodyID
		name     string
	}{{2, 1, "a moon into its planet"}, {2, 3, "a moon into another planet"}, {4, 1, "an asteroid"}} {
		t.Run(c.name, func(t *testing.T) {
			w := premadeWorld(t, "Stone Rain")
			for b := w.Bodies[c.body-1]; w.Snapshot().Tick <= b.Comes; {
				w.Step(nil)
			}
			var ids []protocol.EntityID
			for i := range w.Bodies[c.body-1].Engines {
				s, k := math.Sincos(float64(i))
				ids = append(ids, w.SpawnUnit(defs.Get(defs.PlanetEngine), 1, c.body, mathx.V3(k, 0.2, s).Norm()).ID)
			}
			dir := mathx.V3(0.3, 0.9, -0.3).Norm()
			was, now := w.Snapshot(), w.Snapshot()
			f := foresight{&now, &was, true, mathx.Vec3{}}
			plan := f.plan(f.find(c.body), f.find(c.to), dir)
			hits, in := f.meets(f.find(c.body), f.find(c.to), plan)
			if o := ramOrderOf(&now, ids, 1, ramCatalog()); !o.ready() || o.body != c.body || len(o.ids) != len(ids) {
				t.Errorf("the engines can't be told to: %+v", o)
			}
			from := now.Tick
			w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdRam, Units: ids, Body: c.to, Pos: dir}})
			now = w.Snapshot()
			b := now.Bodies[c.body-1]
			if b.Hit != hits || math.Abs(float64(b.HitAt-from)/ramRate-in) > 1.5 {
				t.Errorf("it hits %d after %.1f s, foreseen was %d after %.1f", b.Hit, float64(b.HitAt-from)/ramRate, hits, in)
			}
			was = now
			w.Step(nil)
			now = w.Snapshot()
			half := (f.find(c.body).HitAt - now.Tick) / 2
			way, start := f.under(f.find(c.body)).at(float64(half)/ramRate), now.Tick
			for range half {
				w.Step(nil)
			}
			at := w.Snapshot().Bodies[c.body-1].Pos
			if d := at.Dist(way); d > 60 {
				t.Errorf("half way it is %.0f from where its line went", d)
			}
			if d := at.Dist(plan.at(float64(start+half-from) / ramRate)); d > 60 {
				t.Errorf("half way it is %.0f from where the plan had it", d)
			}
		})
	}
}

// What the lines and the alerts say.
func TestRamWords(t *testing.T) {
	cat := ramCatalog()
	s := protocol.Snapshot{Tick: 1000, Bodies: []protocol.BodyState{{ID: 1, Name: "Castor", Radius: 500}, {ID: 2, Name: "Pollux", Radius: 500}, {ID: 3, Name: "Chip", Radius: 150, Engines: 2, Parent: 1}}}
	if got := ramLines(&s, 1, cat); len(got) != 0 {
		t.Errorf("lines without anything to say: %+v", got)
	}
	s.Units = []protocol.UnitState{{ID: 7, Owner: 2, Def: defs.PlanetEngine, Body: 3, Built: 1}, {ID: 8, Owner: 2, Def: defs.PlanetEngine, Body: 3, Built: 0.456}}
	if got := ramLines(&s, 1, cat); len(got) != 1 || got[0].text != "Enemy Planet Engine on Chip: 45% built, 1 of 2 ready" || !got[0].hostile {
		t.Errorf("an engine being built: %+v", got)
	}
	prev := s
	prev.Bodies = append([]protocol.BodyState(nil), s.Bodies...)
	a, b := &s.Bodies[0], &s.Bodies[1]
	a.Hit, a.HitAt, a.Crossing = 2, 1000+6*1200, true
	b.Hit, b.HitAt, b.Crossing = 1, 1000+6*1200, true
	s.Bodies[2].Ram = protocol.RamState{To: 1, By: 2, Start: 990, End: 3390}
	s.Bodies[2].Hit, s.Bodies[2].HitAt = 1, 3400
	got := ramLines(&s, 1, cat)
	if len(got) != 2 || got[0].text != "Chip hits Castor in 2:00" || got[1].text != "Castor and Pollux collide in 6:00" {
		t.Errorf("lines: %+v", got)
	}
	var said []string
	raise := func(_ alertKind, text string, _ protocol.UnitState) { said = append(said, text) }
	tr := &alertTracker{}
	prev.Tick = 999
	tr.rams(&prev, &s, 1, cat, raise)
	next := s
	next.Tick = 1000 + 1200
	tr.rams(&s, &next, 1, cat, raise)
	stop := next
	stop.Bodies = append([]protocol.BodyState(nil), next.Bodies...)
	stop.Bodies[2].Ram, stop.Bodies[2].Hit = protocol.RamState{}, 0
	tr.rams(&next, &stop, 1, cat, raise)
	want := "Enemy engines push Chip into Castor|5 minutes until Castor and Pollux collide|One minute until Chip and Castor collide|Chip has stopped: Castor is safe"
	if got := strings.Join(said, "|"); got != want {
		t.Errorf("heard %q, want %q", got, want)
	}
	if b := ramButtons(ramOrder{body: 3, have: 1, need: 2}); len(b) != 1 || b[0].label != "Ram: 1 of 2 engines" {
		t.Errorf("with one engine too few: %+v", b)
	}
}

// Where a ray meets a planet.
func TestRayOnBall(t *testing.T) {
	eye := mathx.V3(0, 0, 100)
	if got := rayOnBall(eye, mathx.V3(0, 0, -1), mathx.Vec3{}, 10); got.Dist(mathx.V3(0, 0, 1)) > 1e-9 {
		t.Errorf("straight on: %v", got)
	}
	if got := rayOnBall(eye, mathx.V3(1, 0, -5).Norm(), mathx.Vec3{}, 10); math.Abs(got.Len()-1) > 1e-9 || got.X < 0.9 {
		t.Errorf("beside it: %v", got)
	}
}
