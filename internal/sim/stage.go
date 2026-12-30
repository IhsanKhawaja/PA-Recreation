package sim

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// For whoever puts units on the map before a match starts, or during it
// (internal/warmatch): the parts of the world that SpawnUnit doesn't reach.

// Landing reports whether the landing phase is on.
func (w *World) Landing() bool { return w.landing.on }

// Remove takes a unit off the map as if it had never been there.
func (w *World) Remove(id protocol.EntityID) { w.removeUnit(id) }

// Arm puts a missile of that kind into launcher u.
func (w *World) Arm(u *Unit, missile protocol.DefID) { u.Ammo, u.Loaded = 1, missile }

// Switch turns u on or off, as CmdPower does.
func (w *World) Switch(u *Unit, on bool) { u.off = !on && u.Def.HasSwitch() }

// Staged is for after the last of it: everybody sees from where their units are now
// and has seen nothing else.
func (w *World) Staged() {
	for _, bv := range w.vis {
		for _, seen := range bv.seen {
			clear(seen)
		}
	}
	w.updateVision()
	w.refreshIncome()
}
