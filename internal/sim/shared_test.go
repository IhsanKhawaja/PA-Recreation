package sim

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// sharedWorld is a match of armies with so many commanders each.
func sharedWorld(edit func(*Config), commanders ...uint8) *World {
	cfg := DefaultConfig()
	cfg.Players, cfg.Commanders = len(commanders), commanders
	if edit != nil {
		edit(&cfg)
	}
	return New(cfg)
}

func commandersOf(w *World, p protocol.PlayerID) (out []*Unit) {
	for _, u := range w.Units {
		if u.Owner == p && u.Def.ID == defs.Commander {
			out = append(out, u)
		}
	}
	return out
}

// An army starts with a commander for each of its people, beside each other on good ground, and
// with what all of them store and make.
func TestSharedArmyStart(t *testing.T) {
	for seed := uint64(1); seed <= 6; seed++ {
		w := sharedWorld(func(c *Config) { c.Seed = seed }, 3, 1)
		pl := w.Bodies[0].Terrain
		us := commandersOf(w, 1)
		if len(us) != 3 || len(commandersOf(w, 2)) != 1 {
			t.Fatalf("seed %d: %d and %d commanders, want 3 and 1", seed, len(us), len(commandersOf(w, 2)))
		}
		for i, u := range us {
			if !groundFor(pl, pl.CellAt(u.Pos.Norm())) {
				t.Errorf("seed %d: commander %d stands where nobody can land", seed, i)
			}
			if d := u.Pos.Dist(us[0].Pos); d > 200 {
				t.Errorf("seed %d: commander %d starts %.0f from the first", seed, i, d)
			}
			for _, o := range us[:i] {
				if d := u.Pos.Dist(o.Pos); d < 2*u.Def.Radius {
					t.Errorf("seed %d: two commanders start %.1f apart", seed, d)
				}
			}
		}
		w.Step(nil)
		one, three := w.Players[1].Metal, w.Players[0].Metal
		if three.Capacity != 3*one.Capacity || three.Income != 3*one.Income || three.Stored < 2.9*one.Stored {
			t.Errorf("seed %d: three have %+v, one %+v", seed, three, one)
		}
	}
	if w := sharedWorld(func(c *Config) { c.StartMetal = 3000 }, 2, 1); w.Players[0].Metal.Stored != 6000 || w.Players[1].Metal.Stored != 3000 {
		t.Errorf("3000 metal for each: %v and %v", w.Players[0].Metal.Stored, w.Players[1].Metal.Stored)
	}
}

// The army is out with its last commander, whichever that is.
func TestSharedArmyLosesWithItsLastCommander(t *testing.T) {
	w := sharedWorld(nil, 3, 1)
	us := commandersOf(w, 1)
	tank := spawn(t, w, defs.VehicleTank, 1, us[0].Pos.Norm())
	for i, k := range []int{0, 2, 1} {
		if over, _, _ := w.GameOver(); over || !w.Players[0].Alive || w.Unit(tank.ID) == nil {
			t.Fatalf("with %d commanders left: over %v, alive %v", 3-i, over, w.Players[0].Alive)
		}
		if w.Unit(w.Players[0].Commander) == nil {
			t.Fatalf("Player.Commander is %d, who is gone", w.Players[0].Commander)
		}
		us[k].Health, us[k].Def = 0, without(us[k].Def) // no blast: the others stand beside it
		w.Step(nil)
		if got := w.Snapshot().Players[0].Commanders; got[k] != 0 {
			t.Errorf("the snapshot still has commander %d: %v", k, got)
		}
	}
	if over, winner, _ := w.GameOver(); !over || winner != 2 || w.Players[0].Alive || w.Unit(tank.ID) != nil {
		t.Errorf("after the last: over %v, winner %d, alive %v", over, winner, w.Players[0].Alive)
	}
}

// without is d without its death explosion.
func without(d *defs.Def) *defs.Def {
	c := *d
	c.Blast = defs.Blast{}
	return &c
}

// Giving up takes all of its commanders, and sudden death the army with its first.
func TestSharedArmyAllAtOnce(t *testing.T) {
	w := sharedWorld(nil, 2, 2)
	w.Step([]protocol.Command{{Player: 2, Kind: protocol.CmdSurrender}})
	if over, winner, _ := w.GameOver(); !over || winner != 1 || len(commandersOf(w, 2)) != 0 {
		t.Errorf("after giving up: over %v, winner %d", over, winner)
	}
	w = sharedWorld(func(c *Config) { c.SuddenDeath = true }, 2, 2)
	u := commandersOf(w, 1)[1]
	u.Health, u.Def = 0, without(u.Def)
	w.Step(nil)
	if over, winner, _ := w.GameOver(); !over || winner != 2 {
		t.Errorf("sudden death: over %v, winner %d", over, winner)
	}
}

