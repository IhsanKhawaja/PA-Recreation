package defs

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// What a match can do without: the list of units in Titans' lobby, as a few choices
// that make a different game. Everything is found by what it is and not by name, so a
// new unit falls where it belongs. Only what builds things is barred: without an air
// factory there are no aircraft.

// Limit is one choice.
type Limit struct {
	Name string
	Says string // what it means for the match
	bars func(d *Def) bool
}

// Limits are the choices; 0 is the usual match.
var Limits = []Limit{
	{"All units", "Everything can be built.", func(*Def) bool { return false }},
	{"No titans", "Nobody can build titans, or the Worldbreaker that destroys a planet.", titanWork},
	{"No missiles", "Nobody can build nuclear missiles, or launchers that stop them.", missileWork},
	{"No superweapons", "Nobody can build titans or nuclear missiles.", func(d *Def) bool { return titanWork(d) || missileWork(d) }},
	{"No orbit", "Nothing leaves the first planet: no satellites, landers or teleporters.", orbitWork},
	{"Basic units", "No advanced fabricators or factories, so no titans or missiles either.", func(d *Def) bool {
		return titanWork(d) || missileWork(d) || d.Advanced
	}},
	{"Land and sea", "No aircraft, and nothing in orbit.", func(d *Def) bool { return orbitWork(d) || makes(d, protocol.LayerAir) }},
}

func titanWork(d *Def) bool   { return d.Becomes != "" || d.Breaks > 0 }
func missileWork(d *Def) bool { return d.Magazine > 0 }
func orbitWork(d *Def) bool {
	return d.Layer == protocol.LayerOrbital || d.Teleporter || d.Holds > 0 || makes(d, protocol.LayerOrbital)
}

// makes reports whether d is a factory for units of layer.
func makes(d *Def, layer protocol.Layer) bool {
	return d.Kind == protocol.DefStructure && slices.ContainsFunc(d.Builds, func(id protocol.DefID) bool {
		m := Get(id)
		return m != nil && m.Kind == protocol.DefUnit && !m.Ammo && m.Layer == layer
	})
}

// Barred is what nobody can build with limit i, nil for nothing.
func Barred(i int) (out []protocol.DefID) {
	if i <= 0 || i >= len(Limits) {
		return nil
	}
	for k := range All {
		if Limits[i].bars(&All[k]) {
			out = append(out, All[k].ID)
		}
	}
	return out
}
