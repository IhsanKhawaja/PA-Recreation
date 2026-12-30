package nav

import (
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

const (
	land  = protocol.LayerLand
	naval = protocol.LayerNaval
	air   = protocol.LayerAir
)

// capMesh builds a level-n icosphere where water[i] = isWater(cell direction).
func capMesh(level int, isWater func(mathx.Vec3) bool) *Mesh {
	ico := planet.NewIcosphere(level)
	water := make([]bool, len(ico.Verts))
	for i, v := range ico.Verts {
		water[i] = isWater(v)
	}
	return New(ico.Verts, ico.Neighbors, water, nil)
}

// rotZ rotates the +X axis by angle a around +Z.
func rotZ(a float64) mathx.Vec3 { return mathx.V3(math.Cos(a), math.Sin(a), 0) }

// inCap reports whether v is within angle r of center c.
func inCap(v, c mathx.Vec3, r float64) bool { return v.AngleTo(c) < r }

// checkPath verifies the invariants every path must satisfy on a surface layer:
// raw cells are passable and adjacent, every smoothed segment is passable
// along its whole great circle (sampled finer than nav itself does), and the
// path ends at the last raw cell.
func checkPath(t *testing.T, m *Mesh, layer protocol.Layer, from int32, p Path) {
	t.Helper()
	g := m.graph(layer)
	if len(p.Cells) == 0 {
		t.Fatalf("empty raw path")
	}
	if p.Cells[0] != from {
		t.Fatalf("raw path starts at %d, want %d", p.Cells[0], from)
	}
	for k, c := range p.Cells {
		if k == 0 && !g.passable[c] {
			continue // impassable start is allowed (substituted)
		}
		if !g.passable[c] {
			t.Fatalf("raw path cell %d (step %d) is impassable for %v", c, k, layer)
		}
		// Step 0->1 out of an impassable start jumps to the nearest passable
		// cell, which need not be adjacent.
		if k > 1 || k == 1 && g.passable[from] {
			if !contains(m.neighbors[p.Cells[k-1]], c) {
				t.Fatalf("raw path steps %d -> %d are not neighbors", p.Cells[k-1], c)
			}
		}
	}
	if n := len(p.Waypoints); n == 0 && len(p.Cells) > 1 || n > 0 && p.Waypoints[n-1] != p.Cells[len(p.Cells)-1] {
		t.Fatalf("waypoints %v do not end at last raw cell %d", p.Waypoints, p.Cells[len(p.Cells)-1])
	}
	prev := from
	for k, w := range p.Waypoints {
		if k == 0 && !g.passable[from] {
			prev = w // segment out of an impassable start is not checked
			continue
		}
		a, b := m.cells[prev], m.cells[w]
		steps := int(math.Ceil(a.AngleTo(b)/checkStep)) + 1
		for s := 0; s <= steps; s++ {
			c := m.loc.Nearest(a.Slerp(b, float64(s)/float64(steps)))
			if !g.passable[c] {
				t.Fatalf("segment %d->%d crosses impassable cell %d for %v", prev, w, c, layer)
			}
		}
		prev = w
	}
}

// checkStep is the test's own sampling step for segments (radians), about
// 1/15 of a level-5 cell edge, independent of nav's exact cell walk.
const checkStep = 0.002

func contains(s []int32, v int32) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// A lake sits on the straight line between two land cells; the land path must
// go around it and never touch water.
func TestLandPathAroundLake(t *testing.T) {
	lake := mathx.V3(1, 0, 0)
	m := capMesh(5, func(v mathx.Vec3) bool { return inCap(v, lake, 0.5) })
	from, to := m.loc.Nearest(rotZ(-0.8)), m.loc.Nearest(rotZ(0.8))

	p := m.FindPath(land, from, to)
	if !p.Reached {
		t.Fatalf("goal should be reachable")
	}
	checkPath(t, m, land, from, p)
	if p.Waypoints[len(p.Waypoints)-1] != to {
		t.Fatalf("path ends at %d, want %d", p.Waypoints[len(p.Waypoints)-1], to)
	}
	if len(p.Waypoints) < 2 {
		t.Fatalf("straight line crosses the lake, so a detour waypoint is needed: %v", p.Waypoints)
	}
	if len(p.Waypoints) >= len(p.Cells)/2 {
		t.Errorf("smoothing barely helped: %d waypoints from %d cells", len(p.Waypoints), len(p.Cells))
	}
}

// The mirror image: a naval unit sails around a landmass.
func TestNavalPathAroundLandmass(t *testing.T) {
	island := mathx.V3(1, 0, 0)
	m := capMesh(5, func(v mathx.Vec3) bool { return !inCap(v, island, 0.5) })
	from, to := m.loc.Nearest(rotZ(-0.8)), m.loc.Nearest(rotZ(0.8))

	p := m.FindPath(naval, from, to)
	if !p.Reached {
		t.Fatalf("goal should be reachable")
	}
	checkPath(t, m, naval, from, p)
	if len(p.Waypoints) < 2 {
		t.Fatalf("straight line crosses the island, so a detour waypoint is needed: %v", p.Waypoints)
	}
}

// Two landmasses separated by ocean: a land unit ordered onto the other
// continent goes to the closest cell of its own continent instead.
func TestUnreachableGoesToClosestReachable(t *testing.T) {
	west, east := rotZ(-0.6), rotZ(0.6)
	m := capMesh(5, func(v mathx.Vec3) bool { return !inCap(v, west, 0.45) && !inCap(v, east, 0.45) })
	if got := m.NumComponents(land); got != 2 {
		t.Fatalf("%d land components, want 2", got)
	}
	from, to := m.loc.Nearest(west), m.loc.Nearest(east)
	if m.Reachable(land, from, to) {
		t.Fatalf("continents should not be connected")
	}

	p := m.FindPath(land, from, to)
	if p.Reached {
		t.Fatalf("Reached = true for an unreachable goal")
	}
	checkPath(t, m, land, from, p)

	// Brute force: the closest cell to the goal within the start's component.
	want, bestDot := int32(-1), math.Inf(-1)
	for i := range m.cells {
		c := int32(i)
		if m.Component(land, c) == m.Component(land, from) {
			if d := m.cells[c].Dot(m.cells[to]); d > bestDot {
				want, bestDot = c, d
			}
		}
	}
	if got := p.Waypoints[len(p.Waypoints)-1]; got != want {
		t.Fatalf("path ends at %d, want closest reachable %d", got, want)
	}

	// Ordering a land unit into the sea also falls back.
	sea := m.loc.Nearest(mathx.V3(0, 0, 1))
	p = m.FindPath(land, from, sea)
	if p.Reached {
		t.Fatalf("Reached = true for a water goal on the land layer")
	}
	checkPath(t, m, land, from, p)
}

// A land unit standing on a water cell (e.g. pushed onto the shore) still gets
// a path: it first steps to the nearest land cell.
func TestImpassableStart(t *testing.T) {
	lake := mathx.V3(1, 0, 0)
	m := capMesh(4, func(v mathx.Vec3) bool { return inCap(v, lake, 0.3) })
	from := m.loc.Nearest(rotZ(0.25)) // inside the lake, near its edge
	if m.Passable(land, from) {
		t.Fatalf("test setup: start should be water")
	}
	to := m.loc.Nearest(rotZ(1.2))
	p := m.FindPath(land, from, to)
	if !p.Reached {
		t.Fatalf("goal should be reachable")
	}
	checkPath(t, m, land, from, p)
	if !m.Passable(land, p.Waypoints[0]) {
		t.Fatalf("first waypoint %d is water", p.Waypoints[0])
	}
}

func TestNoPassableCells(t *testing.T) {
	m := capMesh(3, func(mathx.Vec3) bool { return false }) // all land
	p := m.FindPath(naval, 0, 5)
	if p.Reached || len(p.Waypoints) != 0 {
		t.Fatalf("naval path on an all-land planet: %+v", p)
	}
}

func TestAirNeverPaths(t *testing.T) {
	m := capMesh(4, func(v mathx.Vec3) bool { return inCap(v, mathx.V3(1, 0, 0), 0.5) })
	from, to := m.loc.Nearest(rotZ(-0.8)), m.loc.Nearest(rotZ(0.8))
	p := m.FindPath(air, from, to)
	if !p.Reached || !reflect.DeepEqual(p.Waypoints, []int32{to}) || p.Cells != nil {
		t.Fatalf("air path = %+v, want straight to %d", p, to)
	}
	if !m.Passable(air, m.loc.Nearest(mathx.V3(1, 0, 0))) || !m.Reachable(air, from, to) {
		t.Fatalf("air should be able to go anywhere")
	}
}

func TestSameCell(t *testing.T) {
	m := capMesh(3, func(mathx.Vec3) bool { return false })
	p := m.FindPath(land, 7, 7)
	if !p.Reached || len(p.Waypoints) != 0 || !reflect.DeepEqual(p.Cells, []int32{7}) {
		t.Fatalf("same-cell path = %+v", p)
	}
}

// On open ground, smoothing collapses a long cell chain to a few waypoints
// (at most maxSegment apart).
func TestSmoothingOpenGround(t *testing.T) {
	m := capMesh(5, func(mathx.Vec3) bool { return false })
	from, to := m.loc.Nearest(rotZ(0)), m.loc.Nearest(rotZ(2.5))
	p := m.FindPath(land, from, to)
	checkPath(t, m, land, from, p)
	if len(p.Waypoints) > 2 {
		t.Fatalf("%d waypoints on open ground over 2.5 rad, want <= 2 (%d raw cells)", len(p.Waypoints), len(p.Cells))
	}
}

// A* must be optimal over the cell graph: compare its cost with Dijkstra.
func TestAStarOptimal(t *testing.T) {
	pl := planet.Generate(rand.New(rand.NewPCG(4, 5)), planet.Params{Radius: 500, Subdiv: 4, WaterFraction: 0.35})
	m := FromPlanet(pl)
	rng := rand.New(rand.NewPCG(9, 9))
	for range 30 {
		a, b := randomPair(rng, m, land)
		if a < 0 {
			continue
		}
		got := pathCost(m, m.astar(newSearch(len(m.cells)), &m.land, a, b, 0))
		want := dijkstra(m, &m.land, a, b)
		if math.Abs(got-want) > 1e-9 {
			t.Fatalf("A* %d->%d cost %v, Dijkstra %v", a, b, got, want)
		}
	}
}

func pathCost(m *Mesh, cells []int32) float64 {
	var c float64
	for k := 1; k < len(cells); k++ {
		c += arc(m.cells[cells[k-1]], m.cells[cells[k]])
	}
	return c
}

func dijkstra(m *Mesh, g *layerGraph, a, b int32) float64 {
	dist := make([]float64, len(m.cells))
	done := make([]bool, len(m.cells))
	for i := range dist {
		dist[i] = math.Inf(1)
	}
	dist[a] = 0
	for {
		c, best := int32(-1), math.Inf(1)
		for i, d := range dist {
			if !done[i] && d < best {
				c, best = int32(i), d
			}
		}
		if c < 0 || c == b {
			return dist[b]
		}
		done[c] = true
		for _, nb := range m.neighbors[c] {
			if g.passable[nb] {
				dist[nb] = min(dist[nb], dist[c]+arc(m.cells[c], m.cells[nb]))
			}
		}
	}
}

// randomPair picks two passable cells in the same component (or -1, -1).
func randomPair(rng *rand.Rand, m *Mesh, layer protocol.Layer) (int32, int32) {
	for range 1000 {
		a, b := int32(rng.IntN(len(m.cells))), int32(rng.IntN(len(m.cells)))
		if m.Reachable(layer, a, b) {
			return a, b
		}
	}
	return -1, -1
}

// Random orders on generated planets: every path satisfies the invariants,
// and Reached agrees with the component labels.
func TestGeneratedPlanets(t *testing.T) {
	for seed := uint64(1); seed <= 6; seed++ {
		pl := planet.Generate(rand.New(rand.NewPCG(seed, seed+1)), planet.Params{Radius: 500, Subdiv: 5, WaterFraction: 0.35, MetalSpots: 24})
		m := FromPlanet(pl)
		rng := rand.New(rand.NewPCG(seed, 77))
		for range 100 {
			for _, layer := range []protocol.Layer{land, naval} {
				a, b := int32(rng.IntN(len(m.cells))), int32(rng.IntN(len(m.cells)))
				p := m.FindPath(layer, a, b)
				// From an impassable start, Reached depends on the substituted start; skip.
				if m.Passable(layer, a) && p.Reached != m.Reachable(layer, a, b) {
					t.Fatalf("seed %d %v %d->%d: Reached=%v but Reachable=%v", seed, layer, a, b, p.Reached, m.Reachable(layer, a, b))
				}
				checkPath(t, m, layer, a, p)
			}
		}
	}
}

// Same inputs give identical paths, from a reused mesh and from a fresh one.
func TestDeterministic(t *testing.T) {
	gen := func() *Mesh {
		return FromPlanet(planet.Generate(rand.New(rand.NewPCG(1, 2)), planet.Params{Radius: 500, Subdiv: 5, WaterFraction: 0.35}))
	}
	m1, m2 := gen(), gen()
	rng := rand.New(rand.NewPCG(3, 3))
	for range 50 {
		a, b := int32(rng.IntN(len(m1.cells))), int32(rng.IntN(len(m1.cells)))
		for _, layer := range []protocol.Layer{land, naval} {
			p1 := m1.FindPath(layer, a, b)
			p1again := m1.FindPath(layer, a, b)
			p2 := m2.FindPath(layer, a, b)
			if !reflect.DeepEqual(p1, p1again) || !reflect.DeepEqual(p1, p2) {
				t.Fatalf("%v %d->%d not deterministic", layer, a, b)
			}
		}
	}
}

// On a perfectly symmetric all-land sphere many shortest paths tie; the chosen
// one must be fixed (ties broken by cell index), not depend on history.
func TestTiesBrokenByIndex(t *testing.T) {
	m := capMesh(3, func(mathx.Vec3) bool { return false })
	// Warm the scratch buffers with unrelated searches first.
	m.FindPath(land, 100, 400)
	m.FindPath(land, 3, 600)
	got := m.FindPath(land, 0, 3)

	fresh := capMesh(3, func(mathx.Vec3) bool { return false })
	want := fresh.FindPath(land, 0, 3)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("history changed the tie-break: %v vs %v", got.Cells, want.Cells)
	}
}

