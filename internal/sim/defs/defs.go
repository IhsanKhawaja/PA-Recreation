// Package defs is the data-driven unit and structure table. Adding a unit
// should mean adding an entry to All, not writing new logic.
//
// Phase 1 kickoff (#1) defines the Def type and the commander; Lane B (#5)
// fills in the rest. Lanes may ADD fields (call it out in the PR), never
// rename or remove them.
package defs

import (
	"fmt"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Def is one unit or structure type. Distances are world units (planet radius
// is ~500); rates are per second.
type Def struct {
	ID      protocol.DefID
	Name    string
	Kind    protocol.DefKind
	Layer   protocol.Layer
	Chassis protocol.Chassis
	Hotkey  string // single lowercase letter, unique within one build menu

	Radius    float64 // footprint / collision radius
	MaxHealth float64
	Speed     float64 // max movement speed; 0 for structures

	Cost       protocol.Cost    // total resources to build (spent continuously while building)
	BuildRate  float64          // builders/factories: metal-equivalent per second they can apply
	BuildRange float64          // builders: max distance from a structure they are building
	Builds     []protocol.DefID // what this can build, in menu order

	Production protocol.Cost // resources produced per second once finished
	Storage    protocol.Cost // storage capacity added once finished
}

// IDs used by sim code. Lane B adds more as the table grows.
const (
	Commander protocol.DefID = "commander"
)

// All is the definitions table, in a fixed order (menus and catalogs follow it).
// Stats marked "placeholder" are for Lane B (#5) to balance.
var All = []Def{
	{
		ID: Commander, Name: "Commander", Kind: protocol.DefUnit,
		Layer: protocol.LayerLand, Chassis: protocol.ChassisSphere, Hotkey: "",
		Radius: 9, MaxHealth: 5000, Speed: 30, // placeholder
		Cost:      protocol.Cost{Metal: 0, Energy: 0}, // never built
		BuildRate: 20, BuildRange: 40,                 // placeholder
		Production: protocol.Cost{Metal: 2, Energy: 50},     // placeholder
		Storage:    protocol.Cost{Metal: 500, Energy: 5000}, // placeholder
	},
}

var index = buildIndex()

func buildIndex() map[protocol.DefID]int {
	m := make(map[protocol.DefID]int, len(All))
	for i, d := range All {
		m[d.ID] = i
	}
	return m
}

// Get returns the definition with the given ID, or nil.
func Get(id protocol.DefID) *Def {
	if i, ok := index[id]; ok {
		return &All[i]
	}
	return nil
}

// Info returns the client-facing part of d.
func Info(d *Def) protocol.DefInfo {
	return protocol.DefInfo{
		ID: d.ID, Name: d.Name, Kind: d.Kind, Layer: d.Layer, Chassis: d.Chassis,
		Radius: d.Radius, Cost: d.Cost, Builds: slices.Clone(d.Builds), Hotkey: d.Hotkey,
	}
}

// Catalog returns Info for every definition, in table order.
func Catalog() []protocol.DefInfo {
	out := make([]protocol.DefInfo, len(All))
	for i := range All {
		out[i] = Info(&All[i])
	}
	return out
}

// Validate checks the table for internal consistency: unique IDs, every Builds
// entry exists, sane stats, and hotkeys unique within each build menu.
func Validate() error {
	seen := map[protocol.DefID]bool{}
	for _, d := range All {
		if d.ID == "" {
			return fmt.Errorf("def with empty ID: %+v", d)
		}
		if seen[d.ID] {
			return fmt.Errorf("duplicate def ID %q", d.ID)
		}
		seen[d.ID] = true
		if d.Radius <= 0 || d.MaxHealth <= 0 {
			return fmt.Errorf("%s: radius and max health must be positive", d.ID)
		}
		if d.Kind == protocol.DefStructure && d.Speed != 0 {
			return fmt.Errorf("%s: structures cannot move", d.ID)
		}
		if d.Layer == protocol.LayerNone {
			return fmt.Errorf("%s: no layer", d.ID)
		}
	}
	for _, d := range All {
		keys := map[string]protocol.DefID{}
		for _, b := range d.Builds {
			bd := Get(b)
			if bd == nil {
				return fmt.Errorf("%s builds unknown def %q", d.ID, b)
			}
			if d.BuildRate <= 0 {
				return fmt.Errorf("%s builds things but has no build rate", d.ID)
			}
			if bd.Hotkey != "" {
				if other, dup := keys[bd.Hotkey]; dup {
					return fmt.Errorf("%s menu: hotkey %q used by both %s and %s", d.ID, bd.Hotkey, other, b)
				}
				keys[bd.Hotkey] = b
			}
		}
	}
	return nil
}
