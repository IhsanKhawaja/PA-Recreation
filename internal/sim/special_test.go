package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/vision"
)

func special(w *World, u, target *Unit, pos mathx.Vec3) {
	c := protocol.Command{Player: u.Owner, Kind: protocol.CmdSpecial, Units: []protocol.EntityID{u.ID}, Body: 1, Pos: pos}
	if target != nil {
		c.Target = target.ID
	}
	w.Step([]protocol.Command{c})
}

// duel is a commander facing a tough enemy tank in range, with energy stored
// and no income, so every drop in it is a shot's.
func duel(t *testing.T, energy float64) (*World, *Unit, *Unit) {
	w, base := flatWorld()
	cmd := spawn(t, w, defs.Commander, 1, base)
	d := *cmd.Def
	d.Production = protocol.Cost{}
	cmd.Def = &d
	tank := spawn(t, w, defs.EnergyPlant, 2, at(w, base, 60, 0))
	tank.Health = 1e6
	for range vision.Interval + 1 { // until player 1 sees it
		w.Step(nil)
	}
	w.Players[0].Energy.Stored = energy
	return w, cmd, tank
}

func specials(w *World) (n int) {
	for _, p := range w.Projectiles {
		if p.Special {
			n++
		}
	}
	return n
}

// The Uber Cannon fires once per order, takes its energy from storage, and
// needs its reload before the next one.
func TestSpecialFiresOncePerOrder(t *testing.T) {
	w, cmd, tank := duel(t, 25000)
	special(w, cmd, tank, mathx.Vec3{})
	if !stepUntil(w, 2*TickRate, func() bool { return specials(w) == 1 }) {
		t.Fatal("the Uber Cannon never fired")
	}
	if e := w.Players[0].Energy.Stored; e != 15000 {
		t.Errorf("energy after one shot: %v, want 15000", e)
	}
	for range 6 * TickRate {
		w.Step(nil)
	}
	if e := w.Players[0].Energy.Stored; e != 15000 || len(cmd.Orders) != 0 {
		t.Errorf("it kept firing: energy %v, orders %+v", e, cmd.Orders)
	}
	w.Players[0].Energy.Stored = 25000
	cmd.combat.special = 30 // still reloading: two orders in a row are one shot
	special(w, cmd, tank, mathx.Vec3{})
	special(w, cmd, tank, mathx.Vec3{})
	for i := range 6 * TickRate {
		w.Step(nil)
		if i < 25 && specials(w) > 0 {
			t.Fatal("it fired while reloading")
		}
	}
	if e := w.Players[0].Energy.Stored; e != 15000 {
		t.Errorf("energy %v after ordering the same shot twice, want 15000", e)
	}
}

// With too little energy the shot waits while the main gun keeps firing, and it
// goes off once the energy is there.
func TestSpecialWaitsForEnergyWhileMainGunFires(t *testing.T) {
	w, cmd, tank := duel(t, 9999)
	special(w, cmd, tank, mathx.Vec3{})
	health := tank.Health
	for range 6 * TickRate {
		w.Step(nil)
		if specials(w) > 0 {
			t.Fatal("the Uber Cannon fired without its energy")
		}
	}
	if lost := health - tank.Health; lost < 4*cmd.Def.Weapon.Damage {
		t.Errorf("the main gun did %v in 6 s while the special shot waited", lost)
	}
	if e := w.Players[0].Energy.Stored; e != 9999 {
		t.Errorf("energy %v, want it untouched", e)
	}
	w.Players[0].Energy.Stored = 12000
	if !stepUntil(w, 2*TickRate, func() bool { return specials(w) == 1 }) {
		t.Error("the waiting shot didn't go off once there was energy")
	}
}

