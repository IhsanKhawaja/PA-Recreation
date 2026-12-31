package ai

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// orbit returns the orbital-layer point above the surface point pos.
func (sc *scene) orbit(pos mathx.Vec3) mathx.Vec3 {
	return pos.Norm().Scale(1.3 * sc.td.Radius)
}

// addOrbital adds an orbital unit above the surface point pos.
func (sc *scene) addOrbital(owner protocol.PlayerID, id protocol.EntityID, def protocol.DefID, pos mathx.Vec3, orders int) {
	sc.add(owner, id, def, sc.orbit(pos), orders)
}

// established adds what the AI counts as an established economy (orbitAfter
// extractors, two land factories) plus an air and a naval factory, so the
// build plan has nothing left before the launcher except turrets and extra
// factories. It returns a snapshot with orbitIncome metal income.
func established(sc *scene, tick uint64) protocol.Snapshot {
	if sc.unit(100) == nil {
		for i := range orbitAfter {
			sc.add(2, protocol.EntityID(100+i), defs.MetalExtractor, sc.at(600, float64(i)), 0)
		}
		sc.add(2, 120, defs.BotFactory, sc.at(800, 0), 0)
		sc.add(2, 121, defs.VehicleFactory, sc.at(800, 1), 0)
		sc.add(2, 122, defs.AirFactory, sc.at(800, 2), 0)
		sc.add(2, 123, defs.NavalFactory, sc.at(800, 3), 0)
		sc.add(2, 124, defs.EnergyPlant, sc.at(800, 4), 0)
		for _, id := range []protocol.EntityID{120, 121, 122, 123} {
			sc.unit(id).Queue = []protocol.DefID{defs.BotRaider} // busy: no produce noise
		}
	}
	return incomeSnap(sc, tick, orbitIncome)
}

// incomeSnap is sc.snap with the AI's metal income set and its metal storage
// 60% full (floating).
func incomeSnap(sc *scene, tick uint64, income float64) protocol.Snapshot {
	s := sc.snap(tick)
	s.Players[1].Metal = protocol.Resource{Income: income, Stored: 600, Capacity: 1000}
	s.Players[1].Energy = protocol.Resource{Income: float64(energyRatio*income) + 1, Stored: 5000, Capacity: 5000}
	return s
}

// The catalog lookups find the launcher and its units by layer and weapon
// targets, not by name.
func TestOrbitalCatalog(t *testing.T) {
	if launcher != defs.OrbitalLauncher {
		t.Fatalf("launcher = %q, want %q", launcher, defs.OrbitalLauncher)
	}
	if !isStrike(defs.OrbitalLaser) || isStrike(defs.OrbitalFighter) || isStrike(defs.AirBomber) {
		t.Fatal("isStrike: want only the laser satellite")
	}
	if !canHit(defs.OrbitalFighter, protocol.LayerOrbital) || canHit(defs.AirFighter, protocol.LayerOrbital) {
		t.Fatal("canHit orbit: want the orbital fighter only")
	}
}

// Once the economy is established (extractors, factories, metal income),
// metal is floating and nothing comes earlier in the plan, the AI builds one
// orbital launcher; not before, and never a second.
func TestAIBuildsLauncherWhenEstablished(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	s := established(sc, 0)
	s.Players[1].Metal.Income = orbitIncome - 1
	p.observe(s)
	if def, _, ok := p.nextBuild(p.base, 0); ok && def == launcher {
		t.Fatalf("income %v < %v: built a launcher", orbitIncome-1, orbitIncome)
	}
	s = established(sc, 10)
	s.Players[1].Metal.Stored = 400
	p.observe(s)
	if def, _, ok := p.nextBuild(p.base, 0); ok && def == launcher {
		t.Fatal("metal not floating (40% of storage): built a launcher")
	}
	p.observe(established(sc, 20))
	def, dir, ok := p.nextBuild(p.base, 0)
	if !ok || def != launcher {
		t.Fatalf("established economy: next build %q (ok %v), want %q", def, ok, launcher)
	}
	if _, valid := p.canPlace(launcher, dir); !valid {
		t.Fatalf("launcher site %v fails canPlace", dir)
	}
	sc.add(2, 130, launcher, dir.Scale(sc.td.Radius), 0)
	p.observe(established(sc, 40))
	if def, _, ok := p.nextBuild(p.base, 0); ok && def == launcher {
		t.Fatal("built a second launcher")
	}
}

