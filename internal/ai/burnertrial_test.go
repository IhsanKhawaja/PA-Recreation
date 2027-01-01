package ai

import (
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// TestBurnerTrials walks a Drone Burner, and a Reckoner for comparison, 400 to the middle of a
// guarded advanced base, or of 20 Maulers, who do nothing but shoot: alone, behind an army, and while an army attacks
// from the side. No computer player has a hand in it. Skipped unless ORBITFALL_BURNER_TRIALS is set.
// ORBITFALL_BURNER_HEALTH tries the Drone Burner with another health.
func TestBurnerTrials(t *testing.T) {
	if os.Getenv("ORBITFALL_BURNER_TRIALS") == "" {
		t.Skip("set ORBITFALL_BURNER_TRIALS to run")
	}
	if h, err := strconv.ParseFloat(os.Getenv("ORBITFALL_BURNER_HEALTH"), 64); err == nil {
		d := defs.Get(defs.BotBurner)
		defer func(old float64) { d.MaxHealth = old }(d.MaxHealth)
		d.MaxHealth = h
	}
	const n = 20
	for _, guard := range []string{"light", "typical", "army"} {
		for _, how := range []string{"alone", "behind an army", "army from the side"} {
			for _, def := range []protocol.DefID{defs.BotBurner, defs.VehicleNuke} {
				for _, radar := range []bool{false, true} {
					there, off, took, burnt, lost, secs, all := 0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0
					for seed := range n {
						r := burnTrial(uint64(seed+1), def, how, radar, guard)
						if r.there {
							there++
						}
						off += r.off
						took += r.took
						burnt += r.burnt
						lost += r.lost
						secs += r.secs
						all += r.all
					}
					t.Logf("%-7s guard, %-18s %-10s radar %-5v: there %2d of %d, went off %3.0f from the middle on average after %2.0f s, the blast took %5.0f metal of a base of %.0f and the ten seconds after it %5.0f more (and %4.0f of its own side's)",
						guard, how, def, radar, there, n, off/n, secs/n, took/n, all/n, burnt/n, lost/n)
				}
			}
		}
	}
}

type trial struct {
	there                             bool
	off, took, burnt, lost, secs, all float64
}

func burnTrial(seed uint64, def protocol.DefID, how string, radar bool, guard string) (r trial) {
	rng := rand.New(rand.NewPCG(seed, 5))
	cfg := sim.DefaultConfig()
	cfg.Seed = seed
	w := sim.New(cfg)
	td, _ := w.Terrain(1)
	kings := [2]mathx.Vec3{w.Unit(w.Players[0].Commander).Pos.Norm(), w.Unit(w.Players[1].Commander).Pos.Norm()}
	var mid mathx.Vec3 // open land for 440 around, far from the commanders
	best := math.Inf(1)
	for _, k := range rng.Perm(len(td.Cells))[:400] {
		c, wet := td.Cells[k], 0.0
		if c.AngleTo(kings[0])*td.Radius < 600 || c.AngleTo(kings[1])*td.Radius < 500 {
			continue
		}
		for i, q := range td.Cells {
			if td.Water[i] && q.AngleTo(c)*td.Radius < 440 {
				wet++
			}
		}
		if wet < best {
			mid, best = c, wet
		}
	}
	e1 := mid.AnyPerp().Norm()
	e2 := mid.Cross(e1)
	turn := rng.Float64() * 2 * math.Pi
	at := func(d, a float64) mathx.Vec3 {
		dir := e1.Scale(math.Cos(a + turn)).Add(e2.Scale(math.Sin(a + turn)))
		return mid.Scale(math.Cos(d / td.Radius)).Add(dir.Scale(math.Sin(d / td.Radius)))
	}
	put := func(def protocol.DefID, who protocol.PlayerID, d, a float64) protocol.EntityID {
		return w.SpawnUnit(defs.Get(def), who, 1, at(d, a).Scale(td.Radius)).ID
	}
	goal := protocol.EntityID(0)
	towers, guns, tanks := 3, 1, 4
	if guard == "army" { // 20 Maulers in the open, and no base
		for i := range 20 {
			goal = put(defs.BotAssault, 2, 12*float64(i%5)+5, float64(i)*1.3)
		}
	} else {
		goal = put(defs.AdvBotFactory, 2, 0, 0)
		put(defs.AdvVehicleFactory, 2, 60, 1)
		for i := range 2 {
			put(defs.AdvPlant, 2, 60, 2.5+float64(i))
			put(defs.AdvExtractor, 2, 75, 4+float64(i))
		}
		put(defs.VehicleFactory, 2, 75, 5.8)
		if radar {
			put(defs.Radar, 2, 40, 3.3)
		}
		// Towers all around, and an army that stands between them.
		if guard == "typical" {
			towers, guns, tanks = 5, 2, 12
			put(defs.AdvTurret, 2, 105, 0.6)
			put(defs.AdvTurret, 2, 105, 3.7)
		}
		for i := range towers {
			put(defs.DefenseTurret, 2, 115, float64(i)*2*math.Pi/float64(towers))
		}
		for i := range guns {
			put(defs.Artillery, 2, 55, 0.3+float64(i)*3)
		}
		for i := range tanks {
			put([]protocol.DefID{defs.VehicleTank, defs.BotHeavy, defs.BotAssault, defs.VehicleTank}[i%4], 2, 90, rng.Float64()*6.28)
		}
	}
	// The way in lies between two towers, as a player would choose it.
	in := math.Pi / float64(towers)
	bomb := put(def, 1, 400, in)
	var army []protocol.EntityID
	if how != "alone" {
		a, d := in, 330.0
		if how == "army from the side" {
			a, d = in+math.Pi/2, 260
		}
		for i := range 18 {
			army = append(army, put([]protocol.DefID{defs.VehicleTank, defs.BotHeavy, defs.BotAssault}[i%3], 1, d+12*float64(i/6), a+0.04*float64(i%6)))
		}
	}
	metal := func(who protocol.PlayerID) (sum float64) {
		for _, u := range w.Units {
			if u.Owner == who && u.Def.ID != defs.Commander && u.ID != bomb {
				sum += u.Def.Cost.Metal
			}
		}
		return sum
	}
	r.all = metal(2)
	to := mid.Scale(td.Radius)
	cmds := []protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{bomb}, Body: 1, Pos: to}}
	if army != nil {
		cmds = append(cmds, protocol.Command{Player: 1, Kind: protocol.CmdAttackMove, Units: army, Body: 1, Pos: to})
	}
	w.Step(cmds)
	sent := false
	for tick := range 60 * 20 {
		u := w.Unit(bomb)
		if u == nil {
			break
		}
		r.off, r.secs = u.Pos.Norm().AngleTo(mid)*td.Radius, float64(tick)/20
		cmds = nil
		if r.off < 60 && !sent {
			sent, r.there = true, true
			cmds = []protocol.Command{{Player: 1, Kind: protocol.CmdDetonate, Units: []protocol.EntityID{bomb}}}
			if def == defs.VehicleNuke {
				cmds[0].Kind, cmds[0].Target = protocol.CmdAttack, goal
			}
		}
		theirs, ours := metal(2), metal(1)
		w.Step(cmds)
		if w.Unit(bomb) == nil { // what the blast took, and then the radiation
			for range 2 * 20 {
				w.Step(nil)
			}
			r.took = theirs - metal(2)
			for range 10 * 20 {
				w.Step(nil)
			}
			r.burnt, r.lost = theirs-metal(2)-r.took, ours-metal(1)
			break
		}
	}
	return r
}
