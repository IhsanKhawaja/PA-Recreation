package client

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// alertCat knows only what the tests need: other defs go by their ID.
var alertCat = map[protocol.DefID]protocol.DefInfo{"metal_extractor_adv": {Name: "Advanced Metal Extractor", Upgrades: defs.MetalExtractor}}

func snap(tick uint64, us ...protocol.UnitState) protocol.Snapshot {
	return protocol.Snapshot{Tick: tick, Units: us}
}

func au(id protocol.EntityID, owner protocol.PlayerID, def protocol.DefID, hp float64) protocol.UnitState {
	return protocol.UnitState{ID: id, Owner: owner, Def: def, Health: hp, MaxHealth: 100, Built: 1}
}

func kinds(as []alert) []alertKind {
	var k []alertKind
	for _, a := range as {
		k = append(k, a.Kind)
	}
	return k
}

func TestAlertEnemySightedOnce(t *testing.T) {
	var tr alertTracker
	a := tr.note(snap(1), snap(2, au(5, 2, "tank", 100)), 1, alertCat)
	if len(a) != 1 || a[0].Kind != alertSighted {
		t.Fatalf("want one sighted alert, got %v", a)
	}
	// Out of view and back, long after the cooldown: still only the first time.
	tr.note(snap(2, au(5, 2, "tank", 100)), snap(3), 1, alertCat)
	if a := tr.note(snap(3), snap(500, au(5, 2, "tank", 100)), 1, alertCat); len(a) != 0 {
		t.Fatalf("second sighting of the same type alerted: %v", a)
	}
}

func TestAlertCommanderEachSight(t *testing.T) {
	var tr alertTracker
	c := au(9, 2, defs.Commander, 100)
	a := tr.note(snap(1), snap(2, c), 1, alertCat)
	if len(a) != 1 || a[0].Kind != alertCommander {
		t.Fatalf("want commander alert, got %v", a)
	}
	if a := tr.note(snap(2, c), snap(3, c), 1, alertCat); len(a) != 0 {
		t.Fatalf("still in view should not repeat: %v", a)
	}
	tr.note(snap(3, c), snap(4), 1, alertCat)
	if a := tr.note(snap(4), snap(600, c), 1, alertCat); len(a) != 1 {
		t.Fatalf("re-sighted after cooldown should alert: %v", a)
	}
}

func TestAlertDamageAndRateLimit(t *testing.T) {
	var tr alertTracker
	got := 0
	for k := uint64(1); k <= 30; k++ { // 30 ticks of continuous damage
		a := tr.note(snap(k, au(1, 1, "tank", 100-float64(k))), snap(k+1, au(1, 1, "tank", 99-float64(k))), 1, alertCat)
		got += len(a)
	}
	if got != 1 {
		t.Fatalf("30 ticks of damage inside the cooldown gave %d alerts, want 1", got)
	}
	if a := tr.note(snap(300, au(1, 1, "tank", 50)), snap(301, au(1, 1, "tank", 40)), 1, alertCat); len(a) != 1 {
		t.Fatalf("damage after the cooldown should alert again")
	}
}

func TestAlertIgnoresEnemyDamageAndConstruction(t *testing.T) {
	var tr alertTracker
	tr.seenDefs = map[protocol.DefID]bool{"tank": true}
	if a := tr.note(snap(1, au(1, 2, "tank", 100)), snap(2, au(1, 2, "tank", 50)), 1, alertCat); len(a) != 0 {
		t.Fatalf("enemy damage alerted: %v", a)
	}
	b := au(2, 1, "plant", 10)
	b.Built = 0.5
	c := b
	c.Health = 20
	if a := tr.note(snap(1, b), snap(2, c), 1, alertCat); len(a) != 0 {
		t.Fatalf("construction alerted: %v", a)
	}
}

func TestAlertLost(t *testing.T) {
	var tr alertTracker
	// A healthy unit vanishes: one shot killed it.
	a := tr.note(snap(1, au(1, 1, "tank", 100)), snap(2), 1, alertCat)
	if len(a) != 1 || a[0].Kind != alertLost {
		t.Fatalf("want lost, got %v", kinds(a))
	}
	// The player deleted it: not lost, but the next one is.
	tr.noteDeleted([]protocol.EntityID{2})
	if a := tr.note(snap(100, au(2, 1, "tank", 100)), snap(101), 1, alertCat); len(a) != 0 {
		t.Fatalf("deleted structure alerted: %v", kinds(a))
	}
	if a := tr.note(snap(200, au(3, 1, "tank", 100)), snap(201), 1, alertCat); len(a) != 1 || a[0].Kind != alertLost {
		t.Fatalf("want lost, got %v", kinds(a))
	}
	// An upgrade took its place.
	old, better := au(6, 1, defs.MetalExtractor, 100), au(7, 1, "metal_extractor_adv", 100)
	if a := tr.note(snap(250, old), snap(251, better), 1, alertCat); len(a) != 0 {
		t.Fatalf("an upgraded extractor isn't lost: %v", kinds(a))
	}
	// Construction sites and other players' units don't count.
	site := au(4, 1, "tank", 100)
	site.Built = 0.5
	if a := tr.note(snap(300, site, au(5, 2, "tank", 100)), snap(301), 1, alertCat); len(a) == 1 && a[0].Kind == alertLost {
		t.Fatalf("not ours to lose: %v", kinds(a))
	}
}

