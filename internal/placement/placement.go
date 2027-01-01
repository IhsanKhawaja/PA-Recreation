// Package placement holds the structure placement rules, shared by the sim
// (authoritative: build orders and construction), the client (ghost feedback)
// and the AI (site choice), so the three can never disagree.
//
// It is pure, deterministic Go over plain data: it imports only protocol, geo
// and mathx, never sim, client or raylib. Callers convert their own view of
// the world (sim units, snapshot units) into Structure values.
package placement

import (
	"iter"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// AssistDist is how close (great-circle distance, world units) a build site
// must be to the owner's own unfinished structure of the same def to join
// that build instead of being rejected as an overlap.
const AssistDist = 1.0

// Def is the part of a definition placement looks at.
type Def struct {
	ID             protocol.DefID
	Structure      bool // only structures can be placed
	Radius         float64
	Layer          protocol.Layer // LayerNaval goes on water, LayerOrbital anywhere above, everything else on land
	NeedsMetalSpot bool
	NeedsGas       bool           // in orbit, and only over a gas giant
	Engine         bool           // only on a body that engines can move
	Upgrades       protocol.DefID // it may stand on the owner's own finished structure of this def
}

// FromInfo takes a Def from a definition as the protocol publishes it.
func FromInfo(d protocol.DefInfo) Def {
	return Def{ID: d.ID, Structure: d.Kind == protocol.DefStructure, Radius: d.Radius,
		Layer: d.Layer, NeedsMetalSpot: d.NeedsMetalSpot, NeedsGas: d.NeedsGas, Engine: d.Engine, Upgrades: d.Upgrades}
}

// Terrain is one body's surface, as placement needs it.
type Terrain struct {
	Radius     float64      // base radius: overlap is measured at it
	Cells      []mathx.Vec3 // unit direction per cell
	Water      []bool       // per cell
	Lava       bool         // what is in Water is no water: ships and shipyards can't be there either (PD-4)
	Gas        bool         // a gas giant
	Moves      bool         // engines can move it
	Cliff      []bool       // per cell; nil means no cliffs. Land structures are refused on cliff cells
	MetalSpots []int32      // cell indices, ascending
	Loc        *geo.Locator // nearest-cell lookup over Cells
}

// Structure is an existing structure on the body being checked.
type Structure struct {
	ID     protocol.EntityID
	Owner  protocol.PlayerID
	Def    protocol.DefID
	Dir    mathx.Vec3 // unit direction from the body center
	Radius float64
	Built  float64 // 0..1; below 1 it is still under construction
	Orbit  bool    // it floats in orbit, out of the way of what is on the ground
}

// Reason says why a site was rejected.
type Reason uint8

// Rejection reasons. OK means the site is valid.
const (
	OK Reason = iota
	NotStructure
	NoDirection // the position is the body center
	NeedsMetalSpot
	NeedsGas
	NeedsMovable
	NeedsWater
	NeedsLand
	OnCliff
	Overlap
)

// String is a short player-facing explanation.
func (r Reason) String() string {
	switch r {
	case OK:
		return "ok"
	case NotStructure:
		return "not a structure"
	case NoDirection:
		return "no site"
	case NeedsMetalSpot:
		return "must be on a metal spot"
	case NeedsGas:
		return "must be over a gas giant"
	case NeedsMovable:
		return "no engine can move this planet"
	case NeedsWater:
		return "must be on water"
	case NeedsLand:
		return "must be on land"
	case OnCliff:
		return "too steep to build on"
	case Overlap:
		return "overlaps a structure"
	}
	return "invalid"
}

// Result is the outcome of Check.
type Result struct {
	Dir     mathx.Vec3 // the snapped site: a metal extractor is centered on its spot
	OK      bool
	Reason  Reason
	Assist  protocol.EntityID // the unfinished structure this build joins; 0 if none
	Blocker Structure         // the structure overlapped, when Reason == Overlap
}

// Check reports whether owner may place def at dir (a unit direction from the
// body center; the zero vector is rejected) on the body described by t, given
// the structures already on that body in a fixed order (by ID: the first one
// eligible for assist wins):
//   - def must be a structure;
//   - a metal-spot structure must be on a metal spot, and is snapped to its center;
//   - the cell under the site must be water for the naval layer and land otherwise;
//   - a non-naval structure must not be on a cliff cell (too steep);
//   - a structure in orbit goes above anything, and only minds others up there;
//   - it must not overlap (great-circle distance < sum of radii) another
//     structure, except the owner's own unfinished structure of the same def
//     within AssistDist of the site: the build then helps finish that one, and
//     except the owner's own finished one that def upgrades, there too.
//
// The caller normalizes the site (pos.Norm()). Before PR #45 rounded every
// float product explicitly, Go fused Vec3.Dot into FMAs differently depending
// on the function it was inlined into, so a Norm moved in here rounded some
// sites differently from the sim's own and changed games. The float math here
// follows the same rule (float64(a*b)); TestNoFusableFloatMath checks it.
func Check(t Terrain, def Def, owner protocol.PlayerID, dir mathx.Vec3, structures iter.Seq[Structure]) Result {
	if !def.Structure {
		return Result{Dir: dir, Reason: NotStructure}
	}
	if dir == (mathx.Vec3{}) {
		return Result{Dir: dir, Reason: NoDirection}
	}
	cell := t.Loc.Nearest(dir)
	if def.NeedsMetalSpot {
		if _, found := slices.BinarySearch(t.MetalSpots, cell); !found {
			return Result{Dir: dir, Reason: NeedsMetalSpot}
		}
		dir = t.Cells[cell]
	}
	if def.NeedsGas && !t.Gas {
		return Result{Dir: dir, Reason: NeedsGas}
	}
	if def.Engine && !t.Moves {
		return Result{Dir: dir, Reason: NeedsMovable}
	}
	orbit := def.Layer == protocol.LayerOrbital
	if water := t.Water[cell]; !orbit && (water != (def.Layer == protocol.LayerNaval) || water && t.Lava) {
		if water && def.Layer != protocol.LayerNaval {
			return Result{Dir: dir, Reason: NeedsLand}
		}
		return Result{Dir: dir, Reason: NeedsWater}
	}
	if t.Cliff != nil && t.Cliff[cell] && !orbit && def.Layer != protocol.LayerNaval {
		return Result{Dir: dir, Reason: OnCliff}
	}
	dn := dir.Norm() // overlap is measured against the renormalized site, as the sim always has
	var assist protocol.EntityID
	for s := range structures {
		if s.Orbit != orbit {
			continue
		}
		d := float64(s.Dir.AngleTo(dn) * t.Radius)
		if d >= s.Radius+def.Radius {
			continue
		}
		if assist == 0 && s.Owner == owner && s.Def == def.ID && s.Built < 1 && d <= AssistDist {
			assist = s.ID
			continue
		}
		if def.Upgrades != "" && s.Owner == owner && s.Def == def.Upgrades && s.Built >= 1 && d <= AssistDist {
			continue
		}
		return Result{Dir: dir, Reason: Overlap, Blocker: s}
	}
	return Result{Dir: dir, OK: true, Assist: assist}
}
