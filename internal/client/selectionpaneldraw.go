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
	holo := rl.LoadShaderFromMemory("", holoFS)
	defer rl.UnloadShader(holo)
	for i, d := range defs {
		s.index[d.ID] = i
		m := modelOf(d.ID, d.Chassis)
		c := iconCamera(m, frame)
		rt := rl.LoadRenderTexture(iconPx, iconPx)
		rl.BeginTextureMode(rt)
		rl.ClearBackground(rl.Blank)
		rl.BeginMode3D(rl.Camera3D{Position: vec(c.pos), Target: vec(c.target), Up: vec(c.up),
			Fovy: float32(c.fovy), Projection: rl.CameraOrthographic})
		if lookLive == nil || !lookLive.drawIcon(d, frame, c) {
			r.begin()
			r.add(m, frame, localPlayer, false, nil)
			r.flush()
		}
		rl.EndMode3D()
		rl.EndTextureMode()
		rt = holoIcon(rt, holo) // I1: blue hologram look, applied once here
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
		if !a.drawTileIcon(g.def.ID, r, 0) { // I1: 2D icon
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
		extra := fmt.Sprintf("x%d selected. Click: select only. Shift/right-click: deselect.", len(g.ids))
		a.drawTooltip(tooltipFor(a.tipInfo(g.def), 0), extra, in.selRows[hover])
	}
}

// holoFS turns a rendered icon into a blue hologram: luminance mapped to a
// blue ramp, faint scanlines, a bright rim where the alpha edge is, and some
// transparency. It runs once per icon, when the icon is cached.
const holoFS = `#version 330
in vec2 fragTexCoord;
uniform sampler2D texture0;
out vec4 finalColor;
void main() {
    vec4 c = texture(texture0, fragTexCoord);
    float px = 1.0 / 128.0;
    float n = texture(texture0, fragTexCoord + vec2(px, 0)).a + texture(texture0, fragTexCoord - vec2(px, 0)).a
            + texture(texture0, fragTexCoord + vec2(0, px)).a + texture(texture0, fragTexCoord - vec2(0, px)).a;
    float rim = (clamp(c.a - n * 0.25, 0.0, 1.0) * 2.0 + clamp(n * 0.25 - c.a, 0.0, 1.0) * 1.5) * 0.7;
    float lum = dot(c.rgb, vec3(0.3, 0.59, 0.11));
    vec3 holo = mix(vec3(0.15, 0.5, 1.0), vec3(0.75, 0.97, 1.0), lum) * 1.25;
    vec3 col = mix(c.rgb, holo, 0.7);
    col *= 0.86 + 0.14 * sin(fragTexCoord.y * 128.0 * 1.2566);
    col += rim * vec3(0.3, 0.7, 1.0);
    float a = clamp(c.a * 0.88 + rim * 0.3, 0.0, 1.0);
    finalColor = vec4(col * a, a);
}
`

// bakeSrcRect is the source rectangle for copying a render texture of w x h
// into another one: negative height, because render textures are stored
// upside down. Every consumer draws icons with one flip (negative height) to
// undo the first bake; the hologram pass must flip once too, or the icons
// come out upside down.
func bakeSrcRect(w, h int) rl.Rectangle {
	return rl.NewRectangle(0, 0, float32(w), -float32(h))
}

// holoIcon redraws rt through the hologram shader and returns the result
// (rt is unloaded). Premultiplied output, so it is drawn with plain tinting.
func holoIcon(rt rl.RenderTexture2D, sh rl.Shader) rl.RenderTexture2D {
	out := rl.LoadRenderTexture(iconPx, iconPx)
	rl.BeginTextureMode(out)
	rl.ClearBackground(rl.Blank)
	rl.BeginShaderMode(sh)
	rl.DrawTextureRec(rt.Texture, bakeSrcRect(iconPx, iconPx), rl.Vector2{}, rl.White)
	rl.EndShaderMode()
	rl.EndTextureMode()
	rl.UnloadRenderTexture(rt)
	return out
}
