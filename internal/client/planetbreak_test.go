package client

import (
	"math"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func breakCatalog() map[protocol.DefID]protocol.DefInfo {
	cat := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		cat[d.ID] = d
	}
	return cat
}

// twoWorlds is a match on a planet and its moon at tick, with a Worldbreaker of the enemy's
// on the moon that is built so far and has left ticks to go.
func twoWorlds(tick uint64, built float64, left int, units ...protocol.UnitState) protocol.Snapshot {
	s := protocol.Snapshot{Tick: tick, Bodies: []protocol.BodyState{{ID: 1, Radius: 500}, {ID: 2, Radius: 200, Parent: 1, Pos: mathx.V3(1500, 0, 0)}},
		Players: []protocol.PlayerState{{ID: 1, Alive: true}, {ID: 2, Alive: true}}, Units: units}
	if built > 0 {
		s.Units = append(s.Units, protocol.UnitState{ID: 90, Owner: 2, Def: defs.PlanetBreaker, Body: 2, Pos: mathx.V3(0, 200, 0), Built: built, Health: 9000, MaxHealth: 15000, Breaks: left})
	}
	return s
}

// The client counts as the sim does.
func TestBreakTimes(t *testing.T) {
	if breakTicks != sim.TickRate {
		t.Errorf("breakTicks %d, the sim has %d", breakTicks, sim.TickRate)
	}
	d := breakCatalog()[defs.PlanetBreaker]
	v := unitView{info: d, state: protocol.UnitState{Breaks: int((d.Breaks + bombSeconds) * breakTicks)}}
	if k := v.charged(); k > 0.001 {
		t.Errorf("just finished and charged %.3f", k)
	}
	if v.state.Breaks = bombSeconds * breakTicks; v.charged() != 1 {
		t.Errorf("the bomb goes down and it is charged %.3f", v.charged())
	}
	var a unitAnim
	for range 600 {
		a.stepBreaker(&v, 1.0/60)
	}
	if got := bombDrop(a.fall); got != lookgen.BombDrop {
		t.Errorf("the bomb has fallen %.2f of %.2f", got, lookgen.BombDrop)
	}
	if v.state.Breaks = 0; v.charged() != 0 {
		t.Error("one that is being built is charged")
	}
}

// Everybody hears of a Worldbreaker when it is begun, half built, finished, a minute before
// the end, when it is stopped, and of the planet's end. Nothing that goes with the planet is
// a loss of its own.
func TestBreakAlerts(t *testing.T) {
	cat := breakCatalog()
	mine := protocol.UnitState{ID: 5, Owner: 1, Def: defs.VehicleTank, Body: 2, Pos: mathx.V3(0, -200, 0), Built: 1, Health: 100, MaxHealth: 100}
	var tr alertTracker
	step := func(prev, curr protocol.Snapshot) (out []string) {
		for _, a := range tr.note(prev, curr, 1, cat) {
			out = append(out, a.Text)
		}
		return out
	}
	want := func(got []string, text string) {
		t.Helper()
		if text == "" && len(got) == 0 {
			return
		}
		if len(got) != 1 || !strings.Contains(got[0], text) || text == "" {
			t.Errorf("said %q, want %q", got, text)
		}
	}
	at := func(tick uint64, built float64, left int) protocol.Snapshot {
		return twoWorlds(tick, built, left, mine)
	}
	want(step(at(100, 0, 0), at(101, 0.01, 0)), "Enemy Worldbreaker, being built on moon 2")
	want(step(at(200, 0.4, 0), at(201, 0.45, 0)), "")
	want(step(at(300, 0.49, 0), at(301, 0.51, 0)), "half built on moon 2")
	want(step(at(400, 0.99, 0), at(401, 1, 3620)), "breaks moon 2 apart in 3:01")
	want(step(at(500, 1, 1201), at(501, 1, 1200)), "one minute until moon 2")
	want(step(at(600, 1, 900), at(601, 0, 0)), "destroyed: moon 2 is safe")
	now := at(701, 1, 100)
	now.Bodies[1].Ends = 801
	want(step(at(700, 1, 101), now), "Moon 2 breaks apart now")
	before, after := at(800, 1, 1), twoWorlds(801, 0, 0)
	before.Bodies[1].Ends, after.Bodies[1].Ends = 801, 801
	want(step(before, after), "Moon 2 is gone")
	for _, a := range append(tr.past, tr.active...) {
		if a.Body == 2 {
			t.Errorf("%q still leads to where the moon was", a.Text)
		}
	}
}

