package ai

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// queued returns the defs queued by CmdQueueUnit commands in cmds.
func queued(cmds []protocol.Command) []protocol.DefID {
	var out []protocol.DefID
	for _, c := range cmds {
		if c.Kind == protocol.CmdQueueUnit {
			out = append(out, c.Def)
		}
	}
	return out
}

// An air factory builds bombers (they hit the ground) until the enemy has
// armed air; then it builds fighters, until the AI has minAA air-capable
// units. Fighters (air only) never join a wave against the land commander.
func TestAIBuildsAntiAirAgainstEnemyAir(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.add(2, 5, defs.AirFactory, sc.at(60, 0), 0)
	sc.add(2, 6, defs.BotFabricator, sc.at(30, 1), 1) // so the factory doesn't start with one
	if got := queued(p.Think(sc.snap(0))); !slices.Equal(got, []protocol.DefID{defs.AirBomber}) {
		t.Fatalf("no enemy air: want a bomber queued, got %v", got)
	}

	sc.add(1, 50, defs.AirBomber, sc.at(900, 1), 1) // far away: still a reason to build anti-air
	if got := queued(p.Think(sc.snap(20))); !slices.Equal(got, []protocol.DefID{defs.AirFighter}) {
		t.Fatalf("enemy bomber: want a fighter queued, got %v", got)
	}
	// A fighter in the queue counts: no second one while it is building.
	sc.unit(5).Queue = []protocol.DefID{defs.AirFighter}
	p.Think(sc.snap(40))
	if p.myAA != 1 || !p.wantAA() {
		t.Fatalf("queued fighter: myAA %d, wantAA %v; want 1, true", p.myAA, p.wantAA())
	}
	sc.unit(5).Queue = nil
	for i := range minAA {
		sc.add(2, protocol.EntityID(20+i), defs.AirFighter, sc.at(40, float64(i)), 0)
	}
	if got := queued(p.Think(sc.snap(60))); !slices.Equal(got, []protocol.DefID{defs.AirBomber}) {
		t.Fatalf("%d fighters vs 1 bomber: want bombers again, got %v", minAA, got)
	}

	// Six raiders and the fighters at home: only the raiders launch.
	var raiders []protocol.EntityID
	for i := range firstWave {
		id := protocol.EntityID(30 + i)
		raiders = append(raiders, id)
		sc.add(2, id, defs.BotRaider, sc.at(20, float64(i)), 0)
	}
	got := army(p.Think(sc.snap(80)))
	if len(got) != 1 || !slices.Equal(got[0].Units, raiders) {
		t.Fatalf("want a wave of just the raiders %v, got %+v", raiders, got)
	}
	for _, s := range p.army {
		if s.def == defs.AirFighter && s.role != roleHome {
			t.Fatalf("fighter %d left home (role %d)", s.id, s.role)
		}
	}
}

// With a bomber and a raider both near the base, fighters go for the bomber
// and land units for the raider, even though the bomber is closer.
func TestAIDefendsAgainstAirAndLand(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.add(2, 10, defs.AirFighter, sc.at(30, 0), 0)
	sc.add(2, 11, defs.BotRaider, sc.at(30, 1), 0)
	sc.add(2, 12, defs.VehicleTank, sc.at(30, 2), 0)
	p.Think(sc.snap(0))
	bomber, raider := sc.at(100, 1), sc.at(200, 2)
	sc.add(1, 50, defs.AirBomber, bomber, 1)
	sc.add(1, 51, defs.BotRaider, raider, 1)
	got := army(p.Think(sc.snap(20)))
	if len(got) != 2 ||
		got[0].Pos != bomber || !slices.Equal(got[0].Units, []protocol.EntityID{10}) ||
		got[1].Pos != raider || !slices.Equal(got[1].Units, []protocol.EntityID{11, 12}) {
		t.Fatalf("want fighter 10 at the bomber %v and 11, 12 at the raider %v; got %+v", bomber, raider, got)
	}
	// Only a bomber left: the land units can't hit it and stand down.
	sc.remove(51)
	for _, id := range []protocol.EntityID{10, 11, 12} {
		sc.unit(id).Orders = 1
	}
	if got := army(p.Think(sc.snap(40))); len(got) != 0 {
		t.Fatalf("fighter already on its way, land units can't help: want no orders, got %+v", got)
	}
	for _, s := range p.army {
		want := roleHome
		if s.id == 10 {
			want = roleDefend
		}
		if s.role != want {
			t.Fatalf("unit %d: role %d, want %d", s.id, s.role, want)
		}
	}
}

