package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
)

// In the creator a planet is put on another one's path with one choice, moved with it, and taken
// off again.
func TestPutOnOnePath(t *testing.T) {
	d := openTestDesigner("")
	m := d.sys.NewMoon(4)
	m.Around, m.Orbit = planetspec.AroundSun, 20000
	d.sys.Add(m)
	d.look(1)
	d.tab = tabOrbit
	d.show()
	if len(d.way.Options) != 3 || d.way.Sel != 0 {
		t.Fatalf("choices %v, picked %d", d.way.Options, d.way.Sel)
	}
	d.turnTo(2)
	d.show()
	ticks, ok := d.sys.Meets(2)
	if d.sys.Against(2) != 1 || !ok || d.way.Sel != 2 || d.sys.Check() != nil {
		t.Fatalf("not on planet 1's path: %v, choice %d", d.sys.Check(), d.way.Sel)
	}
	if s, bad := d.status(); bad || s == "" {
		t.Errorf("the line under the page says %q", s)
	}
	if got := collideText(&d.sys); got != "Planets 1 and 2 collide after "+meetClock(ticks) {
		t.Errorf("the setup screen says %q", got)
	}
	d.slide(slOrbit, d.sys, 16000)
	d.slide(slTilt, d.sys, 10)
	if d.sys.OrbitOf(1) != 16000 || d.sys.Home.Tilt != 10 || d.sys.Against(1) != 2 {
		t.Error("moved on its slider, it left the path")
	}
	// Dragged on the map both go farther out.
	c := chart{wide: 1}
	s := c.drop(d.sys, 2, place2{0, 18000})
	if s.Against(2) != 1 || s.OrbitOf(1) != 18000 || s.Body(2).Angle != 90 {
		t.Errorf("dragged, it is at %v, %v degrees, the other at %v", s.OrbitOf(2), s.Body(2).Angle, s.OrbitOf(1))
	}
	if r := d.orbitMap(wRect{W: 300, H: 300}); r[1].ring != r[2].ring || math.Abs(float64(r[1].at.X+r[2].at.X-2*r[0].at.X)) > 0.1 {
		t.Error("on the small map they aren't on one ring, across from each other")
	}
	d.turnTo(0)
	d.show()
	if d.spec().Back || d.sys.Against(2) != 0 || d.sys.Check() != nil || d.way.Sel != 0 {
		t.Errorf("sent forward, it is still against the other, or in its way: %v", d.sys.Check())
	}
	d.turnTo(1)
	if !d.spec().Back || d.sys.Against(2) != 0 {
		t.Error("a planet by itself can't go backward")
	}
}

// Whoever picks a system whose planets collide gets the computers on the other planet.
func TestCollisionCourseSetup(t *testing.T) {
	all := planetspec.Premade()
	st := defaultSetup()
	st.pickSystem(newSystems, all)
	if st.Land != 0 {
		t.Errorf("computers land %q on %s", landChoices[st.Land].name, all[0].Home.Name)
	}
	st.pickSystem(newSystems+len(all)-1, all)
	if landChoices[st.Land].name != "away from people" || st.System().Starts() != 2 {
		t.Errorf("computers land %q, %d planets to start on", landChoices[st.Land].name, st.System().Starts())
	}
}
