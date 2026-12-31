package client

import (
	"slices"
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

// What the player's own builders take apart is neither attacked nor lost.
func TestAlertNotWhenTakenApart(t *testing.T) {
	var tr alertTracker
	fab := au(1, 1, "fab_bot", 100)
	fab.Reclaiming = 2
	if a := tr.note(snap(1, fab, au(2, 1, "tank", 100)), snap(2, fab, au(2, 1, "tank", 50)), 1, alertCat); len(a) != 0 {
		t.Errorf("under attack by the own builder: %v", a)
	}
	if a := tr.note(snap(2, fab, au(2, 1, "tank", 50)), snap(3, fab), 1, alertCat); len(a) != 0 {
		t.Errorf("lost to the own builder: %v", a)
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
	if a := tr.note(snap(202, au(3, 1, "tank", 100)), snap(203), 1, alertCat); len(a) != 1 || a[0].Kind != alertLost {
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
	a := &App{alertBoxes: []alertBox{{box(84), alert{Text: "new"}}, {box(122), alert{Text: "old"}}}}
	for _, c := range []struct {
		p    screenPt
		want string
	}{{screenPt{200, 90}, "new"}, {screenPt{200, 130}, "old"}, {screenPt{200, 119}, ""}, {screenPt{50, 90}, ""}} {
		if al, ok := a.alertUnder(c.p); al.Text != c.want || ok != (c.want != "") {
			t.Errorf("%v: got %q, want %q", c.p, al.Text, c.want)
		}
	}
	units := []projectedUnit{{Screen: screenPt{200, 95}, Radius: 12, Visible: true}, {Screen: screenPt{120, 95}, Radius: 12, Visible: true}, {Screen: screenPt{280, 95}, Radius: 12}} // the last one is hidden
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
	a.flight.land(&a.cam) // on the planet in view it flies there
	if rl.Vector3Distance(a.cam.Dir, rl.NewVector3(0, 0, -1)) > 1e-3 {
		t.Errorf("over %v", a.cam.Dir)
	}
	if !equalSel(a.input.sel, selection{3}) {
		t.Errorf("selected %v", a.input.sel)
	}
	if a.clickAlert(alert{Kind: alertLost, Pos: mathx.V3(1000, 0, 0), Unit: 77}); !a.sys.on {
		t.Error("an alert from between the planets shows nothing")
	}
	if a.clickAlert(alert{Kind: alertLost, Pos: mathx.V3(1000, 0, 0), Unit: 77}); !a.sys.on {
		t.Error("and the second click takes it away")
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

// The own commander's warning doesn't wait for the others', and comes again each time
// much less of it is left. In a practice match a tank hit two seconds earlier was the
// reason why nobody heard that the commander was dying.
func TestAlertOwnCommander(t *testing.T) {
	var tr alertTracker
	c := func(hp float64) protocol.UnitState { return au(1, 1, defs.Commander, hp) }
	tank := func(hp float64) protocol.UnitState { return au(2, 1, "tank", hp) }
	tr.note(snap(1, c(100), tank(100)), snap(2, c(100), tank(90)), 1, alertCat)
	for _, s := range []struct {
		tick     uint64
		from, to float64
		want     string
	}{
		{5, 100, 97, "Commander under attack"},
		{20, 97, 90, ""}, // said a moment ago
		{40, 90, 74, "Commander at 74% under attack"},
		{60, 74, 60, ""},
		{230, 60, 59, "Commander at 59% under attack"}, // still going on
		{240, 59, 49.9, "Commander at 49% under attack"},
		{250, 49.9, 0.4, "Commander at 1% under attack"},
	} {
		a := tr.note(snap(s.tick, c(s.from), tank(90)), snap(s.tick+1, c(s.to), tank(90)), 1, alertCat)
		got := ""
		if len(a) > 0 {
			got = a[0].Text
		}
		if got != s.want || len(a) > 1 {
			t.Errorf("tick %d, %v to %v: %q, want %q", s.tick, s.from, s.to, got, s.want)
		}
	}
	n := 0
	for _, a := range tr.active {
		if a.Kind == alertOwnCommander {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d banners about the commander, want one", n)
	}
	for i := range uint64(4) { // other news doesn't take it off the screen
		tr.add(alert{Kind: alertSighted, At: 252 + i})
	}
	if !slices.ContainsFunc(tr.active, func(a alert) bool { return a.Kind == alertOwnCommander }) {
		t.Error("the commander's banner made room for sightings")
	}
}

// A lost factory is news even right after a lost unit, and so is a finished one that has
// nothing to do.
func TestAlertFactories(t *testing.T) {
	var tr alertTracker
	cat := map[protocol.DefID]protocol.DefInfo{
		"works": {Name: "Works", Kind: protocol.DefStructure, Builds: []protocol.DefID{"tank"}},
		"plant": {Name: "Plant", Kind: protocol.DefStructure},
		"silo":  {Name: "Silo", Kind: protocol.DefStructure, Builds: []protocol.DefID{"missile"}, Magazine: 1},
	}
	tr.note(snap(1, au(1, 1, "tank", 100)), snap(2), 1, cat)
	a := tr.note(snap(3, au(2, 1, "works", 100), au(3, 1, "plant", 100), au(4, 1, "tank", 100)), snap(4), 1, cat)
	if len(a) != 2 || a[0].Text != "Works lost" || a[1].Text != "Plant lost" {
		t.Errorf("after a lost tank: %v, want the works and the plant", a)
	}
	site := func(def protocol.DefID, built float64, queue ...protocol.DefID) protocol.UnitState {
		u := au(9, 1, def, 100)
		u.Built, u.Queue = built, queue
		return u
	}
	for _, c := range []struct {
		def   protocol.DefID
		queue []protocol.DefID
		want  int
	}{{"works", nil, 1}, {"works", []protocol.DefID{"tank"}, 0}, {"plant", nil, 0}, {"silo", nil, 0}} {
		if a := tr.note(snap(10, site(c.def, 0.99, c.queue...)), snap(11, site(c.def, 1, c.queue...)), 1, cat); len(a) != c.want {
			t.Errorf("%s with queue %v finished: %v, want %d alerts", c.def, c.queue, a, c.want)
		}
	}
	if who, what := alertWords("Works ready"); who != "Works" || what != "ready" {
		t.Errorf("banner says %q, %q", who, what)
	}
}

func TestIdleNote(t *testing.T) {
	cat := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		cat[d.ID] = d
	}
	busy, queued, theirs, site := au(3, 1, defs.BotFabricator, 100), au(5, 1, defs.BotFactory, 100), au(6, 2, defs.BotFabricator, 100), au(7, 1, defs.BotFactory, 100)
	busy.Orders, queued.Queue, site.Built = 1, []protocol.DefID{defs.BotFabricator}, 0.5
	units := []protocol.UnitState{au(1, 1, defs.Commander, 100), au(2, 1, defs.BotFabricator, 100), busy, au(4, 1, defs.BotFactory, 100), queued, theirs, site, au(8, 1, "fab_bot_combat", 100)}
	b, f := countIdle(units, cat, 1)
	if got := idleText(b, f, "F"); got != "1 idle fabricator (F)   1 idle factory (Shift+F2)" {
		t.Errorf("got %q", got)
	}
	// The count beside it leaves out buildings and what is theirs.
	units = append(units, au(9, 1, "light_tank", 100), au(10, 2, "light_tank", 100))
	if got := unitsText(countOwn(units, cat, 1)); got != "5 units, 1 combat" {
		t.Errorf("got %q", got)
	}
	if got := unitsText(countOwn(units, cat, 3)); got != "7 units" { // only watches
		t.Errorf("got %q", got)
	}
	if got := idleText(0, 3, "F"); got != "3 idle factories (Shift+F2)" {
		t.Errorf("got %q", got)
	}
	if got := idleText(0, 0, "F"); got != "" {
		t.Errorf("nobody idle, but %q", got)
	}
}

// With no room for all, the least important banner goes: in a practice match the warning of
// an army near the base stood for a second and a half before a damaged power plant took its
// place.
func TestAlertWeight(t *testing.T) {
	var tr alertTracker
	at := func(kind alertKind, class alertClass, tick uint64) {
		tr.add(alert{Kind: kind, class: class, At: tick, Body: 1, Pos: mathx.V3(float64(tick)*100, 500, 0)})
	}
	want := func(kinds ...alertKind) {
		t.Helper()
		if len(tr.active) != len(kinds) {
			t.Fatalf("%d banners, want %d", len(tr.active), len(kinds))
		}
		for i, k := range kinds {
			if tr.active[i].Kind != k {
				t.Fatalf("banner %d is of kind %d, want %d", i, tr.active[i].Kind, k)
			}
		}
	}
	at(alertArmy, classUnit, 1)
	at(alertLost, classUnit, 2)
	at(alertDamage, classStructure, 3)
	at(alertLost, classStructure, 4) // the lost unit's banner makes way
	want(alertArmy, alertDamage, alertLost)
	at(alertDamage, classUnit, 5) // a scratched tank doesn't get in
	want(alertArmy, alertDamage, alertLost)
	at(alertOwnCommander, classUnit, 6)
	at(alertNuke, classUnit, 7)
	want(alertArmy, alertOwnCommander, alertNuke)
	at(alertFleet, classUnit, 8)
	want(alertOwnCommander, alertNuke, alertFleet)
	at(alertSighted, classUnit, 9)
	want(alertOwnCommander, alertNuke, alertFleet)
	if len(tr.past) != 8 {
		t.Errorf("the last-alert key knows %d places, want 8 of the 9", len(tr.past))
	}
}
