package client

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Placeholder unit rendering from the Phase 1 kickoff (#1): every unit is an
// immediate-mode sphere in its team color. Lane C (#8) replaces drawUnits with
// instanced chassis meshes; interpolateUnits and the catalog lookup stay useful.

// unitView is one unit as drawn this frame.
type unitView struct {
	state  protocol.UnitState
	info   protocol.DefInfo
	center mathx.Vec3 // world-space center of the drawn shape
	radius float64
}

// teamColors is indexed by owner (0 = unowned).
var teamColors = []rl.Color{
	rl.NewColor(180, 180, 180, 255), // 0: neutral
	rl.NewColor(60, 140, 255, 255),  // 1: blue
	rl.NewColor(235, 70, 60, 255),   // 2: red
	rl.NewColor(80, 210, 110, 255),  // 3: green
	rl.NewColor(240, 200, 60, 255),  // 4: yellow
}

func teamColor(owner protocol.PlayerID) rl.Color {
	return teamColors[int(owner)%len(teamColors)]
}

// interpolateUnits builds this frame's unit views, lerping each unit between
// the previous and current snapshot. Both Units slices are sorted by ID, so a
// merge-join pairs them in O(n). Units new this tick are drawn where they are.
func (a *App) interpolateUnits(alpha float64, out []unitView) []unitView {
	prev := a.prev.Units
	j := 0
	for _, u := range a.curr.Units {
		for j < len(prev) && prev[j].ID < u.ID {
			j++
		}
		local := u.Pos
		if j < len(prev) && prev[j].ID == u.ID && prev[j].Body == u.Body {
			local = prev[j].Pos.Lerp(u.Pos, alpha)
		}
		info := a.catalog[u.Def]
		r := info.Radius
		if r <= 0 {
			r = 5
		}
		up := local.Norm()
		out = append(out, unitView{
			state:  u,
			info:   info,
			center: a.bodyPos(u.Body, alpha).Add(local).Add(up.Scale(r)), // rest on the surface
			radius: r,
		})
	}
	return out
}

func (a *App) drawUnits() {
	for i := range a.units {
		v := &a.units[i]
		col := teamColor(v.state.Owner)
		if v.state.Built < 1 {
			col.A = 110
		}
		rl.DrawSphere(vec(v.center), float32(v.radius), col)
		if i == a.hoverUnit {
			rl.DrawSphereWires(vec(v.center), float32(v.radius*1.25), 8, 12, rl.White)
		}
	}
}

// pickUnit returns the index in a.units of the nearest unit hit by the ray,
// and the distance along the (normalized) ray; -1 if none.
func (a *App) pickUnit(origin, dir mathx.Vec3) (int, float64) {
	best, bestT := -1, 0.0
	for i := range a.units {
		v := &a.units[i]
		if t, ok := geo.RaySphere(origin, dir, v.center, v.radius); ok && (best < 0 || t < bestT) {
			best, bestT = i, t
		}
	}
	return best, bestT
}

func (v *unitView) describe() string {
	name := v.info.Name
	if name == "" {
		name = string(v.state.Def)
	}
	return fmt.Sprintf("unit %d  %s  player %d  hp %.0f/%.0f", v.state.ID, name, v.state.Owner, v.state.Health, v.state.MaxHealth)
}