func TestAlertUnder(t *testing.T) {
	box := func(y float64) screenRect { return screenRect{Min: screenPt{100, y}, Max: screenPt{300, y + 34}} }
	a := &App{alertBoxes: []alertBox{{box(84), 140, alert{Text: "new"}}, {box(122), 140, alert{Text: "old"}}}}
	for _, c := range []struct {
		p    screenPt
		want string
	}{{screenPt{200, 90}, "new"}, {screenPt{200, 130}, "old"}, {screenPt{200, 119}, ""}, {screenPt{50, 90}, ""}} {
		if al, ok := a.alertUnder(c.p, nil); al.Text != c.want || ok != (c.want != "") {
			t.Errorf("%v: got %q, want %q", c.p, al.Text, c.want)
		}
	}
	// The player's own unit that shows under the banner gets the click, but not
	// the beacon's; one that is hidden gets nothing, and an enemy neither.
	units := []projectedUnit{{Owner: 1, Screen: screenPt{200, 95}, Radius: 12, Visible: true}, {Owner: 1, Screen: screenPt{120, 95}, Radius: 12, Visible: true}, {Owner: 1, Screen: screenPt{280, 95}, Radius: 12}}
	if _, ok := a.alertUnder(screenPt{250, 95}, []projectedUnit{{Owner: 2, Screen: screenPt{250, 95}, Radius: 12, Visible: true}}); !ok {
		t.Error("an enemy under the banner took the click")
	}
	for _, c := range []struct {
		x    float64
		want bool
	}{{205, false}, {250, true}, {280, true}, {120, true}} {
		if _, ok := a.alertUnder(screenPt{c.x, 95}, units); ok != c.want {
			t.Errorf("click at %v: the alert's = %v, want %v", c.x, ok, c.want)
		}
	}
	if n := unitsIn(units, box(84)); n != 2 {
		t.Errorf("%d units under the banner, want 2", n)
	}
	if n := unitsIn(units, box(122)); n != 0 {
		t.Errorf("%d units under the lower banner, want 0", n)
	}
}

// A banner keeps its place while others come and go, and a click just after it
// has gone, or after another has taken its place, is still for it.
func TestAlertPlaces(t *testing.T) {
	at := func(kind alertKind, tick uint64, x float64) alert {
		return alert{Kind: kind, At: tick, Body: 1, Pos: mathx.V3(x, 500, 0)}
	}
	var tr alertTracker
	tr.add(at(alertDamage, 1, 0))
	tr.add(at(alertNuke, 2, 100))
	tr.add(at(alertLost, 3, 200))
	slots := func() (s [alertMax]alertKind) {
		if len(tr.active) != alertMax {
			t.Fatalf("%d banners", len(tr.active))
		}
		for _, a := range tr.active {
			s[a.slot] = a.Kind
		}
		return s
	}
	if s := slots(); s != [alertMax]alertKind{alertDamage, alertNuke, alertLost} {
		t.Errorf("places %v", s)
	}
	tr.add(at(alertLost, 4, 230)) // more of the same fight
	if s := slots(); s != [alertMax]alertKind{alertDamage, alertNuke, alertLost} || len(tr.gone) != 0 {
		t.Errorf("places %v, %d gone", s, len(tr.gone))
	}
	tr.add(at(alertSighted, 5, 400)) // in the oldest's place
	tr.add(at(alertTaken, 6, 500))   // the missile warning is the oldest now, and stays
	if s := slots(); s != [alertMax]alertKind{alertSighted, alertNuke, alertTaken} {
		t.Errorf("places %v", s)
	}
	if len(tr.gone) != 2 || tr.gone[0].Kind != alertDamage || tr.gone[0].slot != 0 {
		t.Errorf("gone %+v", tr.gone)
	}
	tr.expire(5 + alertLate)
	if len(tr.gone) != 1 {
		t.Errorf("%d still take clicks", len(tr.gone))
	}
	if tr.expire(6 + alertLife); len(tr.active) != 0 || len(tr.gone) != 3 {
		t.Errorf("%d banners, %d gone", len(tr.active), len(tr.gone))
	}
}

