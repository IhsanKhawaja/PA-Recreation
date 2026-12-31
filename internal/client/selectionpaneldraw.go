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

// iconPx is the icon render texture's side. Boxes are smaller, so
// the icon is drawn scaled down with trilinear filtering, which smooths the
// edges the render texture has no MSAA for.
const iconPx = 192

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

// holoFS makes a hologram of a unit's picture: ice-blue light, strongest along its
// rim and its edges.
const holoFS = `#version 330
in vec2 fragTexCoord;
uniform sampler2D texture0;
out vec4 finalColor;
vec4 at(vec2 o) { return texture(texture0, fragTexCoord + o / vec2(textureSize(texture0, 0))); }
float lum(vec4 c) { return dot(c.rgb, vec3(0.3, 0.59, 0.11)) * c.a; }
void main() {
    vec4 c = at(vec2(0.0));
    vec2 x = vec2(1.5, 0.0), y = vec2(0.0, 1.5);
    float edge = min(1.0, (abs(lum(at(x)) - lum(at(-x))) + abs(lum(at(y)) - lum(at(-y)))) * 1.7);
    float rim = max(0.0, c.a - (at(2.0 * x).a + at(-2.0 * x).a + at(2.0 * y).a + at(-2.0 * y).a) * 0.25) * 1.8;
    float v = min(1.0, 0.16 + pow(lum(c), 0.75) * 0.80 + edge * 0.55 + rim);
    finalColor = vec4(mix(vec3(0.60, 0.86, 0.95), vec3(0.97, 1.0, 1.0), v), c.a * (0.25 + 0.75 * v));
}
`

// newIconSet renders every def's icon.
func newIconSet(r *unitRenderer, defs []protocol.DefInfo) *iconSet {
	s := &iconSet{index: make(map[protocol.DefID]int, len(defs)), tex: make([]rl.RenderTexture2D, len(defs))}
	frame := iconFrame()
	holo := rl.LoadShaderFromMemory("", holoFS)
	model := rl.LoadRenderTexture(iconPx, iconPx)
	defer rl.UnloadShader(holo)
	defer rl.UnloadRenderTexture(model)
	for i, d := range defs {
		s.index[d.ID] = i
		m := modelOf(d.ID, d.Chassis)
		c := iconCamera(m, frame)
		rl.BeginTextureMode(model)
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
		rt := rl.LoadRenderTexture(iconPx, iconPx)
		rl.BeginTextureMode(rt)
		rl.ClearBackground(rl.Blank)
		rl.BeginShaderMode(holo)
		rl.DisableColorBlend()
		drawPicture(model.Texture, rl.NewRectangle(0, 0, iconPx, -iconPx), rl.NewRectangle(0, 0, iconPx, iconPx), rl.White)
		rl.EndShaderMode()
		rl.EnableColorBlend()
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

// drawSelectionPanel draws the middle panel: one box per selected unit type with
// its picture, how many there are and their health, and the help line below. The
// box under the cursor shows its name and the click bindings.
func (a *App) drawSelectionPanel() {
	in := &a.input
	if len(in.selRows) == 0 {
		return
	}
	sw, sh := float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight())
	tray := in.pods[0]
	visorShade(screenRect{Min: screenPt{tray.Min.X, tray.Min.Y + px(8)}, Max: screenPt{tray.Max.X, tray.Max.Y + px(50)}})
	mouse := mousePt()
	hover := hitRow(in.selRows, mouse)
	lit := -1 // whose panel is open, once there is a choice
	if len(in.selGroups) > 1 {
		lit = in.shownKind()
	}
	in.selHealth = groupHealth(in.selGroups, a.curr.Units, in.selHealth)
	for i, g := range in.selGroups {
		if i >= len(in.selRows) {
			break
		}
		r := in.selRows[i]
		w, h := r.Max.X-r.Min.X, r.Max.Y-r.Min.Y
		if i == hover {
			touch(r)
		}
		visorPick(r, i == hover, i == lit)
		size := math.Min(h-px(10), w)
		left := r.Min.X + px(6)
		if w < size+px(60) { // the count is over the picture
			left = r.Min.X + (w-size)/2
		}
		if !a.drawTileIcon(g.def.ID, boxAt(left, r.Min.Y+px(2), size, size)) {
			stamp(faceBody, fitFace(faceBody, g.def.Name, visorSize(17), int32(w)-6), r.Min.X+w/2, r.Min.Y+h/2, 17, visorText, alignMid)
		}
		v := 30.0
		if h < px(selBoxH) {
			v = 26
		}
		shadowText(faceBold, fmt.Sprint(len(g.ids)), int32(r.Max.X-px(9))-faceWidth(faceBold, fmt.Sprint(len(g.ids)), visorSize(v)), int32(r.Min.Y+px(6)), visorSize(v), rl.White)
		drawHealthLine(boxAt(r.Min.X+px(9), r.Max.Y-px(12), w-px(18), px(6)), in.selHealth[i])
	}
	stamp(faceBody, in.help, sw/2, sh-px(14), 20, visorDim, alignMid)
	if hover >= 0 && hover < len(in.selGroups) {
		g := in.selGroups[hover]
		does := "select only"
		if len(in.selGroups) == 1 {
			does = "go there"
		}
		extra := fmt.Sprintf("x%d selected. Click: %s. Shift/right-click: deselect.", len(g.ids), does)
		a.drawTooltip(tooltipFor(a.tipInfo(g.def), 0), extra, in.selRows[hover])
	}
}

// drawHealthLine draws f (0..1) as a line of light at the foot of r.
func drawHealthLine(r screenRect, f float64) {
	c, h := healthColor(f), math.Max(px(3), 2)
	y, w := r.Max.Y-h, r.Max.X-r.Min.X
	fillRect(rl.NewRectangle(float32(r.Min.X), float32(y), float32(w), float32(h)), rl.Fade(visorIce, 0.25))
	visorBar(boxAt(r.Min.X, y, w*mathx.Clamp(f, 0, 1), h), rl.NewColor(c.R, c.G, c.B, 255))
}
