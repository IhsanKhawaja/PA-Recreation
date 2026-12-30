package client

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

const lineR = 500.0

// at is a point x to the east and z to the north of (0, R, 0), in world units.
func at(x, z float64) mathx.Vec3 {
	return mathx.V3(x, lineR, -z).Norm().Scale(lineR)
}

// lineUnits puts n units of one size at the given place, 7 apart in tens.
func lineUnits(n int, layer protocol.Layer, x, z float64) []formationUnit {
	out := make([]formationUnit, n)
	for i := range out {
		out[i] = formationUnit{id: protocol.EntityID(i + 1), layer: layer, radius: 3, from: at(x+float64(i%10)*7, z+float64(i/10)*7)}
	}
	return out
}

func surfaceDist(a, b mathx.Vec3) float64 { return a.AngleTo(b) * lineR }

func TestFormationSpreadsEvenlyAlongABend(t *testing.T) {
	var line []mathx.Vec3
	for i := range 41 { // a quarter circle of radius 100
		a := float64(i) / 40 * math.Pi / 2
		line = append(line, at(100*math.Cos(a), 100*math.Sin(a)))
	}
	units := lineUnits(12, protocol.LayerLand, -60, -60)
	spots := formationSpots(line, lineR, units, formationGround{}, true)
	slices.SortFunc(spots, func(a, b mathx.Vec3) int {
		return int(math.Copysign(1, surfaceDist(a, line[0])-surfaceDist(b, line[0])))
	})
	if surfaceDist(spots[0], line[0]) > 0.01 || surfaceDist(spots[11], line[40]) > 0.01 {
		t.Fatalf("the outer units miss the line's ends by %.2f and %.2f", surfaceDist(spots[0], line[0]), surfaceDist(spots[11], line[40]))
	}
	want := surfaceDist(spots[0], spots[1])
	for i := 1; i < len(spots); i++ {
		if d := surfaceDist(spots[i-1], spots[i]); math.Abs(d-want) > 0.05*want {
			t.Errorf("gap %d is %.2f, the first is %.2f", i, d, want)
		}
	}
}

// A line too short for everyone gets more rows, on the side the units come
// from, and nobody stands inside anybody else.
func TestFormationRows(t *testing.T) {
	line := []mathx.Vec3{at(0, 0), at(60, 0)}
	units := lineUnits(40, protocol.LayerLand, 0, -200)
	spots := formationSpots(line, lineR, units, formationGround{}, true)
	for i, p := range spots {
		if z := -p.Z; z > 0.5 {
			t.Errorf("unit %d stands %.1f past the line", i, z)
		}
		for j := range i {
			if d := surfaceDist(p, spots[j]); d < 6 {
				t.Errorf("units %d and %d stand %.1f apart, want 6 or more", i, j, d)
			}
		}
	}
}

func TestFormationLayersShareTheLine(t *testing.T) {
	line := []mathx.Vec3{at(0, 0), at(200, 0)}
	units := append(lineUnits(5, protocol.LayerLand, 0, -100), lineUnits(5, protocol.LayerAir, 0, -100)...)
	spots := formationSpots(line, lineR, units, formationGround{}, true)
	for _, half := range [][]mathx.Vec3{spots[:5], spots[5:]} {
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, p := range half {
			lo, hi = min(lo, surfaceDist(p, line[0])), max(hi, surfaceDist(p, line[0]))
		}
		if lo > 0.01 || hi < surfaceDist(line[0], line[1])-0.01 {
			t.Errorf("a layer covers %.1f to %.1f of the line's %.1f", lo, hi, surfaceDist(line[0], line[1]))
		}
	}
}

// Few of the units' straight paths to their spots cross (at random, about a
// quarter do), and who stands in front goes to the front row.
func TestFormationKeepsItsOrder(t *testing.T) {
	var line []mathx.Vec3
	for i := range 80 {
		line = append(line, at(-150+float64(i)*4, 120+40*math.Sin(float64(i)/8)))
	}
	units := lineUnits(60, protocol.LayerLand, 20, -90)
	spots := formationSpots(line, lineR, units, formationGround{}, true)
	side := func(a, b, p mathx.Vec3) bool { return a.Cross(b).Dot(p) > 0 }
	crossings := 0
	for i := range units {
		for j := range i {
			a, b, c, d := units[i].from, spots[i], units[j].from, spots[j]
			if side(a, b, c) != side(a, b, d) && side(c, d, a) != side(c, d, b) {
				crossings++
			}
		}
	}
	if pairs := len(units) * (len(units) - 1) / 2; crossings > pairs/10 {
		t.Errorf("%d of %d pairs of paths cross", crossings, pairs)
	}

	units = lineUnits(20, protocol.LayerLand, 0, -100) // two rows of ten
	spots = formationSpots([]mathx.Vec3{at(0, 100), at(70, 100)}, lineR, units, formationGround{}, true)
	for i := range 10 {
		if front, back := -spots[i+10].Z, -spots[i].Z; front < back+5 {
			t.Errorf("unit %d set out in front of unit %d and ends up at %.0f, the other at %.0f", i+11, i+1, front, back)
		}
	}
}

