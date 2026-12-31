package client

import (
	"math"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	rules "github.com/IhsanKhawaja/PA-Recreation/internal/placement"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// buildWorld is a real match, as the client sees it.
func buildWorld(t testing.TB, seed uint64) (*sim.World, placeEnv, map[protocol.DefID]protocol.DefInfo) {
	cfg := sim.DefaultConfig()
	cfg.Seed, cfg.Cliffs = seed, true
	w := sim.New(cfg)
	td, ok := w.Terrain(1)
	if !ok {
		t.Fatal("no ground")
	}
	surf := make([]float64, len(td.Cells))
	for i, h := range td.Heights {
		surf[i] = math.Max(h, td.SeaLevel)
	}
	cat := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range w.DefCatalog() {
		cat[d.ID] = d
	}
	return w, placeEnv{td: &td, loc: geo.NewLocator(td.Cells, td.Neighbors, td.Triangles), surface: surf}, cat
}

// drag is what the button held from a to b places, far apart on the screen.
func (e placeEnv) drag(info protocol.DefInfo, a, b mathx.Vec3, units []protocol.UnitState, cat map[protocol.DefID]protocol.DefInfo, queued []rules.Structure) []buildSite {
	first := buildSite{placement: e.place(info, a, 1, 1, units, cat)}
	first.facing = turnTo(first.Pos, b, info.Radius, mathx.Vec3{})
	return e.buildLine(info, first, b, 1000, 1, 1, units, cat, queued)
}

// Near the building the drag only turns it, a second one appears as soon as it
// fits, and going back takes it away again.
func TestDragTurnsThenMakesALine(t *testing.T) {
	env, cat := octaPlanet(), testCatalog()
	info := cat["plant"] // radius 10
	X, Y := mathx.V3(1, 0, 0), mathx.V3(0, 1, 0)
	at := func(d float64) mathx.Vec3 { return toward(X, Y, d/500).Scale(500) }
	step := lineStep(info, cat)
	if step < 20 || step > 22 {
		t.Fatalf("plants of radius 10 stand %.1f apart", step)
	}
	for _, c := range []struct {
		d    float64
		want int
	}{{3, 1}, {step - 0.1, 1}, {step + 0.1, 2}, {5*step + 1, 6}, {step - 0.1, 1}} {
		sites := env.drag(info, at(0), at(c.d), nil, cat, nil)
		if len(sites) != c.want {
			t.Errorf("a drag of %.1f places %d, want %d", c.d, len(sites), c.want)
		}
		for i, s := range sites {
			up := s.Pos.Norm()
			if !s.OK || math.Abs(s.facing.Dot(up)) > 1e-9 || math.Abs(s.facing.Len()-1) > 1e-9 {
				t.Errorf("site %d of a drag of %.1f: %+v", i, c.d, s)
			}
			if want := Y.ProjectOnPlane(up).Norm(); s.facing.Dot(want) < 1-1e-9 {
				t.Errorf("site %d faces %v, the mouse is toward %v", i, s.facing, want)
			}
			if d := s.Pos.Norm().AngleTo(X) * 500; math.Abs(d-float64(i)*step) > 1e-6 {
				t.Errorf("site %d is at %.2f, want %.2f", i, d, float64(i)*step)
			}
		}
	}
	// Zoomed far out a wobble of the hand covers a lot of ground.
	first := buildSite{placement: env.place(info, at(0), 1, 1, nil, cat)}
	if n := len(env.buildLine(info, first, at(200), buildLineMinPx-1, 1, 1, nil, cat, nil)); n != 1 {
		t.Errorf("a few pixels made a line of %d", n)
	}
	if n := len(env.buildLine(info, first, first.Pos, 1000, 1, 1, nil, cat, nil)); n != 1 {
		t.Errorf("the cursor on the building made a line of %d", n)
	}
}

// With the cursor on its middle a building keeps the way it was turned.
func TestTurnToKeepsItsWay(t *testing.T) {
	pos, east := mathx.V3(0, 500, 0), mathx.V3(1, 0, 0)
	if f := turnTo(pos, mathx.V3(-3, 500, 0), 10, east); !f.ApproxEq(east.Neg(), 1e-9) {
		t.Errorf("faces %v", f)
	}
	if f := turnTo(pos, mathx.V3(-0.1, 500, 0), 10, east); f != east {
		t.Errorf("faces %v with the cursor on it", f)
	}
}

// Spots that are taken, in the water or already in the queue are left out, and
// the rest of the line stands.
func TestLineLeavesOutWhatIsBlocked(t *testing.T) {
	env, cat := octaPlanet(), testCatalog()
	info := cat["plant"]
	X, Y, Z := mathx.V3(1, 0, 0), mathx.V3(0, 1, 0), mathx.V3(0, 0, 1)
	at := func(to mathx.Vec3, d float64) mathx.Vec3 { return toward(X, to, d/500).Scale(500) }
	step := lineStep(info, cat)
	units := []protocol.UnitState{{ID: 9, Def: "bots", Owner: 2, Body: 1, Pos: at(Y, 3*step), Built: 1}}
	queued := []rules.Structure{{Dir: at(Y, 6*step).Norm(), Radius: 2}}
	sites := env.drag(info, at(Y, 0), at(Y, 7*step+1), units, cat, queued)
	got := ""
	for _, s := range sites {
		if s.OK {
			got += "o"
		} else {
			got += "x"
		}
	}
	if got != "ooxxxoxo" {
		t.Errorf("line %s", got)
	}
	if sites[6].Reason != "already in the queue" {
		t.Errorf("the queued spot: %q", sites[6].Reason)
	}
	cmds := buildCommands(1, []protocol.EntityID{4, 5}, "plant", 1, sites, false)
	if len(cmds) != 4 || cmds[0].Append || !cmds[1].Append || !cmds[3].Append || len(cmds[2].Units) != 2 || cmds[1].Facing != sites[1].facing {
		t.Errorf("orders: %+v", cmds)
	}
	if cmds := buildCommands(1, []protocol.EntityID{4}, "plant", 1, sites, true); !cmds[0].Append {
		t.Error("with shift the first order replaces the queue")
	}
	if title, note, bad := buildDragText("Energy Plant", sites, false, false); title != "4 × Energy Plant" || !bad || !strings.Contains(note, "4 spots") {
		t.Errorf("%q, %q", title, note)
	}
	sites = env.drag(info, at(Z, 0), at(Z, 700), nil, cat, nil) // toward the water
	if n := goodSites(sites); n == 0 || n == len(sites) || sites[len(sites)-1].OK {
		t.Errorf("%d of %d on the way into the sea", n, len(sites))
	}
}

// A drag with an extractor takes every free metal spot in the circle, each once,
// the nearest next; one that is taken or in the queue is left out.
func TestAreaOfExtractors(t *testing.T) {
	_, env, cat := buildWorld(t, 3)
	info, r := cat[defs.MetalExtractor], env.td.Radius
	most := 0
	for i, c := range env.td.MetalSpots {
		a, b := env.td.Cells[c], env.td.Cells[env.td.MetalSpots[(i*7+3)%len(env.td.MetalSpots)]]
		angle := a.AngleTo(b)
		if angle*r < 2*lineStep(info, cat) {
			continue
		}
		sites := env.drag(info, a.Scale(env.surface[c]), b.Scale(r), nil, cat, nil)
		most = max(most, len(sites))
		if !sites[0].Pos.Norm().ApproxEq(a, 1e-9) {
			t.Fatal("it doesn't begin where the button went down")
		}
		for k, s := range sites {
			if !s.OK || s.Pos.Norm().AngleTo(a) > angle+1e-6 {
				t.Fatalf("site %d: %+v", k, s)
			}
			for _, o := range sites[:k] {
				if o.Pos.Norm().AngleTo(s.Pos.Norm())*r < 2*info.Radius {
					t.Fatal("two extractors in one another")
				}
			}
			if k > 0 {
				for _, o := range sites[k+1:] {
					if at := sites[k-1].Pos.Norm(); at.AngleTo(o.Pos.Norm()) < at.AngleTo(s.Pos.Norm())-1e-9 {
						t.Fatal("a nearer one is built later")
					}
				}
			}
		}
	}
	if most < 5 {
		t.Fatalf("at most %d in a circle", most)
	}

	// The whole planet, but for one spot that is taken and one in the queue.
	press := buildSite{placement: env.place(info, env.td.Cells[env.td.MetalSpots[0]].Scale(r), 1, 1, nil, cat)}
	all := env.buildArea(info, press, math.Pi, 1, 1, nil, cat, nil)
	if len(all) < 10 || len(all) > buildLineMax {
		t.Fatalf("%d on the whole planet", len(all))
	}
	units := []protocol.UnitState{{ID: 9, Def: defs.MetalExtractor, Owner: 2, Body: 1, Pos: all[4].Pos, Built: 1}}
	queued := []rules.Structure{{Dir: all[6].Pos.Norm(), Radius: info.Radius}}
	rest := env.buildArea(info, press, math.Pi, 1, 1, units, cat, queued)
	if len(rest) != len(all)-2 {
		t.Errorf("%d of %d with two gone", len(rest), len(all))
	}
	env.from = all[5].Pos
	if first := env.buildArea(info, press, math.Pi, 1, 1, nil, cat, nil)[0]; !first.Pos.ApproxEq(all[5].Pos, 1e-9) {
		t.Error("the builder doesn't begin at the spot beside it")
	}

	// Nothing in the circle.
	none := env.buildArea(info, buildSite{placement: placement{Pos: env.td.Cells[0].Scale(r)}}, 1e-6, 1, 1, nil, cat, nil)
	if len(none) != 1 || none[0].OK {
		t.Errorf("%+v in an empty circle", none)
	}
	if _, note, bad := buildDragText("Extractor", none, false, true); !bad || !strings.Contains(note, noMetalInside) {
		t.Errorf("%q", note)
	}
}

// The simulation takes exactly what the preview shows: lines of everything, all
// over real planets.
func TestPreviewedLinesAreTaken(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 6))
	good, refused := 0, 0
	for seed := range uint64(3) {
		w, env, cat := buildWorld(t, seed+1)
		me := w.Unit(w.Players[0].Commander)
		for range 60 {
			dir := mathx.V3(rng.Float64()-0.5, rng.Float64()-0.5, rng.Float64()-0.5).Norm()
			w.SpawnUnit(defs.Get(defs.EnergyPlant), 1, 1, dir)
		}
		for i := range defs.All {
			d := &defs.All[i]
			if d.Kind != protocol.DefStructure {
				continue
			}
			var builder *defs.Def
			for k := range defs.All {
				if b := &defs.All[k]; b.Kind == protocol.DefUnit && b.Speed > 0 && len(b.Builds) > 0 && strings.Contains(" "+joinDefs(b.Builds)+" ", " "+string(d.ID)+" ") {
					builder = b
				}
			}
			if builder == nil {
				t.Fatalf("nobody builds %s", d.ID)
			}
			for range 6 {
				a := mathx.V3(rng.Float64()-0.5, rng.Float64()-0.5, rng.Float64()-0.5).Norm()
				side := a.AnyPerp().Norm()
				b := toward(a, side, 0.1+rng.Float64()*0.5)
				u := w.SpawnUnit(builder, 1, 1, me.Pos.Norm())
				sites := env.drag(cat[d.ID], a.Scale(500), b.Scale(500), w.Snapshot().Units, cat, nil)
				cmds := buildCommands(1, []protocol.EntityID{u.ID}, d.ID, 1, sites, false)
				w.Step(cmds)
				u.Def = defs.Get(defs.BotRaider) // it dies without a bang
				took := 0
				for _, o := range u.Orders {
					if o.Kind == sim.OrderBuild {
						took++
					}
				}
				if took != goodSites(sites) {
					t.Fatalf("%s, seed %d: %d of %d shown as good, %d taken", d.ID, seed+1, goodSites(sites), len(sites), took)
				}
				good, refused = good+took, refused+len(sites)-took
				w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdStop, Units: []protocol.EntityID{u.ID}}})
				u.Health = 0
				w.Step(nil)
			}
		}
	}
	if good < 500 || refused < 100 {
		t.Errorf("only %d good and %d refused spots tried", good, refused)
	}
}