// A bounty is for the last commander of an army, and goes to who destroyed that one.
func TestSharedArmyBounty(t *testing.T) {
	w := sharedWorld(func(c *Config) { c.Bounty = 0.25 }, 2, 1, 1)
	for i, by := range []protocol.PlayerID{2, 3} {
		u := commandersOf(w, 1)[0]
		u.Def = without(u.Def)
		u.Health, u.combat.killedBy = 0, by
		w.Step(nil)
		if got := w.Players[2].bounty; w.Players[1].bounty != 0 || got != 0.25*float64(i) {
			t.Errorf("after commander %d: bounties %v and %v", i+1, w.Players[1].bounty, got)
		}
	}
}

// Everybody in an army picks a spot for their own commander, in the same zone.
func TestSharedArmyLanding(t *testing.T) {
	cfg := landingConfig(3, 2, 45)
	cfg.Commanders = []uint8{2, 1}
	w := New(cfg)
	z := w.SnapshotFor(1).Landing.Zones
	if len(z) != 2 || z[0].Seat != 0 || z[1].Seat != 1 || z[0].Center != z[1].Center || z[0].Radius != z[1].Radius || !slices.Equal(z[0].Cells, z[1].Cells) {
		t.Fatalf("the army's zones: %d, seats %d and %d", len(z), z[0].Seat, z[len(z)-1].Seat)
	}
	if z[0].Spot.Dist(z[1].Spot) < 10 {
		t.Errorf("both are offered the same spot")
	}
	at := farCell(w, z[1])
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdLand, Body: 1, Pos: at, Target: 1}, {Player: 2, Kind: protocol.CmdLand, Body: 1, Pos: w.Snapshot().Landing.Zones[2].Spot}})
	if s := w.SnapshotFor(1).Landing; s.Stage != protocol.LandingChoice || s.Zones[0].Chosen || !s.Zones[1].Chosen {
		t.Fatalf("after the second has chosen: %+v %v %v", s.Stage, s.Zones[0].Chosen, s.Zones[1].Chosen)
	}
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdLand, Body: 1, Pos: z[0].Spot}})
	if s := w.SnapshotFor(1).Landing; s.Stage != protocol.LandingCountdown {
		t.Fatalf("all have chosen, but the stage is %v", s.Stage)
	}
	comeDown(t, w)
	s := w.SnapshotFor(1)
	for seat, want := range []mathx.Vec3{z[0].Spot, at} {
		u := w.Unit(s.Players[0].Commanders[seat])
		if u == nil || u.Pos.Norm().AngleTo(want.Norm()) > 0.01 {
			t.Errorf("the commander in seat %d isn't where its player wanted it", seat)
		}
	}
}

// Nobody gets the others' zones mixed up where there are several planets to start on, and who
// hasn't chosen lands beside the one in the army who has.
func TestSharedArmyLandsTogether(t *testing.T) {
	cfg := startsConfig(5, 2, 2, true)
	cfg.Commanders = []uint8{2, 2}
	w := New(cfg)
	zones := w.SnapshotFor(1).Landing.Zones
	if len(zones) != 4 {
		t.Fatalf("%d zones, want two planets for each of two", len(zones))
	}
	for _, z := range zones {
		if z.Body == 2 && z.Seat == 1 {
			w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdLand, Body: 2, Pos: z.Spot, Target: 1}})
		}
	}
	for w.landing.on {
		w.Step(nil)
	}
	for i, id := range w.Snapshot().Players[0].Commanders {
		if u := w.Unit(id); u.Body != 2 {
			t.Errorf("commander %d of the first army landed on %d", i, u.Body)
		}
	}
	if b := w.StartBodies(); b[0] != 2 || b[1] != 1 {
		t.Errorf("the armies start on %v", b)
	}
	cfg.Landing, cfg.StartOn = false, []protocol.BodyID{2, 1}
	w = New(cfg)
	for _, u := range commandersOf(w, 1) {
		if u.Body != 2 {
			t.Errorf("without the landing phase a commander starts on %d", u.Body)
		}
	}
}

// Whose commander is whose is not for the enemy, and the state has it.
func TestSharedArmySnapshots(t *testing.T) {
	w := sharedWorld(nil, 2, 1)
	if s := w.SnapshotFor(1); len(s.Players[0].Commanders) != 2 || s.Players[1].Commanders != nil {
		t.Errorf("for the army: %v %v", s.Players[0].Commanders, s.Players[1].Commanders)
	}
	if s := w.SnapshotFor(2); s.Players[0].Commanders != nil {
		t.Errorf("the enemy is told: %v", s.Players[0].Commanders)
	}
	a, b := sharedWorld(nil, 2, 1), sharedWorld(nil, 2, 1)
	if a.Hash() != b.Hash() || a.Hash() != w.Hash() {
		t.Error("the same match has different hashes")
	}
	b.Players[0].kings[1] = 0
	if a.Hash() == b.Hash() {
		t.Error("the hash doesn't know the commanders")
	}
	one := DefaultConfig()
	ones := DefaultConfig()
	ones.Commanders = []uint8{1, 1}
	if New(one).Hash() != New(ones).Hash() {
		t.Error("one commander each isn't the usual match")
	}
}