func TestComponentLabels(t *testing.T) {
	pl := planet.Generate(rand.New(rand.NewPCG(1, 2)), planet.Params{Radius: 500, Subdiv: 5, WaterFraction: 0.35})
	m := FromPlanet(pl)
	for _, layer := range []protocol.Layer{land, naval} {
		g := m.graph(layer)
		for c, nbs := range m.neighbors {
			if !g.passable[c] {
				if g.comp[c] != NoComponent {
					t.Fatalf("%v: impassable cell %d labelled %d", layer, c, g.comp[c])
				}
				continue
			}
			if g.comp[c] < 0 || g.comp[c] >= g.ncomp {
				t.Fatalf("%v: cell %d has label %d of %d", layer, c, g.comp[c], g.ncomp)
			}
			for _, nb := range nbs {
				if g.passable[nb] && g.comp[nb] != g.comp[c] {
					t.Fatalf("%v: neighbors %d,%d in different components", layer, c, nb)
				}
			}
		}
	}
}

// worstCase returns the land cell pair on seed 1 / level 5 that is farthest
// apart while still connected: the near-antipodal worst case for A*.
func worstCase(tb testing.TB) (*Mesh, int32, int32) {
	tb.Helper()
	pl := planet.Generate(rand.New(rand.NewPCG(1, 2)), planet.Params{Radius: 500, Subdiv: 5, WaterFraction: 0.35, MetalSpots: 24})
	m := FromPlanet(pl)
	from := m.loc.Nearest(mathx.V3(0, 1, 0))
	from = m.closestIn(&m.land, m.cells[from], func(int32) bool { return true })
	comp := m.land.comp[from]
	to := m.closestIn(&m.land, m.cells[from].Neg(), func(c int32) bool { return m.land.comp[c] == comp })
	return m, from, to
}

