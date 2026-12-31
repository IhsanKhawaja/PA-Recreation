package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Units that drive once round the planet, over both poles, stay where they are in the
// picture; the camera's height and turn stay as they were.
func TestCameraGoesAlong(t *testing.T) {
	c := NewOrbitCamera(500)
	c.Dir, c.Up = vec(mathx.V3(1, 0, 0)), vec(mathx.V3(0, 1, 0))
	c.orthonormalize()
	dist := c.Dist
	f := camFollow{ids: []protocol.EntityID{1}, body: 1, at: mathx.V3(1, 0, 0)}
	const steps = 3600 // a minute
	for i := 1; i <= steps; i++ {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / steps)
		at := mathx.V3(cos, sin, 0)
		if f.moved(&c) {
			t.Fatal("it takes its own steps for somebody else's")
		}
		f.frame(&c, at, 1.0/60)
		if off := mvec(c.Dir).Norm().AngleTo(at); off > 0.03 { // about followSoft behind
			t.Fatalf("step %d: %.3f rad behind", i, off)
		}
	}
	for range 200 {
		f.frame(&c, mathx.V3(1, 0, 0), 1.0/60)
	}
	if mvec(c.Dir).AngleTo(mathx.V3(1, 0, 0)) > 1e-3 || mvec(c.Up).AngleTo(mathx.V3(0, 1, 0)) > 1e-3 || c.Dist != dist {
		t.Errorf("after a lap it looks at %v with %v up, from %v", c.Dir, c.Up, c.Dist)
	}
	c.Dir = vec(mathx.V3(0, 0, 1))
	if !f.moved(&c) {
		t.Error("a jump isn't noticed")
	}
}

func TestMiddleOfThoseLeft(t *testing.T) {
	units := []unitView{
		{state: protocol.UnitState{ID: 1, Body: 1, Pos: mathx.V3(500, 10, 0)}}, {state: protocol.UnitState{ID: 2, Body: 1, Pos: mathx.V3(500, -10, 0)}},
		{state: protocol.UnitState{ID: 3, Body: 2, Pos: mathx.V3(0, 250, 0)}}, {state: protocol.UnitState{ID: 4, Body: 1, Pos: mathx.V3(0, 0, 500)}},
	}
	pos := func(v *unitView) mathx.Vec3 { return v.state.Pos }
	if at, n := middle([]protocol.EntityID{1, 2, 3, 9}, units, 1, pos); n != 2 || at.AngleTo(mathx.V3(1, 0, 0)) > 1e-6 {
		t.Errorf("%v of %d", at, n)
	}
	if _, n := middle([]protocol.EntityID{9}, units, 1, pos); n != 0 {
		t.Error("the middle of nobody")
	}
}
