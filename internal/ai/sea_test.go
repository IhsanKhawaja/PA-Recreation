package ai

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// harborScene is a scene with a naval factory of the AI's, and where it stands.
func harborScene(t *testing.T) (*scene, *Player, mathx.Vec3) {
	sc := newScene(t)
	p := New(2, sc.td)
	p.Think(sc.rich(0, 50))
	site, ok := p.baseSite(defs.NavalFactory)
	if !ok {
		t.Fatal("no naval site")
	}
	at := site.Scale(sc.td.Radius)
	sc.add(2, 5, defs.NavalFactory, at, 0)
	return sc, p, at
}

// Only torpedoes hit submarines: the AI answers submarines with Sentinels and a
// fleet that has no torpedoes with submarines of its own.
func TestAIPicksShips(t *testing.T) {
	naval, advanced := defs.Get(defs.NavalFactory), defs.Get(defs.AdvNavalFactory)
	next := func(p *Player, d *defs.Def, n int) (out []protocol.DefID) {
		for p.shipsMade = 0; p.shipsMade < n; p.shipsMade++ {
			out = append(out, p.pickShip(d))
		}
		return out
	}
	see := func(def protocol.DefID, n int) *Player {
		sc, p, at := harborScene(t)
		for i := range n {
			sc.add(1, protocol.EntityID(50+i), def, at, 0)
		}
		p.Think(sc.rich(20, 50))
		return p
	}
	if got := next(see("", 0), naval, 4); slices.Contains(got, defs.NavalSub) || !slices.Contains(got, defs.NavalFrigate) || !slices.Contains(got, defs.NavalDestroyer) {
		t.Errorf("nothing seen: %v", got)
	}
	if got := next(see(defs.NavalDestroyer, 3), naval, 1); got[0] != defs.NavalSub {
		t.Errorf("three Cutlasses, no torpedoes: %v, want a Moray", got)
	}
	if got := next(see(defs.NavalFrigate, 3), naval, 4); slices.Contains(got, defs.NavalSub) {
		t.Errorf("three Sentinels, which have torpedoes: %v", got)
	}
	if got := next(see(defs.NavalSub, 2), naval, 3); slices.ContainsFunc(got, func(d protocol.DefID) bool { return d != defs.NavalFrigate }) {
		t.Errorf("two Morays: %v, want Sentinels", got)
	}
	poor, rich := see("", 0), see("", 0)
	rich.metal.Income = carrierIncome + 20
	if got := next(poor, advanced, 8); slices.Contains(got, defs.NavalCarrier) || !slices.Contains(got, defs.NavalBattleship) || !slices.Contains(got, defs.NavalNukeSub) {
		t.Errorf("advanced, poor: %v", got)
	}
	if got := next(rich, advanced, 8); !slices.Contains(got, defs.NavalCarrier) {
		t.Errorf("advanced, rich: %v, want a carrier", got)
	}
}

// Once it has seen a submarine near its base, the AI has a Shipwright made, and
// that one builds Torpedo Launchers.
func TestAIDefendsAgainstSubmarines(t *testing.T) {
	sc, p, at := harborScene(t)
	if got := queued(p.Think(sc.rich(20, 50))); slices.Contains(got, defs.NavalFabricator) {
		t.Error("a Shipwright without a reason")
	}
	sc.add(1, 50, defs.NavalSub, at, 0)
	if got := queued(p.Think(sc.rich(40, 50))); !slices.Contains(got, defs.NavalFabricator) {
		t.Fatalf("queued %v, want a Shipwright", got)
	}
	sc.add(2, 6, defs.NavalFabricator, at, 0)
	c := orderOf(p.Think(sc.rich(60, 50)), 6)
	if c.Kind != protocol.CmdBuild || c.Def != defs.TorpedoTower {
		t.Errorf("the Shipwright got %+v, want a Torpedo Launcher", c)
	}
}

