package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// spiderLegs are the Colossus's.
var spiderLegs = lookgen.Colossus(lookgen.LOD2).Legs

// The front feet are up when the next stomp comes, and down as it lands.
func TestSpiderStomp(t *testing.T) {
	if got := defs.Get(defs.BotTitan).Weapon.Reload; got != stompEvery {
		t.Errorf("the legs go by %v s between stomps, it is %v", float64(stompEvery), got)
	}
	for id := range sixLegged {
		if m := lookgen.All[string(id)](lookgen.LOD2); m.Legs == nil {
			t.Errorf("%s has no six legs", id)
		}
	}
	const dt = 1.0 / 60
	v := unitView{state: protocol.UnitState{Def: defs.BotTitan, Built: 1, WeaponTarget: 7}}
	a := unitAnim{}
	for a.fired < stompEvery-dt {
		a.fired += dt
		a.stepRear(&v, dt)
	}
	if a.rear < 0.95 {
		t.Errorf("front legs %.2f up when the stomp is due", a.rear)
	}
	a.fired = 0
	for a.fired < stompLand {
		a.fired += dt
		a.stepRear(&v, dt)
	}
	if a.rear > 0.01 {
		t.Errorf("front legs %.2f up as the stomp lands", a.rear)
	}
	if s := stompSinkAt(stompLand); math.Abs(s-stompSink) > 1e-9 {
		t.Errorf("the body has sunk %v then", s)
	}
	v.state.WeaponTarget = 0
	a.fired = stompEvery - 0.1
	a.stepRear(&v, dt)
	if a.rear > 0 {
		t.Error("it rears with nothing to stomp on")
	}
}

// What a building site shows up to some height is measured on the model as it
// is kept, so its one leg must stand on the ground there.
func TestSpiderLegKeptUpright(t *testing.T) {
	m := lookgen.Colossus(lookgen.LOD1)
	for g, want := range map[lookgen.Group][2]float64{lookgen.Limb: {0.7, 1.5}, lookgen.Calf: {0.1, 1.5}, lookgen.Claw: {-0.02, 0.3}} {
		for _, p := range m.Groups[g].V {
			if p.P.Y < want[0] || p.P.Y > want[1] {
				t.Fatalf("group %d has a corner at height %.2f, want within %v", g, p.P.Y, want)
			}
		}
	}
}