// A shot at the ground out of range: the commander walks up, fires, and then
// carries on with the move it was doing.
func TestSpecialAtGroundThenCarriesOn(t *testing.T) {
	w, base := flatWorld()
	cmd := spawn(t, w, defs.Commander, 1, base)
	w.Step(nil)
	w.Players[0].Energy.Stored = 45000
	far := at(w, base, -80, 0)
	move(w, cmd, far, false)
	victim := spawn(t, w, defs.BotRaider, 2, at(w, base, 150, 0))
	d := *victim.Def
	d.Weapon, d.SightRange, d.Speed = defs.Weapon{}, 0, 0
	victim.Def = &d
	special(w, cmd, nil, at(w, base, 150, 8).Scale(505))
	if len(cmd.Orders) != 3 && len(cmd.Orders) != 2 {
		t.Fatalf("orders %+v", cmd.Orders)
	}
	if !stepUntil(w, 20*TickRate, gone(w, victim)) {
		t.Fatal("the ground shot's splash never reached the Scrapper beside it")
	}
	if len(cmd.Orders) != 1 || cmd.Orders[0].Kind != OrderMove || cmd.Orders[0].Approach {
		t.Fatalf("after the shot: orders %+v, want the old move", cmd.Orders)
	}
	if !stepUntil(w, 60*TickRate, func() bool { return len(cmd.Orders) == 0 }) || cmd.Pos.Norm().AngleTo(far)*505 > 5 {
		t.Error("it didn't finish its move after the shot")
	}
}

// Several weapons, one storage: the lowest IDs shoot, the rest wait.
func TestEnergyPerShotGoesToLowestIDs(t *testing.T) {
	w, base := flatWorld()
	spawn(t, w, defs.EnergyStorage, 1, at(w, base, -60, 0))
	d := *defs.Get(defs.DefenseTurret)
	d.Weapon.EnergyPerShot = 100
	var towers []*Unit
	for i := range 5 {
		u := spawn(t, w, defs.DefenseTurret, 1, at(w, base, 0, float64(14*(i-2))))
		u.Def = &d
		towers = append(towers, u)
	}
	spawn(t, w, defs.MetalExtractor, 2, at(w, base, 60, 0)).Health = 1e6
	w.Step(nil)
	w.Players[0].Energy.Stored = 350
	for i := range 3 * TickRate {
		w.Step(nil)
		if i > ScanInterval && w.Players[0].Energy.Stored < 0 {
			t.Fatal("storage went negative")
		}
	}
	if e := w.Players[0].Energy.Stored; e != 50 {
		t.Errorf("energy %v left of 350, want 50 (three shots)", e)
	}
	if r := w.Players[0].shotRate; r <= 0 {
		t.Error("the snapshot's weapon energy rate stayed at zero")
	}
	// Give exactly one shot's worth: the first tower off cooldown takes it.
	for range 3 * TickRate {
		w.Step(nil)
	}
	w.Players[0].Energy.Stored = 100
	w.Step(nil)
	if towers[0].combat.cooldown == 0 || towers[1].combat.cooldown != 0 {
		t.Errorf("cooldowns %d and %d: the lowest ID should have fired alone", towers[0].combat.cooldown, towers[1].combat.cooldown)
	}
}

// The commander's guns have PA's numbers and reach what they should: the main gun
// ground and sea only, the Uber Cannon aircraft too, the missiles only those.
func TestCommanderLoadout(t *testing.T) {
	d := defs.Get(defs.Commander)
	if d.Weapon.TargetLayers.Has(protocol.LayerAir) || !d.Weapon.TargetLayers.Has(protocol.LayerNaval) {
		t.Errorf("main gun hits %v", d.Weapon.TargetLayers.Layers())
	}
	if !d.Special.TargetLayers.Has(protocol.LayerAir) || d.Special.EnergyPerShot != 10000 {
		t.Errorf("Uber Cannon %+v", d.Special)
	}
	if a, b := d.Weapon.DPS(), d.Second.DPS(); a != 160 || b != 400 || d.Second.TargetLayers != protocol.MaskOf(protocol.LayerAir) || d.Second.Range != 150 {
		t.Errorf("main gun %v a second, want 160; anti-air %+v, want 400", a, d.Second)
	}
}

// A dying commander takes everything near it along, friend and foe, and a
// second commander caught in the blast sets off its own.
func TestCommanderBlast(t *testing.T) {
	w, base := flatWorld()
	cmd := spawn(t, w, defs.Commander, 1, base)
	near := spawn(t, w, defs.VehicleTank, 2, at(w, base, 60, 0))
	friend := spawn(t, w, defs.VehicleTank, 1, at(w, base, -60, 0))
	far := spawn(t, w, defs.VehicleTank, 2, at(w, base, 160, 0))
	other := spawn(t, w, defs.Commander, 2, at(w, base, 0, 90))
	other.Health = 500
	chained := spawn(t, w, defs.VehicleTank, 2, at(w, base, 0, 190))
	cmd.Health = 0
	ride(w)
	for name, u := range map[string]*Unit{"enemy": near, "friend": friend, "weak commander": other, "tank behind it": chained} {
		if u.Health > 0 {
			t.Errorf("the %s survived with %.0f", name, u.Health)
		}
	}
	if far.Health != far.Def.MaxHealth {
		t.Errorf("a tank out of the blast's reach lost %.0f", far.Def.MaxHealth-far.Health)
	}
	hurt := spawn(t, w, defs.VehicleTank, 2, at(w, base, 60, 0)) // came in after the blast
	ride(w)
	if hurt.Health != hurt.Def.MaxHealth {
		t.Error("the blast went off twice")
	}
}

