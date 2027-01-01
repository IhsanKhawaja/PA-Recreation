package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Alliances made during a match (alliances.go).

// pactWorld is a free-for-all of n players on land, each with a commander far from the others.
func pactWorld(n int, on bool) *World {
	cfg := DefaultConfig()
	cfg.Players, cfg.Alliances = n, on
	w := New(cfg)
	allLand(w)
	return w
}

func asks(p, q protocol.PlayerID) protocol.Command {
	return protocol.Command{Player: p, Kind: protocol.CmdAlly, Target: protocol.EntityID(q), Count: 1}
}

func ends(p, q protocol.PlayerID) protocol.Command {
	return protocol.Command{Player: p, Kind: protocol.CmdAlly, Target: protocol.EntityID(q)}
}

func TestAllianceNeedsBoth(t *testing.T) {
	w := pactWorld(3, true)
	w.Step([]protocol.Command{asks(1, 2)})
	if w.allied(1, 2) {
		t.Fatal("one alone made an alliance")
	}
	if one, two, three := w.SnapshotFor(1).Players[0], w.SnapshotFor(2).Players[1], w.SnapshotFor(3); one.Offers != 1<<2 || two.Asked != 1<<1 || three.Players[0].Offers != 0 || three.Players[1].Asked != 0 || !three.Alliances {
		t.Errorf("who knows of the offer: %+v, %+v, %+v", one, two, three.Players)
	}
	w.Step([]protocol.Command{ends(2, 1)}) // no, thanks
	w.Step([]protocol.Command{asks(2, 1)})
	if w.allied(1, 2) {
		t.Fatal("an offer that was turned down still stood")
	}
	w.Step([]protocol.Command{asks(1, 2)})
	if !w.allied(1, 2) || !w.allied(2, 1) || w.allied(1, 3) || w.Players[0].offers|w.Players[1].offers != 0 {
		t.Fatal("both want to, and have no alliance")
	}
	if s := w.SnapshotFor(3); s.Players[0].Allies|s.Players[1].Allies != 0 {
		t.Error("the third player is told of it")
	}
	h := w.Hash()
	w.Step([]protocol.Command{ends(2, 1)})
	if w.allied(1, 2) || w.allied(2, 1) {
		t.Error("it goes on after one has ended it")
	}
	if w.gameOver {
		t.Error("the match is over")
	}
	v := pactWorld(3, true)
	for range 5 {
		v.Step(nil)
	}
	if h == v.Hash() {
		t.Error("an alliance isn't hashed")
	}
	for _, c := range []protocol.Command{asks(1, 1), asks(1, 0), asks(1, 9), asks(3, 2), {Player: 3, Kind: protocol.CmdAlly, Target: 1, Count: -5}, {Player: 1, Kind: protocol.CmdAlly, Target: 1 << 20, Count: 1}} {
		w.Step([]protocol.Command{c})
	}
	if w.allied(2, 3) || w.allied(1, 3) {
		t.Error("nonsense makes an alliance")
	}
}

func TestAlliancesOnlyWhereTheyAreOn(t *testing.T) {
	w := pactWorld(3, false)
	w.Step([]protocol.Command{asks(1, 2), asks(2, 1)})
	if w.allied(1, 2) || w.SnapshotFor(1).Alliances {
		t.Error("an alliance in a match without them")
	}
	cfg := DefaultConfig()
	cfg.Players, cfg.Teams, cfg.Alliances = 3, []uint8{1, 1, 2}, true
	w = New(cfg)
	w.Step([]protocol.Command{asks(1, 3), asks(3, 1)})
	if w.allied(1, 3) || w.SnapshotFor(1).Alliances {
		t.Error("an alliance across teams")
	}
}

