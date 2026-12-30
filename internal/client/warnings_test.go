package client

import (
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func warnCatalog() map[protocol.DefID]protocol.DefInfo {
	ground := protocol.MaskOf(protocol.LayerLand, protocol.LayerNaval)
	return map[protocol.DefID]protocol.DefInfo{
		"plant": {ID: "plant", Name: "Plant", Kind: protocol.DefStructure},
		"tank":  {ID: "tank", Name: "Tank", Kind: protocol.DefUnit, Layer: protocol.LayerLand, WeaponRange: 100, TargetLayers: ground},
		"laser": {ID: "laser", Name: "Laser", Kind: protocol.DefUnit, Layer: protocol.LayerOrbital, WeaponRange: 40, TargetLayers: ground},
		"ship":  {ID: "ship", Name: "Ship", Kind: protocol.DefUnit, Layer: protocol.LayerNaval, WeaponRange: 150, TargetLayers: ground},
		"sky":   {ID: "sky", Name: "Skylance", Kind: protocol.DefStructure, WeaponRange: 150, TargetLayers: protocol.MaskOf(protocol.LayerOrbital)},
		"spy":   {ID: "spy", Name: "Spy", Kind: protocol.DefUnit, Layer: protocol.LayerOrbital},
	}
}

// spotAt is a point r from the middle, as many world units along the ground from +X.
func spotAt(r, d float64) mathx.Vec3 {
	return toward(mathx.V3(1, 0, 0), mathx.V3(0, 1, 0), d/500).Scale(r)
}

// raised is what one look at s says, with nothing seen before.
func raised(tr *alertTracker, s protocol.Snapshot) (out []string) {
	for _, a := range tr.note(s, s, 1, warnCatalog()) {
		if a.Kind == alertOrbit || a.Kind == alertArmy || a.Kind == alertFleet {
			out = append(out, a.Text)
		}
	}
	return out
}

func warnSnap(tick uint64, enemies ...protocol.UnitState) protocol.Snapshot {
	s := protocol.Snapshot{Tick: tick, Viewer: 1, Bodies: []protocol.BodyState{{ID: 1, Radius: 500}},
		Units: []protocol.UnitState{{ID: 1, Owner: 1, Def: "plant", Body: 1, Built: 1, Layer: protocol.LayerLand, Pos: spotAt(500, 0)}}}
	for i, u := range enemies {
		u.ID, u.Owner, u.Body, u.Built = protocol.EntityID(10+i), 2, 1, 1
		s.Units = append(s.Units, u)
	}
	return s
}

func TestSatelliteWarning(t *testing.T) {
	sat := func(def protocol.DefID, d float64) protocol.UnitState {
		return protocol.UnitState{Def: def, Layer: protocol.LayerOrbital, Pos: spotAt(700, d)}
	}
	for _, c := range []struct {
		def  protocol.DefID
		far  float64
		want bool
	}{{"laser", 0, true}, {"laser", 120, true}, {"laser", 300, false}, {"spy", 0, false}} {
		var tr alertTracker
		if got := raised(&tr, warnSnap(100, sat(c.def, c.far))); (len(got) == 1) != c.want {
			t.Errorf("%s %.0f away: %q", c.def, c.far, got)
		}
	}
	var tr alertTracker
	n := 0
	for tick := uint64(100); tick < 100+orbitQuiet; tick++ {
		n += len(raised(&tr, warnSnap(tick, sat("laser", 10))))
	}
	if n != 1 {
		t.Errorf("warned %d times of the same one", n)
	}
}

func TestArmyWarning(t *testing.T) {
	army := func(n int, d float64) (out []protocol.UnitState) {
		for i := range n {
			out = append(out, protocol.UnitState{Def: "tank", Layer: protocol.LayerLand, Pos: spotAt(500, d+float64(i%10)*6)})
		}
		return out
	}
	var tr alertTracker
	for _, c := range []struct {
		tick uint64
		n    int
		far  float64
		want string
	}{
		{100, 40, 900, ""},                 // at its own base
		{200, 9, 200, ""},                  // a few
		{300, 43, 250, "about 40 units"},   // here they come
		{500, 50, 200, ""},                 // the same ones
		{700, 110, 150, "about 110 units"}, // many more
		{1000, 60, 100, ""},                // beaten back
		{2600, 30, 200, "about 30 units"},  // the next wave
		{2800, 30, -250, ""},               // another from the other side, at once
		{3010, 30, -250, "about 30 units"}, // and still there after that one was dealt with
		{3300, 30, -200, ""},
	} {
		got := raised(&tr, warnSnap(c.tick, army(c.n, c.far)...))
		if c.want == "" && len(got) > 0 || c.want != "" && (len(got) != 1 || !strings.Contains(got[0], c.want)) {
			t.Errorf("%+v: %q", c, got)
		}
	}
	// What only the radar has counts too, but nothing in orbit does.
	for r, want := range map[float64]int{500: 1, 700: 0} {
		s := warnSnap(100)
		for i := range 30 {
			s.Blips = append(s.Blips, protocol.BlipState{Body: 1, Pos: spotAt(r, 200+float64(i))})
		}
		var tr alertTracker
		if got := raised(&tr, s); len(got) != want {
			t.Errorf("30 contacts at %.0f: %q", r, got)
		}
	}
}

// Two warships off the coast are news, and more than twice as many again; one isn't, nor
// are those far away.
func TestFleetWarning(t *testing.T) {
	fleet := func(n int, d float64) (out []protocol.UnitState) {
		for i := range n {
			out = append(out, protocol.UnitState{Def: "ship", Layer: protocol.LayerNaval, Pos: spotAt(500, d+float64(i)*9)})
		}
		return out
	}
	var tr alertTracker
	for _, c := range []struct {
		tick uint64
		n    int
		far  float64
		want string
	}{{100, 1, 100, ""}, {200, 4, 900, ""}, {300, 3, 200, "3 warships"}, {500, 4, 150, ""}, {700, 7, 150, "7 warships"}, {2600, 2, 150, "2 warships"}} {
		got := raised(&tr, warnSnap(c.tick, fleet(c.n, c.far)...))
		if c.want == "" && len(got) > 0 || c.want != "" && (len(got) != 1 || !strings.HasSuffix(got[0], c.want)) {
			t.Errorf("%+v: %q", c, got)
		}
	}
}

// The satellite's warning names what would hit it, until the player has one.
func TestSatelliteWarningNamesTheAnswer(t *testing.T) {
	s := warnSnap(100, protocol.UnitState{Def: "laser", Layer: protocol.LayerOrbital, Pos: spotAt(700, 0)})
	var tr alertTracker
	if got := raised(&tr, s); len(got) != 1 || got[0] != "Overhead, a Skylance hits it: Laser" {
		t.Errorf("%q", got)
	}
	s.Units = append(s.Units, protocol.UnitState{ID: 50, Owner: 1, Def: "sky", Body: 1, Built: 1, Layer: protocol.LayerLand, Pos: spotAt(500, 50)})
	tr = alertTracker{}
	if got := raised(&tr, s); len(got) != 1 || got[0] != "Enemy satellite overhead: Laser" {
		t.Errorf("with one: %q", got)
	}
}

func BenchmarkWarn(b *testing.B) {
	s := warnSnap(0)
	for i := range 1000 {
		u := protocol.UnitState{ID: protocol.EntityID(100 + i), Owner: protocol.PlayerID(1 + i%2), Def: "tank", Body: 1, Layer: protocol.LayerLand, Pos: spotAt(500, float64(i))}
		s.Units = append(s.Units, u)
	}
	cat := warnCatalog()
	for b.Loop() {
		var tr alertTracker
		s.Tick += warnEvery
		tr.warn(&s, 1, cat, func(alertKind, string, protocol.UnitState) {})
	}
}
