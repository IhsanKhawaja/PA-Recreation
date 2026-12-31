package ai

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// rich is sc.snap with income metal per second and energy to spare.
func (sc *scene) rich(tick uint64, income float64) protocol.Snapshot {
	s := sc.snap(tick)
	s.Players[1].Metal = protocol.Resource{Income: income, Demand: income, Stored: 1000, Capacity: 1500}
	s.Players[1].Energy = protocol.Resource{Income: 200000, Stored: 40000, Capacity: 45000}
	return s
}

// town gives the AI two factories, a power plant and n extractors on the metal
// spots closest to its base, with IDs from 100.
func (sc *scene) town(p *Player, n int) {
	sc.add(2, 90, defs.BotFactory, sc.at(60, 1), 0)
	sc.add(2, 91, defs.VehicleFactory, sc.at(60, 2), 0)
	sc.add(2, 92, defs.EnergyPlant, sc.at(60, 3), 0)
	sc.unit(90).Queue, sc.unit(91).Queue = []protocol.DefID{defs.BotHeavy}, []protocol.DefID{defs.VehicleTank}
	spots := slices.Clone(sc.td.MetalSpots)
	slices.SortStableFunc(spots, func(a, b int32) int {
		return int(1000 * (sc.td.Cells[a].AngleTo(sc.base) - sc.td.Cells[b].AngleTo(sc.base)))
	})
	for i, c := range spots[:n] {
		sc.add(2, protocol.EntityID(100+i), defs.MetalExtractor, sc.td.Cells[c].Scale(sc.td.Radius), 0)
	}
}

func orderOf(cmds []protocol.Command, id protocol.EntityID) protocol.Command {
	for _, c := range cmds {
		if slices.Contains(c.Units, id) {
			return c
		}
	}
	return protocol.Command{}
}

// A fabricator puts up a radar once there is an economy, and only one at the
// base. The commander can't build any.
func TestAIBuildsRadar(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.town(p, radarAfter)
	sc.add(2, 200, defs.BotFabricator, sc.at(30, 0), 0)
	if c := orderOf(p.Think(sc.rich(0, radarIncome-1)), 200); c.Def == defs.Radar {
		t.Error("a radar before the economy allows")
	}
	p = New(2, sc.td)
	cmds := p.Think(sc.rich(0, radarIncome+1))
	c := orderOf(cmds, 200)
	if c.Kind != protocol.CmdBuild || c.Def != defs.Radar {
		t.Fatalf("the fabricator got %+v, want a radar", c)
	}
	if got := orderOf(cmds, 2); got.Def == defs.Radar {
		t.Error("the commander was told to build a radar")
	}
	if got := orderOf(p.Think(sc.rich(20, radarIncome+1)), 200); got.Def == defs.Radar {
		t.Error("a second radar at the base")
	}
}

// A blip that stays where it is counts as a building, one that moves doesn't.
func TestAITakesStillBlipsForBuildings(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	still := sc.at(500, 1)
	for tick := uint64(0); tick <= blipStill; tick += ThinkEvery {
		s := sc.snap(tick)
		s.Blips = []protocol.BlipState{{Body: sc.td.Body, Pos: still}, {Body: sc.td.Body, Pos: sc.at(400+float64(tick)/10, 2)}, {Body: 9, Pos: still}}
		slices.SortFunc(s.Blips, func(a, b protocol.BlipState) int {
			if before(a.Pos, b.Pos) {
				return -1
			}
			return 1
		})
		p.Think(s)
		if tick < blipStill && len(p.known) != 0 {
			t.Fatalf("tick %d: known %+v", tick, p.known)
		}
	}
	if len(p.known) != 1 || p.known[0].pos != still || p.known[0].def != "" {
		t.Fatalf("known %+v, want the blip that stands still", p.known)
	}
}

// Of all the unarmed aircraft only the Gnat is a scout, not a transport or one
// that heals.
func TestAIOnlyScout(t *testing.T) {
	for i := range defs.All {
		if d := &defs.All[i]; isScout(d) != (d.ID == defs.AirScout) {
			t.Errorf("%s: isScout = %v", d.ID, isScout(d))
		}
	}
}

