package client

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Marks on metal, from so far away that the deposits themselves are too small to find: as in Titans
// always, only while somebody who builds is selected, or never. What is being placed on metal shows
// them from everywhere.
//
// A deposit that is the player's or an ally's has none. An enemy's that the player has seen, or
// remembers, keeps a small one, so that it isn't forgotten and left alone; it lies beside what
// stands there, which would cover it. One that the player knows nothing of has the full mark,
// whatever stands there in the fog.

const (
	metalMarkPx   = 19.0 // the least a mark is across, in pixels of a window 1200 high
	metalMarkMost = 5.0  // and how many times its own size it gets for that, or clusters run into one
	metalMarkHeld = 0.55 // an enemy's, as a part of that
)

// spotHold is who has a metal deposit, as far as the player knows.
type spotHold uint8

const (
	spotFree   spotHold = iota
	spotTheirs          // an enemy's, in sight or remembered
	spotOurs            // the player's or an ally's
)

// noteHolds learns from s who has the body's metal deposits.
func (pm *planetMesh) noteHolds(s *protocol.Snapshot, catalog map[protocol.DefID]protocol.DefInfo) {
	spots := pm.terrain.MetalSpots
	pm.holds = slices.Grow(pm.holds[:0], len(spots))[:len(spots)]
	clear(pm.holds)
	pm.mine = 0
	mark := func(body protocol.BodyID, def protocol.DefID, owner protocol.PlayerID, pos mathx.Vec3) {
		if body != pm.body || !catalog[def].NeedsMetalSpot {
			return
		}
		hold := spotOurs
		if hostile(owner, localPlayer) && !onlooker {
			hold = spotTheirs
			pm.mine = max(pm.mine, catalog[def].Radius)
		}
		near := math.Cos(catalog[def].Radius / pm.terrain.Radius)
		for i, c := range spots {
			if pm.terrain.Cells[c].Dot(pos.Norm()) > near {
				pm.holds[i] = max(pm.holds[i], hold)
			}
		}
	}
	for i := range s.Units {
		mark(s.Units[i].Body, s.Units[i].Def, s.Units[i].Owner, s.Units[i].Pos)
	}
	for i := range s.Ghosts {
		mark(s.Ghosts[i].Body, s.Ghosts[i].Def, s.Ghosts[i].Owner, s.Ghosts[i].Pos)
	}
}

// markSize is how many times its own size deposit i's mark is in this frame, 0 for none.
func (pm *planetMesh) markSize(i int) float64 {
	size := max(pm.grow, 1)
	if i < len(pm.holds) {
		switch pm.holds[i] {
		case spotOurs:
			return 0
		case spotTheirs:
			return size * metalMarkHeld
		}
	}
	return size
}

// metalMarked reports whether free metal has its marks at any distance (near), and far away.
func (a *App) metalMarked() (near, far bool) {
	near = a.catalog[a.input.placing].NeedsMetalSpot || a.curr.Landing.On && a.curr.Landing.Stage != protocol.LandingDrop
	switch a.settings.Gameplay.MetalMarks {
	case showNever:
		return near, near
	case showSelected:
		return near, near || len(a.input.roles.builders) > 0
	}
	return near, true
}

// growMetal sets how large pm's marks are in this frame, for a camera at eye with right to its right,
// and the body at center.
func (a *App) growMetal(pm *planetMesh, eye, right, center mathx.Vec3) {
	dist := max(eye.Dist(center)-pm.terrain.Radius, 1)
	px := dist * math.Tan(float64(a.camera3D().Fovy)*math.Pi/360) * 2 / float64(max(rl.GetScreenHeight(), 1)) // world units
	k := a.iconScale()
	pm.grow, pm.right, pm.icon = metalGrow(px, k), right, 0
	if a.iconsOn() {
		pm.icon = iconSide(&protocol.DefInfo{Radius: pm.mine, Kind: protocol.DefStructure}) / 2 * k * px
	}
}

// markAside is how far deposit i's mark, size times its own size, lies from the deposit at d: an enemy's
// is at the right of what stands there, and of its icon.
func (pm *planetMesh) markAside(i int, d mathx.Vec3, size float64) mathx.Vec3 {
	if i >= len(pm.holds) || pm.holds[i] == spotFree {
		return mathx.Vec3{}
	}
	along := pm.right.ProjectOnPlane(d)
	l := along.Len() // less toward the sides of the planet, where the ground turns away
	if l < 1e-6 {
		return mathx.Vec3{}
	}
	return along.Scale((max(pm.mine, pm.icon) + metalPadRadius*size*1.25) / (l * max(l, 0.4)))
}

// metalGrow is how many times its own size a mark is where a pixel is px world units. k is the icons' scale.
func metalGrow(px, k float64) float64 {
	return mathx.Clamp(metalMarkPx*k*px/(2*metalPadRadius), 1, metalMarkMost)
}
