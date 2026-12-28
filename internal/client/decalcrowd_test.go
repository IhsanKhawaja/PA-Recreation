package client

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// crowdItems is a marching army's marks: a ring under each unit, a line to
// where it goes and a marker there, seen from cam.
func crowdItems(pm *planetMesh, units int, cam mathx.Vec3) []decalItem {
	rng := rand.New(rand.NewPCG(1, 2))
	const r = 500.0
	at := func() mathx.Vec3 {
		return mathx.V3(1, rng.Float64()*0.5, rng.Float64()*0.5).Norm().Scale(r)
	}
	var out []decalItem
	for i := range units {
		from, to := at(), at()
		d := cam.Dist(from)
		out = append(out,
			decalItem{pm: pm, from: from, radius: 6.5, width: 1, n: decalPointsAt(7, selectRingN, d), col: selectColor},
			decalItem{pm: pm, from: from, to: to, width: 1, step: arcStepAt(d), col: orderMoveColor},
			decalItem{from: from, to: from.Norm(), radius: 5, width: 1, n: 40 + i%3, col: selectColor},
			decalItem{pm: pm, from: from, radius: 20, n: lightSegments, light: 0.5, col: selectColor})
	}
	return out
}

// However the work is shared out, the triangles are the ones each item gives
// by itself, in order.
func TestDecalCrowdIsEveryItemInOrder(t *testing.T) {
	pm := ruggedPlanet(5, 500, 12, 3)
	cam := mathx.V3(1200, 0, 0)
	items := crowdItems(pm, 100, cam)
	var want decalBatch
	for _, it := range items {
		switch {
		case it.light > 0:
			want.pool(pm.surfaceAt, it.origin, it.from, it.radius, it.n, [3]uint8{it.col.R, it.col.G, it.col.B}, it.light)
		case it.step > 0:
			want.arcEvery(pm.surfaceAt, it.origin, it.from, it.to, it.width, it.step, it.col)
		case it.pm != nil:
			want.ringOf(pm.surfaceAt, it.origin, it.from, it.radius, it.width, it.n, it.col)
		default:
			want.flatRingOf(it.from, it.to, it.radius, it.width, it.n, it.col)
		}
	}
	want.pack(cam)
	var c decalCrowd
	for range 2 { // the second time reuses the first's memory
		c.reset()
		for _, it := range items {
			c.add(it)
		}
		var pos []float32
		var rgba []uint8
		for _, b := range c.build(cam) {
			pos, rgba = append(pos, b.pos...), append(rgba, b.rgba...)
		}
		if !slices.Equal(pos, want.pos) || !slices.Equal(rgba, want.rgba) {
			t.Fatal("the crowd's triangles are not the items' own")
		}
	}
}

func TestDecalPointsAt(t *testing.T) {
	const r = 6.5
	full := decalPoints(r, selectRingN)
	if got := decalPointsAt(r, selectRingN, 50); got != full {
		t.Errorf("close up: %d points, want all %d", got, full)
	}
	last := full
	for d := 50.0; d < 5000; d *= 1.3 {
		n := decalPointsAt(r, selectRingN, d)
		if n > last || n < decalMinPoints {
			t.Errorf("%d points at distance %.0f after %d", n, d, last)
		}
		last = n
		if n == full {
			continue // decalPoints' own limits
		}
		// How far the middle of a side strays from the circle, in pixels.
		if off := r * (1 - math.Cos(math.Pi/float64(n))) / (d * decalPx); off > 0.4 {
			t.Errorf("at distance %.0f a ring of %d points is %.2f pixels off", d, n, off)
		}
	}
}

func BenchmarkDecalCrowd(b *testing.B) {
	pm := ruggedPlanet(5, 500, 12, 3)
	cam := mathx.V3(1200, 0, 0)
	c := decalCrowd{items: crowdItems(pm, 500, cam)}
	for b.Loop() {
		c.build(cam)
	}
}
