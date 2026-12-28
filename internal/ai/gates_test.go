package ai

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func ofKind(cmds []protocol.Command, k protocol.CommandKind, def protocol.DefID) []protocol.Command {
	var out []protocol.Command
	for _, c := range cmds {
		if c.Kind == k && c.Def == def {
			out = append(out, c)
		}
	}
	return out
}

// gateScene is an established AI (player 2) with an outpost of two extractors
// and a turret on the moon, a builder there and one at home.
func gateScene(t *testing.T) (sc *scene, p *Player, moon protocol.TerrainData, spot func(i int) mathx.Vec3, on func(owner protocol.PlayerID, id protocol.EntityID, def protocol.DefID, pos mathx.Vec3)) {
	sc = newScene(t)
	moon = moonTerrain(t)
	p = New(2, sc.td)
	p.AddTerrain(moon)
	var spots []mathx.Vec3 // on land, nearest to the first one first
	for _, s := range moon.MetalSpots {
		if !moon.Water[s] {
			spots = append(spots, moon.Cells[s].Scale(moon.Radius))
		}
	}
	first := spots[0]
	slices.SortStableFunc(spots, func(a, b mathx.Vec3) int {
		if dist(a, first) < dist(b, first) {
			return -1
		}
		return 1
	})
	spot = func(i int) mathx.Vec3 { return spots[i] }
	on = func(owner protocol.PlayerID, id protocol.EntityID, def protocol.DefID, pos mathx.Vec3) {
		sc.add(owner, id, def, pos, 0)
		sc.unit(id).Body = sim.MoonID
	}
	established(sc, 0)
	on(2, 200, defs.MetalExtractor, spot(0))
	on(2, 201, defs.MetalExtractor, spot(1))
	on(2, 202, defs.DefenseTurret, moon.Cells[moon.Neighbors[p.others[0].loc.Nearest(spot(0).Norm())][0]].Scale(moon.Radius))
	return sc, p, moon, spot, on
}

func rich(sc *scene, tick uint64) protocol.Snapshot {
	established(sc, tick)
	return incomeSnap(sc, tick, 2*gateIncome)
}

// With an enemy on the moon and the income for it, the outpost's builder puts a
// teleporter up there, and then a fabricator builds the other end at home.
func TestAIBuildsTeleporters(t *testing.T) {
	sc, p, _, spot, on := gateScene(t)
	on(2, 210, defs.BotFabricator, spot(0).Add(spot(1)).Norm().Scale(spot(0).Len()))
	gates := func(s protocol.Snapshot) []protocol.Command {
		return ofKind(p.Think(s), protocol.CmdBuild, defs.Teleporter)
	}
	if got := gates(rich(sc, 0)); len(got) != 0 {
		t.Fatalf("no enemy there: %+v", got)
	}
	on(1, 300, defs.MetalExtractor, spot(6))
	if got := gates(incomeSnap(sc, 20, orbitIncome)); len(got) != 0 {
		t.Fatalf("too poor for it: %+v", got)
	}
	got := gates(rich(sc, 40))
	if len(got) != 1 || got[0].Body != sim.MoonID || !slices.Equal(got[0].Units, []protocol.EntityID{210}) {
		t.Fatalf("want one on the moon by 210, got %+v", got)
	}
	on(2, 220, defs.Teleporter, got[0].Pos.Norm().Scale(spot(0).Len()))
	sc.unit(220).Built = 0.1
	sc.add(2, 230, defs.VehicleFabricator, sc.at(40, 1), 0)
	if got := gates(rich(sc, 60)); len(got) != 0 {
		t.Fatalf("the other end before the first is finished: %+v", got)
	}
	// Its builder has died: the next one there goes on with it.
	tick := uint64(60 + reserveTicks)
	if got := ofKind(p.Think(rich(sc, tick)), protocol.CmdAssist, ""); len(got) != 1 || got[0].Target != 220 || got[0].Units[0] != 210 {
		t.Fatalf("want 210 to finish it, got %+v", got)
	}
	sc.unit(220).Built = 1
	got = gates(rich(sc, tick+20))
	if len(got) != 1 || got[0].Body != sc.td.Body || !slices.Equal(got[0].Units, []protocol.EntityID{230}) {
		t.Fatalf("want one at home by 230, got %+v", got)
	}
	sc.add(2, 221, defs.Teleporter, got[0].Pos.Norm().Scale(sc.td.Radius), 0)
	if got := gates(rich(sc, tick+40)); len(got) != 0 {
		t.Fatalf("has both: %+v", got)
	}
}