// A launcher in an established economy builds laser satellites, at most
// maxStrike of them (finished or queued), and while the enemy has no orbital
// units nothing else but their escorts (TestAIBuildsEscortFighters, T19).
// Without the economy it builds no lasers; unlike the launcher itself, lasers
// don't wait for metal to float.
func TestAILauncherBuildsLasers(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.add(2, 130, launcher, sc.at(60, 0), 0)
	if got := queued(p.Think(established(sc, 0))); !slices.Equal(got, []protocol.DefID{defs.OrbitalLaser}) {
		t.Fatalf("want a laser queued, got %v", got)
	}
	for i := range maxStrike {
		sc.addOrbital(2, protocol.EntityID(140+i), defs.OrbitalLaser, sc.at(50, float64(i)), 1)
	}
	for i := range maxEscorts {
		sc.addOrbital(2, protocol.EntityID(150+i), defs.OrbitalFighter, sc.at(45, float64(i)), 1)
	}
	if got := queued(p.Think(established(sc, 20))); len(got) != 0 {
		t.Fatalf("%d lasers and %d escorts already: want nothing queued, got %v", maxStrike, maxEscorts, got)
	}
	for i := range maxStrike {
		sc.remove(protocol.EntityID(140 + i))
	}
	if got := queued(p.Think(incomeSnap(sc, 40, orbitIncome/2))); len(got) != 0 {
		t.Fatalf("low income: want no laser, got %v", got)
	}
	s := established(sc, 60)
	s.Players[1].Metal.Stored = 0
	if got := queued(p.Think(s)); !slices.Equal(got, []protocol.DefID{defs.OrbitalLaser}) {
		t.Fatalf("launcher up, storage empty: want a laser (only the launcher waits for floating metal), got %v", got)
	}
}

// Against enemy laser satellites the AI builds a launcher early (before
// farther extractors, without an established economy) and orbital fighters
// until it has as many orbit-capable units as the enemy has armed orbital
// units; the fighters it keeps as guards attack satellites near the base.
func TestAICountersEnemyOrbit(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.add(2, 5, defs.EnergyPlant, sc.at(700, 0), 0)
	sc.add(2, 6, defs.BotFactory, sc.at(700, 1), 0)
	sc.unit(6).Queue = []protocol.DefID{defs.BotRaider}
	sc.add(2, 7, defs.MetalExtractor, sc.at(700, 3), 0) // past the opening extractors
	sc.add(2, 8, defs.MetalExtractor, sc.at(700, 4), 0)
	far := sc.at(900, 2) // far from the base: a threat anyway
	sc.addOrbital(1, 50, defs.OrbitalLaser, far, 1)
	sc.addOrbital(1, 51, defs.OrbitalLaser, sc.at(950, 2), 1)
	sc.add(2, 131, defs.OrbitTurret, sc.at(60, 2), 0) // skylance.go: that comes first
	p.observe(incomeSnap(sc, 0, 5))
	if def, _, ok := p.nextBuild(p.base, spotRadius); !ok || def != launcher {
		t.Fatalf("enemy lasers: next build %q (ok %v), want %q", def, ok, launcher)
	}

	sc.add(2, 130, launcher, sc.at(60, 0), 0)
	if got := queued(p.Think(incomeSnap(sc, 20, 5))); !slices.Equal(got, []protocol.DefID{defs.OrbitalFighter}) {
		t.Fatalf("enemy lasers: want a fighter queued, got %v", got)
	}
	sc.unit(130).Queue = []protocol.DefID{defs.OrbitalFighter}
	sc.addOrbital(2, 10, defs.OrbitalFighter, sc.at(40, 0), 0)
	if got := army(p.Think(incomeSnap(sc, 30, 5))); len(got) != 0 {
		t.Fatalf("lasers far away: want fighter 10 to guard the base, got %+v", got)
	}
	near := sc.at(400, 2)
	sc.unit(50).Pos = sc.orbit(near)
	got := army(p.Think(incomeSnap(sc, 40, 5)))
	if len(got) != 1 || got[0].Kind != protocol.CmdAttackMove || got[0].Pos != sc.orbit(near) ||
		!slices.Equal(got[0].Units, []protocol.EntityID{10}) {
		t.Fatalf("want fighter 10 to attack-move at the laser near the base %v, got %+v", sc.orbit(near), got)
	}
	// One finished, one queued: as many as the enemy's two. The launcher
	// goes back to lasers only with an established economy.
	sc.unit(130).Queue = nil
	sc.addOrbital(2, 11, defs.OrbitalFighter, sc.at(40, 1), 0)
	if got := queued(p.Think(incomeSnap(sc, 60, 5))); len(got) != 0 {
		t.Fatalf("2 fighters vs 2 lasers, weak economy: want nothing queued, got %v", got)
	}
	if !p.orbitThreat() || p.wantAO() {
		t.Fatalf("orbitThreat %v, wantAO %v; want true, false", p.orbitThreat(), p.wantAO())
	}
}