// An air factory makes a scout, which looks at the enemy's base first, and the
// next one only comes when that one is gone and some time has passed.
func TestAIScouts(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.add(2, 5, defs.AirFactory, sc.at(60, 0), 0)
	sc.add(2, 6, defs.BotFabricator, sc.at(30, 1), 1)
	sc.add(2, 7, defs.BotFabricator, sc.at(30, 2), 1)
	enemy := sc.unit(1).Pos
	sc.remove(1)
	p.SetStarts([]mathx.Vec3{enemy, sc.unit(2).Pos})
	if got := queued(p.Think(sc.snap(scoutFirst))); !slices.Equal(got, []protocol.DefID{defs.AirScout}) {
		t.Fatalf("queued %v, want a scout", got)
	}
	if got := queued(p.Think(sc.snap(scoutFirst + 20))); slices.Contains(got, defs.AirScout) {
		t.Fatal("a second scout right away")
	}
	sc.add(2, 8, defs.AirScout, sc.at(60, 0), 0)
	if c := orderOf(p.Think(sc.snap(scoutFirst+40)), 8); c.Kind != protocol.CmdMove || c.Pos != enemy {
		t.Fatalf("the scout got %+v, want to fly to %v", c, enemy)
	}
	if got := queued(p.Think(sc.snap(scoutFirst + 3*scoutEvery))); slices.Contains(got, defs.AirScout) {
		t.Error("another scout while one is alive")
	}
}

// Artillery goes where it reaches an enemy building the AI knows of, never into
// the range of an enemy turret, and nowhere without a target.
func TestAIPlacesArtillery(t *testing.T) {
	sc := newScene(t)
	sc.walkable()
	p := New(2, sc.td)
	sc.town(p, gunAfter)
	sc.add(2, 201, defs.Radar, sc.at(80, 2), 0)
	sc.add(2, 200, defs.BotFabricator, sc.at(30, 0), 0)
	if c := orderOf(p.Think(sc.rich(0, gunIncome+5)), 200); c.Def == defs.Artillery {
		t.Fatal("artillery with nothing to shoot at")
	}
	p = New(2, sc.td)
	target := sc.at(300, 0.5)
	sc.add(1, 300, defs.MetalExtractor, target, 0)
	c := orderOf(p.Think(sc.rich(0, gunIncome+5)), 200)
	if c.Kind != protocol.CmdBuild || c.Def != defs.Artillery {
		t.Fatalf("got %+v, want artillery", c)
	}
	if d := dist(c.Pos.Scale(sc.td.Radius), target); d > defs.Get(defs.Artillery).Weapon.Range {
		t.Errorf("it stands %.0f from its target, out of range", d)
	}
	// With turrets all over the place there is nowhere safe.
	for i := range 40 {
		sc.add(1, protocol.EntityID(400+i), defs.DefenseTurret, sc.at(float64(100+50*(i%5)), float64(i)*0.8), 0)
	}
	p = New(2, sc.td)
	p.Think(sc.rich(0, gunIncome+5))
	for _, r := range p.reserved {
		if r.def == defs.Artillery && p.threatened(r.dir.Scale(sc.td.Radius)) {
			t.Error("artillery in range of an enemy turret")
		}
	}
}

// silo is a scene with a loaded silo, and the AI's view of it.
func silo(t *testing.T) (*scene, *Player) {
	sc := newScene(t)
	sc.add(2, 50, defs.NukeLauncher, sc.at(80, 0), 0)
	sc.unit(50).Ammo, sc.unit(50).Loaded = 1, defs.NukeMissile
	return sc, New(2, sc.td)
}

