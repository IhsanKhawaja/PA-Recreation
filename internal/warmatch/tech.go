package warmatch

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/war"
)

// What a war's groups and upgrades are in the unit table. Everything is found by
// what it is and not by name, so that a new unit or titan falls into its group.

// groupsOf are the groups somebody needs all of to build d.
func groupsOf(d *defs.Def) (out []war.Group) {
	add := func(g war.Group, is bool) {
		if is {
			out = append(out, g)
		}
	}
	makes := func(is func(m *defs.Def) bool) bool {
		return slices.ContainsFunc(d.Builds, func(id protocol.DefID) bool { return is(defs.Get(id)) })
	}
	factory := d.Kind == protocol.DefStructure && len(d.Builds) > 0 && d.Magazine == 0 && d.Holds == 0
	hull := func(m *defs.Def) bool { return m.TurnAccel > 0 && m.Layer == protocol.LayerLand }
	add(war.Vehicles, factory && d.Layer == protocol.LayerLand && makes(hull))
	add(war.Ships, factory && makes(func(m *defs.Def) bool { return m.Layer == protocol.LayerNaval }))
	add(war.Aircraft, factory && makes(func(m *defs.Def) bool { return m.Layer == protocol.LayerAir }))
	add(war.Orbital, factory && makes(func(m *defs.Def) bool { return m.Layer == protocol.LayerOrbital }) || d.Layer == protocol.LayerOrbital || d.Teleporter || d.Holds > 0)
	add(war.Missiles, d.Magazine > 0)
	add(war.Titans, d.Becomes != "" || d.Breaks > 0)
	add(war.Advanced, d.Advanced && d.Kind == protocol.DefStructure)
	return out
}

// barred are the defs that need one of groups.
func barred(groups []war.Group) (out []protocol.DefID) {
	for i := range defs.All {
		if slices.ContainsFunc(groupsOf(&defs.All[i]), func(g war.Group) bool { return slices.Contains(groups, g) }) {
			out = append(out, defs.All[i].ID)
		}
	}
	return out
}

// closed are the groups the player of p hasn't won.
func closed(p war.Plan) []war.Group {
	open := p.Open()
	return slices.DeleteFunc(slices.Clone(war.Groups), func(g war.Group) bool { return slices.Contains(open, g) })
}

// which are the defs that is says yes to.
func which(is func(d *defs.Def) bool) (out []protocol.DefID) {
	for i := range defs.All {
		if is(&defs.All[i]) {
			out = append(out, defs.All[i].ID)
		}
	}
	return out
}

func factories(d *defs.Def) bool {
	return d.Kind == protocol.DefStructure && len(d.Builds) > 0 && d.Magazine == 0
}

// made are the units that factories of group g make, and no others do.
func made(g war.Group) func(d *defs.Def) bool {
	return func(d *defs.Def) bool {
		if d.Kind != protocol.DefUnit {
			return false
		}
		return slices.ContainsFunc(defs.All, func(f defs.Def) bool {
			return slices.Contains(groupsOf(&f), g) && !slices.Contains(groupsOf(&f), war.Titans) && slices.Contains(f.Builds, d.ID)
		})
	}
}

// boosts are what each upgrade does to the unit table. The others are in the
// match: see stage.
var boosts = map[string]func() sim.Boost{
	"hands": func() sim.Boost { return sim.Boost{Defs: []protocol.DefID{defs.Commander}, Build: 1.5} },
	"barrels": func() sim.Boost {
		return sim.Boost{Defs: which(func(d *defs.Def) bool { return d.Kind == protocol.DefStructure && d.Weapon.Range > 0 }), Range: 1.25, Health: 1.5}
	},
	"treads": func() sim.Boost { return sim.Boost{Defs: which(made(war.Vehicles)), Cost: 0.7} },
	"drills": func() sim.Boost {
		return sim.Boost{Defs: which(func(d *defs.Def) bool { return d.NeedsMetalSpot }), Output: 1.5}
	},
	"armor": func() sim.Boost {
		return sim.Boost{Defs: which(func(d *defs.Def) bool {
			return d.Kind == protocol.DefUnit && d.Layer == protocol.LayerLand && d.Speed > 0 && !d.Ammo && d.ID != defs.Commander && d.MaxHealth < 20000
		}), Health: 1.3}
	},
	"wings": func() sim.Boost {
		return sim.Boost{Defs: which(func(d *defs.Def) bool { return d.Kind == protocol.DefUnit && d.Layer == protocol.LayerAir }), Damage: 1.35, Speed: 1.15}
	},
	"crash": func() sim.Boost { return sim.Boost{Defs: which(factories), Build: 1.4} },
	"yards": func() sim.Boost {
		return sim.Boost{Defs: which(func(d *defs.Def) bool { return d.Becomes != "" || d.Breaks > 0 }), Cost: 0.6}
	},
	"warheads": func() sim.Boost { return sim.Boost{Defs: which(func(d *defs.Def) bool { return d.Ammo }), Cost: 0.5} },
}

// tech is what everybody in the match of p can build and has better.
func tech(p war.Plan) []sim.Tech {
	you := sim.Tech{Locked: barred(closed(p))}
	for _, id := range p.Picks {
		if b, ok := boosts[id]; ok {
			you.Boosts = append(you.Boosts, b())
		}
	}
	out := []sim.Tech{you}
	for _, e := range p.Match().Enemies {
		out = append(out, sim.Tech{Locked: barred(e.Barred)})
	}
	if p.Ally() { // the same things to build as its friend
		out = append(out, sim.Tech{Locked: you.Locked})
	}
	return out
}