// Laser satellites don't join waves or defense: each attacks the enemy
// commander directly, and isn't re-ordered while on it.
func TestAILaserAttacksCommander(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.addOrbital(2, 10, defs.OrbitalLaser, sc.at(40, 0), 0)
	for i := range firstWave {
		sc.add(2, protocol.EntityID(20+i), defs.BotRaider, sc.at(20, float64(i)), 0)
	}
	got := army(p.Think(sc.snap(reaimEvery)))
	var attack, move *protocol.Command
	for i := range got {
		switch got[i].Kind {
		case protocol.CmdAttack:
			attack = &got[i]
		case protocol.CmdAttackMove:
			move = &got[i]
		}
	}
	if attack == nil || attack.Target != 1 || !slices.Equal(attack.Units, []protocol.EntityID{10}) {
		t.Fatalf("want laser 10 to attack the enemy commander, got %+v", got)
	}
	if move == nil || slices.Contains(move.Units, 10) {
		t.Fatalf("want a wave without the laser, got %+v", got)
	}
	sc.unit(10).Orders = 1
	for _, c := range army(p.Think(sc.snap(2 * reaimEvery))) {
		if slices.Contains(c.Units, 10) {
			t.Fatalf("laser on its target re-ordered: %+v", c)
		}
	}
}

// Enemy units in transit (Body 0) or on another body are not contacts, even
// at coordinates that look like the AI's base: no defense, no orbital
// counter. The AI's own lander (a transport, unarmed) is never in its army,
// and the launcher never queues one.
func TestAIIgnoresOtherBodies(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	for i := range 3 {
		sc.add(2, protocol.EntityID(10+i), defs.BotRaider, sc.at(30, float64(i)), 0)
	}
	sc.add(2, 13, defs.OrbitalLander, sc.orbit(sc.at(30, 3)), 0)
	sc.add(2, 130, launcher, sc.at(60, 0), 0)
	sc.add(1, 50, defs.BotHeavy, sc.at(40, 0), 0)
	sc.add(1, 51, defs.OrbitalLaser, sc.orbit(sc.at(40, 1)), 0)
	sc.add(1, 52, defs.OrbitalLander, sc.orbit(sc.at(40, 2)), 0)
	sc.unit(50).Body = 0 // in transit
	sc.unit(51).Body = sc.td.Body + 1
	sc.unit(52).Body = 0
	cmds := p.Think(incomeSnap(sc, 0, 5))
	if got := army(cmds); len(got) != 0 {
		t.Fatalf("enemies off the AI's body drew army orders: %+v", got)
	}
	if got := queued(cmds); len(got) != 0 {
		t.Fatalf("launcher queued %v; want nothing (no orbital threat on this body, weak economy)", got)
	}
	if len(p.enemies) != 1 || p.enemies[0].id != 1 || p.enemyOrbit != 0 || p.enemyStrike != 0 {
		t.Fatalf("enemies %+v, enemyOrbit %d, enemyStrike %d; want only the commander", p.enemies, p.enemyOrbit, p.enemyStrike)
	}
	for _, s := range p.army {
		if s.id == 13 {
			t.Fatal("the lander is in the army")
		}
	}
	if isStrike(defs.OrbitalLander) {
		t.Fatal("isStrike(lander)")
	}
	// The same enemies on the AI's body are threats: the test can fail.
	sc.unit(50).Body, sc.unit(51).Body = sc.td.Body, sc.td.Body
	cmds = p.Think(incomeSnap(sc, 20, 5))
	if p.enemyStrike != 1 || len(army(cmds)) == 0 {
		t.Fatalf("enemies on the AI's body: enemyStrike %d, army orders %+v; want 1 and some", p.enemyStrike, army(cmds))
	}
}

// builds returns the CmdBuild commands in cmds.
func builds(cmds []protocol.Command) []protocol.Command {
	var out []protocol.Command
	for _, c := range cmds {
		if c.Kind == protocol.CmdBuild {
			out = append(out, c)
		}
	}
	return out
}