// The AI launches at a commander it sees, not where its own army stands, not
// past a battery, and waits for a fresh look when it has lost sight of it.
func TestAILaunchesMissiles(t *testing.T) {
	sc, p := silo(t)
	enemy := sc.unit(1).Pos
	c := orderOf(p.Think(sc.snap(20)), 50)
	if c.Kind != protocol.CmdSpecial || c.Pos != enemy || c.Body != sc.td.Body {
		t.Fatalf("got %+v, want a launch at the commander", c)
	}

	sc, p = silo(t)
	for i := range 20 { // its own titans in the blast
		sc.add(2, protocol.EntityID(60+i), defs.VehicleTitan, enemy.Add(sc.base.AnyPerp().Scale(float64(i))), 1)
	}
	if c := orderOf(p.Think(sc.snap(20)), 50); c.Kind == protocol.CmdSpecial {
		t.Error("launched at its own army")
	}

	sc, p = silo(t)
	sc.add(1, 70, defs.AntiNuke, enemy.Add(sc.base.AnyPerp().Scale(30)), 0)
	if c := orderOf(p.Think(sc.snap(20)), 50); c.Kind == protocol.CmdSpecial {
		t.Error("launched into a battery")
	}

	sc, p = silo(t)
	sc.unit(50).Ammo, sc.unit(50).Loaded = 0, ""
	p.Think(sc.snap(scoutFirst)) // sees the commander
	sc.remove(1)
	sc.unit(50).Ammo, sc.unit(50).Loaded = 1, defs.NukeMissile
	later := uint64(scoutFirst + nukeFresh + 40)
	if c := orderOf(p.Think(sc.snap(later)), 50); c.Kind == protocol.CmdSpecial {
		t.Error("launched without waiting for a fresh look")
	}
	if !p.needsLook() || !p.wantScout() {
		t.Error("doesn't want a scout to look")
	}
	if c := orderOf(p.Think(sc.snap(later+nukeWait)), 50); c.Kind != protocol.CmdSpecial || c.Pos != enemy {
		t.Errorf("got %+v, want a launch where the commander was last seen", c)
	}
}

// A missile for other planets goes to what the enemy has there.
func TestAILaunchesAcross(t *testing.T) {
	sc, p := silo(t)
	moon := moonTerrain(t)
	p.AddTerrain(moon)
	at := moon.Cells[10].Scale(moon.Radius)
	sc.remove(1)
	s := sc.snap(0)
	for i := range 3 {
		s.Units = append(s.Units, protocol.UnitState{ID: protocol.EntityID(500 + i), Def: defs.AdvBotFactory, Owner: 1, Layer: protocol.LayerLand,
			Body: moon.Body, Pos: at, Health: 1000, MaxHealth: 1000, Built: 1})
	}
	s.Units[1].Ammo, s.Units[1].Loaded = 0, ""
	if i := slices.IndexFunc(s.Units, func(u protocol.UnitState) bool { return u.ID == 50 }); i != 1 {
		t.Fatal("the silo isn't where this test thinks")
	}
	if c := orderOf(p.Think(s), 50); c.Kind != protocol.CmdQueueUnit || c.Def != defs.NukeAcross {
		t.Fatalf("got %+v, want a missile for another planet", c)
	}
	s.Tick = 20
	s.Units[1].Ammo, s.Units[1].Loaded = 1, defs.NukeAcross
	if c := orderOf(p.Think(s), 50); c.Kind != protocol.CmdSpecial || c.Body != moon.Body || c.Pos.Dist(at) > 1 {
		t.Fatalf("got %+v, want a launch at the moon", c)
	}
}

// An advanced fabricator builds a silo only when rich and never early, and a
// battery as soon as somebody else has a silo or a missile.
func TestAIArms(t *testing.T) {
	setup := func() (*scene, *Player) {
		sc := newScene(t)
		p := New(2, sc.td)
		sc.town(p, 1)
		sc.add(2, 201, defs.Radar, sc.at(80, 2), 0)
		sc.add(2, 200, defs.AdvBotFabricator, sc.at(30, 0), 0)
		return sc, p
	}
	sc, p := setup()
	if c := orderOf(p.Think(sc.rich(siloAfter-20, siloIncome*2)), 200); c.Def == defs.NukeLauncher || c.Def == defs.AntiNuke {
		t.Errorf("too early: %+v", c)
	}
	if c := orderOf(p.Think(sc.rich(siloAfter, siloIncome-20)), 200); c.Def == defs.NukeLauncher || c.Def == defs.AntiNuke {
		t.Errorf("too poor: %+v", c)
	}
	if c := orderOf(p.Think(sc.rich(siloAfter+20, siloIncome+20)), 200); c.Def != defs.NukeLauncher {
		t.Errorf("rich and late: got %+v, want a silo", c)
	}

	sc, p = setup()
	s := sc.rich(100, 80)
	s.Ghosts = []protocol.GhostState{{ID: 900, Def: defs.NukeLauncher, Owner: 1, Body: sc.td.Body, Pos: sc.at(1200, 0), Built: 0.5}}
	if c := orderOf(p.Think(s), 200); c.Def != defs.AntiNuke {
		t.Errorf("knows of a silo: got %+v, want a battery", c)
	}
	sc, p = setup()
	s = sc.rich(100, 80)
	s.Projectiles = []protocol.ProjectileState{{ID: 1, Owner: 1, Body: sc.td.Body, Pos: sc.at(1200, 0), From: defs.NukeLauncher, Special: true}}
	if c := orderOf(p.Think(s), 200); c.Def != defs.AntiNuke {
		t.Errorf("saw a missile: got %+v, want a battery", c)
	}
}