// The army goes through once it is strong enough, gathers there, attacks what
// the enemy has on the moon, comes home, and the link is cut.
func TestAIAttacksThroughTeleporters(t *testing.T) {
	sc, p, moon, spot, on := gateScene(t)
	on(2, 220, defs.Teleporter, spot(0).Add(sc.at(0, 0).Scale(0)).Norm().AnyPerp().Scale(60).Add(spot(0)).Norm().Scale(moon.Radius))
	sc.add(2, 221, defs.Teleporter, sc.at(150, 3), 0)
	on(1, 300, defs.DefenseTurret, spot(6))
	tick := uint64(0)
	think := func() []protocol.Command { tick += reaimEvery; return p.Think(rich(sc, tick)) }
	away := func(cmds []protocol.Command, k protocol.CommandKind, b protocol.BodyID) (ids []protocol.EntityID) {
		for _, c := range cmds {
			if c.Kind == k && c.Body == b && c.Units[0] >= 400 {
				ids = append(ids, c.Units...)
			}
		}
		return ids
	}
	var tanks []protocol.EntityID
	for i := range 3 {
		tanks = append(tanks, protocol.EntityID(400+i))
		sc.add(2, tanks[i], defs.VehicleTank, sc.at(50, float64(i)), 0)
	}
	cmds := think()
	if ids := away(cmds, protocol.CmdAttackMove, sim.MoonID); len(ids) != 0 || len(ofKind(cmds, protocol.CmdLink, "")) != 0 {
		t.Fatalf("three tanks are too few, sent %v", ids)
	}
	for i := 3; i < 12; i++ {
		tanks = append(tanks, protocol.EntityID(400+i))
		sc.add(2, tanks[i], defs.VehicleTank, sc.at(50, float64(i)), 0)
	}
	cmds = think()
	sent := away(cmds, protocol.CmdAttackMove, sim.MoonID)
	link := ofKind(cmds, protocol.CmdLink, "")
	if len(sent) < sortieMin || len(link) != 1 || link[0].Units[0] != 221 || link[0].Target != 220 {
		t.Fatalf("sent %v, links %+v", sent, link)
	}
	if first := slices.IndexFunc(cmds, func(c protocol.Command) bool { return c.Kind == protocol.CmdLink }); cmds[first+1].Kind != protocol.CmdAttackMove {
		t.Error("the link has to come before the order through it")
	}
	sc.unit(220).Link, sc.unit(221).Link = 221, 220
	for _, id := range sent {
		sc.unit(id).Orders = 2
	}
	// Half of them are there: they wait for the rest.
	arrive := func(ids []protocol.EntityID) {
		for i, id := range ids {
			u := sc.unit(id)
			u.Body, u.Orders = sim.MoonID, 0
			u.Pos = sc.unit(220).Pos.Add(mathx.V3(20, float64(i), 0)).Norm().Scale(moon.Radius)
		}
	}
	arrive(sent[:2])
	if ids := away(think(), protocol.CmdAttackMove, sim.MoonID); slices.ContainsFunc(ids, func(id protocol.EntityID) bool { return !slices.Contains(sent, id) }) {
		t.Errorf("sent more while the first are still crossing: %v", ids)
	}
	if p.others[0].army.out {
		t.Fatal("attacks before all are there")
	}
	arrive(sent)
	cmds = think()
	hit := false
	for _, c := range cmds {
		hit = hit || c.Kind == protocol.CmdAttackMove && c.Body == sim.MoonID && len(c.Units) == len(sent) && dist(c.Pos, spot(6)) < 1
	}
	if !hit {
		t.Fatalf("want all %d at the turret, got %+v", len(sent), army(cmds))
	}
	// Whoever hasn't got through after a while is given up on.
	u := sc.unit(sent[0])
	u.Body, u.Orders = sc.td.Body, 2
	p.army = append(p.army, soldier{id: u.ID, role: roleAway, to: sim.MoonID})
	slices.SortFunc(p.army, func(a, b soldier) int { return int(a.id) - int(b.id) })
	tick += sortieGather
	if ids := away(think(), protocol.CmdMove, sc.td.Body); !slices.Contains(ids, u.ID) {
		t.Errorf("%d waits at a closed teleporter, called back %v", u.ID, ids)
	}
	// It falls: home again, and no link without anybody to use it.
	sc.remove(300)
	arrive(sent)
	think()
	if ids := away(p.Think(rich(sc, tick+reaimEvery)), protocol.CmdMove, sc.td.Body); len(ids) != 0 {
		t.Log("told again", ids)
	}
	for _, id := range sent {
		u := sc.unit(id)
		u.Body, u.Pos, u.Orders = sc.td.Body, sc.at(120, float64(id)), 0
	}
	tick += gateLinger + reaimEvery
	if link := ofKind(think(), protocol.CmdLink, ""); len(link) != 1 || link[0].Units[0] != 221 || link[0].Target != 0 {
		t.Fatalf("want the link cut, got %+v", link)
	}
}