func TestBreakLine(t *testing.T) {
	d := breakCatalog()[defs.PlanetBreaker]
	s := twoWorlds(10, 0.345, 0)
	if text, done, urgent := breakLine(&s, &s.Units[0], d, 1); text != "Enemy Worldbreaker on moon 2: 34% built" || done != 0.345 || urgent {
		t.Errorf("%q %v %v", text, done, urgent)
	}
	s = twoWorlds(10, 1, 1501)
	if text, done, urgent := breakLine(&s, &s.Units[0], d, 1); text != "Moon 2 breaks apart in 1:16" || math.Abs(done-(1-75.05/181)) > 0.01 || !urgent {
		t.Errorf("%q %v %v", text, done, urgent)
	}
	if got := breakHint(&s, 2, 1); got != "Destroys moon 2" {
		t.Error(got)
	}
	s.Units = append(s.Units, protocol.UnitState{ID: 91, Owner: 1, Def: defs.Commander, Body: 2, Built: 1})
	if got := breakHint(&s, 2, 1); got != "Destroys moon 2, with your commander on it" {
		t.Error(got)
	}
}

// Nothing leads to a planet that is gone: not Tab, the minimap or a saved view.
func TestGonePlanets(t *testing.T) {
	s := twoWorlds(900, 0, 0)
	s.Bodies = append(s.Bodies, protocol.BodyState{ID: 3, Radius: 200, Parent: 1, Pos: mathx.V3(0, 0, 2500)})
	s.Bodies[1].Ends = 800
	if got := nextFocus(1, s); got != 3 {
		t.Errorf("Tab goes to %d", got)
	}
	if got := nextFocus(3, s); got != 1 {
		t.Errorf("Tab goes to %d", got)
	}
	bs := mapLayout(&s, mathx.Vec3{}, false)
	e := systemEye(bs, 300)
	for _, b := range bs {
		if got, ok := e.pick(bs, e.project(b.at)); ok && got.id == 2 {
			t.Error("the map still takes a click on the moon")
		}
	}
	a := &App{curr: s, cam: NewOrbitCamera(500), focus: 1}
	if len(a.zoomBodies(1)) != 2 {
		t.Error("zooming in can go there")
	}
	a.marks.spots[2] = camSpot{saved: true, body: 2, dist: 400}
	if note, ok := a.mark(markGoSpot, 2); ok || note != "View 3 was on moon 2, which is gone" || a.focus != 1 {
		t.Errorf("%q %v, on %d", note, ok, a.focus)
	}
	if note, _ := a.mark(markGoSpot, 2); !strings.HasPrefix(note, "No view 3 yet") {
		t.Errorf("the second time: %q", note)
	}
	a.jumpTo(2, mathx.V3(0, 1, 0))
	if a.focus != 1 {
		t.Error("an old alert led there")
	}
	// The camera that was there goes to the commander, wherever that is.
	a.curr.Units = []protocol.UnitState{{ID: 1, Owner: 1, Def: defs.VehicleTank, Body: 3, Pos: mathx.V3(200, 0, 0), Built: 1}}
	if body, _, ok := a.nextHome(); body != 3 || !ok {
		t.Errorf("with a tank on moon 3 it goes to %d", body)
	}
	a.curr.Units = append(a.curr.Units, protocol.UnitState{ID: 2, Owner: 1, Def: defs.Commander, Body: 1, Pos: mathx.V3(500, 0, 0), Built: 1})
	if body, _, ok := a.nextHome(); body != 1 || !ok {
		t.Errorf("with the commander on planet 1 it goes to %d", body)
	}
}

func TestGameOverByBreak(t *testing.T) {
	s := twoWorlds(801, 0, 0)
	s.GameOver, s.Bodies[1].Ends = true, 801
	if b, _ := gameOverFor(s, 1); b.sub != "Moon 2 broke apart with both commanders after 0:40" {
		t.Error(b.sub)
	}
	two := s
	two.Bodies = append([]protocol.BodyState{}, s.Bodies...)
	if two.Bodies[0].Ends = 801; true {
		if b, _ := gameOverFor(two, 1); !strings.Contains(b.sub, " and moon 2 broke apart with both commanders") {
			t.Error(b.sub)
		}
	}
	if s.Winner = 1; true {
		if b, _ := gameOverFor(s, 1); b.sub != "Moon 2 broke apart with the enemy commander after 0:40" {
			t.Error(b.sub)
		}
		if b, _ := gameOverFor(s, 2); !strings.HasPrefix(b.sub, "Moon 2 broke apart with your commander") {
			t.Error(b.sub)
		}
	}
	if s.Tick = 1000; true {
		if b, _ := gameOverFor(s, 1); !strings.HasPrefix(b.sub, "The enemy commander was destroyed") {
			t.Error(b.sub)
		}
	}
}

// A shard starts exactly where its ground was, moves away and never comes back.
func TestShardFlight(t *testing.T) {
	v := shardView{at: mathx.V3(0, 480, 0), out: mathx.V3(0, 1, 0), axis: mathx.V3(1, 0, 0), far: 200, spin: 0.1}
	if at := v.place(0).apply(v.at); at.Dist(v.at) > 1e-6 {
		t.Errorf("begins %.2f away", at.Dist(v.at))
	}
	last := 0.0
	for s := 1; s < 1200; s++ {
		d := v.place(float64(s)).apply(v.at).Dist(v.at)
		if d <= last || d > 1.2*v.far {
			t.Fatalf("after %d s it is %.2f away, before that %.2f", s, d, last)
		}
		last = d
	}
}