// The last-alert key goes to the newest place, then back one press at a time.
func TestLastAlert(t *testing.T) {
	var tr alertTracker
	if _, ok := tr.back(1); ok {
		t.Fatal("went to an alert before there was one")
	}
	add := func(tick uint64, x float64) {
		tr.add(alert{Kind: alertDamage, At: tick, Body: 1, Pos: mathx.V3(x, 500, 0)})
		tr.expire(tick)
	}
	press := func(tick uint64, want float64) {
		t.Helper()
		if a, ok := tr.back(tick); !ok || a.Pos.X != want {
			t.Errorf("tick %d: went to %v, want %v", tick, a.Pos.X, want)
		}
	}
	add(1, 0)
	add(10, 200)
	add(20, 400)
	add(30, 205) // that fight again
	tr.expire(1000)
	for i, want := range []float64{205, 400, 0, 205} { // and round again
		press(1000+uint64(i), want)
	}
	press(1010, 400)
	add(1011, 600)
	press(1012, 600)
	press(1013, 205)
	press(1014+alertBack, 600)
	add(1015+alertBack, 605) // more of what is on the screen doesn't hold the key up
	press(1016+alertBack, 205)
	add(1017+alertBack, 210)
	press(1018+alertBack, 605)
	for i := range 20 {
		add(2000+uint64(i), float64(1000+100*i))
	}
	if len(tr.past) != alertPast {
		t.Errorf("remembers %d places", len(tr.past))
	}
}

// Clicking an alert or pressing its key shows the unit where it is by now, and
// where it was once it is dead. The selection stays.
func TestAlertGoesToTheUnit(t *testing.T) {
	a := markApp()
	a.input.sel = selection{3}
	a.setFocus(2)
	a.clickAlert(alert{Kind: alertDamage, Body: 1, Pos: mathx.V3(0, 0, -500), Unit: 2})
	if a.focus != 1 || rl.Vector3Distance(a.cam.Dir, rl.NewVector3(1, 0, 0)) > 1e-3 {
		t.Errorf("body %d, over %v", a.focus, a.cam.Dir)
	}
	a.clickAlert(alert{Kind: alertLost, Body: 1, Pos: mathx.V3(0, 0, -500), Unit: 77})
	if rl.Vector3Distance(a.cam.Dir, rl.NewVector3(0, 0, -1)) > 1e-3 {
		t.Errorf("over %v", a.cam.Dir)
	}
	if !equalSel(a.input.sel, selection{3}) {
		t.Errorf("selected %v", a.input.sel)
	}
}

func TestAlertExpiry(t *testing.T) {
	var tr alertTracker
	tr.note(snap(1), snap(2, au(5, 2, "tank", 100)), 1, alertCat)
	if len(tr.active) != 1 {
		t.Fatal("banner missing")
	}
	tr.note(snap(2), snap(2+alertLife, au(5, 2, "tank", 100)), 1, alertCat)
	if len(tr.active) != 0 {
		t.Fatalf("banner should expire, have %d", len(tr.active))
	}
}

// A builder's order that ends because the enemy is on the site says so, once.
func TestAlertSiteTaken(t *testing.T) {
	cat := map[protocol.DefID]protocol.DefInfo{
		"fab": {ID: "fab", Name: "Fabricator", Kind: protocol.DefUnit},
		"mex": {ID: "mex", Name: "Metal Extractor", Kind: protocol.DefStructure, Radius: 6, NeedsMetalSpot: true},
	}
	spot := mathx.V3(0, 500, 0)
	mex := func(owner protocol.PlayerID) protocol.UnitState {
		return protocol.UnitState{ID: 9, Def: "mex", Owner: owner, Body: 1, Pos: spot, Built: 1, Health: 1}
	}
	fab := protocol.UnitState{ID: 1, Def: "fab", Owner: 1, Body: 1, Built: 1, Health: 1}
	busy := fab
	busy.OrderQueue = []protocol.OrderState{{Kind: protocol.OrderMove, Body: 1, Pos: spot}, {Kind: protocol.OrderBuild, Body: 1, Pos: spot, Def: "mex"}}
	shot := func(tick uint64, u ...protocol.UnitState) protocol.Snapshot {
		return protocol.Snapshot{Tick: tick, Bodies: []protocol.BodyState{{ID: 1, Radius: 500}}, Units: u}
	}
	taken := func(prev, curr protocol.Snapshot) (n int) {
		var tr alertTracker
		for _, a := range tr.note(prev, curr, 1, cat) {
			if a.Kind == alertTaken {
				n++
				if a.Pos != spot || a.Text != "Metal spot already taken by the enemy" {
					t.Errorf("alert %+v", a)
				}
			}
		}
		return n
	}
	if n := taken(shot(10, busy), shot(11, fab, mex(2))); n != 1 {
		t.Errorf("%d alerts when the enemy has the spot", n)
	}
	if n := taken(shot(10, busy), shot(11, fab)); n != 0 {
		t.Error("the player took the order back, and it says the spot is taken")
	}
	if n := taken(shot(10, busy), shot(11, fab, mex(1))); n != 0 {
		t.Error("another builder of ours has built it")
	}
	if n := taken(shot(10, busy), shot(11, busy, mex(2))); n != 0 {
		t.Error("the order is still there")
	}
}
