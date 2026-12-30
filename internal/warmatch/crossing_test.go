package warmatch

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The match that begins on the moon is won the way it is meant to be: a transport
// takes a builder down, it puts up a teleporter, and the army walks through. The
// computer never crosses in the player's place, so this plays the crossing itself
// and leaves only the base on the moon to a Stand.
func TestCrossingIsWonOnFoot(t *testing.T) {
	g, d, err := New(plan(5, 0))
	if err != nil {
		t.Fatal(err)
	}
	const planet, moon = 1, 2
	home := g.Stand(d, 10, 60)
	foe := func() *sim.Unit { return g.Unit(g.Player(enemy).Commander) }
	mine := func(def protocol.DefID, body protocol.BodyID) *sim.Unit {
		for _, u := range g.Units {
			if u.Owner == you && u.Def.ID == def && u.Body == body && u.Built >= 1 {
				return u
			}
		}
		return nil
	}
	army := func(body protocol.BodyID) (ids []protocol.EntityID) {
		for _, u := range g.Units {
			if u.Owner == you && u.Body == body && u.Def.Kind == protocol.DefUnit && u.Def.Layer == protocol.LayerLand && u.Def.Weapon.Damage > 0 &&
				u.Def.ID != defs.Commander && (len(u.Orders) == 0 || u.Orders[0].Kind != sim.OrderTeleport) {
				ids = append(ids, u.ID)
			}
		}
		return ids
	}
	var cmds []protocol.Command
	order := func(k protocol.CommandKind, body protocol.BodyID, pos mathx.Vec3, u ...protocol.EntityID) *protocol.Command {
		cmds = append(cmds, protocol.Command{Player: you, Kind: k, Units: u, Body: body, Pos: pos})
		return &cmds[len(cmds)-1]
	}
	done := map[string]bool{}
	once := func(what string) bool {
		first := !done[what]
		done[what] = true
		return first
	}
	attacked := uint64(0)
	for g.Tick() < 20*minute {
		if over, who, at := g.GameOver(); over {
			if who != you {
				t.Fatalf("player %d wins at tick %d", who, at)
			}
			t.Logf("won at tick %d", at)
			return
		}
		cmds = cmds[:0]
		if tick := g.Tick(); tick%40 == 0 {
			boss, near, far := g.Unit(g.Player(you).Commander), mine(defs.Teleporter, moon), mine(defs.Teleporter, planet)
			f := g.frame(moon, boss.Pos.Norm(), mathx.Vec3{})
			if once("order") {
				c := order(protocol.CmdQueueUnit, 0, mathx.Vec3{}, mine(defs.OrbitalLauncher, moon).ID)
				c.Def, c.Count = defs.OrbitalTransport, 1
				c = order(protocol.CmdQueueUnit, 0, mathx.Vec3{}, mine(defs.VehicleFactory, moon).ID)
				c.Def, c.Count = defs.VehicleFabricator, 1
				at, _ := f.site(defs.Teleporter, you, f.at(0, 60), 120)
				order(protocol.CmdBuild, moon, at, boss.ID).Def = defs.Teleporter
			}
			if ship, builder := mine(defs.OrbitalTransport, moon), mine(defs.VehicleFabricator, moon); ship != nil && builder != nil && once("load") {
				order(protocol.CmdLoad, 0, mathx.Vec3{}, ship.ID).Target = builder.ID
				down := g.frame(planet, foe().Pos.Norm(), mathx.Vec3{})
				at, _ := down.site(defs.Teleporter, you, down.at(0, 520), 300)
				order(protocol.CmdTransfer, planet, at, ship.ID).Append = true
			}
			if builder := mine(defs.VehicleFabricator, planet); builder != nil && once("gate") {
				down := g.frame(planet, builder.Pos.Norm(), foe().Pos.Norm())
				at, _ := down.site(defs.Teleporter, you, down.at(30, 0), 100)
				order(protocol.CmdBuild, planet, at, builder.ID).Def = defs.Teleporter
			}
			if near != nil && far != nil && once("link") {
				order(protocol.CmdLink, 0, mathx.Vec3{}, near.ID).Target = far.ID
			}
			if ids := army(moon); done["link"] && near != nil && len(ids) >= 6 {
				order(protocol.CmdTeleport, moon, near.Pos, ids...).Target = near.ID
			}
			if ids := army(planet); len(ids) >= 60 && tick >= attacked+minute {
				attacked = tick
				order(protocol.CmdAttackMove, planet, foe().Pos, ids...)
			}
			if tick%200 == 0 && tick > 0 {
				for _, c := range home.p.Think(g.SnapshotFor(you)) {
					if c.Kind == protocol.CmdQueueUnit || c.Kind == protocol.CmdBuild {
						cmds = append(cmds, c)
					}
				}
			}
		}
		d.Step(cmds)
	}
	t.Errorf("not won in 20 minutes: did %v, %d killed, %d lost", done, g.Player(you).Kills, g.Player(you).Lost)
}

// Laser satellites alone don't end it in the first minutes.
func TestCrossingNotByLasers(t *testing.T) {
	g, d, err := New(plan(5, 1))
	if err != nil {
		t.Fatal(err)
	}
	var cmds []protocol.Command
	for g.Tick() < 6*minute {
		if over, _, at := g.GameOver(); over {
			t.Fatalf("over at tick %d", at)
		}
		cmds = cmds[:0]
		foe := g.Unit(g.Player(enemy).Commander)
		for _, u := range g.Units {
			switch {
			case u.Owner != you || g.Tick()%20 != 0:
			case u.Def.ID == defs.OrbitalLauncher && g.Tick() == 0:
				cmds = append(cmds, protocol.Command{Player: you, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{u.ID}, Def: defs.OrbitalLaser, Count: 4})
			case u.Def.ID == defs.OrbitalLaser && u.Built >= 1 && len(u.Orders) == 0:
				c := protocol.Command{Player: you, Kind: protocol.CmdTransfer, Units: []protocol.EntityID{u.ID}, Body: 1, Pos: foe.Pos}
				if u.Body == 1 {
					c.Kind, c.Target = protocol.CmdAttack, foe.ID
				}
				cmds = append(cmds, c)
			}
		}
		d.Step(cmds)
	}
}
