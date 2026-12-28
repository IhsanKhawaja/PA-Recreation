package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func TestPropsDue(t *testing.T) {
	here, near, far := mathx.Vec3{X: 100}, mathx.Vec3{X: 100, Y: 3}, mathx.Vec3{X: 100, Y: 9}
	ready := props{shown: true, of: 1, at: here}
	for _, c := range []struct {
		name  string
		p     props
		body  int
		at    mathx.Vec3
		want  bool
		shown bool
	}{
		{"nothing yet", props{of: 1}, 1, here, true, false},
		{"hardly moved", ready, 1, near, false, true},
		{"moved", ready, 1, far, true, true},
		{"built on", props{shown: true, stale: true, of: 1, at: here}, 1, here, true, true},
		{"built on during a search", props{shown: true, stale: true, busy: true, of: 1, at: here}, 1, here, false, true},
		{"another planet", ready, 2, here, true, false},
	} {
		stale := c.p.stale
		if got := c.p.due(protocol.BodyID(c.body), c.at); got != c.want || c.p.shown != c.shown {
			t.Errorf("%s: due %v, shown %v", c.name, got, c.p.shown)
		} else if !got && c.p.stale != stale {
			t.Errorf("%s: forgot that something was built", c.name)
		} else if got && (!c.p.busy || c.p.stale) {
			t.Errorf("%s: search not counted as begun", c.name)
		}
	}
}

func TestBuiltOnFree(t *testing.T) {
	b := builtOn{{mathx.Vec3{X: 100}, 5}}
	if b.free(mathx.Vec3{X: 100, Y: 4}) || !b.free(mathx.Vec3{X: 100, Y: 6}) {
		t.Error("grass must grow around a building, not on it")
	}
}