// Units stop shooting at each other, see what the others see, and start again when it ends.
func TestAllianceStopsAFight(t *testing.T) {
	w := pactWorld(3, true)
	base := mathx.V3(0.3, 0.8, 0.5).Norm()
	a := spawn(t, w, defs.VehicleTank, 1, base)
	b := spawn(t, w, defs.VehicleTank, 2, at(w, base, 40, 0))
	c := spawn(t, w, defs.Radar, 3, at(w, base, 20, 20))
	c.Health = 1e9
	give(w, a, protocol.Command{Kind: protocol.CmdAttack, Target: b.ID})
	for range 40 {
		w.Step(nil)
	}
	if b.Health >= b.Def.MaxHealth {
		t.Fatal("enemies don't fight")
	}
	w.Step([]protocol.Command{asks(1, 2), asks(2, 1)})
	for range 20 { // what was in the air
		w.Step(nil)
	}
	ha, hb := a.Health, b.Health
	for range 100 {
		w.Step(nil)
	}
	if a.Health != ha || b.Health != hb {
		t.Errorf("allies fight on: %v then %v, %v then %v", ha, a.Health, hb, b.Health)
	}
	if late := spawn(t, w, defs.VehicleTank, 2, at(w, base, 50, 10)); late.foe(a) || a.foe(late) || !late.foe(c) {
		t.Error("a unit made after the alliance doesn't know of it")
	}
	if !w.unitVisibleTo(1, w.Unit(w.Players[1].Commander)) || w.unitVisibleTo(3, w.Unit(w.Players[1].Commander)) {
		t.Error("allies don't see each other's commanders, or others do")
	}
	w.Step([]protocol.Command{ends(1, 2)})
	for range 100 {
		w.Step(nil)
	}
	if w.Unit(a.ID) != nil && w.Unit(b.ID) != nil && a.Health == ha && b.Health == hb {
		t.Error("the fight doesn't go on after the alliance")
	}
}

// Sight is shared by pairs: an ally's ally is no ally, and sees nothing more.
func TestAlliancesAreBetweenTwo(t *testing.T) {
	w := pactWorld(3, true)
	w.Step([]protocol.Command{asks(1, 2), asks(2, 1), asks(2, 3), asks(3, 2)})
	base := mathx.V3(0.3, 0.8, 0.5).Norm()
	spawn(t, w, defs.VehicleTank, 1, base)
	for range 20 {
		w.Step(nil)
	}
	cell := w.Bodies[0].Terrain.CellAt(base)
	if !w.CellVisible(1, 1, cell) || !w.CellVisible(2, 1, cell) || w.CellVisible(3, 1, cell) {
		t.Errorf("seen by 1, 2, 3: %v %v %v, want the first two", w.CellVisible(1, 1, cell), w.CellVisible(2, 1, cell), w.CellVisible(3, 1, cell))
	}
	if w.allied(1, 3) || w.gameOver {
		t.Error("two enemies with the same ally are allies, or the match is over")
	}
	if !w.OneSide(1) || !w.OneSide(3) || w.OneSide(2) || w.OneSide(0) {
		t.Error("who has to go for it to be over")
	}
	// 1 and 3 still have to settle it.
	shoot(w, 3, 1)
	w.Step(nil)
	if over, winner, _ := w.GameOver(); !over || winner != 1 {
		t.Errorf("only allies are left: over %v, winner %d", over, winner)
	}
	if s := w.SnapshotFor(3); s.Players[0].Allies&(1<<2) == 0 {
		t.Error("at the end nobody is told who was allied")
	}
}

// When everybody who is left is allied there is nobody to fight.
func TestAllianceOfAllEndsTheMatch(t *testing.T) {
	w := pactWorld(2, true)
	w.Step([]protocol.Command{asks(1, 2)})
	if over, _, _ := w.GameOver(); over {
		t.Fatal("an offer ended it")
	}
	w.Step([]protocol.Command{asks(2, 1)})
	if over, winner, _ := w.GameOver(); !over || winner != 1 {
		t.Errorf("over %v, winner %d", over, winner)
	}
}

// The last of the most players there can be has alliances as well.
func TestAllianceOfTheLastPlayers(t *testing.T) {
	w := pactWorld(MaxPlayers, true)
	a, b := protocol.PlayerID(MaxPlayers-1), protocol.PlayerID(MaxPlayers)
	w.Step([]protocol.Command{asks(a, b), asks(1, b)})
	w.Step([]protocol.Command{asks(b, a)})
	if !w.allied(a, b) || w.allied(1, b) || w.allied(a, 1) {
		t.Errorf("allied: %v, %v, %v", w.allied(a, b), w.allied(1, b), w.allied(a, 1))
	}
	if s := w.SnapshotFor(b).Players[b-1]; s.Allies != 1<<a || s.Asked != 1<<1 {
		t.Errorf("player %d is told of %b and %b", b, s.Allies, s.Asked)
	}
}