func joinDefs(ids []protocol.DefID) string {
	var b strings.Builder
	for _, id := range ids {
		b.WriteString(string(id) + " ")
	}
	return b.String()
}

// Units come out between the factories of a line: the next one stands clear of
// where they appear.
func TestFactoriesInALineLeaveRoom(t *testing.T) {
	_, _, cat := buildWorld(t, 1)
	for _, d := range cat {
		if d.Kind != protocol.DefStructure {
			continue
		}
		step := lineStep(d, cat)
		if step < 2*d.Radius {
			t.Errorf("%s overlap in a line", d.ID)
		}
		for _, id := range d.Builds {
			if u := cat[id]; u.Speed > 0 && u.Layer != protocol.LayerAir && u.Layer != protocol.LayerOrbital {
				if out := d.Radius + u.Radius + 2; step-out < d.Radius+u.Radius { // spawnFromFactory's distance
					t.Errorf("%s: a %s comes out inside the next one", d.ID, id)
				}
			}
		}
	}
}

func BenchmarkBuildLine(b *testing.B) {
	w, env, cat := buildWorld(b, 1)
	rng := rand.New(rand.NewPCG(1, 1))
	for i := range 1200 {
		def := defs.EnergyPlant
		if i%6 != 0 {
			def = defs.BotRaider
		}
		w.SpawnUnit(defs.Get(def), 1, 1, mathx.V3(rng.Float64()-0.5, rng.Float64()-0.5, rng.Float64()-0.5).Norm())
	}
	units := w.Snapshot().Units
	at := w.Unit(w.Players[0].Commander).Pos
	to := toward(at.Norm(), at.AnyPerp().Norm(), 1.4).Scale(500)
	b.ReportAllocs()
	for b.Loop() {
		if n := len(env.drag(cat[defs.DefenseTurret], at, to, units, cat, nil)); n < 40 {
			b.Fatal(n)
		}
	}
}

