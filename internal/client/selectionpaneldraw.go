package client

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Selection panel icons and drawing (U4). Each def's V5 model is rendered
// once, at startup, into a small render texture through the same instanced
// renderer as the game, in the local player's team color. Drawing the panel
// is then one textured quad per box.

// iconPx is the icon render texture's side. Boxes are smaller (selBox), so
// the icon is drawn scaled down with trilinear filtering, which smooths the
// edges the render texture has no MSAA for.
const iconPx = 128

// iconScale is the radius models are rendered at: big enough that the
// camera (iconDist away) is well past the near clip plane.
const iconScale = 10.0

// iconView points from an icon's model toward its camera: in front, a
// little right and above, roughly from the sun's side so the front is lit.
var iconView = mathx.V3(0.35, 0.55, 0.9).Norm()

// iconFrame is the transform icons render their model with: at the origin,
// facing as in the model lineup (front and one side show).
func iconFrame() affine {
	return modelFrame(mathx.Vec3{}, mathx.V3(0, 1, 0), lineupFacing, iconScale, 1)
}

// iconCam is an orthographic camera framing m's bounding box (placed by
// frame) along iconView, with a margin. Pure.
type iconCam struct {
	pos, target, up mathx.Vec3
	fovy            float64 // view height in world units (orthographic)
}

func iconCamera(m *model, frame affine) iconCam {
	fwd := iconView.Scale(-1) // camera looks along fwd
	right := fwd.Cross(mathx.V3(0, 1, 0)).Norm()
	up := right.Cross(fwd)
	lo, hi := mathx.V3(math.Inf(1), math.Inf(1), 0), mathx.V3(math.Inf(-1), math.Inf(-1), 0)
	var center mathx.Vec3
	for i := range 8 {
		c := mathx.V3(pick(i&1 != 0, m.hi.X, m.lo.X), pick(i&2 != 0, m.hi.Y, m.lo.Y), pick(i&4 != 0, m.hi.Z, m.lo.Z))
		w := frame.apply(c)
		center = center.Add(w.Scale(1.0 / 8))
		x, y := w.Dot(right), w.Dot(up)
		lo = mathx.V3(math.Min(lo.X, x), math.Min(lo.Y, y), 0)
		hi = mathx.V3(math.Max(hi.X, x), math.Max(hi.Y, y), 0)
	}
	// Center the view on the box's screen-space middle, at the box center's depth.
	depth := center.Dot(fwd)
	target := right.Scale((lo.X + hi.X) / 2).Add(up.Scale((lo.Y + hi.Y) / 2)).Add(fwd.Scale(depth))
	span := math.Max(hi.X-lo.X, hi.Y-lo.Y)
	return iconCam{pos: target.Sub(fwd.Scale(10 * iconScale)), target: target, up: up, fovy: span * 1.12}
}

func pick(b bool, x, y float64) float64 {
	if b {
		return x
	}
	return y
}

// iconSet holds one icon per catalog def, indexed like App.defOrder.
type iconSet struct {
	index map[protocol.DefID]int
	tex   []rl.RenderTexture2D
}

// newIconSet renders every def's icon.
func newIconSet(r *unitRenderer, defs []protocol.DefInfo) *iconSet {
	s := &iconSet{index: make(map[protocol.DefID]int, len(defs)), tex: make([]rl.RenderTexture2D, len(defs))}
	frame := iconFrame()
	for i, d := range defs {
		s.index[d.ID] = i
		m := modelOf(d.ID, d.Chassis)
		c := iconCamera(m, frame)
		rt := rl.LoadRenderTexture(iconPx, iconPx)
		rl.BeginTextureMode(rt)
		rl.ClearBackground(rl.Blank)
		rl.BeginMode3D(rl.Camera3D{Position: vec(c.pos), Target: vec(c.target), Up: vec(c.up),
			Fovy: float32(c.fovy), Projection: rl.CameraOrthographic})
		r.begin()
		r.add(m, frame, localPlayer, false, nil)
		r.flush()
		rl.EndMode3D()
		rl.EndTextureMode()
		rl.GenTextureMipmaps(&rt.Texture)
		rl.SetTextureFilter(rt.Texture, rl.FilterTrilinear)
		s.tex[i] = rt
	}
	return s
}

// icon is def's icon, if it has one (client-only fake defs don't).
func (s *iconSet) icon(def protocol.DefID) (rl.Texture2D, bool) {
	if s == nil {
		return rl.Texture2D{}, false
	}
	i, ok := s.index[def]
	if !ok {
		return rl.Texture2D{}, false
	}
	return s.tex[i].Texture, true
}

func (s *iconSet) unload() {
	for _, rt := range s.tex {
		rl.UnloadRenderTexture(rt)
	}
}

// drawSelectionPanel draws one box per selected unit type: background, icon
// (one textured quad), count in the bottom-right corner, and for the box
// under the cursor its name and the click bindings above the panel.
func (a *App) drawSelectionPanel() {
	in := &a.input
	mouse := mousePt()
	hover := hitRow(in.selRows, mouse)
	for i, g := range in.selGroups {
		if i >= len(in.selRows) {
			break
		}
		r := in.selRows[i]
		x, y, w, h := int32(r.Min.X), int32(r.Min.Y), int32(r.Max.X-r.Min.X), int32(r.Max.Y-r.Min.Y)
		bg := panelBG
		if i == hover {
			bg = panelHover
		}
		rl.DrawRectangle(x, y, w, h, bg)
		rl.DrawRectangleLines(x, y, w, h, rl.NewColor(90, 100, 130, 255))
		if tex, ok := a.icons.icon(g.def.ID); ok {
			const pad = 3
			src := rl.NewRectangle(0, 0, float32(tex.Width), -float32(tex.Height)) // render textures are upside down
			dst := rl.NewRectangle(float32(r.Min.X)+pad, float32(r.Min.Y)+pad, float32(w)-2*pad, float32(h)-2*pad)
			rl.DrawTexturePro(tex, src, dst, rl.Vector2{}, 0, rl.White)
		} else {
			rl.DrawText(fitText(g.def.Name, 12, w-6), x+3, y+4, 12, rl.RayWhite)
		}
		count := fmt.Sprint(len(g.ids))
		cw := rl.MeasureText(count, 18)
		rl.DrawRectangle(x+w-cw-7, y+h-19, cw+6, 18, rl.NewColor(10, 14, 24, 170)) // keeps the count readable over the icon
		rl.DrawText(count, x+w-cw-3, y+h-18, 18, rl.Black)
		rl.DrawText(count, x+w-cw-4, y+h-19, 18, rl.RayWhite)
	}
	if hover >= 0 && hover < len(in.selGroups) {
		g := in.selGroups[hover]
		msg := fmt.Sprintf("%s x%d   click: select only   shift+click / right-click: deselect", g.def.Name, len(g.ids))
		top := in.selRows[0].Min.Y
		mw := rl.MeasureText(msg, 16)
		x := mathx.Clamp(float64(rl.GetScreenWidth()-int(mw))/2, 4, float64(rl.GetScreenWidth()))
		rl.DrawRectangle(int32(x)-6, int32(top)-26, mw+12, 22, tooltipBG)
		rl.DrawText(msg, int32(x), int32(top)-23, 16, rl.RayWhite)
	}
}
