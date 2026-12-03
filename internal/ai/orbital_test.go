package ai

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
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
	s.Players[1].Energy = protocol.Resource{Income: 100, Stored: 5000, Capacity: 5000}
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
// maxStrike of them (finished or queued), and nothing else while the enemy
// has no orbital units. Without the economy it builds no lasers; unlike the
// launcher itself, lasers don't wait for metal to float.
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
	if got := queued(p.Think(established(sc, 20))); len(got) != 0 {
		t.Fatalf("%d lasers already: want nothing queued, got %v", maxStrike, got)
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
// units; its fighters attack the satellites wherever they are.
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
	got := army(p.Think(incomeSnap(sc, 40, 5)))
	if len(got) != 1 || got[0].Kind != protocol.CmdAttackMove || got[0].Pos != sc.orbit(far) ||
		!slices.Equal(got[0].Units, []protocol.EntityID{10}) {
		t.Fatalf("want fighter 10 to attack-move at the far laser %v, got %+v", sc.orbit(far), got)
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

// An idle builder goes back to the AI's own abandoned factory-like structure
// (builds units; unfinished, no progress for abandonTicks, nobody sent there
// lately) before starting anything new, at its exact center so the sim joins
// it; one sent there is not sent again while its reservation lasts.
func TestAIResumesAbandonedStructure(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	site := sc.at(80, 1)
	sc.add(2, 130, launcher, site, 0)
	sc.unit(130).Built = 0.004
	sc.add(2, 129, defs.DefenseTurret, sc.at(20, 0), 0) // closer, but builds no units: left alone
	sc.unit(129).Built = 0
	sc.add(2, 131, defs.EnergyPlant, sc.at(500, 2), 0) // so the plan has nothing urgent
	sc.add(2, 132, defs.MetalExtractor, sc.at(500, 3), 0)
	sc.add(2, 133, defs.MetalExtractor, sc.at(500, 4), 0)
	sc.add(2, 134, defs.BotFactory, sc.at(500, 5), 0)
	sc.add(2, 135, defs.VehicleFactory, sc.at(500, 6), 0)
	for _, c := range builds(p.Think(sc.snap(0))) {
		if c.Def == launcher {
			t.Fatalf("launcher just seen (not stalled yet), but resumed: %+v", c)
		}
	}
	sc.unit(130).Built = 0.01 // progress: somebody is building it
	for _, c := range builds(p.Think(sc.snap(abandonTicks))) {
		if c.Def == launcher {
			t.Fatalf("launcher still progressing, but resumed: %+v", c)
		}
	}
	p.reserved = nil // forget whatever that Think started
	got := builds(p.Think(sc.snap(2 * abandonTicks)))
	if len(got) != 1 || got[0].Def != launcher || got[0].Pos != site.Norm() ||
		!slices.Equal(got[0].Units, []protocol.EntityID{2}) {
		t.Fatalf("want commander 2 to resume the launcher at %v, got %+v", site.Norm(), got)
	}
	for _, c := range builds(p.Think(sc.snap(2*abandonTicks + 20))) {
		if c.Def == launcher {
			t.Fatalf("launcher resumed twice within the reservation: %+v", c)
		}
	}
}

// AI vs AI on seed 4: one side gets an established economy, builds a
// launcher, and sends its laser satellite at the enemy commander (or a turret
// or factory on the way, T16); the other
// side answers with a launcher of its own and orbital fighters that go after
// the satellite.
func TestAIUsesOrbital(t *testing.T) {
	const limit = 24000
	w, d := newGame(t, 4, 1, 2)
	built := map[protocol.EntityID]protocol.DefID{} // lookups and per-def tallies only
	var strikeOwner, fighterOwner protocol.PlayerID // first to order a laser / an orbital fighter
	for tick := 0; tick < limit && (strikeOwner == 0 || fighterOwner == 0); tick++ {
		d.Step(nil)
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
					tgt := w.Unit(c.Target)
					if c.Kind != protocol.CmdAttack || tgt == nil || tgt.Owner == u.Owner ||
						c.Target != w.Players[2-u.Owner].Commander && (tgt.Def.Kind != protocol.DefStructure || dpsOf(tgt.Def) <= 0 && len(tgt.Def.Builds) == 0) {
						t.Errorf("laser %d: want an attack on the enemy commander or a turret/factory, got %+v", id, c)
					}
				case canHit(u.Def.ID, protocol.LayerOrbital) && fighterOwner == 0:
					fighterOwner = u.Owner
				}
			}
		}
		if tick%20 == 0 {
			for _, u := range w.Units {
				if u.Built >= 1 && built[u.ID] == "" {
					built[u.ID] = u.Def.ID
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
	t.Logf("tick %d: laser ordered by p%d, orbital fighter by p%d; launchers %d, lasers %d, fighters %d", w.Tick(),
		strikeOwner, fighterOwner, seen[defs.OrbitalLauncher], seen[defs.OrbitalLaser], seen[defs.OrbitalFighter])
	if seen[defs.OrbitalLauncher] < 2 || strikeOwner == 0 || fighterOwner == 0 || strikeOwner == fighterOwner {
		t.Fatalf("want a launcher each, one side's laser ordered and the other's fighters; got %v, laser p%d, fighter p%d",
			seen, strikeOwner, fighterOwner)
	}
}