// Help for an outpost under attack, unless the base is.
func TestAIHelpsOutpost(t *testing.T) {
	for _, atHome := range []bool{false, true} {
		sc, p, moon, spot, on := gateScene(t)
		on(2, 220, defs.Teleporter, spot(0).Norm().AnyPerp().Scale(60).Add(spot(0)).Norm().Scale(moon.Radius))
		sc.add(2, 221, defs.Teleporter, sc.at(150, 3), 0)
		for i := range 8 {
			sc.add(2, protocol.EntityID(400+i), defs.VehicleTank, sc.at(50, float64(i)), 0)
		}
		on(1, 300, defs.VehicleTank, spot(1).Add(mathx.V3(15, 0, 0)).Norm().Scale(moon.Radius))
		if atHome {
			sc.add(1, 301, defs.VehicleTank, sc.at(200, 0), 0)
		}
		sent := false
		for _, c := range p.Think(rich(sc, 20)) {
			sent = sent || c.Kind == protocol.CmdAttackMove && c.Body == sim.MoonID && len(c.Units) >= sortieMin
		}
		if sent == atHome {
			t.Errorf("base under attack %v: help sent %v", atHome, sent)
		}
	}
}

// Units that can't get through a closed teleporter go home and stay there for a
// while; two outposts don't share a teleporter at home; an army that has lost
// its way home gets a new one.
func TestAITeleporterTroubles(t *testing.T) {
	sc, p, moon, spot, on := gateScene(t)
	beside := func(i int) mathx.Vec3 {
		return spot(i).Norm().AnyPerp().Scale(60).Add(spot(i)).Norm().Scale(moon.Radius)
	}
	on(2, 220, defs.Teleporter, beside(0))
	sc.add(2, 221, defs.Teleporter, sc.at(150, 3), 0)
	sc.add(2, 223, defs.Teleporter, sc.at(150, 4), 0)
	on(1, 300, defs.MetalExtractor, spot(6))
	for i := range 30 {
		sc.add(2, protocol.EntityID(400+i), defs.VehicleTank, sc.at(50, float64(i)), 0)
	}
	sends, most, next := 0, 0, protocol.EntityID(430)
	for tick := uint64(20); tick < 200*20; tick += ThinkEvery {
		for _, c := range p.Think(rich(sc, tick)) {
			switch {
			case c.Kind == protocol.CmdLink && c.Target != 0:
				sc.unit(221).Link, sc.unit(220).Link = 220, 221
			case c.Kind == protocol.CmdAttackMove && c.Body == sim.MoonID:
				sends++
				for _, id := range c.Units {
					sc.unit(id).Orders = 2
				}
			}
		}
		most = max(most, p.crossing(&p.others[0]))
		if tick%400 == 0 { // the factories go on
			sc.add(2, next, defs.VehicleTank, sc.at(60, float64(next)), 0)
			next++
		}
	}
	if sends != 1 || most > 8 || p.crossing(&p.others[0]) != 0 {
		t.Errorf("closed teleporter: sent %d times, up to %d waiting, %d still", sends, most, p.crossing(&p.others[0]))
	}

	// Two outposts at once: each has its own teleporter at home.
	a, b := p.gates[slices.IndexFunc(p.gates, func(g gate) bool { return g.id == 221 })], gate{id: 900, body: 3, built: true}
	for i := range p.gates {
		p.gates[i].link = 0
	}
	p.gates = append(p.gates, b)
	a.link = 0
	p.link(a, p.gates[slices.IndexFunc(p.gates, func(g gate) bool { return g.id == 220 })])
	if near, _, ok := p.pair(&outpost{td: protocol.TerrainData{Body: 3}}); !ok || near.id != 223 {
		t.Errorf("the second outpost gets %+v", near)
	}

	// The teleporter on the moon is gone and so is the enemy.
	sc.remove(220)
	sc.remove(300)
	sc.unit(221).Link = 0
	on(2, 210, defs.BotFabricator, spot(3))
	on(2, 390, defs.VehicleTank, spot(3))
	sc.remove(200)
	sc.remove(201)
	got := ofKind(p.Think(rich(sc, contestedFor+20000)), protocol.CmdBuild, defs.Teleporter)
	if len(got) != 1 || got[0].Body != sim.MoonID {
		t.Errorf("the army on the moon needs a way home, got %+v", got)
	}
}
