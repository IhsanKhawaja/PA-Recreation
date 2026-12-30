package warmatch

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// What stands on the map when a mission begins.

func (g *Game) stage() {
	starts := g.StartPositions()
	mine, theirs := starts[0].Norm(), starts[1].Norm()
	switch g.Plan.Match().ID {
	case "hold":
		f := g.frame(1, mine, theirs)
		f.base(you, 5, 4)
		f.put(defs.BotFactory, you, f.at(-46, -8), 150)
		f.put(defs.VehicleFactory, you, f.at(46, -8), 150)
		for i := range 5 {
			f.put(defs.DefenseTurret, you, f.at(float64(i)*34-68, 72-6*math.Abs(float64(i-2))), 120)
		}
		e := g.frame(1, theirs, mine)
		e.base(enemy, 4, 3)
		e.put(defs.BotFactory, enemy, e.at(-46, 0), 150)
		e.put(defs.VehicleFactory, enemy, e.at(46, 0), 150)
	case "lakes":
		for i, s := range starts[:2] {
			f := g.frame(1, s.Norm(), starts[1-i].Norm())
			f.base(protocol.PlayerID(i+1), 2, 2)
			f.put(defs.NavalFactory, protocol.PlayerID(i+1), s.Norm(), 700)
		}
	case "sky":
		g.airfields(mine, theirs)
	case "clock":
		g.silo(mine, theirs)
	case "crossing":
		g.toMoon()
		g.guns(enemy, 4)
	}
}

// field is a place for a target: open, dry ground on the same land as the player.
func (f frame) field(score func(c mathx.Vec3) float64) mathx.Vec3 {
	comp := f.pl.LandComponents()
	home, best, most := comp[f.pl.CellAt(f.o)], f.o, math.Inf(-1)
	for i, c := range f.pl.Cells {
		if comp[i] != home || !f.g.CanPlace(enemy, defs.Get(defs.NukeLauncher), f.body, c) { // the largest building fits
			continue
		}
		if s := score(c); s > most {
			best, most = c, s
		}
	}
	return best
}

// airfields are the enemy's three: one at its base and two as far from
// everything as there is.
func (g *Game) airfields(mine, theirs mathx.Vec3) {
	you := g.frame(1, mine, theirs)
	at := []mathx.Vec3{theirs}
	for range 2 {
		at = append(at, you.field(func(c mathx.Vec3) float64 {
			d := math.Min(you.apart(c, mine), 520)
			for _, o := range at {
				d = math.Min(d, you.apart(c, o))
			}
			return d
		}))
	}
	for i, p := range at {
		f := g.frame(1, p, mine)
		u := f.put(defs.AirFactory, enemy, f.at(0, 40*float64(min(1-min(i, 1), 1))), 200)
		if u == nil {
			continue
		}
		g.target(u, [...]string{"Main airfield", "Second airfield", "Third airfield"}[i])
		a := g.frame(1, u.Pos.Norm(), mine)
		a.put(defs.DefenseTurret, enemy, a.at(-20, 34), 80)
		a.put(defs.DefenseTurret, enemy, a.at(20, 34), 80)
		a.put(defs.EnergyPlant, enemy, a.at(0, -36), 80)
	}
	g.frame(1, theirs, mine).base(enemy, 3, 2)
}

// silo is the enemy's, on the far side, with towers around it. It is switched
// off until its clock has run down (script).
func (g *Game) silo(mine, theirs mathx.Vec3) {
	f := g.frame(1, mine, theirs)
	at := f.field(func(c mathx.Vec3) float64 { return f.apart(c, mine) - 0.35*math.Max(0, 160-f.apart(c, theirs)) })
	s := g.frame(1, at, mine)
	u := s.put(defs.NukeLauncher, enemy, at, 200)
	if u == nil {
		return
	}
	g.target(u, "Missile silo")
	s = g.frame(1, u.Pos.Norm(), mine)
	for _, p := range [][2]float64{{-36, 34}, {36, 34}, {0, 52}, {0, -46}} {
		s.put(defs.DefenseTurret, enemy, s.at(p[0], p[1]), 90)
	}
	s.put(defs.AATurret, enemy, s.at(-44, -14), 90)
	s.put(defs.AATurret, enemy, s.at(44, -14), 90)
	g.Switch(u, false)
	g.frame(1, theirs, mine).base(enemy, 3, 2)
}

func (g *Game) target(u *sim.Unit, name string) {
	g.Targets = append(g.Targets, Target{u.ID, name, u.Body, u.Pos})
}

// guns puts guns against satellites around the commander of player: two laser
// satellites that come in the first minutes would end the match before it began.
func (g *Game) guns(player protocol.PlayerID, n int) {
	c := g.Unit(g.Player(player).Commander)
	f := g.frame(c.Body, c.Pos.Norm(), mathx.Vec3{})
	for i := range n {
		s, co := math.Sincos(2 * math.Pi * (float64(i) + 0.5) / float64(n))
		f.put(defs.OrbitTurret, player, f.at(float64(38*co), float64(38*s)), 100)
	}
}

// toMoon takes the player's commander to the moon, with a launcher and what it
// needs. The enemy keeps the planet.
func (g *Game) toMoon() {
	const moon = 2
	pl := g.Body(moon).Terrain
	best, most := mathx.Vec3{}, -1
	for _, c := range pl.MetalClusters {
		n := 0
		for _, s := range pl.MetalSpots {
			if float64(pl.Cells[s].AngleTo(pl.Cells[c.Center])*pl.Radius) < 160 {
				n++
			}
		}
		if n > most {
			best, most = pl.Cells[c.Center], n
		}
	}
	f := g.frame(moon, best, mathx.Vec3{})
	if at, ok := f.walkable(best, 100); ok {
		f = g.frame(moon, at, mathx.Vec3{})
	}
	c := g.Unit(g.Player(you).Commander)
	at := g.SpawnUnit(defs.Get(defs.EnergyPlant), you, moon, f.o) // where one stands on the ground there
	c.Body, c.Pos, c.Cell, c.Forward = moon, at.Pos, at.Cell, f.f
	at.Health = 0
	g.Remove(at.ID)
	f.base(you, 4, 5)
	f.put(defs.VehicleFactory, you, f.at(-52, 0), 150)
	f.put(defs.OrbitalLauncher, you, f.at(52, 0), 150)
}
