package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

func detonate(w *World, u *Unit) {
	w.Step([]protocol.Command{{Player: u.Owner, Kind: protocol.CmdDetonate, Units: []protocol.EntityID{u.ID}}})
}

// On orders the Drone Burner goes off where it stands: the blast takes what is around, friends too,
// and a small sun burns for ten seconds, hurting who comes in, on the ground or in the air, and nobody
// beside or above it.
func TestDroneBurner(t *testing.T) {
	w, base := combatWorld()
	d := defs.Get(defs.BotBurner)
	bomb := spawn(t, w, defs.BotBurner, 1, base)
	tower := spawn(t, w, defs.AdvTurret, 2, at(w, base, 90, 0))
	friend := spawn(t, w, defs.VehicleTank, 1, at(w, base, 20, 30))
	stranger := protocol.Command{Player: 2, Kind: protocol.CmdDetonate, Units: []protocol.EntityID{bomb.ID}}
	w.Step([]protocol.Command{stranger})
	if w.Unit(bomb.ID) == nil {
		t.Fatal("somebody else set it off")
	}
	detonate(w, bomb)
	if w.Unit(bomb.ID) != nil || len(w.waves) != 1 || len(w.fallouts) != 1 {
		t.Fatalf("it doesn't go off: %d waves, %d fallouts", len(w.waves), len(w.fallouts))
	}
	for range 2 * TickRate {
		w.Step(nil)
	}
	if w.Unit(tower.ID) != nil || w.Unit(friend.ID) != nil {
		t.Error("the blast spares somebody")
	}
	s := w.SnapshotFor(2)
	if len(s.Fallouts) != 1 || s.Fallouts[0].Radius != d.Fallout.Radius || s.Fallouts[0].Owner != 1 {
		t.Fatalf("the other side sees %+v", s.Fallouts)
	}
	edge := d.Fallout.Radius
	in := spawn(t, w, defs.AdvTurret, 1, at(w, base, edge-5, 0))
	over := spawn(t, w, defs.AirTransport, 2, at(w, base, 0, 50))
	above := spawn(t, w, defs.AirTransport, 2, at(w, base, 0, -50))
	above.Alt, above.Pos = 400, above.Pos.Add(above.Pos.Norm().Scale(edge+80))
	r := defs.Get(defs.AdvTurret).Radius
	out := spawn(t, w, defs.AdvTurret, 2, at(w, base, 0, -edge-r-2))
	full, high := in.Health, over.Health
	for range TickRate {
		w.Step(nil)
	}
	if got := full - in.Health; got != d.Fallout.Damage {
		t.Errorf("a second at the edge costs %v, want %v", got, d.Fallout.Damage)
	}
	if over.Health >= high {
		t.Error("the air in it is safe")
	}
	if above.Health != above.Def.MaxHealth {
		t.Error("it reaches up through the sky")
	}
	if out.Health != out.Def.MaxHealth {
		t.Error("it reaches beyond its edge")
	}
	for range 10 * TickRate {
		w.Step(nil)
	}
	if len(w.fallouts) != 0 {
		t.Error("it is still there after ten seconds")
	}
	late := spawn(t, w, defs.VehicleTank, 1, base)
	for range TickRate {
		w.Step(nil)
	}
	if late.Health != late.Def.MaxHealth {
		t.Error("the ground still hurts")
	}
}

// How long it hurts, in all: as long and as much as the table says.
func TestFalloutTotal(t *testing.T) {
	w, base := combatWorld()
	d := defs.Get(defs.BotBurner)
	detonate(w, spawn(t, w, defs.BotBurner, 1, base))
	for len(w.waves) > 0 {
		w.Step(nil)
	}
	tough := *defs.Get(defs.AdvTurret)
	tough.MaxHealth = 1e6
	u := spawn(t, w, defs.AdvTurret, 2, at(w, base, 30, 0))
	u.Def, u.Health = &tough, 1e6
	for len(w.fallouts) > 0 {
		w.Step(nil)
	}
	if got, want := 1e6-u.Health, d.Fallout.Damage*d.Fallout.Seconds; got != want {
		t.Errorf("all of it costs %v, want %v", got, want)
	}
}