// The hint that a building covers a metal spot is right exactly where an extractor
// is refused once the building stands.
func TestCoversMetal(t *testing.T) {
	_, env, cat := buildWorld(t, 3)
	fac, ex := cat[defs.VehicleFactory], cat[defs.MetalExtractor]
	if extractorRadius(cat) != ex.Radius {
		t.Fatalf("the extractor is %v wide, not %v", ex.Radius, extractorRadius(cat))
	}
	tried, r := [2]int{}, fac.Radius+ex.Radius
	for _, c := range env.td.MetalSpots {
		spot := env.td.Cells[c].Scale(env.surface[c])
		for _, off := range []float64{0, r / 2, r - 1, r + 1, 2 * r} {
			p := env.place(fac, toward(env.td.Cells[c], env.td.Cells[env.td.Neighbors[c][0]].ProjectOnPlane(env.td.Cells[c]).Norm(), off/env.td.Radius).Scale(env.td.Radius), 1, 1, nil, cat)
			if !p.OK {
				continue
			}
			built := []protocol.UnitState{{ID: 9, Def: fac.ID, Owner: 1, Body: 1, Pos: p.Pos, Built: 1}}
			refused := !env.place(ex, spot, 1, 1, built, cat).OK
			free := env.place(ex, spot, 1, 1, nil, cat).OK
			covers := coversMetal(env.td, p.Pos, fac.Radius+extractorRadius(cat))
			if free && refused && !covers {
				t.Errorf("%v from a metal spot: no word of it", off)
			}
			if covers {
				tried[1]++
			} else {
				tried[0]++
				if d := env.td.Radius * p.Pos.Norm().AngleTo(env.td.Cells[c]); d < r-0.1 {
					t.Errorf("%v from a metal spot isn't seen", d)
				}
			}
		}
	}
	if tried[0] == 0 || tried[1] == 0 {
		t.Fatalf("only %v tried", tried)
	}
}
