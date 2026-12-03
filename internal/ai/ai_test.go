package ai

import (
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// newGame returns a world driven by an AI for each listed player.
func newGame(t *testing.T, seed uint64, players ...protocol.PlayerID) (*sim.World, *Driver) {
	t.Helper()
	cfg := sim.DefaultConfig()
	cfg.Seed = seed
	w := sim.New(cfg)
	td, ok := w.Terrain(1)
	if !ok {
		t.Fatal("no terrain")
	}
	var ais []*Player
	for _, id := range players {
		ais = append(ais, New(id, td))
	}
	return w, NewDriver(w, ais...)
}

func run(d *Driver, seconds int) {
	for range seconds * sim.TickRate {
		d.Step(nil)
	}
}

type tally struct {
	finished map[protocol.DefID]int
	combat   int // finished armed mobile units, excluding the commander
}

func count(w *sim.World, owner protocol.PlayerID) tally {
	t := tally{finished: map[protocol.DefID]int{}}
	for _, u := range w.Units {
		if u.Owner != owner || u.Built < 1 {
			continue
		}
		t.finished[u.Def.ID]++
		if isCombat(u.Def) {
			t.combat++
		}
	}
	return t
}

// isCombat reports whether d is an armed mobile unit other than the
// commander (fabricators are unarmed).
func isCombat(d *defs.Def) bool {
	return d.Kind == protocol.DefUnit && d.Weapon.Range > 0 && len(d.Builds) == 0
}

// The AI builds an economy, a factory and an army on several seeds.
func TestAIBuildsEconomyAndArmy(t *testing.T) {
	for _, seed := range []uint64{1, 2, 3} {
		w, d := newGame(t, seed, 2)
		// Every finished combat unit seen, alive or dead since (Player.Lost
		// counts fabricators too, so it can't stand in for dead combat units).
		combat := map[protocol.EntityID]bool{} // lookups and len only
		for range 240 * sim.TickRate {
			d.Step(nil)
			for _, u := range w.Units {
				if u.Owner == 2 && u.Built >= 1 && isCombat(u.Def) {
					combat[u.ID] = true
				}
			}
		}
		c := count(w, 2)
		if c.finished[defs.MetalExtractor] < 2 {
			t.Errorf("seed %d: %d extractors after 4 min, want ≥ 2", seed, c.finished[defs.MetalExtractor])
		}
		if c.finished[defs.EnergyPlant] < 1 {
			t.Errorf("seed %d: no energy plant", seed)
		}
		if c.finished[defs.BotFactory]+c.finished[defs.VehicleFactory] < 1 {
			t.Errorf("seed %d: no factory", seed)
		}
		// Dead units count too: an early half wave may already have died
		// attacking the idle commander.
		if c.combat > len(combat) {
			t.Fatalf("seed %d: %d combat units alive but only %d ever seen", seed, c.combat, len(combat))
		}
		if built := len(combat); built < 4 {
			t.Errorf("seed %d: %d combat units (alive + dead) after 4 min, want ≥ 4", seed, built)
		}
		if p := w.Players[1]; p.Metal.Income <= w.Players[0].Metal.Income {
			t.Errorf("seed %d: AI metal income %v not above idle player's %v", seed, p.Metal.Income, w.Players[0].Metal.Income)
		}
	}
}

// Once it has a wave, the AI attack-moves at the enemy commander.
func TestAIAttacksEnemyCommander(t *testing.T) {
	w, d := newGame(t, 1, 2)
	enemy := w.Unit(w.Players[0].Commander).Pos.Norm()
	home := w.Unit(w.Players[1].Commander).Pos.Norm()
	r := w.Bodies[0].Radius
	start := home.AngleTo(enemy) * r
	best := start
	for range 8 * 60 {
		run(d, 1)
		for _, u := range w.Units {
			if u.Owner == 2 && u.Def.Kind == protocol.DefUnit && u.Def.Weapon.Range > 0 && len(u.Def.Builds) == 0 {
				best = min(best, u.Pos.Norm().AngleTo(enemy)*r)
			}
		}
		if best < start/2 {
			return
		}
	}
	t.Fatalf("no AI combat unit got halfway to the enemy commander in 8 min (closest %.0f of %.0f)", best, start)
}

// Two AIs against each other run deterministically.
func TestAIDeterminism(t *testing.T) {
	hash := func() uint64 {
		w, d := newGame(t, 4, 1, 2)
		run(d, 120)
		return w.Hash()
	}
	if a, b := hash(), hash(); a != b {
		t.Fatalf("hash %x != %x", a, b)
	}
}

// The AI's placement check must agree with the sim's, or its orders get
// silently rejected. Compare them on every metal spot and a spread of cells,
// with the AI's starting structures in place.
func TestPlacementMirrorsSim(t *testing.T) {
	w, d := newGame(t, 1, 2)
	run(d, 90) // some structures exist now
	p := d.ais[0]
	snap := w.Snapshot()
	p.observe(snap)
	td, _ := w.Terrain(1)
	cells := append([]int32(nil), td.MetalSpots...)
	for i := int32(0); i < int32(len(td.Cells)); i += 7 {
		cells = append(cells, i)
	}
	mismatch := 0
	for _, id := range []protocol.DefID{defs.MetalExtractor, defs.EnergyPlant, defs.BotFactory, defs.NavalFactory} {
		def := defs.Get(id)
		for _, c := range cells {
			// Offset a little from the cell center, like a real click.
			dir := td.Cells[c].Add(mathx.V3(0.001, -0.0007, 0.0004)).Norm()
			_, aiOK := p.canPlace(id, dir)
			if simOK := w.CanPlace(2, def, 1, dir); aiOK != simOK {
				mismatch++
				if mismatch <= 5 {
					t.Errorf("%s at cell %d: ai %v, sim %v", id, c, aiOK, simOK)
				}
			}
		}
	}
	if mismatch > 0 {
		t.Fatalf("%d placement mismatches", mismatch)
	}
}

// Thinking is cheap: well under a millisecond per decision on average.
func TestAIThinkCost(t *testing.T) {
	w, d := newGame(t, 1, 2)
	run(d, 180)
	p := d.ais[0]
	snap := w.Snapshot()
	start := time.Now()
	const n = 50
	for range n {
		p.Think(snap)
	}
	if avg := time.Since(start) / n; avg > 2*time.Millisecond {
		t.Fatalf("Think took %v on average", avg)
	}
}

// The driver only adds commands for its own players and passes the rest through.
func TestDriverPassesCommandsThrough(t *testing.T) {
	w, d := newGame(t, 1, 2)
	c := w.Unit(w.Players[0].Commander)
	target := c.Pos.Norm().Add(mathx.V3(0.02, 0, 0)).Norm().Scale(w.Bodies[0].Radius)
	d.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{c.ID}, Body: 1, Pos: target}})
	if len(c.Orders) != 1 || c.Orders[0].Kind != sim.OrderMove {
		t.Fatalf("player command lost: %+v", c.Orders)
	}
	for _, cmd := range d.last {
		if cmd.Player != 1 && cmd.Player != 2 {
			t.Fatalf("unexpected player %d", cmd.Player)
		}
		if cmd.Player == 2 {
			for _, id := range cmd.Units {
				if u := w.Unit(id); u != nil && u.Owner != 2 {
					t.Fatalf("AI commanded unit %d owned by %d", id, u.Owner)
				}
			}
		}
	}
}