func TestFormationSingleUnitGoesToTheEnd(t *testing.T) {
	line := []mathx.Vec3{at(0, 0), at(50, 0), at(90, 10)}
	spots := formationSpots(line, lineR, lineUnits(1, protocol.LayerLand, 0, 0), formationGround{}, true)
	if d := surfaceDist(spots[0], line[2]); d > 0.01 {
		t.Fatalf("it stands %.1f from where the line ends", d)
	}
}

func TestFormationDragKeepsTheLine(t *testing.T) {
	var d formationDrag
	for i := range 6000 { // a spiral drawn slowly, 0.5 units at a time
		a := float64(i) * 0.02
		d.add(at(25*math.Cos(a)+float64(i)*0.02, 25*math.Sin(a)))
	}
	if n := len(d.pts); n > formationMaxPts || n < 100 {
		t.Fatalf("%d points kept", n)
	}
	if e := d.pts[len(d.pts)-1].Dist(at(25*math.Cos(5999*0.02)+5999*0.02, 25*math.Sin(5999*0.02))); e > 1e-9 {
		t.Fatalf("the last point is %.2f from the cursor", e)
	}
	if e := d.pts[0].Dist(at(25, 0)); e > 1e-9 {
		t.Fatal("the line lost its start")
	}
}

func TestFormationUnits(t *testing.T) {
	cat := testCatalog()
	end := at(10, 10)
	units := []protocol.UnitState{
		{ID: 1, Def: "raider", Owner: 1, Built: 1, Body: 1, Pos: at(0, 0), OrderQueue: []protocol.OrderState{{Kind: protocol.OrderMove, Body: 1, Pos: end}}},
		{ID: 2, Def: "raider", Owner: 1, Built: 1, Body: 2, Pos: at(0, 0)}, // on another body
		{ID: 3, Def: "bots", Owner: 1, Built: 1, Body: 1, Pos: at(0, 0)},   // a factory
		{ID: 4, Def: "raider", Owner: 1, Built: 1, Body: 1, Pos: at(5, 0)}, // not selected
	}
	got := formationUnits(selection{1, 2, 3}, units, cat, 1, false)
	if len(got) != 1 || got[0].id != 1 || got[0].from != at(0, 0) {
		t.Fatalf("units = %+v, want unit 1 from where it stands", got)
	}
	if got = formationUnits(selection{1, 2, 3}, units, cat, 1, true); got[0].from != end {
		t.Fatal("a queued line should start where the orders before it end")
	}
	cmds := formationCommands(1, got, []mathx.Vec3{at(20, 0)}, 1, true, true)
	if len(cmds) != 1 || cmds[0].Kind != protocol.CmdAttackMove || !cmds[0].Append || len(cmds[0].Units) != 1 || cmds[0].Pos != at(20, 0) {
		t.Fatalf("commands = %+v", cmds)
	}
}

// lineWorld is a world with n units of player 1 on open land, and the
// orders for a line of the given length 150 units away from them.
func lineWorld(t *testing.T, n int, length float64) (*sim.World, []protocol.Command) {
	t.Helper()
	cfg := sim.DefaultConfig()
	cfg.Seed, cfg.Cliffs, cfg.WaterFraction = 3, true, 0.1
	w := sim.New(cfg)
	b := w.Bodies[0]
	up := w.Unit(w.Players[0].Commander).Pos.Norm()
	e1 := up.AnyPerp().Norm()
	e2 := up.Cross(e1)
	dir := func(x, z float64) mathx.Vec3 {
		return up.Scale(b.Radius).Add(e1.Scale(x)).Add(e2.Scale(z)).Norm()
	}
	for i, k := 0, 0; k < n; i++ {
		d := dir(20+float64(i%25)*8, float64(i/25)*8-90)
		if b.Nav.FindPath(protocol.LayerLand, b.Terrain.CellAt(up), b.Terrain.CellAt(d)).Reached {
			w.SpawnUnit(defs.Get(defs.BotRaider), 1, 1, d)
			k++
		}
	}
	var line []mathx.Vec3
	for i := range 100 {
		line = append(line, dir(-150, (float64(i)/99-0.5)*length).Scale(b.Radius))
	}
	td, _ := w.Terrain(1)
	give := LineOrders(w.DefCatalog(), td)
	start := time.Now()
	cmds := give(1, w.Snapshot().Units, line, false)
	t.Logf("working out %d places took %v", n, time.Since(start))
	return w, cmds
}