// Through a whole Step: the dead are credited, and two commanders that take
// each other with them end the game in a draw.
func TestCommanderBlastCanDraw(t *testing.T) {
	w := gameWorld(t)
	c1, c2 := cmdr(w, 1), cmdr(w, 2)
	c2.Pos = at(w, c1.Pos.Norm(), 40, 0).Scale(c1.Pos.Len())
	c2.Cell = w.Body(1).Terrain.CellAt(c2.Pos.Norm())
	c2.Health = 100
	c1.Health = 0
	w.Step(nil)
	if over, _, _ := w.GameOver(); over || w.Players[0].Alive {
		t.Error("decided while the shockwave is still on its way to the other commander")
	}
	ride(w)
	if over, winner, _ := w.GameOver(); !over || winner != 0 {
		t.Errorf("GameOver() = %v, winner %d; want a draw", over, winner)
	}
	if k := w.Players[0].Kills; k != 1 {
		t.Errorf("player 1 has %d kills, want the one its blast made", k)
	}
}

// The target dies while the commander walks toward it: the walk ends too, and
// the commander goes on with its queue.
func TestSpecialTargetDiesDuringApproach(t *testing.T) {
	w, cmd, _ := duel(t, 45000)
	base := cmd.Pos.Norm()
	target := spawn(t, w, defs.BotFabricator, 2, at(w, base, 130, 0))
	see := spawn(t, w, defs.AirFabricator, 1, at(w, base, 130, 20))
	for range vision.Interval + 1 {
		w.Step(nil)
	}
	_ = see
	special(w, cmd, target, mathx.Vec3{})
	for range TickRate {
		w.Step(nil)
	}
	if len(cmd.Orders) != 2 || !cmd.Orders[0].Approach {
		t.Fatalf("setup: orders %+v, want an approach and the shot", cmd.Orders)
	}
	target.Health = 0
	w.removeDead() // as after a shell from somebody else, late in the tick
	w.Step(nil)
	if len(cmd.Orders) != 0 {
		t.Errorf("still walking: %+v", cmd.Orders)
	}
}

// Stop, then the same shot again: the second one walks up like the first.
func TestSpecialAfterStop(t *testing.T) {
	w, cmd, _ := duel(t, 45000)
	spot := at(w, cmd.Pos.Norm(), 0, 200).Scale(505)
	special(w, cmd, nil, spot)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdStop, Units: []protocol.EntityID{cmd.ID}}})
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdSpecial, Units: []protocol.EntityID{cmd.ID}, Body: 1, Pos: spot, Append: true}})
	w.Step(nil)
	if len(cmd.Orders) != 2 {
		t.Errorf("the shot after a stop was dropped: %+v", cmd.Orders)
	}
}

// On real terrain every shot at the ground bursts where it was aimed, also on
// a crest or at a cliff's edge.
func TestSpecialGroundShotsLand(t *testing.T) {
	w := gameWorld(t)
	cmd := cmdr(w, 1)
	tr := w.Body(1).Terrain
	shots, late := 0, 0
	for c, dir := range tr.Cells {
		if d := cmd.Pos.Norm().AngleTo(dir) * tr.Radius; d < 40 || d > 95 {
			continue
		}
		to := w.groundAt(1, dir.Scale(tr.Heights[c]))
		w.shoot(cmd, &cmd.Def.Special, nil, to)
		p := w.Projectiles[len(w.Projectiles)-1]
		shots++
		if p.Aim.Dist(to) > 1 || p.ToAim > p.Life {
			late++
		}
		for range p.ToAim {
			w.updateProjectiles()
		}
		if len(w.Projectiles) != 0 {
			late++
			w.Projectiles = w.Projectiles[:0]
		}
	}
	if shots < 20 || late > 0 {
		t.Errorf("%d of %d shots at the ground flew on past their spot", late, shots)
	}
}