// placeNear spawns a finished def for owner on the valid site (World.CanPlace)
// nearest to center that is at least minDist (surface distance) from it.
// Metal extractors only consider metal spots; sites closer to avoid than to
// center (e.g. near the enemy start) are skipped. It returns false if no
// site qualifies: the caller treats that seed as a miss (T1: a terrain
// can have too few metal spots on one side).
func placeNear(w *sim.World, owner protocol.PlayerID, id protocol.DefID, center, avoid mathx.Vec3, minDist float64) bool {
	td, _ := w.Terrain(1)
	def := defs.Get(id)
	cells := make([]int32, 0, len(td.Cells))
	if def.NeedsMetalSpot {
		cells = append(cells, td.MetalSpots...)
	} else {
		for c := range td.Cells {
			cells = append(cells, int32(c))
		}
	}
	center, avoid = center.Norm(), avoid.Norm()
	best, bestA := int32(-1), 0.0
	for _, c := range cells { // index order; ties keep the lower index
		dir := td.Cells[c].Norm()
		a := dir.AngleTo(center)
		if float64(a*td.Radius) < minDist || dir.AngleTo(avoid) <= a || best >= 0 && a >= bestA {
			continue
		}
		if w.CanPlace(owner, def, 1, dir) {
			best, bestA = c, a
		}
	}
	if best < 0 {
		return false
	}
	w.SpawnUnit(def, owner, 1, td.Cells[best])
	return true
}

// orbitalSeeds are the terrains TestAIUsesOrbital builds its scenario on.
var orbitalSeeds = []uint64{1, 2, 3, 7, 8}

// The orbital loop end to end in the real sim. The scenario is built directly
// instead of hoping a whole AI-vs-AI game gets there: a pinned seed broke
// whenever combat changed the course of a game (T15). It's played on each of
// orbitalSeeds in turn until one shows the whole loop. The test fails if
// none does, or if any run breaks a hard rule (a laser sent at anything but
// the enemy commander or an enemy turret/factory (T16), a player 1 orbital
// fighter ordered before the enemy has any armed orbital unit, a player 2
// escort fighter (T19) ordered before player 2 has a satellite).
func TestAIUsesOrbital(t *testing.T) {
	var misses []string
	for _, seed := range orbitalSeeds {
		ok, why := orbitalScenario(t, seed)
		if ok {
			t.Logf("seed %d: %s", seed, why)
			return
		}
		misses = append(misses, fmt.Sprintf("seed %d: %s", seed, why))
	}
	t.Fatalf("the orbital loop (player 2's laser, then player 1's launcher and fighters) happened on none of seeds %v:\n%s",
		orbitalSeeds, strings.Join(misses, "\n"))
}

