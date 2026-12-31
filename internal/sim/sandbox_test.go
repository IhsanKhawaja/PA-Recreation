package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func sandWorld(on bool) *World {
	cfg := DefaultConfig()
	cfg.Sandbox = on
	return New(cfg)
}

func bringCmd(w *World, id protocol.DefID, n int, for_ protocol.PlayerID, pos mathx.Vec3) protocol.Command {
	return protocol.Command{Player: 1, Kind: protocol.CmdSandbox, Target: protocol.EntityID(for_), Def: id, Count: n, Body: 1, Pos: pos}
}

func sandCount(w *World, id protocol.DefID, owner protocol.PlayerID) (n int) {
	for _, u := range w.Units {
		if u.Def.ID == id && u.Owner == owner {
			n++
		}
	}
	return n
}

// Units appear for any side, apart from each other and where they can walk; nothing
// happens in a usual match, for a commander or a missile.
func TestSandboxPlaces(t *testing.T) {
	w := sandWorld(true)
	com := w.Unit(w.Players[0].Commander).Pos
	for _, c := range []protocol.Command{bringCmd(w, defs.BotRaider, 500, 2, com), bringCmd(w, defs.AirFighter, 100, 1, com),
		bringCmd(w, defs.Commander, 5, 1, com), bringCmd(w, "nothing", 5, 1, com), bringCmd(w, defs.VehicleTank, 5, 9, com)} {
		w.applyCommands([]protocol.Command{c}) // before anybody shoots
	}
	if n, f := sandCount(w, defs.BotRaider, 2), sandCount(w, defs.AirFighter, 1); n != 500 || f != 100 {
		t.Errorf("%d of 500 and %d of 100", n, f)
	}
	if sandCount(w, defs.Commander, 1) != 1 || sandCount(w, defs.VehicleTank, 1)+sandCount(w, defs.VehicleTank, 2) != 0 {
		t.Error("a second commander, or units for nobody")
	}
	usual := sandWorld(false)
	usual.Step([]protocol.Command{bringCmd(usual, defs.BotRaider, 5, 1, com)})
	if sandCount(usual, defs.BotRaider, 1) != 0 {
		t.Error("it works in any match")
	}
	hash := func() uint64 {
		w := sandWorld(true)
		for i := range 100 {
			w.Step([]protocol.Command{bringCmd(w, defs.BotRaider, 1+i%7, protocol.PlayerID(1+i%2), com)})
		}
		return w.Hash()
	}
	if hash() != hash() {
		t.Error("not the same twice")
	}
}

// Full storages, players who stand still, and taking away.
func TestSandboxSwitches(t *testing.T) {
	w := sandWorld(true)
	p := &w.Players[1]
	flags := func(n int) protocol.Command {
		return protocol.Command{Player: 1, Kind: protocol.CmdSandbox, Target: 2, Count: n}
	}
	p.Metal.Stored, p.Energy.Stored = 0, 0
	h := w.Hash()
	w.Step([]protocol.Command{flags(protocol.SandboxFull | protocol.SandboxStill)})
	if p.Metal.Stored < sandboxFill || p.Energy.Stored < sandboxFill || h == w.Hash() {
		t.Errorf("metal %.0f, energy %.0f", p.Metal.Stored, p.Energy.Stored)
	}
	com := w.Unit(p.Commander)
	move := protocol.Command{Player: 2, Kind: protocol.CmdMove, Units: []protocol.EntityID{com.ID}, Body: 1, Pos: w.Unit(w.Players[0].Commander).Pos}
	if w.Step([]protocol.Command{move}); len(com.Orders) != 0 {
		t.Error("it moves")
	}
	if w.Step([]protocol.Command{flags(0)}); p.full || p.still {
		t.Error("the switches don't go back")
	}
	if w.Step([]protocol.Command{move}); len(com.Orders) == 0 {
		t.Error("it stays still")
	}
	w.Step([]protocol.Command{bringCmd(w, defs.VehicleTank, 10, 2, com.Pos)})
	c := protocol.Command{Player: 1, Kind: protocol.CmdSandbox}
	for _, u := range w.Units {
		c.Units = append(c.Units, u.ID)
	}
	lost := p.Lost
	w.Step([]protocol.Command{c})
	if len(w.Units) != len(w.Players) || len(w.Wrecks) != 0 || p.tally.lost != 0 {
		t.Errorf("%d units left, %d wrecks, %d lost (%d)", len(w.Units), len(w.Wrecks), p.Lost, lost)
	}
}
