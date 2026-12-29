package ai

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// A Welder comes with every so many units once there is metal for it, and goes
// after a unit of the wave, not back and forth.
func TestHealersFollowTheArmy(t *testing.T) {
	p := New(1, protocol.TerrainData{Body: 1, Radius: 500})
	at := func(x float64) mathx.Vec3 { return mathx.V3(x, 500, 0).Norm().Scale(500) }
	tank := func(id protocol.EntityID, x float64, r role) soldier {
		return soldier{id: id, def: defs.BotRaider, layer: protocol.LayerLand, pos: at(x), hp: defs.Get(defs.BotRaider).MaxHealth, role: r}
	}
	for i := range healerPer {
		p.army = append(p.army, tank(protocol.EntityID(i+1), float64(i), roleHome))
	}
	p.metal.Income = healerIncome
	if !p.wantHealer() {
		t.Error("no healer for a full group")
	}
	if p.healersMade++; p.wantHealer() {
		t.Error("two for one group")
	}
	p.healersMade, p.metal.Income = 0, healerIncome-1
	if p.wantHealer() {
		t.Error("a healer the income can't feed")
	}

	p.army[3].hp /= 2
	p.healers = []protocol.UnitState{{ID: 99, Pos: at(0)}}
	follows := func() protocol.EntityID {
		t.Helper()
		cmds := p.heal(nil)
		if len(cmds) == 0 {
			return 0
		}
		if c := cmds[0]; len(cmds) > 1 || c.Kind != protocol.CmdFollow || c.Units[0] != 99 {
			t.Fatalf("orders %+v", cmds)
		}
		p.healers[0].OrderQueue = []protocol.OrderState{{Kind: protocol.OrderFollow, Target: cmds[0].Target}}
		return cmds[0].Target
	}
	if id := follows(); id != 4 {
		t.Error("at home it goes to", id, "want the hurt one")
	}
	if id := follows(); id != 0 {
		t.Error("ordered again")
	}
	p.army[9].role = roleWave
	if id := follows(); id != 10 {
		t.Error("with a wave out it goes to", id)
	}
	p.army[8].role, p.army[8].hp = roleWave, p.army[8].hp/3
	if id := follows(); id != 0 {
		t.Error("it left who it was with for", id)
	}
}
