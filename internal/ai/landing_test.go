package ai

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// walkable moves the enemy commander, who stands on separate land, to the closest place that
// the AI can walk to.
func (sc *scene) walkable() {
	p := New(2, sc.td)
	p.Think(sc.snap(0))
	u, best := sc.unit(1), mathx.Vec3{}
	for c := range sc.td.Cells {
		if pos := sc.td.Cells[c].Scale(sc.td.Radius); p.lands[c] == p.homeLand && (best == mathx.Vec3{} || dist(pos, u.Pos) < dist(best, u.Pos)) {
			best = pos
		}
	}
	u.Pos = best
}

// islandScene has the enemy commander in the middle of an island on the far side of the planet, that wide
// from the middle to the shore, with a strait around it. It returns the AI, which knows it all from the start.
func islandScene(t *testing.T, wide float64) (*scene, *Player) {
	t.Helper()
	const strait = 60
	sc := newScene(t)
	king := sc.unit(1).Pos
	sc.td.Water = slices.Clone(sc.td.Water)
	for c := range sc.td.Cells {
		if d := dist(sc.td.Cells[c].Scale(sc.td.Radius), king); d <= wide+strait {
			sc.td.Water[c] = d > wide
		} else if d <= wide+2*strait {
			sc.td.Water[c] = false // land to shoot from
		}
	}
	p := New(2, sc.td)
	p.Think(sc.snap(0))
	if p.exiled == 0 {
		t.Fatal("it thinks that it can walk to him")
	}
	return sc, New(2, sc.td)
}

// Artillery on the nearest shore: every level can do that.
func TestAIShellsAnIsland(t *testing.T) {
	sc, p := islandScene(t, 80)
	p.At([]uint8{0, uint8(Easy)})
	sc.add(2, 200, defs.BotFabricator, sc.at(30, 0), 0)
	sc.town(p, gunAfter)
	sc.add(2, 201, defs.Radar, sc.at(80, 2), 0)
	c := orderOf(p.Think(sc.rich(0, shoreIncome+30)), 200)
	if c.Def != defs.Artillery {
		t.Fatalf("got %+v, want an Artillery Turret", c)
	}
	if d := dist(c.Pos.Scale(sc.td.Radius), sc.unit(1).Pos); d > defs.Get(defs.Artillery).Weapon.Range {
		t.Errorf("it stands %.0f from him, out of range", d)
	}
}

// While he is out of reach the army takes down what he has on this side.
func TestAILeavesNothingBehind(t *testing.T) {
	sc, p := islandScene(t, 400)
	p.Think(sc.snap(0))
	target := sc.at(500, 0.5)
	for a := 0.6; !p.onFoot(target); a += 0.1 {
		target = sc.at(500, a)
	}
	sc.add(1, 60, defs.MetalExtractor, target, 0)
	p.Think(sc.snap(20))
	if c, ok := p.footTarget(); !ok || c.id != 60 {
		t.Errorf("the army goes for %+v, want the extractor", c)
	}
}

// A flying fabricator puts up a teleporter where nothing shoots, and with one at home the waves
// go through.
func TestAILandsAnArmy(t *testing.T) {
	sc, p := islandScene(t, 400)
	sc.add(2, 5, defs.AirFactory, sc.at(60, 0), 0)
	sc.add(2, 6, defs.BotFabricator, sc.at(30, 1), 1)
	sc.add(2, 7, defs.BotFabricator, sc.at(30, 2), 1)
	if got := queued(p.Think(sc.rich(0, 100))); !slices.Contains(got, defs.AirFabricator) {
		t.Fatalf("queued %v, want a flying fabricator", got)
	}
	sc.add(2, 8, defs.AirFabricator, sc.at(60, 0), 0)
	c := orderOf(p.Think(sc.rich(20, 100)), 8)
	if c.Kind != protocol.CmdBuild || c.Def != defs.Teleporter || p.landOf(c.Pos) != p.exiled {
		t.Fatalf("it got %+v, want a teleporter on his land", c)
	}

	far, near := c.Pos.Norm().Scale(sc.td.Radius), sc.at(100, 0)
	sc.add(2, 50, defs.Teleporter, near, 0)
	sc.add(2, 51, defs.Teleporter, far, 0)
	for i := range 20 {
		sc.add(2, protocol.EntityID(100+i), defs.VehicleTank, sc.at(120, 0.05*float64(i)), 0)
	}
	cmds := p.Think(sc.rich(40, 100))
	i := slices.IndexFunc(cmds, func(c protocol.Command) bool { return c.Kind == protocol.CmdTeleport })
	if i < 1 || len(p.active) != 1 {
		t.Fatalf("no wave through the teleporters: %+v", cmds)
	}
	if l := cmds[i-1]; l.Kind != protocol.CmdLink || l.Units[0] != 50 || l.Target != 51 {
		t.Errorf("link %+v, want 50 to 51", l)
	}
	if c := cmds[i]; c.Target != 50 || len(c.Units) != 20 {
		t.Errorf("%+v, want all 20 tanks through 50", c)
	}
	if c := cmds[i+1]; c.Kind != protocol.CmdAttackMove || !c.Append || p.landOf(c.Pos) != p.exiled {
		t.Errorf("behind it %+v, want the way on over there", c)
	}

	// With his towers around, there is no place for one.
	for i, c := range p.isles[p.exiled-1].cells {
		if i%20 == 0 {
			sc.add(1, protocol.EntityID(300+i), defs.AATurret, sc.td.Cells[c].Scale(sc.td.Radius), 0)
		}
	}
	p = New(2, sc.td)
	p.Think(sc.rich(60, 100))
	if p.landing(p.exiled) != (mathx.Vec3{}) {
		t.Error("it lands among his AA Turrets")
	}
}

// A scout that doesn't come back from an island tells where he is.
func TestAIMissesItsScout(t *testing.T) {
	sc, p := islandScene(t, 400)
	sc.remove(1)
	p.Think(sc.snap(0))
	k := 0
	for i, l := range p.isles {
		if int32(i+1) != p.homeLand && len(l.cells) > len(p.isles[k].cells) || k == int(p.homeLand)-1 {
			k = i
		}
	}
	sc.add(2, 30, defs.AirScout, p.isles[k].mid, 1)
	p.rival(1)
	p.out = []protocol.UnitState{*sc.unit(30)}
	p.Think(sc.snap(20))
	if p.exiled != 0 {
		t.Fatal("it is still there")
	}
	sc.remove(30)
	p.Think(sc.snap(40))
	p.Think(sc.snap(60))
	if p.exiled != int32(k+1) {
		t.Errorf("exiled on land %d, want %d", p.exiled, k+1)
	}
}
