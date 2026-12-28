package client

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// forest is a square of trees 6 apart on top of a planet of radius 500.
func forest(n int) *flora {
	var plants []lookgen.Plant
	for i := range n {
		for j := range n {
			d := mathx.V3(float64(i-n/2)*6, 500, float64(j-n/2)*6).Norm()
			plants = append(plants, lookgen.Plant{Pos: d.Scale(500), Up: d, Size: 10, Wide: 1})
		}
	}
	return newFlora(plants, QualityHigh)
}

func siteView(id protocol.EntityID, kind protocol.DefKind, r, built, speed float64) unitView {
	up := mathx.V3(0, 1, 0)
	return unitView{state: protocol.UnitState{ID: id, Body: 1, Built: built}, info: protocol.DefInfo{Kind: kind, Radius: r, Layer: protocol.LayerLand},
		ground: up.Scale(500), up: up, xform: modelFrame(up.Scale(500), up, mathx.V3(0, 0, 1), r, 1), speed: speed}
}

func standing(f *flora, within float64) (in, out int) {
	for i, p := range f.plants {
		if f.gone[i] {
			continue
		}
		if p.Pos.Dist(mathx.V3(0, 500, 0)) < within {
			in++
		} else {
			out++
		}
	}
	return in, out
}

func TestSiteIsCleared(t *testing.T) {
	f := forest(21)
	f.clearSites(nil, 1, mathx.Vec3{}) // the match has begun
	_, before := standing(f, 25)
	v := []unitView{siteView(7, protocol.DefStructure, 15, 0, 0)}
	if !f.clearSites(v, 1, mathx.Vec3{}) {
		t.Fatal("a new building did not clear its site")
	}
	in, out := standing(f, 15)
	if in != 0 || out < before {
		t.Fatalf("%d plants left on the site, %d of %d around it", in, out, before)
	}
	if len(f.falls) == 0 {
		t.Fatal("nothing falls")
	}
	for _, x := range f.falls {
		p := f.plants[x.plant].Pos
		if away := p.Sub(mathx.V3(0, 500, 0)); away.Len() > 1 && x.dir.Dot(away) <= 0 {
			t.Fatalf("a tree at %v falls toward the building", p)
		}
	}
	if f.clearSites(v, 1, mathx.Vec3{}) {
		t.Fatal("the same building cleared its site twice")
	}
	// They fall, lie and go, and are never drawn out of the ground's reach.
	fx, drawn := newLookFX(QualityHigh), 0
	for range 60 * 6 {
		f.step(fx, 1, 1.0/60, func(p *lookgen.Plant, _ rl.Matrix) { drawn++ })
	}
	if len(f.falls) != 0 || drawn == 0 {
		t.Fatalf("%d plants still falling after six seconds, %d drawn", len(f.falls), drawn)
	}
}

func TestOldBuildingsStandInTheClear(t *testing.T) {
	for name, start := range map[string]bool{"at the start": false, "finished out of sight": true} {
		f := forest(21)
		if start {
			f.clearSites(nil, 1, mathx.Vec3{})
		}
		f.clearSites([]unitView{siteView(7, protocol.DefStructure, 15, 1, 0)}, 1, mathx.Vec3{})
		if in, _ := standing(f, 15); in != 0 || len(f.falls) != 0 {
			t.Errorf("%s: %d plants on the site, %d falling", name, in, len(f.falls))
		}
	}
}

func TestUnitsKnockTreesOver(t *testing.T) {
	f := forest(21)
	f.clearSites(nil, 1, mathx.Vec3{})
	f.clearSites([]unitView{siteView(3, protocol.DefUnit, 6, 1, 0)}, 1, mathx.Vec3{}) // parked
	if len(f.falls) != 0 {
		t.Fatal("a parked unit knocked a tree over")
	}
	f.clearSites([]unitView{siteView(3, protocol.DefUnit, 6, 1, 10)}, 1, mathx.Vec3{})
	if n := len(f.falls); n == 0 || n > 5 {
		t.Fatalf("driving into the trees knocked over %d", n)
	}
	for _, x := range f.falls {
		if x.dir.Z < 0 {
			t.Fatal("a tree fell back over the unit")
		}
	}
}

// The edge of sight is drawn where blended cells pass half: a lone hole or
// spur is smoothed away, a real edge stays within a cell of where it is.
func TestSoftCells(t *testing.T) {
	ts := tileTerrain(t, 5, 10)
	in := make([]bool, len(ts.td.Cells))
	axis := mathx.V3(0.3, 1, 0.2).Norm()
	const r = 0.6
	for i, c := range ts.td.Cells {
		in[i] = c.Dot(axis) > math.Cos(r)
	}
	soft := softCells(in, ts.td.Neighbors)
	n := 0
	cell := math.Sqrt(4 * math.Pi / float64(len(in)))
	eachSoftEdge(ts.td.Cells, ts.td.Triangles, soft, func(p, q mathx.Vec3) {
		n++
		if a := math.Acos(p.Dot(axis)); math.Abs(a-r) > cell {
			t.Fatalf("the edge is %.3f from where sight ends, cells are %.3f", math.Abs(a-r), cell)
		}
	})
	if n < 10 {
		t.Fatalf("only %d pieces of edge", n)
	}
}

func BenchmarkFloraNear(b *testing.B) {
	f := forest(100)
	v := make([]unitView, 200)
	for i := range v {
		v[i] = siteView(protocol.EntityID(i+1), protocol.DefUnit, 6, 1, 10)
	}
	f.clearSites(v, 1, mathx.Vec3{})
	for b.Loop() {
		f.clearSites(v, 1, mathx.Vec3{})
	}
}