// crowding returns the smallest distance between two spots and the largest
// from a spot to mid.
func crowding(spots []mathx.Vec3, mid mathx.Vec3) (closest, farthest float64) {
	closest = math.Inf(1)
	for i, p := range spots {
		farthest = max(farthest, surfaceDist(p, mid))
		for j := range i {
			closest = min(closest, surfaceDist(p, spots[j]))
		}
	}
	return closest, farthest
}

// A big army on a very short line stands in a block around it.
func TestFormationShortLines(t *testing.T) {
	for _, n := range []int{2, 40, 120, 500} {
		for _, length := range []float64{0, 5, 20, 60} {
			line := []mathx.Vec3{at(0, 0), at(length/2, 0), at(length, 0)}
			spots := formationSpots(line, lineR, lineUnits(n, protocol.LayerLand, 0, -300), formationGround{}, true)
			closest, farthest := crowding(spots, line[1])
			if limit := 22 * math.Sqrt(float64(n)); closest < 6 || farthest > limit {
				t.Errorf("%d units on a line of %.0f: closest %.1f (want 6), farthest %.0f (want %.0f)", n, length, closest, farthest, limit)
			}
			for _, p := range spots {
				if length > 0 && -p.Z > 0.5 { // without a direction the row lies across the army's way
					t.Errorf("%d units on a line of %.0f: one stands past the line", n, length)
					break
				}
			}
		}
	}
}

// Rings, tight bends and mixed sizes don't put two units on one spot.
func TestFormationAwkwardLines(t *testing.T) {
	curve := func(r, from, to float64) []mathx.Vec3 {
		var out []mathx.Vec3
		for i := range 81 {
			a := from + (to-from)*float64(i)/80
			out = append(out, at(r*math.Cos(a), r*math.Sin(a)))
		}
		return out
	}
	mixed := lineUnits(20, protocol.LayerLand, 0, -200)
	mixed[7].radius = 9 // a commander among Scrappers
	for _, c := range []struct {
		name  string
		line  []mathx.Vec3
		units []formationUnit
		want  float64
	}{
		{"a ring", curve(40, 0, 2*math.Pi), lineUnits(12, protocol.LayerLand, 0, -200), 7},
		{"a ring too small for everyone", curve(40, 0, 2*math.Pi), lineUnits(90, protocol.LayerLand, 0, -200), 5},
		{"the inside of a bend", curve(30, 0, math.Pi), lineUnits(40, protocol.LayerLand, 0, -200), 5},
		{"the outside of a bend", curve(30, 0, math.Pi), lineUnits(40, protocol.LayerLand, 0, 200), 5},
		{"mixed sizes", []mathx.Vec3{at(0, 0), at(60, 0)}, mixed, 12},
	} {
		spots := formationSpots(c.line, lineR, c.units, formationGround{}, true)
		if closest, _ := crowding(spots, c.line[0]); closest < c.want {
			t.Errorf("%s: two units stand %.1f apart, want %.0f", c.name, closest, c.want)
		}
	}
}

// shore is ground with sea wherever wet says so.
func shore(wet func(x, z float64) bool) formationGround {
	ico := planet.NewGeodesic(100)
	td := &protocol.TerrainData{Radius: lineR, Cells: ico.Verts, Neighbors: ico.Neighbors, Triangles: ico.Triangles, Water: make([]bool, len(ico.Verts))}
	for i, c := range ico.Verts {
		td.Water[i] = c.Y > 0 && wet(c.X/c.Y*lineR, -c.Z/c.Y*lineR)
	}
	return formationGround{td: td, loc: geo.NewLocator(td.Cells, td.Neighbors, td.Triangles)}
}

