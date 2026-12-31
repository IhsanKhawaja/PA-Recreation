package sim

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The sandbox (Config.Sandbox), as Titans' lobby offers it: a match for trying things
// out. With CmdSandbox any player puts units and buildings on a planet, finished and
// for nothing, for any side; takes things away again; and has a player's storage stay
// full, or its orders not count, which leaves its units standing where they are.
// Everything else goes by the usual rules. In any other match the command does nothing.

// maxPlaced is how many units one CmdSandbox can bring.
const maxPlaced = 1000

// sandboxFill is the least a storage that stays full holds.
const sandboxFill = 1000.0

// sandbox handles CmdSandbox.
func (w *World) sandbox(c protocol.Command) {
	if !w.cfg.Sandbox {
		return
	}
	for _, id := range c.Units { // away with these
		if u := w.Unit(id); u != nil && u.Def.ID != defs.Commander {
			u.Health, u.taken, u.combat.killedBy = 0, true, 0
		}
	}
	p := w.player(protocol.PlayerID(c.Target))
	if p == nil || !p.Alive || c.Target > MaxPlayers {
		return
	}
	switch d := defs.Get(c.Def); {
	case d != nil && d.ID != defs.Commander && !d.Ammo && d.Lifetime == 0:
		w.bring(d, p.ID, c.Body, c.Pos, min(c.Count, maxPlaced))
	case c.Def == "" && len(c.Units) == 0:
		p.full, p.still = c.Count&protocol.SandboxFull != 0, c.Count&protocol.SandboxStill != 0
	}
}

// bring puts n of d around pos, in the pattern of a rally point, each on a free spot.
// Buildings go where they may stand, one at pos.
func (w *World) bring(d *defs.Def, owner protocol.PlayerID, body protocol.BodyID, pos mathx.Vec3, n int) {
	b := w.Body(body)
	if b == nil || b.Terrain == nil || pos == (mathx.Vec3{}) {
		return
	}
	at := pos.Norm()
	if d.Speed <= 0 {
		if dir, assist, fit := w.placement(owner, d, body, pos); fit == siteFree && assist == nil && n > 0 {
			w.SpawnUnit(d, owner, body, dir)
		}
		return
	}
	step := float64(2*d.Room()) + spotGap
	goal := b.Terrain.CellAt(at)
	near := &Unit{Def: d, Owner: owner, Body: body, Layer: d.Layer, Pos: at.Scale(b.Radius)}
	taken := newSpots(w.spotsNear(near, d, at, math.Min(float64(step*math.Sqrt(float64(12*n+400))), float64(b.Radius*3))), d.Room(), b.Radius)
	ahead := defaultForward(at)
	left := at.Cross(ahead)
	tries := 12*n + 400 // some are in water, on cliffs or taken
	for k := 0; k < tries && n > 0; k++ {
		a, r := float64(float64(k)*2.399963229728653), float64(step*math.Sqrt(float64(k)))
		if r > float64(b.Radius*1.5) { // round the planet
			return
		}
		dir, _ := advance(at, ahead.Scale(mathx.Cos(a)).Add(left.Scale(mathx.Sin(a))), r/b.Radius)
		if taken.free(dir) && w.canWait(b, d, dir, goal) {
			w.SpawnUnit(d, owner, body, dir)
			n--
		}
	}
}

// fillUp keeps the storage of p full.
func (p *Player) fillUp() {
	if p.full {
		p.Metal.Stored = math.Max(p.Metal.Stored, math.Max(p.Metal.Capacity, sandboxFill))
		p.Energy.Stored = math.Max(p.Energy.Stored, math.Max(p.Energy.Capacity, sandboxFill))
	}
}