// orbitalScenario plays one built scenario on seed's terrain and reports
// whether the whole orbital loop happened, and what happened either way.
//
// Player 2 starts with an established economy (orbitAfter+1 extractors, two
// land factories, an energy plant) and a finished launcher. Player 1 gets
// orbitAfter-3 extractors and an energy plant: below the orbit gate, so it
// has no reason to go to orbit on its own, but enough metal that its answer
// usually isn't starved by its own factories. Both commanders are made very
// tough, so the land war (player 2's head start also buys an army) can't end
// the game before the loop has played out. This is about orbit, not who wins.
//
// The loop: player 2 builds a laser satellite and sends it at player 1's
// commander (or a turret/factory on the way); player 1 answers with a launcher, started only after player 2
// has a finished satellite, and orbital fighters. Some runs legitimately
// miss it: player 1 reaches the gate by itself and goes to orbit first, or
// its launcher never finishes (its factories starve it, or the enemy laser,
// which goes for factories too since T16, keeps it down). About 1 seed in 3
// missed over seeds 1-12 when this was written, hence several seeds; a miss
// costs ~1.7 s (limit ticks), a hit ~0.3 s.
func orbitalScenario(t *testing.T, seed uint64) (bool, string) {
	t.Helper()
	const limit = 20000
	w, d := newGame(t, seed, 1, 2)
	home1 := w.Unit(w.Players[0].Commander).Pos
	home2 := w.Unit(w.Players[1].Commander).Pos
	placed := true
	for range orbitAfter + 1 {
		placed = placed && placeNear(w, 2, defs.MetalExtractor, home2, home1, 0)
	}
	for _, id := range []protocol.DefID{defs.BotFactory, defs.VehicleFactory, defs.EnergyPlant, launcher} {
		placed = placed && placeNear(w, 2, id, home2, home1, 40)
	}
	for range orbitAfter - 3 {
		placed = placed && placeNear(w, 1, defs.MetalExtractor, home1, home2, 0)
	}
	placed = placed && placeNear(w, 1, defs.EnergyPlant, home1, home2, 40)
	if !placed {
		return false, "setup: too few sites on one side of this terrain"
	}
	for _, p := range w.Players {
		w.Unit(p.Commander).Health = 1e7
	}

	var strikeOwner, fighterOwner protocol.PlayerID // first to order a laser / an orbital fighter
	laserDone, launcherStart := -1, -1              // first tick player 2 had a finished laser / player 1 had a launcher (any progress)
	orbitDone := [3]int{-1, -1, -1}                 // per player: first tick it had a finished armed orbital unit
	for tick := 0; tick < limit && (strikeOwner == 0 || fighterOwner == 0); tick++ {
		d.Step(nil)
		for _, u := range w.Units {
			switch {
			case laserDone < 0 && u.Owner == 2 && isStrike(u.Def.ID) && u.Built >= 1:
				laserDone = tick
			case launcherStart < 0 && u.Owner == 1 && u.Def.ID == launcher:
				launcherStart = tick
			}
			if u.Layer == protocol.LayerOrbital && u.Built >= 1 && defs.Get(u.Def.ID).Weapon.Range > 0 && orbitDone[u.Owner] < 0 {
				orbitDone[u.Owner] = tick
			}
		}
		for _, c := range d.last {
			if c.Kind != protocol.CmdAttack && c.Kind != protocol.CmdAttackMove {
				continue
			}
			for _, id := range c.Units {
				u := w.Unit(id)
				switch {
				case u == nil || u.Def.Layer != protocol.LayerOrbital:
				case isStrike(u.Def.ID) && strikeOwner == 0:
					strikeOwner = u.Owner
					// T16: the commander, or an enemy turret/factory first.
					// G7: with the commander out of sight, an attack-move
					// toward its base is fine too.
					tgt := w.Unit(c.Target)
					enemy := w.Unit(w.Players[2-u.Owner].Commander)
					if c.Kind == protocol.CmdAttackMove && enemy != nil && dist(c.Pos, enemy.Pos) <= enemyBase {
						break
					}
					if c.Kind != protocol.CmdAttack || tgt == nil || tgt.Owner == u.Owner ||
						c.Target != w.Players[2-u.Owner].Commander && (tgt.Def.Kind != protocol.DefStructure || dpsOf(tgt.Def) <= 0 && len(tgt.Def.Builds) == 0) {
						t.Errorf("seed %d: laser %d: want an attack on the enemy commander or a turret/factory, got %+v", seed, id, c)
					}
				case canHit(u.Def.ID, protocol.LayerOrbital) && u.Owner == 2:
					// T19: player 2's fighters are escorts for its satellites.
					if laserDone < 0 {
						t.Errorf("seed %d, tick %d: player 2 ordered an orbital fighter before it had a satellite", seed, tick)
					}
				case canHit(u.Def.ID, protocol.LayerOrbital) && fighterOwner == 0:
					fighterOwner = u.Owner // player 1: the counter
					if orbitDone[3-u.Owner] < 0 {
						t.Errorf("seed %d, tick %d: player %d ordered an orbital fighter before the enemy had any armed orbital unit", seed, tick, u.Owner)
					}
				}
			}
		}
	}
	what := fmt.Sprintf("tick %d: laser ordered by p%d (first finished at tick %d); player 1 launcher started at tick %d; orbital fighter ordered by p%d",
		w.Tick(), strikeOwner, laserDone, launcherStart, fighterOwner)
	ok := strikeOwner == 2 && laserDone >= 0 && launcherStart >= laserDone && fighterOwner == 1
	return ok, what
}

// Somebody's factory in orbit, right in the way, keeps no laser satellite from
// the commander, and the army takes no notice of it either: nobody can hit it.
func TestAIIgnoresStations(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.addOrbital(2, 10, defs.OrbitalLaser, sc.at(40, 0), 0)
	sc.addOrbital(1, 11, defs.OrbitalFactory, sc.at(60, 0), 0)
	sc.addOrbital(1, 12, defs.OrbitalPlatform, sc.at(50, 10), 0)
	aimed := false
	for _, c := range army(p.Think(sc.snap(reaimEvery))) {
		if c.Target == 11 || c.Target == 12 {
			t.Errorf("an order against a structure in orbit: %+v", c)
		}
		aimed = aimed || c.Target == 1 && slices.Contains(c.Units, 10)
	}
	if !aimed {
		t.Error("the laser satellite doesn't go for the commander")
	}
	if len(p.structs) > 0 && slices.ContainsFunc(p.structs, func(s structure) bool { return s.id == 11 }) || p.enemyOrbit > 0 {
		t.Error("the AI counts what it can do nothing about")
	}
}