// A submarine off the coast is nothing for units without torpedoes: they stay ready for the
// raider that comes after it.
func TestAILeavesSubmarines(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.add(2, 11, defs.BotRaider, sc.at(30, 1), 0)
	sc.add(2, 12, defs.VehicleTank, sc.at(30, 2), 0)
	p.Think(sc.snap(0))
	sc.add(1, 50, defs.NavalSub, sc.at(100, 1), 1)
	if got := army(p.Think(sc.snap(20))); len(got) != 0 {
		t.Fatalf("land units go for a submarine: %+v", got)
	}
	raider := sc.at(200, 2)
	sc.add(1, 51, defs.BotRaider, raider, 1)
	got := army(p.Think(sc.snap(40)))
	if len(got) != 1 || got[0].Pos != raider || !slices.Equal(got[0].Units, []protocol.EntityID{11, 12}) {
		t.Fatalf("want both at the raider %v, got %+v", raider, got)
	}
}

// A naval factory never makes a fabricator (it couldn't reach land sites),
// even when the AI wants one; an air factory does.
func TestAINoNavalFabricators(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	p.Think(sc.snap(0))
	site, ok := p.baseSite(defs.NavalFactory)
	if !ok {
		t.Fatal("no naval site")
	}
	sc.add(2, 5, defs.NavalFactory, site.Scale(sc.td.Radius), 0)
	if got := queued(p.Think(sc.snap(20))); !slices.Equal(got, []protocol.DefID{defs.NavalFrigate}) {
		t.Fatalf("no fabricators yet: naval factory should queue a frigate, got %v", got)
	}
	sc.remove(5)
	sc.add(2, 6, defs.AirFactory, sc.at(60, 0), 0)
	if got := queued(p.Think(sc.snap(40))); !slices.Equal(got, []protocol.DefID{defs.AirFabricator}) {
		t.Fatalf("no fabricators yet: air factory should queue one, got %v", got)
	}
}

// waterCells returns a few cells of the first water body that reaches the
// enemy, starting with its lowest-index cell and then its neighbors.
func waterCells(t *testing.T, p *Player, n int) []int32 {
	t.Helper()
	for c := range p.td.Cells {
		if sea := p.sea[c]; sea >= 0 && p.seaOK[sea] {
			out := []int32{int32(c)}
			for _, nb := range p.td.Neighbors[c] {
				if len(out) < n && p.sea[nb] == sea {
					out = append(out, nb)
				}
			}
			if len(out) == n {
				return out
			}
		}
	}
	t.Fatal("no water body reaches the enemy")
	return nil
}

// Naval units wait for fleetSize, then sail together to the water cell
// closest to the enemy commander; units on course are not re-ordered.
func TestAIFleetSails(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	p.Think(sc.snap(0))
	cells := waterCells(t, p, fleetSize)
	var fleet []protocol.EntityID
	for i, c := range cells[:fleetSize-1] {
		id := protocol.EntityID(10 + i)
		fleet = append(fleet, id)
		sc.add(2, id, defs.NavalFrigate, sc.td.Cells[c].Scale(sc.td.Radius), 0)
	}
	if got := army(p.Think(sc.snap(reaimEvery))); len(got) != 0 {
		t.Fatalf("%d ships (< fleetSize) sailed: %+v", len(fleet), got)
	}
	id := protocol.EntityID(10 + fleetSize - 1)
	fleet = append(fleet, id)
	sc.add(2, id, defs.NavalDestroyer, sc.td.Cells[cells[fleetSize-1]].Scale(sc.td.Radius), 0)
	got := army(p.Think(sc.snap(2 * reaimEvery)))
	if len(got) != 1 || got[0].Kind != protocol.CmdAttackMove || !slices.Equal(got[0].Units, fleet) {
		t.Fatalf("want fleet %v to attack-move, got %+v", fleet, got)
	}
	want, _ := p.seaTarget(p.sea[cells[0]], sc.unit(1).Pos)
	if got[0].Pos != want || p.sea[p.loc.Nearest(got[0].Pos.Norm())] != p.sea[cells[0]] {
		t.Fatalf("fleet sent to %v, want %v (closest water of its sea to the enemy)", got[0].Pos, want)
	}
	for _, id := range fleet {
		sc.unit(id).Orders = 1
	}
	if got := army(p.Think(sc.snap(3 * reaimEvery))); len(got) != 0 {
		t.Fatalf("re-ordered a fleet on course: %+v", got)
	}
	for _, s := range p.army {
		if s.role != roleFleet {
			t.Fatalf("ship %d has role %d, want roleFleet", s.id, s.role)
		}
	}
}