// Nobody is sent into the water while there is land by the line, and where
// there is none everybody still gets a place.
func TestFormationWater(t *testing.T) {
	line := []mathx.Vec3{at(-100, 0), at(100, 0)}
	for _, c := range []struct {
		name string
		wet  func(x, z float64) bool
		dry  bool
	}{
		{"the line ends in the sea", func(x, z float64) bool { return x > 40 }, true},
		{"a lake across the line", func(x, z float64) bool { return math.Abs(x) < 30 }, true},
		{"a lagoon behind it", func(x, z float64) bool { return z < -12 }, true},
		{"the line lies in the sea", func(x, z float64) bool { return z > -25 }, true},
		{"sea everywhere", func(x, z float64) bool { return true }, false},
	} {
		g := shore(c.wet)
		for _, n := range []int{7, 46} {
			spots := formationSpots(line, lineR, lineUnits(n, protocol.LayerLand, 0, -200), g, true)
			if len(spots) != n {
				t.Fatalf("%s: %d places for %d units", c.name, len(spots), n)
			}
			swim, hint := 0, int32(0)
			for _, p := range spots {
				if !g.stands(protocol.LayerLand, p.Norm(), &hint) {
					swim++
				}
			}
			if c.dry && swim > 0 {
				t.Errorf("%s: %d of %d units are sent into the sea", c.name, swim, n)
			}
			if closest, _ := crowding(spots, line[0]); closest < 5 {
				t.Errorf("%s: two of %d units stand %.1f apart", c.name, n, closest)
			}
		}
	}
}

// Whatever ends the game or cancels the line leaves nothing of it behind.
func TestFormationDropped(t *testing.T) {
	in := inputState{line: formationDrag{on: true, shown: true}, rightHold: rightHold{active: true, dragged: true}}
	in.enterSpectator()
	if in.line.on || in.line.shown || in.rightHold.release() {
		t.Fatal("a line outlived the player")
	}
}

// The whole way: a drawn line goes through the simulation, and every unit
// ends up on its own spot.
func TestFormationArrives(t *testing.T) {
	for _, c := range []struct {
		n      int
		length float64
	}{{30, 300}, {120, 200}} {
		w, cmds := lineWorld(t, c.n, c.length)
		if len(cmds) != c.n {
			t.Fatalf("%d orders for %d units", len(cmds), c.n)
		}
		w.Step(cmds)
		for range 60 * sim.TickRate {
			w.Step(nil)
		}
		late := 0
		for _, cmd := range cmds {
			u := w.Unit(cmd.Units[0])
			if len(u.Orders) > 0 || surfaceDist(u.Pos, cmd.Pos)*w.Bodies[0].Radius/lineR > 4 {
				late++
			}
		}
		if late > c.n/20 {
			t.Errorf("%d of %d units are not on their spots after a minute", late, c.n)
		}
	}
}

// The preview (assign off) runs every frame while a line is drawn, the rest once.
func BenchmarkFormation500(b *testing.B) {
	for _, assign := range []bool{false, true} {
		b.Run(fmt.Sprintf("assign=%v", assign), func(b *testing.B) { benchFormation(b, assign) })
	}
}

// A plan that is kept while the line is held says what a new one would, also
// when the army, its side or the line has changed.
func TestLinePlanKeepsUp(t *testing.T) {
	line := []mathx.Vec3{at(-100, 0), at(0, 20), at(100, 0)}
	south, north := lineUnits(300, protocol.LayerLand, 0, -200), lineUnits(300, protocol.LayerLand, 0, 200)
	mixed := append(lineUnits(40, protocol.LayerAir, 0, -200), south[:60]...)
	wide := slices.Clone(south)
	wide[7].radius = 9
	longer := append(slices.Clone(line), at(200, 0))
	ground := shore(func(x, z float64) bool { return math.Abs(x-50) < 20 })
	var plan linePlan
	for i, c := range []struct {
		line  []mathx.Vec3
		units []formationUnit
	}{{line, south}, {line, south}, {line, south[:299]}, {line, north}, {longer, north}, {longer, wide}, {longer, mixed}, {line, mixed[:1]}, {line, mixed}} {
		got := plan.spots(c.line, lineR, c.units, ground, false)
		if want := formationSpots(c.line, lineR, c.units, ground, false); !slices.Equal(got, want) {
			t.Errorf("case %d: the kept plan has other places than a new one", i)
		}
	}
	was := &plan.layers[protocol.LayerLand].places[0]
	moved := slices.Clone(mixed)
	for i := range moved {
		moved[i].from = at(float64(i), -150)
	}
	if plan.spots(line, lineR, moved, ground, false); &plan.layers[protocol.LayerLand].places[0] != was {
		t.Error("the places were looked for again though the army only marched")
	}
}

func benchFormation(b *testing.B, assign bool) {
	units := lineUnits(500, protocol.LayerLand, 0, -200)
	ground := shore(func(x, z float64) bool { return math.Abs(x-50) < 20 })
	var line []mathx.Vec3
	for i := range 200 {
		line = append(line, at(-300+float64(i)*3, 60*math.Sin(float64(i)/20)))
	}
	for b.Loop() {
		formationSpots(line, lineR, units, ground, assign)
	}
}
