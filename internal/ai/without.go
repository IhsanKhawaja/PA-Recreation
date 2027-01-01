package ai

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Without tells p what it can't build in this match (sim.Config.Tech's Locked), so
// that it finds no place for any of it and builds something else. It returns p.
func (p *Player) Without(locked []protocol.DefID) *Player {
	p.locked = slices.Clone(locked)
	return p
}

// barred reports whether def is one of these.
func (p *Player) barred(def protocol.DefID) bool { return slices.Contains(p.locked, def) }

// firstFactory is the kind of land factory to begin with.
func (p *Player) firstFactory() protocol.DefID {
	if p.barred(defs.BotFactory) {
		return defs.VehicleFactory
	}
	return defs.BotFactory
}

// secondFactory is the kind of land factory to add beside a bot factory.
func (p *Player) secondFactory() protocol.DefID {
	if p.barred(defs.VehicleFactory) {
		return defs.BotFactory
	}
	return defs.VehicleFactory
}