func BenchmarkFindPathWorstCase(b *testing.B) {
	m, from, to := worstCase(b)
	for b.Loop() {
		m.FindPath(land, from, to)
	}
	b.ReportMetric(m.cells[from].AngleTo(m.cells[to])*180/math.Pi, "deg")
}

func BenchmarkAStarWorstCase(b *testing.B) {
	m, from, to := worstCase(b)
	for b.Loop() {
		m.astar(newSearch(len(m.cells)), &m.land, from, to, 0)
	}
}

func BenchmarkNewMesh(b *testing.B) {
	pl := planet.Generate(rand.New(rand.NewPCG(1, 2)), planet.Params{Radius: 500, Subdiv: 5, WaterFraction: 0.35})
	for b.Loop() {
		FromPlanet(pl)
	}
}

// T2: worst-case A* on the default home planet (frequency 45), smooth and
// with cliffs, so the cost cliffs add is measured on the same terrain size.
func worstCaseFreq45(tb testing.TB, cliffs bool) (*Mesh, int32, int32) {
	tb.Helper()
	pl := planet.Generate(rand.New(rand.NewPCG(1, 2)), planet.Params{Radius: 500, Freq: 45, WaterFraction: 0.35, MetalSpots: 24, Cliffs: cliffs})
	m := FromPlanet(pl)
	from := m.loc.Nearest(mathx.V3(0, 1, 0))
	from = m.closestIn(&m.land, m.cells[from], func(int32) bool { return true })
	comp := m.land.comp[from]
	to := m.closestIn(&m.land, m.cells[from].Neg(), func(c int32) bool { return m.land.comp[c] == comp })
	return m, from, to
}

