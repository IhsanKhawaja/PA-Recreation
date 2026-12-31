package nav

import (
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

const bodyRadius = 500.0

// plain is an all-land mesh with the game's cell size.
func plain() *Mesh {
	pl := planet.Generate(rand.New(rand.NewPCG(1, 2)), planet.Params{Radius: bodyRadius, Freq: 45, WaterFraction: 0.35})
	for i := range pl.Water {
		pl.Water[i] = false
	}
	return FromPlanet(pl)
}

// on is the place x and y world units from the middle of the plain.
func on(x, y float64) mathx.Vec3 { return mathx.V3(x/bodyRadius, y/bodyRadius, 1).Norm() }

func (m *Mesh) wayOf(from, to mathx.Vec3, size float64) []mathx.Vec3 {
	p := m.Plan(Goal{Layer: land, At: to, Cell: m.loc.Nearest(to), Size: size}, []Start{{from, m.loc.Nearest(from)}})
	defer p.Release()
	return p.Way(0).Points
}

// tightest is the least room along a way, and how long it is.
func tightest(from mathx.Vec3, way []mathx.Vec3, blocks []Block) (room, length float64) {
	room = math.Inf(1)
	for _, to := range way {
		length += from.AngleTo(to) * bodyRadius
		for k := range 200 {
			p := from.Slerp(to, float64(k)/200)
			for _, b := range blocks {
				room = min(room, p.Dist(b.At)*bodyRadius-b.R)
			}
		}
		from = to
	}
	return room, length
}

// base is n rows of buildings of radius 8 with streets wide between their edges.
func base(n int, wide float64) (out []Block) {
	for i := range n {
		for j := range n {
			step := 16 + wide
			out = append(out, Block{uint32(len(out) + 1), on((float64(i)-float64(n-1)/2)*step, (float64(j)-float64(n-1)/2)*step), 8})
		}
	}
	return out
}

// A small unit walks through a base with narrow streets, down the middle of them, and a large
// one around it.
func TestWayThroughStreets(t *testing.T) {
	m := plain()
	blocks := base(8, 9)
	m.SetBlocks(bodyRadius, blocks)
	from, to := on(-140, 3), on(140, -5)
	room, length := tightest(from, m.wayOf(from, to, 4), blocks)
	if room < 3 || length > 1.15*280 {
		t.Errorf("a unit of radius 4: a way of %.0f for 280, with %.1f of room", length, room)
	}
	room, length = tightest(from, m.wayOf(from, to, 20), blocks)
	if room < 18 || length < 300 {
		t.Errorf("a unit of radius 20: a way of %.0f, with %.1f of room", length, room)
	}
}

// A row of walls is closed though a unit's middle would fit between two of them, and
// somebody walled in all round gets a way all the same.
func TestWallsAreClosed(t *testing.T) {
	m := plain()
	var row, ring []Block
	for i := range 20 {
		row = append(row, Block{uint32(i + 1), on(0, float64(i)*8.6-82), 4})
		s, c := math.Sincos(float64(i) * math.Pi / 10)
		ring = append(ring, Block{uint32(i + 1), on(26*c, 26*s), 4})
	}
	from, to := on(-60, 0), on(60, 0)
	m.SetBlocks(bodyRadius, row)
	if room, _ := tightest(from, m.wayOf(from, to, 3), row); room < 2.5 {
		t.Errorf("the way goes through the wall, %.1f from it", room)
	}
	m.SetBlocks(bodyRadius, ring)
	if way := m.wayOf(on(0, 0), to, 3); len(way) == 0 || way[len(way)-1] != to {
		t.Errorf("no way out of the ring: %v", way)
	}
	m.SetBlocks(bodyRadius, nil)
	if way := m.wayOf(from, to, 3); len(way) != 1 {
		t.Errorf("%d waypoints on open ground, once the walls are gone", len(way))
	}
}

// The ways depend on the buildings there are, not on the order in which they came and went.
func TestStreetsForgetTheirHistory(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	var blocks []Block
	for i := range 60 {
		blocks = append(blocks, Block{uint32(i + 1), on(r.Float64()*240-120, r.Float64()*240-120), 4 + 10*r.Float64()})
	}
	a, b := plain(), plain()
	left := slices.Clone(blocks[:40])
	a.SetBlocks(bodyRadius, left)
	now := []Block{}
	for _, i := range r.Perm(60) { // one by one, and then those that a doesn't have go again
		now = append(now, blocks[i])
		b.SetBlocks(bodyRadius, now)
	}
	for i := 59; i >= 40; i-- {
		now = slices.DeleteFunc(now, func(q Block) bool { return q.ID == uint32(i+1) })
		b.SetBlocks(bodyRadius, now)
	}
	for range 100 {
		from, to, size := on(r.Float64()*400-200, r.Float64()*400-200), on(r.Float64()*400-200, r.Float64()*400-200), 3+20*r.Float64()
		if x, y := a.wayOf(from, to, size), b.wayOf(from, to, size); !reflect.DeepEqual(x, y) {
			t.Fatalf("two ways from %v to %v: %v and %v", from, to, x, y)
		}
	}
}

// Every node of the lattice knows its neighbors, and they know it, at the same distance.
func TestLatticeHoldsTogether(t *testing.T) {
	m := plain()
	m.SetBlocks(bodyRadius, base(4, 12))
	s := m.streets
	n := int32(len(m.cells))
	nodes := make([]int32, 0, m.nodes())
	for i := range n {
		nodes = append(nodes, i)
	}
	count := func(slot int32, c int) {
		for j := range int32(c) {
			nodes = append(nodes, n+slot*int32(s.page)+j)
		}
	}
	for _, sl := range s.edgeSlot {
		if sl >= 0 {
			count(sl, s.k-1)
		}
	}
	for _, sl := range s.triSlot {
		if sl >= 0 {
			count(sl, len(s.coord))
		}
	}
	if len(nodes) < int(n)+500 {
		t.Fatalf("setup: only %d nodes beside the cells", len(nodes)-int(n))
	}
	var to, back [8]int32
	var far, near [8]float64
	for _, i := range nodes {
		for k, nb := range to[:m.around(i, &to, &far)] {
			c := m.around(nb, &back, &near)
			q := slices.Index(back[:c], i)
			if q < 0 || math.Abs(near[q]-far[k]) > 1e-6 {
				t.Fatalf("node %d is next to %d, but not the other way round", i, nb)
			}
			if i >= n && far[k]*bodyRadius > 2*latticeStep {
				t.Fatalf("nodes %d and %d are %.1f apart", i, nb, far[k]*bodyRadius)
			}
		}
	}
}

// An army shares a search, and each of it still gets as short a way as on its own.
func TestArmySharesASearch(t *testing.T) {
	m := plain()
	blocks := base(6, 10)
	m.SetBlocks(bodyRadius, blocks)
	r := rand.New(rand.NewPCG(5, 6))
	var starts []Start
	for range 50 {
		p := on(-130-60*r.Float64(), 80*r.Float64()-40)
		starts = append(starts, Start{p, m.loc.Nearest(p)})
	}
	to := on(150, 10)
	p := m.Plan(Goal{Layer: land, At: to, Cell: m.loc.Nearest(to), Size: 4.5}, starts)
	defer p.Release()
	for i, st := range starts {
		_, all := tightest(st.At, p.Way(i).Points, nil)
		if _, one := tightest(st.At, m.wayOf(st.At, to, 4.5), nil); math.Abs(all-one) > 0.03*one {
			t.Errorf("start %d: a way of %.0f in the army, %.0f alone", i, all, one)
		}
	}
}

func BenchmarkBuildingAdded(b *testing.B) {
	m := plain()
	blocks := base(8, 9)
	for i := 0; b.Loop(); i++ {
		m.SetBlocks(bodyRadius, blocks[:len(blocks)-i%2])
	}
}

func BenchmarkPlanThroughBase(b *testing.B) {
	m := plain()
	m.SetBlocks(bodyRadius, base(8, 9))
	for b.Loop() {
		m.wayOf(on(-140, 3), on(140, -5), 4)
	}
}
