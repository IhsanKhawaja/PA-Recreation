package client

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
)

// A matrix holds the woods and the sight in one number, and setting one leaves the other.
func TestSightBesideTheWoods(t *testing.T) {
	for _, wood := range []float64{0, 0.37, 1} {
		var m rl.Matrix
		setClime(&m, lookgen.Clime{Wood: wood})
		if sightOf(&m) != sightSteps {
			t.Errorf("woods %v: new scenery is %d in sight", wood, sightOf(&m))
		}
		for s := sightSteps; s >= 0; s-- {
			setSight(&m, s)
			w := -float64(m.M3) - 2*float64(s)
			if sightOf(&m) != s || w < wood-1e-5 || w > wood+1e-5 || m.M3 > 0.5 {
				t.Errorf("woods %v, sight %d: read back %d and %v from %v", wood, s, sightOf(&m), w, m.M3)
			}
		}
	}
}

// Trees, boulders, pebbles and grass go dark with the ground they stand on, and
// come back with it. They stayed bright, which on snow made the ground look like asphalt.
func TestSceneryGoesIntoTheFog(t *testing.T) {
	a, r := propsApp(t)
	b := r.bodies[1]
	b.flora = newFlora(b.surf.Grow(), QualityHigh)
	b.flora.stand(b.surf)
	r.updateProps(a, 0, true)
	if len(b.flora.mats) < 100 || len(r.grassB.data) < 100 {
		t.Fatalf("%d plants and %d tufts are too few to tell", len(b.flora.mats), len(r.grassB.data))
	}
	count := func(sight int) (n, all int) {
		for i := range b.flora.mats {
			if all++; sightOf(&b.flora.mats[i]) == sight {
				n++
			}
		}
		for _, d := range append(append([][16]float32{}, r.grassB.data...), r.rockB.data...) {
			if all++; int(-d[3]/2) == sight {
				n++
			}
		}
		return n, all
	}
	visible := make([]bool, len(b.td.Cells))
	for _, in := range []bool{false, true, false} {
		for i := range visible {
			visible[i] = in
		}
		b.flora.dirty = false
		r.applyFog(1, visible)
		want := 0
		if in {
			want = sightSteps
		}
		if n, all := count(want); n != all || !b.flora.dirty {
			t.Errorf("all in sight %v: %d of %d are as light as the ground; the plants are drawn anew: %v", in, n, all, b.flora.dirty)
		}
	}
	b.flora.dirty = false
	if r.applyFog(1, visible); b.flora.dirty {
		t.Error("nothing changed, and the plants in view are gathered again")
	}

	// Half the planet in sight: what stands there, and only that, is light.
	for i, c := range b.td.Cells {
		visible[i] = c.X > 0
	}
	r.applyFog(1, visible)
	for i, p := range b.flora.plants {
		x := p.Pos.Norm().X
		if s := sightOf(&b.flora.mats[i]); x > 0.1 && s != sightSteps || x < -0.1 && s != 0 {
			t.Fatalf("the plant at %v is %d in sight", p.Pos.Norm(), s)
		}
	}

	// One that falls stays as it was.
	for i, p := range b.flora.plants {
		if p.Pos.X < -0.1*p.Pos.Len() && !p.Kind.IsRock() {
			b.flora.drop(int32(i), p.Up.AnyPerp().Norm(), 0, false, false)
			break
		}
	}
	seen := 0
	b.flora.step(newLookFX(QualityHigh), 1, 0.1, func(_ *lookgen.Plant, m rl.Matrix) {
		if seen++; sightOf(&m) != 0 {
			t.Error("a tree that falls out of sight lights up")
		}
	})
	if seen != 1 {
		t.Errorf("%d trees fall, not one", seen)
	}
}

func BenchmarkSceneryFog(b *testing.B) {
	t := &testing.T{}
	a, r := propsApp(t)
	body := r.bodies[1]
	body.flora = newFlora(body.surf.Grow(), QualityHigh)
	body.flora.stand(body.surf)
	r.updateProps(a, 0, true)
	visible := [2][]bool{make([]bool, len(body.td.Cells)), make([]bool, len(body.td.Cells))}
	for i, c := range body.td.Cells {
		visible[0][i], visible[1][i] = c.X > 0, c.X > 0.02
	}
	seen := [2][]float32{softCells(visible[0], body.td.Neighbors), softCells(visible[1], body.td.Neighbors)}
	b.ResetTimer()
	for i := range b.N {
		body.seen = seen[i%2]
		resight(body.flora.mats, body.flora.feet, body.seen)
		if r.lightProps() {
			r.packProps()
		}
	}
	b.ReportMetric(float64(len(body.flora.mats)), "plants")
	b.ReportMetric(float64(len(r.grassB.data)), "tufts")
}