// A naval factory goes only on water whose sea reaches the enemy and next to
// land a builder can walk to.
func TestAINavalSiteNeedsSeaRoute(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	p.Think(sc.snap(0))
	dir, ok := p.baseSite(defs.NavalFactory)
	if !ok {
		t.Fatal("seed 1, player 2: no naval site near the base")
	}
	c := p.loc.Nearest(dir)
	if !p.td.Water[c] || !p.seaOK[p.sea[c]] || !p.navalSite(c) {
		t.Fatalf("naval site cell %d: water %v, sea reaches enemy %v", c, p.td.Water[c], p.seaOK[p.sea[c]])
	}
	clear(p.seaOK)
	if dir, ok := p.baseSite(defs.NavalFactory); ok {
		t.Fatalf("no sea reaches the enemy, but got a naval site at %v", dir)
	}
}

// AI vs AI on seed 4 (where the sea joins the bases): the AIs build air and
// naval factories (naval only on water that reaches the enemy), and their
// air and naval combat units get built and sent out.
func TestAIUsesAirAndNaval(t *testing.T) {
	const limit = 20000
	w, d := newGame(t, 4, 1, 2)
	built := map[protocol.EntityID]protocol.DefID{} // lookups and per-def tallies only
	var orderedAir, orderedNaval bool
	done := func() bool {
		n := map[protocol.DefID]int{}
		for _, def := range built {
			n[def]++
		}
		return orderedAir && orderedNaval && n[defs.AirBomber] > 0 && n[defs.AirFighter] > 0 &&
			n[defs.NavalFrigate]+n[defs.NavalDestroyer] >= fleetSize
	}
	for tick := 0; tick < limit && !done(); tick++ {
		d.Step(nil)
		for _, c := range d.last {
			if c.Kind != protocol.CmdAttackMove && c.Kind != protocol.CmdAttack {
				continue
			}
			for _, id := range c.Units {
				if u := w.Unit(id); u != nil {
					orderedAir = orderedAir || u.Def.Layer == protocol.LayerAir
					orderedNaval = orderedNaval || u.Def.Layer == protocol.LayerNaval
				}
			}
		}
		for _, u := range w.Units {
			if u.Built < 1 || built[u.ID] != "" {
				continue
			}
			built[u.ID] = u.Def.ID
			if u.Def.ID == defs.NavalFactory {
				p := d.ais[u.Owner-1]
				c := p.loc.Nearest(u.Pos.Norm())
				if !p.td.Water[c] || !p.seaOK[p.sea[c]] {
					t.Errorf("p%d naval factory on cell %d: water %v, sea reaches enemy %v", u.Owner, c, p.td.Water[c], p.seaOK[p.sea[c]])
				}
			}
		}
		if w.Unit(w.Players[0].Commander) == nil || w.Unit(w.Players[1].Commander) == nil {
			break
		}
	}
	seen := map[protocol.DefID]int{}
	for _, def := range built {
		seen[def]++
	}
	t.Logf("tick %d: air ordered %v, naval ordered %v; built %v", w.Tick(), orderedAir, orderedNaval, seen)
	for _, id := range []protocol.DefID{defs.AirFactory, defs.NavalFactory} {
		if seen[id] == 0 {
			t.Errorf("no %s built", id)
		}
	}
	if seen[defs.AirBomber] == 0 || seen[defs.AirFighter] == 0 || seen[defs.NavalFrigate]+seen[defs.NavalDestroyer] < fleetSize {
		t.Errorf("want bombers, fighters and a fleet built, got %v", seen)
	}
	if !orderedAir || !orderedNaval {
		t.Errorf("air units ordered %v, naval units ordered %v: want both", orderedAir, orderedNaval)
	}
}