// Shot, it goes off where it is. Passing by, or idle, it doesn't for the first enemy around; at what it
// was told to attack it does.
func TestDroneBurnerPicksItsMoment(t *testing.T) {
	w, base := combatWorld()
	shot := spawn(t, w, defs.BotBurner, 1, base)
	shot.Health = 0
	w.Step(nil)
	if len(w.fallouts) != 1 {
		t.Error("shot, it doesn't go off")
	}

	w, base = combatWorld()
	bomb := spawn(t, w, defs.BotBurner, 1, base)
	scout := spawn(t, w, defs.AirFabricator, 2, at(w, base, 20, 0))
	plant := spawn(t, w, defs.EnergyPlant, 2, at(w, base, 30, 20))
	for range 3 * TickRate {
		w.Step(nil)
	}
	if w.Unit(bomb.ID) == nil || len(bomb.Orders) != 0 {
		t.Fatal("idle, it goes for a power plant by itself")
	}
	far := at(w, base, 300, 0)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAttackMove, Units: []protocol.EntityID{bomb.ID}, Body: 1, Pos: far}})
	from := bomb.Pos
	for range 3 * TickRate {
		w.Step(nil)
	}
	if w.Unit(bomb.ID) == nil || bomb.Pos.Sub(from).Len() < 20 {
		t.Error("attacking on the way, it wastes itself on, or stops for, a power plant")
	}
	for i := range 3 { // 14,400 metal
		spawn(t, w, defs.AdvBotFactory, 2, at(w, base, 130, float64(45*i-45)))
	}
	for range 5 * TickRate {
		w.Step(nil)
	}
	if w.Unit(bomb.ID) != nil {
		t.Error("it walks past three advanced factories")
	}
	_ = scout

	w, base = combatWorld()
	bomb = spawn(t, w, defs.BotBurner, 1, base)
	plant = spawn(t, w, defs.EnergyPlant, 2, at(w, base, 120, 0))
	attack(w, bomb, plant, false)
	for range 12 * TickRate {
		w.Step(nil)
	}
	if w.Unit(bomb.ID) != nil || w.Unit(plant.ID) != nil {
		t.Error("told to attack a power plant, it doesn't")
	}
}

// Enemy radar finds it at a fifth of its range. Sight finds it like anything else.
func TestDroneBurnerStealth(t *testing.T) {
	d := defs.Get(defs.BotBurner)
	w, base := combatWorld()
	radar := defs.Get(defs.Radar).RadarRadius
	spawn(t, w, defs.Radar, 2, base)
	blips := func(def protocol.DefID, off float64) int {
		u := spawn(t, w, def, 1, at(w, base, off, 0))
		defer func() { u.Health = 0; w.removeDead() }()
		w.forgetViews()
		return len(w.blips(2, nil))
	}
	// Nothing sees, so that only the radar counts.
	w.vis = nil
	for _, c := range []struct {
		def  protocol.DefID
		off  float64
		want int
	}{{defs.BotAssault, 0.9 * radar, 1}, {defs.BotBurner, 0.9 * radar, 0}, {defs.BotBurner, (d.RadarSeen + 0.03) * radar, 0}, {defs.BotBurner, (d.RadarSeen - 0.03) * radar, 1}} {
		if got := blips(c.def, c.off); got != c.want {
			t.Errorf("%s at %.0f of a radar of %.0f: %d blips, want %d", c.def, c.off, radar, got, c.want)
		}
	}
}

// Its explosion runs three times as fast as any other: "make it's explosion grow thrice as fast".
func TestDroneBurnerIsQuick(t *testing.T) {
	ticks := func(id protocol.DefID) (n int) {
		w, base := combatWorld()
		u := spawn(t, w, id, 1, base)
		u.Health = 0
		for w.Step(nil); len(w.waves) > 0; w.Step(nil) {
			n++
		}
		if len(w.fallouts) == 1 && int(w.fallouts[0].opens) != n {
			t.Errorf("its sun is open after %d ticks, its wave at the end after %d", w.fallouts[0].opens, n)
		}
		return n
	}
	quick, slow := ticks(defs.BotBurner), ticks(defs.VehicleNuke)
	if quick != 9 || slow != 25 {
		t.Errorf("its wave takes %d ticks, the Reckoner's %d", quick, slow)
	}
}