func BenchmarkFindPathFreq45Smooth(b *testing.B) {
	m, from, to := worstCaseFreq45(b, false)
	for b.Loop() {
		m.FindPath(land, from, to)
	}
}

func BenchmarkFindPathFreq45Cliffs(b *testing.B) {
	m, from, to := worstCaseFreq45(b, true)
	for b.Loop() {
		m.FindPath(land, from, to)
	}
}

// T2: cliff cells are impassable for land, naval stays the water, air and
// orbital ignore both.
func TestCliffPassability(t *testing.T) {
	pl := planet.Generate(rand.New(rand.NewPCG(3, 4)), planet.Params{Radius: 500, Subdiv: 5, WaterFraction: 0.35, MetalSpots: 24, Cliffs: true})
	m := FromPlanet(pl)
	if pl.CliffCount() == 0 {
		t.Fatal("no cliffs generated")
	}
	for i := range pl.Cells {
		c := int32(i)
		if m.Passable(land, c) != pl.Walkable(c) {
			t.Fatalf("cell %d: land passable %v, walkable %v", c, m.Passable(land, c), pl.Walkable(c))
		}
		if m.Passable(protocol.LayerNaval, c) != pl.Water[c] {
			t.Fatalf("cell %d: naval passability differs from water", c)
		}
		if !m.Passable(protocol.LayerAir, c) || !m.Passable(protocol.LayerOrbital, c) {
			t.Fatalf("cell %d: air/orbital blocked", c)
		}
	}
}

