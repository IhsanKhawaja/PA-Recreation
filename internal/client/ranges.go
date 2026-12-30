package client

import (
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Circles on the ground around what selected turrets reach, and around a turret
// that is being placed. With one in hand its neighbors' circles show too, fainter,
// so that a gap between them is seen before it is built.

const (
	maxReaches  = 24 // circles at once
	reachPoints = 96
)

var (
	reachColor = rl.NewColor(255, 150, 90, 230)
	reachFaint = rl.NewColor(255, 150, 90, 110)
)

// reachOf is how far a building shoots, or shoots missiles down, 0 if it doesn't. A
// missile silo reaches the whole planet and a unit cannon every body, so they have none.
func reachOf(d *protocol.DefInfo) float64 {
	if d.Kind != protocol.DefStructure || d.SpecialRange > 0 || d.Holds > 0 {
		return 0
	}
	return max(d.WeaponRange, d.SecondRange, d.Intercept)
}

// reachRing is one circle.
type reachRing struct {
	body  protocol.BodyID
	at    mathx.Vec3 // planet-local
	r     float64
	faint bool
}

// reachRings are the circles to draw: picked says which units are selected, placing is the
// building in hand and sites where it would stand on body.
func reachRings(out []reachRing, units []unitView, picked []bool, placing *protocol.DefInfo, sites []mathx.Vec3, body protocol.BodyID) []reachRing {
	if r := reachOf(placing); r > 0 && len(sites) > 0 {
		for _, s := range sites[:min(len(sites), maxReaches/2)] {
			out = append(out, reachRing{body, s, r, false})
		}
		n := len(out)
		for i := range units {
			v := &units[i]
			if v.state.Owner != localPlayer || v.state.Body != body {
				continue
			}
			// Neighbors: their circle and the new one touch.
			if q := reachOf(&v.info); q > 0 && v.state.Pos.Dist(sites[0]) < q+r {
				out = append(out, reachRing{body, v.state.Pos, q, true})
			}
		}
		slices.SortStableFunc(out[n:], func(x, y reachRing) int {
			dx, dy := x.at.Dist(sites[0]), y.at.Dist(sites[0])
			switch {
			case dx < dy:
				return -1
			case dx > dy:
				return 1
			}
			return 0
		})
		return out[:min(len(out), maxReaches)]
	}
	for i := range units {
		v := &units[i]
		if i >= len(picked) || !picked[i] || v.state.Body == 0 || len(out) >= maxReaches {
			continue
		}
		if r := reachOf(&v.info); r > 0 {
			out = append(out, reachRing{v.state.Body, v.state.Pos, r, false})
		}
	}
	return out
}

var (
	reachDecals decalBatch
	reachList   []reachRing
	reachSites  []mathx.Vec3
)

// drawReaches draws them (3D pass).
func (a *App) drawReaches(alpha float64) {
	in := &a.input
	reachSites = reachSites[:0]
	if in.placing != "" && in.placeShown && !in.onButton(mousePt()) {
		for _, s := range in.sites {
			if s.OK {
				reachSites = append(reachSites, s.Pos)
			}
		}
		if len(reachSites) == 0 {
			reachSites = append(reachSites, in.place.Pos)
		}
	}
	info := a.catalog[in.placing]
	reachList = reachRings(reachList[:0], a.units, a.decals.picked, &info, reachSites, in.placeBody)
	if len(reachList) == 0 {
		return
	}
	b := &reachDecals
	b.reset()
	cam := a.camView().Pos
	for _, c := range reachList {
		origin, col, wide := a.bodyPos(c.body, alpha), reachColor, 1.0
		if c.faint {
			col, wide = reachFaint, 0.7
		}
		b.ring(a.surfaceOf(c.body), origin, c.at, c.r, wide*decalWidth(cam.Dist(origin.Add(c.at)), orderMarkerPx, orderMarkerMinW), reachPoints, col)
	}
	b.draw(cam)
}