// New ships wait for each other, and a fleet that meets a stronger one turns back.
func TestAIFleetKeepsTogether(t *testing.T) {
	sc, p, at := harborScene(t)
	sc.add(2, 20, defs.NavalFrigate, at, 0)
	sc.add(2, 21, defs.NavalFrigate, at, 0)
	ships := func(cmds []protocol.Command) (n int, last protocol.Command) {
		for _, c := range cmds {
			for _, id := range c.Units {
				if id >= 20 && id < 30 {
					n, last = n+1, c
				}
			}
		}
		return n, last
	}
	if n, c := ships(p.Think(sc.rich(200, 50))); n > 0 {
		t.Errorf("two ships sailed: %+v", c)
	}
	sc.add(2, 22, defs.NavalFrigate, at, 0)
	n, c := ships(p.Think(sc.rich(400, 50)))
	if n != 3 || c.Kind != protocol.CmdAttackMove {
		t.Fatalf("three ships: %d orders, %+v", n, c)
	}
	sea := p.sea[p.loc.Nearest(at)]
	out := mathx.Vec3{}
	for i, cell := range sc.td.Cells {
		if pos := cell.Scale(sc.td.Radius); p.sea[i] == sea && dist(pos, at) > harborNear+50 && dist(pos, at) < harborNear+200 {
			out = pos
			break
		}
	}
	if out == (mathx.Vec3{}) {
		t.Skip("no room at sea")
	}
	for i := range 3 {
		u := sc.unit(protocol.EntityID(20 + i))
		u.Pos, u.Orders = out, 1
		sc.add(1, protocol.EntityID(50+i), defs.NavalBattleship, out, 0)
	}
	if n, c := ships(p.Think(sc.rich(600, 50))); n != 3 || c.Kind != protocol.CmdMove || dist(c.Pos, at) > 1 {
		t.Errorf("three Dreadnoughts: %d orders, %+v, want all home", n, c)
	}
}

// With a titan's economy the launcher sends up Orbital Fabricators, and they
// build a Corona, which then goes for the enemy commander.
func TestAIBuildsCorona(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.add(2, 40, defs.OrbitalLauncher, sc.at(80, 0), 0)
	sc.town(p, orbitAfter)
	if got := queued(p.Think(sc.rich(100, advTitan-50))); slices.Contains(got, defs.OrbitalFab) {
		t.Error("too poor for a Corona")
	}
	if got := queued(p.Think(sc.rich(120, advTitan+50))); !slices.Contains(got, defs.OrbitalFab) {
		t.Fatalf("queued %v, want an Orbital Fabricator", got)
	}
	sc.addOrbital(2, 41, defs.OrbitalFab, sc.at(80, 0), 0)
	sc.addOrbital(2, 42, defs.OrbitalFab, sc.at(80, 0), 0)
	cmds := p.Think(sc.rich(140, advTitan+50))
	c := orderOf(cmds, 41)
	if c.Kind != protocol.CmdBuild || c.Def != defs.OrbitalTitanFrame || orderOf(cmds, 42).Kind != 0 {
		t.Fatalf("the fabricators got %+v and %+v", c, orderOf(cmds, 42))
	}
	sc.addOrbital(2, 43, defs.OrbitalTitanFrame, sc.at(80, 0), 0)
	sc.unit(43).Built = 0.1
	if c := orderOf(p.Think(sc.rich(160, advTitan+50)), 42); c.Kind != protocol.CmdAssist || c.Target != 43 {
		t.Errorf("the second one got %+v, want to help", c)
	}
	sc.remove(43)
	sc.addOrbital(2, 44, defs.OrbitalTitan, sc.at(80, 0), 0)
	cmds = p.Think(sc.rich(400, advTitan+50))
	if c := orderOf(cmds, 44); c.Kind != protocol.CmdAttack && c.Kind != protocol.CmdAttackMove {
		t.Errorf("the Corona got %+v, want an attack", c)
	}
	if c := orderOf(cmds, 41); c.Kind != 0 {
		t.Errorf("a second Corona: %+v", c)
	}
}

// In the simulation: with the metal for it, a Corona gets built.
func TestAICoronaEndToEnd(t *testing.T) {
	w, d := newGame(t, 1, 1)
	king := w.Unit(w.Players[0].Commander)
	for range coronaFabs {
		w.SpawnUnit(defs.Get(defs.OrbitalFab), 1, 1, king.Pos)
	}
	enemy := w.Unit(w.Players[1].Commander)
	for range 420 * sim.TickRate {
		enemy.Health = enemy.Def.MaxHealth // an AI with all that metal wins sooner
		w.Players[0].Metal.Stored, w.Players[0].Energy.Stored = 60000, 45000
		w.Players[0].Metal.Capacity = 60000
		d.Step(nil)
		for _, u := range w.Units {
			if u.Def.ID == defs.OrbitalTitan {
				return
			}
		}
	}
	for _, u := range w.Units {
		if u.Owner == 1 && u.Def.Layer == protocol.LayerOrbital {
			t.Logf("%s built %.2f orders %d", u.Def.ID, u.Built, len(u.Orders))
		}
	}
	t.Error("no Corona after seven minutes")
}