// Searches running at the same time each find what they would find alone.
func TestFindPathConcurrent(t *testing.T) {
	pl := planet.Generate(rand.New(rand.NewPCG(3, 4)), planet.Params{Radius: 500, Freq: 30, WaterFraction: 0.35, MetalSpots: 8})
	m := FromPlanet(pl)
	n := int32(m.NumCells())
	type job struct{ from, to int32 }
	rng := rand.New(rand.NewPCG(5, 6))
	jobs := make([]job, 200)
	want := make([]Path, len(jobs))
	for i := range jobs {
		jobs[i] = job{rng.Int32N(n), []int32{7, 1234 % n, rng.Int32N(n)}[i%3]} // shared goals too
		want[i] = m.FindPath(protocol.LayerLand, jobs[i].from, jobs[i].to)
	}
	got := make([]Path, len(jobs))
	var wg sync.WaitGroup
	for w := range 8 {
		wg.Go(func() {
			for i := w; i < len(jobs); i += 8 {
				got[i] = m.FindPath(protocol.LayerLand, jobs[i].from, jobs[i].to)
			}
		})
	}
	wg.Wait()
	for i := range jobs {
		if !slices.Equal(got[i].Waypoints, want[i].Waypoints) || !slices.Equal(got[i].Cells, want[i].Cells) || got[i].Reached != want[i].Reached {
			t.Fatalf("path %d differs", i)
		}
	}
}
