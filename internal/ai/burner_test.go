package ai

import (
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// richScene is a late match with an Advanced Bot Factory, metal to spare and an enemy base of three
// advanced factories (14,400 metal) that the AI can see, 600 to the side.
func richScene(t *testing.T) (*scene, *Player, func(tick uint64) []protocol.Command) {
	sc := newScene(t)
	sc.add(2, 10, defs.AdvBotFactory, sc.at(80, 0), 0)
	sc.add(2, 11, defs.BotFactory, sc.at(80, 2), 0)
	sc.add(2, 12, defs.VehicleFactory, sc.at(80, 4), 0)
	for i := range 3 {
		sc.add(1, protocol.EntityID(100+i), defs.AdvBotFactory, sc.at(600+45*float64(i), 1), 0)
	}
	p := New(2, sc.td)
	return sc, p, func(tick uint64) []protocol.Command {
		s := sc.snap(tick)
		s.Players[1].Metal = protocol.Resource{Stored: 1500, Capacity: 1500, Income: 300}
		s.Players[1].Energy = protocol.Resource{Stored: 50000, Capacity: 60000, Income: 30000}
		return p.Think(s)
	}
}

func wants(cmds []protocol.Command) bool {
	return len(ofKind(cmds, protocol.CmdQueueUnit, defs.BotBurner)) > 0
}

// One Drone Burner at a time, late, with metal to spare, for a place that is worth it. Easy ones make none.
func TestAIBuildsBurner(t *testing.T) {
	sc, p, think := richScene(t)
	if wants(think(20)) {
		t.Error("it makes one right away")
	}
	if !wants(think(burnAfter + 20)) {
		t.Fatal("it never makes one")
	}
	sc.unit(10).Queue = []protocol.DefID{defs.BotBurner}
	sc.add(2, 13, defs.AdvBotFactory, sc.at(120, 3), 0)
	if p.burnAt = 1; wants(think(burnAfter + 40)) {
		t.Error("and another one while that is being made")
	}
	_, p, think = richScene(t)
	p.At([]uint8{0, uint8(Easy)})
	if wants(think(burnAfter + 20)) {
		t.Error("an easy one makes one")
	}
	sc, _, think = richScene(t)
	sc.remove(100)
	sc.remove(101)
	if wants(think(burnAfter + 20)) {
		t.Error("it makes one for a single factory")
	}
}

// It goes alone, around a tower that would shoot it, and is set off at the target; never with friends around.
func TestAISendsBurner(t *testing.T) {
	sc, p, think := richScene(t)
	sc.add(2, 20, defs.BotBurner, sc.at(200, 1), 0)
	sc.add(1, 110, defs.DefenseTurret, sc.at(400, 1), 0)
	var way []mathx.Vec3
	for _, c := range think(burnAfter) {
		if slices.Contains(c.Units, 20) {
			if c.Kind != protocol.CmdAttackMove || len(c.Units) != 1 {
				t.Fatalf("it gets %+v", c)
			}
			way = append(way, c.Pos)
		}
	}
	if len(way) < 2 || dist(way[len(way)-1], sc.at(645, 1)) > burnFull {
		t.Fatalf("its way is %v", way)
	}
	from, tower := sc.unit(20).Pos, sc.at(400, 1)
	for _, to := range way {
		if d := arcDistance(tower.Norm(), from.Norm(), to.Norm()) * sc.td.Radius; d < defs.Get(defs.DefenseTurret).Weapon.Range && dist(to, tower) < dist(way[len(way)-1], tower) {
			t.Errorf("it passes the tower at %.0f", d)
		}
		from = to
	}
	blast := func(tick uint64) bool {
		return slices.ContainsFunc(think(tick), func(c protocol.Command) bool { return c.Kind == protocol.CmdDetonate && c.Units[0] == 20 })
	}
	sc.unit(20).Orders = 1
	if blast(burnAfter + 20) {
		t.Error("it goes off right where it starts")
	}
	sc.unit(20).Pos = sc.at(640, 1.02)
	for i := range 6 { // 3,000 metal of its own
		sc.add(2, protocol.EntityID(30+i), defs.BotAssault, sc.at(560, 1+0.02*float64(i)), 1)
	}
	if blast(burnAfter + 40) {
		t.Error("it takes its own army along")
	}
	for i := range 6 {
		sc.remove(protocol.EntityID(30 + i))
	}
	if !blast(burnAfter + 60) {
		t.Error("it doesn't go off at the target")
	}
	if len(p.army) != 0 {
		t.Error("it counts as a soldier")
	}
}

// With nowhere to go it waits where it hurts nobody of its own.
func TestAIKeepsBurner(t *testing.T) {
	sc, _, think := richScene(t)
	for i := range 3 {
		sc.remove(protocol.EntityID(100 + i))
	}
	sc.add(2, 20, defs.BotBurner, sc.at(90, 1), 0)
	for _, c := range think(burnAfter) {
		if slices.Contains(c.Units, 20) {
			if c.Kind != protocol.CmdMove || dist(c.Pos, sc.at(0, 0)) < burnOwn || dist(c.Pos, sc.at(80, 0)) < burnOwn {
				t.Errorf("it is sent to %v", c)
			}
			return
		}
	}
	t.Error("it stays in the base")
}

// Everybody leaves ground that radiates, the commander first, and nobody is sent in.
func TestAILeavesFallout(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	pos := sc.at(60, 0)
	sc.add(2, 10, defs.BotHeavy, sc.at(80, 0.3), 0)
	sc.add(2, 11, defs.BotFabricator, sc.at(150, 0), 0)
	sc.add(2, 12, defs.BotHeavy, sc.at(400, 0), 0)
	sc.add(2, 13, defs.BotFabricator, sc.at(230, 0), 1)
	sc.unit(13).OrderQueue = []protocol.OrderState{{Kind: protocol.OrderMove, Body: sc.td.Body, Pos: sc.at(20, 0)}}
	s := sc.snap(100)
	s.Fallouts = []protocol.FalloutState{{ID: 7, Body: sc.td.Body, Pos: pos, Radius: 150, Opens: 25, Ends: 225, Age: 30}}
	cmds := p.Think(s)
	to := map[protocol.EntityID]mathx.Vec3{}
	first := protocol.EntityID(0)
	for _, c := range cmds {
		for _, id := range c.Units {
			if c.Kind == protocol.CmdMove && first == 0 {
				first = id
			}
			to[id] = c.Pos
		}
		if c.Kind == protocol.CmdBuild {
			t.Errorf("somebody builds: %+v", c)
		}
	}
	if first != 2 {
		t.Errorf("%d gets out first, not the commander", first)
	}
	for _, id := range []protocol.EntityID{2, 10, 11, 13} {
		if d := dist(to[id], pos); d < 150 || d > 200 {
			t.Errorf("%d goes to %.0f from the middle", id, d)
		}
	}
	if at, ok := to[12]; ok && dist(at, pos) < 150 {
		t.Error("one from outside is sent in")
	}
	for i := range sc.units { // on their way: no second order, and no other
		sc.units[i].Orders = 1
	}
	s2 := sc.snap(120)
	s2.Fallouts = s.Fallouts
	for _, c := range p.Think(s2) {
		if c.Kind != protocol.CmdQueueUnit && len(c.Units) > 0 && !slices.Contains(c.Units, 12) {
			t.Errorf("on their way out they get %+v", c)
		}
	}
}

// Three shoot at a bomb that comes, those who reach farthest, and the others and the commander make room.
func TestAIShootsBurner(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	bomb := sc.at(150, 0)
	sc.add(1, 50, defs.BotBurner, bomb, 1)
	for i := range 8 {
		def := defs.BotHeavy
		if i >= 6 {
			def = defs.BotSniper
		}
		sc.add(2, protocol.EntityID(10+i), def, sc.at(60+8*float64(i), 0.1), 0)
	}
	var guns []protocol.EntityID
	away := 0
	for _, c := range p.Think(sc.snap(100)) {
		switch {
		case c.Kind == protocol.CmdAttack && c.Target == 50:
			guns = append(guns, c.Units...)
		case c.Kind == protocol.CmdMove:
			if d := dist(c.Pos, bomb); d < 150 {
				t.Errorf("%v go to %.0f from it", c.Units, d)
			}
			away += len(c.Units)
		case c.Kind == protocol.CmdAttackMove:
			t.Errorf("%v go at it together", c.Units)
		}
	}
	if len(guns) != bombGuns || !slices.Contains(guns, 16) || !slices.Contains(guns, 17) {
		t.Errorf("%v shoot at it", guns)
	}
	if away < 5 {
		t.Errorf("only %d make room", away)
	}
}

// The cheapest way goes around what is dear, and is the shortest where nothing is.
func TestCheapestWalk(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	p.Think(sc.snap(0))
	from, to := sc.at(0, 0), sc.at(500, 1)
	way := p.sneak(from, to, nil)
	if way == nil {
		t.Fatal("no way")
	}
	length := func(way []mathx.Vec3) (sum float64) {
		at := from
		for _, q := range way {
			sum, at = sum+dist(at, q), q
		}
		return sum
	}
	short := length(way)
	if walk := p.landDistances(p.loc.Nearest(from.Norm()))[p.loc.Nearest(to.Norm())]; short > walk+40 || math.IsInf(walk, 1) {
		t.Errorf("%.0f to walk, want about %.0f", short, walk)
	}
	gunAt := way[len(way)/2]
	around := p.sneak(from, to, []gun{{gunAt, 100, 50}})
	if length(around) <= short {
		t.Errorf("around a gun it is %.0f, straight %.0f", length(around), short)
	}
	for _, q := range around {
		if dist(q, gunAt) < 90 {
			t.Errorf("it passes the gun at %.0f", dist(q, gunAt))
		}
	}
}
