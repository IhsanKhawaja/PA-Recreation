package client

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// What is seen from a turned body is the same system, and the camera sees everything where it did.
func TestBodyFrame(t *testing.T) {
	a := &App{}
	q := mathx.Arc(mathx.V3(0, 1, 0), mathx.V3(1, 0.4, -0.3))
	a.curr.Bodies = []protocol.BodyState{{ID: 1, Pos: mathx.V3(20000, 0, 0), Radius: 500}, {ID: 2, Pos: mathx.V3(20000, 300, 1900), Radius: 150, Face: q}}
	a.prev.Bodies = a.curr.Bodies
	a.sys.on = true
	a.focus = 2
	a.setFrame(1)
	if a.frame != (bodyFrame{}) || a.bodyPos(1, 1) != a.curr.Bodies[0].Pos {
		t.Error("from space nothing is turned")
	}
	a.sys.on = false
	a.setFrame(1)
	up := mathx.V3(0, 1, 0)
	on := a.curr.Bodies[1].Pos.Add(q.Turn(up.Scale(150))) // on top of it, in the system
	if got := a.frame.in(on); !got.ApproxEq(a.bodyPos(2, 1).Add(up.Scale(150)), 1e-6) {
		t.Errorf("the top of it is at %v", got)
	}
	if d := a.bodyPos(1, 1).Dist(a.bodyPos(2, 1)); d < 1923 || d > 1924 || a.bodyPos(1, 1).ApproxEq(a.curr.Bodies[0].Pos, 1) {
		t.Errorf("the planet is %v away, at %v", d, a.bodyPos(1, 1))
	}
	p := mathx.V3(19000, 50, 700)
	if got := a.frame.out(a.frame.in(p)); !got.ApproxEq(p, 1e-6) {
		t.Errorf("there and back: %v", got)
	}
	// A camera in one frame and the same one in the other have everything in the same place of the picture.
	c := rl.Camera3D{Position: rl.NewVector3(19000, 900, 2500), Target: rl.NewVector3(20000, 0, 100), Up: rl.NewVector3(0, 1, 0), Fovy: 45}
	l, m := lensOf(c, 1280, 800), lensOf(bodyFrame{}.camera(c, a.frame), 1280, 800)
	if x, y := l.toScreen(p), m.toScreen(a.frame.in(p)); x.dist(y) > 0.3 {
		t.Errorf("at %v, and at %v", x, y)
	}
	seen := mathx.Vec3{}
	a.seenFrom(0, 1, func() { seen = a.bodyPos(1, 1) })
	if seen != a.curr.Bodies[0].Pos || a.frame == (bodyFrame{}) {
		t.Errorf("the system itself has it at %v", seen)
	}
}
