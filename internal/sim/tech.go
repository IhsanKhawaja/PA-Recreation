package sim

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// What sets one player's units and buildings apart from everybody else's
// (Config.Tech): some they can't build, and some that are better. A war against
// the computer (internal/war) uses it.
//
// Every unit points at its def, so all it takes is a table of their own for the
// players who have a Tech: the usual defs, changed, with what is locked taken out
// of every build menu. Whoever has none uses the usual table, and a match without
// any goes exactly as it did before there was this.

// Tech is one player's.
type Tech struct {
	Locked []protocol.DefID // can't be built
	Boosts []Boost
}

// Boost multiplies numbers of some defs. A factor of 0 leaves its number alone.
type Boost struct {
	Defs   []protocol.DefID
	Health float64
	Damage float64 // of every weapon, splash too
	Range  float64 // of the main weapon, and how far it sees with it
	Speed  float64
	Cost   float64 // metal; and the time that goes with it
	Build  float64 // how fast it builds
	Output float64 // metal and energy it makes
}

func (t Tech) empty() bool { return len(t.Locked) == 0 && len(t.Boosts) == 0 }

func (t Tech) clone() Tech {
	t.Locked, t.Boosts = slices.Clone(t.Locked), slices.Clone(t.Boosts)
	for i := range t.Boosts {
		t.Boosts[i].Defs = slices.Clone(t.Boosts[i].Defs)
	}
	return t
}

// Without gives each of n players nothing of locked, on top of what c has.
func (c *Config) Without(n int, locked []protocol.DefID) {
	if len(locked) == 0 {
		return
	}
	for len(c.Tech) < n {
		c.Tech = append(c.Tech, Tech{})
	}
	for i := range c.Tech {
		c.Tech[i].Locked = append(slices.Clone(c.Tech[i].Locked), locked...)
	}
}

// LockedFor is what player id can't build.
func (c *Config) LockedFor(id protocol.PlayerID) []protocol.DefID {
	if i := int(id) - 1; i >= 0 && i < len(c.Tech) {
		return c.Tech[i].Locked
	}
	return nil
}

// table is a player's own defs, by ID.
type table map[protocol.DefID]*defs.Def

// table makes t's: nil when it changes nothing.
func (t Tech) table() table {
	if t.empty() {
		return nil
	}
	out := make(table, len(defs.All))
	for i := range defs.All {
		d := defs.All[i]
		d.Builds = slices.DeleteFunc(slices.Clone(d.Builds), func(id protocol.DefID) bool { return slices.Contains(t.Locked, id) })
		out[d.ID] = &d
	}
	times := func(v *float64, by float64) {
		if by > 0 {
			*v = float64(*v * by)
		}
	}
	for _, b := range t.Boosts {
		for _, id := range b.Defs {
			d := out[id]
			if d == nil {
				continue
			}
			times(&d.MaxHealth, b.Health)
			for _, w := range []*defs.Weapon{&d.Weapon, &d.Second, &d.Special} {
				times(&w.Damage, b.Damage)
				times(&w.Splash, b.Damage)
			}
			times(&d.Weapon.Range, b.Range)
			times(&d.SightRange, b.Range)
			times(&d.Speed, b.Speed)
			times(&d.Accel, b.Speed)
			times(&d.Brake, b.Speed)
			times(&d.Cost.Metal, b.Cost)
			times(&d.Cost.Energy, b.Cost)
			times(&d.BuildRate, b.Build)
			times(&d.Production.Metal, b.Output)
			times(&d.Production.Energy, b.Output)
		}
	}
	return out
}

// get is the def of that ID in t.
func (t table) get(id protocol.DefID) *defs.Def {
	if t == nil {
		return defs.Get(id)
	}
	return t[id]
}

// own is d as it is in t. A def that isn't out of the usual table stays as it is.
func (t table) own(d *defs.Def) *defs.Def {
	if t == nil || d == nil || d != defs.Get(d.ID) {
		return d
	}
	return t[d.ID]
}

// techOf is a player's table, nil for the usual one.
func (w *World) techOf(id protocol.PlayerID) table {
	if p := w.player(id); p != nil {
		return p.tech
	}
	return nil
}

// CatalogFor is DefCatalog with what id's own units and buildings are like.
func (w *World) CatalogFor(id protocol.PlayerID) []protocol.DefInfo {
	t := w.techOf(id)
	if t == nil {
		return defs.Catalog()
	}
	out := make([]protocol.DefInfo, len(defs.All))
	for i := range defs.All {
		out[i] = defs.Info(t[defs.All[i].ID])
	}
	return out
}