// On a sea that reaches the enemy, a Shipwright builds the advanced naval factory
// once the income is there, then helps it build.
func TestAIBuildsAdvancedShips(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	p.Think(sc.rich(0, 50))
	site, ok := p.baseSite(defs.NavalFactory)
	if !ok {
		t.Fatal("no naval site")
	}
	sc.add(2, 5, defs.NavalFactory, site.Scale(sc.td.Radius), 0)
	if got := queued(p.Think(sc.rich(20, shipIncome-20))); slices.Contains(got, defs.NavalFabricator) {
		t.Error("a Shipwright too early")
	}
	if got := queued(p.Think(sc.rich(40, shipIncome+20))); !slices.Contains(got, defs.NavalFabricator) {
		t.Fatalf("queued %v, want a Shipwright", got)
	}
	sc.add(2, 6, defs.NavalFabricator, site.Scale(sc.td.Radius), 0)
	if got := queued(p.Think(sc.rich(60, shipIncome+20))); slices.Contains(got, defs.NavalFabricator) {
		t.Error("a second Shipwright")
	}
	p.reserved = nil
	c := orderOf(p.Think(sc.rich(80, shipIncome+20)), 6)
	if c.Kind != protocol.CmdBuild || c.Def != defs.AdvNavalFactory || p.sea[p.loc.Nearest(c.Pos)] != p.sea[p.loc.Nearest(site)] {
		t.Fatalf("the Shipwright got %+v, want an advanced naval factory in its sea", c)
	}
	sc.add(2, 7, defs.AdvNavalFactory, c.Pos.Scale(sc.td.Radius), 0)
	cmds := p.Think(sc.rich(100, shipIncome+20))
	if c := orderOf(cmds, 6); c.Kind != protocol.CmdAssist || c.Target != 7 {
		t.Errorf("the Shipwright got %+v, want to help the factory", c)
	}
	if got := queued(cmds); !slices.Contains(got, defs.NavalMissile) && !slices.Contains(got, defs.NavalBattleship) {
		t.Errorf("queued %v, want an advanced ship", got)
	}
}

// In the simulation: a loaded silo ends the match, unless the enemy has a loaded
// battery the AI doesn't know of.
func TestAIMissileEndToEnd(t *testing.T) {
	for _, defended := range []bool{false, true} {
		w, d := newGame(t, 1, 1)
		enemy := w.Unit(w.Players[1].Commander)
		spawn := func(def protocol.DefID, owner protocol.PlayerID, near mathx.Vec3) *sim.Unit {
			for _, c := range d.ais[0].cellsNear(near.Norm(), 200) {
				if td := d.ais[0].td; w.CanPlace(owner, defs.Get(def), 1, td.Cells[c]) {
					return w.SpawnUnit(defs.Get(def), owner, 1, td.Cells[c])
				}
			}
			t.Fatalf("no room for %s", def)
			return nil
		}
		s := spawn(defs.NukeLauncher, 1, w.Unit(w.Players[0].Commander).Pos)
		s.Ammo, s.Loaded = 1, defs.NukeMissile
		if defended {
			b := spawn(defs.AntiNuke, 2, enemy.Pos)
			b.Ammo, b.Loaded = 1, defs.Interceptor
		}
		w.SpawnUnit(defs.Get(defs.AirScout), 1, 1, enemy.Pos.Add(enemy.Pos.AnyPerp().Norm().Scale(200))) // sees everything there
		for range 90 * sim.TickRate {
			if over, _, _ := w.GameOver(); over {
				break
			}
			d.Step(nil)
		}
		over, winner, _ := w.GameOver()
		if over == defended || !defended && winner != 1 {
			t.Errorf("defended %v: over %v, winner %d", defended, over, winner)
		}
		if defended && s.Ammo != 1 {
			t.Error("launched into a battery its scout sees")
		}
	}
}
