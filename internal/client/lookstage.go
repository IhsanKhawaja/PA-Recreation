package client

import (
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Staged cameras for the look test, so classic, Low and High are pictured
// from exactly the same spot. They stand relative to the first vehicle
// factory, in its own frame (X right, Y up, Z out of the bay, in units).

// lookShot is a camera: where it stands and what it looks at.
type lookShot struct {
	at, to mathx.Vec3
	fovy   float64
	around protocol.DefID // what it stands relative to; "" = the vehicle factory
}

// The hero tank is parked at lookTankSpot, in the same frame (cmd/game puts
// it there).
var LookTankSpot = mathx.V3(9, 0, 33)

var lookShots = map[string]lookShot{
	"tank":     {at: mathx.V3(25.5, 6.4, 48), to: mathx.V3(8.2, 2.6, 31.5), fovy: 34},
	"factory":  {at: mathx.V3(27, 15, 47), to: mathx.V3(0, 5.5, 0), fovy: 40},
	"base":     {at: mathx.V3(-46, 24, 62), to: mathx.V3(3, 1, 8), fovy: 42},
	"war":      {at: mathx.V3(62, 34, 34), to: mathx.V3(2, 2, 96), fovy: 42},
	"war-low":  {at: mathx.V3(-62, 16, 128), to: mathx.V3(14, 3, 118), fovy: 40},
	"war-base": {at: mathx.V3(-70, 46, 78), to: mathx.V3(2, 4, -12), fovy: 45},
	"war-top":  {at: mathx.V3(20, 150, 40), to: mathx.V3(0, 0, 95), fovy: 45},
	"fleet":    {at: mathx.V3(46, 20, -4), to: mathx.V3(-2, 1, 22), fovy: 42, around: "destroyer"},
	"rts":      {at: mathx.V3(30, 120, 105), to: mathx.V3(4, 0, 12), fovy: 45},
}

// lookClip is the path the clip's camera takes: a shot name and when, in
// seconds, to be there.
var lookClip = []struct {
	t float64
	lookShot
}{
	{0, lookShot{mathx.V3(24, 4.6, 49.5), mathx.V3(8, 2.8, 32.2), 34, ""}},
	{4, lookShot{mathx.V3(28.5, 8, 42), mathx.V3(7.6, 2.8, 30), 36, ""}},
	{8, lookShot{mathx.V3(22, 14, 45), mathx.V3(1, 5, 4), 40, ""}},
	{12, lookShot{mathx.V3(-26, 17, 50), mathx.V3(1, 4, 5), 42, ""}},
	{17, lookShot{mathx.V3(-34, 95, 105), mathx.V3(3, 0, 12), 45, ""}},
	{20, lookShot{mathx.V3(-20, 125, 112), mathx.V3(4, 0, 14), 45, ""}},
}

// lookFilm is -look-shot film: the staged battle cut together, each view
// slowly moving in.
var lookFilm = []struct {
	until float64 // seconds
	shot  string
}{{5.5, "war"}, {9.5, "war-top"}, {14, "fleet"}, {19, "war-base"}}

func filmShot(t float64) (string, lookShot) {
	from := 0.0
	for i, c := range lookFilm {
		if t < c.until || i == len(lookFilm)-1 {
			s := lookShots[c.shot]
			s.at = s.at.Lerp(s.to, 0.028*(t-from))
			return c.shot, s
		}
		from = c.until
	}
	return "", lookShot{}
}

type lookStage struct {
	id   protocol.EntityID // the unit everything is placed around
	shot string            // film: the view it was picked for
}

// StageCam is the fixed camera of a -demo-stage scene (cmd/game): where on the
// home planet it stands and the point it looks at, planet-local.
var StageCam *[2]mathx.Vec3

// StageBody is the body that StageCam and StagePath are about.
var StageBody protocol.BodyID = 1

// StagePath is the moving camera of such a scene: at t seconds, where it stands and what it
// looks at, planet-local.
var StagePath func(t float64) (at, to mathx.Vec3, fovy float64)

// stageLook aims the camera for -look-shot and -demo-stage.
func (a *App) stageLook(alpha float64) {
	if StageAcross != nil {
		a.stageAcross(alpha) // acrossstage.go
		return
	}
	if StagePath != nil {
		o := a.bodyPos(StageBody, alpha)
		at, to, fovy := StagePath(float64(a.frameNo-1) / 60)
		a.lookCam = &rl.Camera3D{Position: vec(o.Add(at)), Target: vec(o.Add(to)), Up: vec(to.Norm()), Fovy: float32(fovy), Projection: rl.CameraPerspective}
		return
	}
	if StageCam != nil {
		o := a.bodyPos(StageBody, alpha)
		a.lookCam = &rl.Camera3D{Position: vec(o.Add(StageCam[0])), Target: vec(o.Add(StageCam[1])), Up: vec(StageCam[1].Norm()), Fovy: 42, Projection: rl.CameraPerspective}
		return
	}
	if a.cfg.LookShot == "" {
		return
	}
	if a.cfg.LookShot == "tour" { // every biome, three seconds each
		t := float64(a.frameNo-1) / 60
		i := min(int(t/tourStop), len(lookTour)-1)
		if a.tourStop != i+1 {
			a.tourStop, a.biomeAt = i+1, nil
		}
		t -= tourStop * float64(i)
		a.biomeShot(lookTour[i], 95, alpha, func(float64) (float64, float64, float64) { return -78 + 5*t, 38, 8 + 5*t })
		return
	}
	if name, yes := strings.CutPrefix(a.cfg.LookShot, "biome:"); yes {
		a.biomeShot(name, 95, alpha, func(t float64) (float64, float64, float64) { return -78 + 3.5*t, 40, 8 + 3.5*t })
		return
	}
	if name, yes := strings.CutPrefix(a.cfg.LookShot, "site:"); yes { // cmd/game has a factory built there
		a.biomeShot(name, SiteReach, alpha, func(t float64) (float64, float64, float64) { return -52 + 1.2*t, 42 - 0.5*t, 0 })
		return
	}
	shot, ok := lookShots[a.cfg.LookShot]
	film := ""
	if a.cfg.LookShot == "film" {
		film, shot = filmShot(float64(a.frameNo-1) / 60)
		ok = true
		if a.lookStage != nil && a.lookStage.shot != film {
			a.lookStage = nil
		}
	}
	around := protocol.DefID("vehicle_factory")
	if shot.around != "" {
		around = shot.around
	}
	var v *unitView
	for i := range a.units {
		if u := &a.units[i]; u.state.Def == around && (a.lookStage == nil || u.state.ID == a.lookStage.id) {
			v = u
			break
		}
	}
	if v == nil {
		return
	}
	if a.lookStage == nil {
		a.lookStage = &lookStage{id: v.state.ID, shot: film}
	}
	if at, yes := strings.CutPrefix(a.cfg.LookShot, "clip"); yes { // "clip", or "clip@8" to hold the view at 8 s
		t := float64(a.frameNo-1) / 60
		if s, err := strconv.ParseFloat(strings.TrimPrefix(at, "@"), 64); err == nil {
			t = s
		}
		shot, ok = clipShot(t), true
	}
	if !ok {
		return
	}
	x, y, z := v.xform.X.Norm(), v.xform.Y.Norm(), v.xform.Z.Norm()
	place := func(p mathx.Vec3) mathx.Vec3 { return v.ground.Add(x.Scale(p.X)).Add(y.Scale(p.Y)).Add(z.Scale(p.Z)) }
	a.lookCam = &rl.Camera3D{Position: vec(place(shot.at)), Target: vec(place(shot.to)), Up: vec(y), Fovy: float32(shot.fovy), Projection: rl.CameraPerspective}
}

// lookTour is -look-shot tour: the biomes it visits, for tourStop seconds each.
var lookTour = []string{"forest", "desert", "ice", "jungle", "volcanic", "savanna"}

const tourStop = 2.0

// SiteReach is how much of the biome the building site of -look-shot site:...
// is looked for in the middle of.
const SiteReach = 50.0

// LookSpot is where cmd/game put the building site, and the way to look.
var LookSpot *[2]mathx.Vec3

// biomeShot looks over the largest stretch of the named biome ("jungle",
// "desert", ...; see lookgen.Biome). path says at time t where the camera is
// (along the view and up) and how far along it looks.
func (a *App) biomeShot(name string, reach, alpha float64, path func(t float64) (z, y, to float64)) {
	b := a.look
	if b == nil || b.bodies[a.focus] == nil {
		return
	}
	pm := a.planets[0]
	if a.biomeAt == nil {
		at, toward := mathx.Vec3{}, mathx.Vec3{}
		if LookSpot != nil {
			at, toward = LookSpot[0], LookSpot[1]
		} else {
			at, toward = b.bodies[pm.body].surf.Stretch(name, reach)
		}
		a.biomeAt = &[2]mathx.Vec3{at, toward}
		_, up, fwd := unitFrame(at, toward)
		sun := up.Scale(0.75).Add(fwd.Cross(up).Scale(0.55)).Sub(fwd.Scale(0.15)).Norm()
		LookSunDir = &sun
	}
	center := a.bodyPos(pm.body, alpha)
	_, up, fwd := unitFrame(a.biomeAt[0], a.biomeAt[1])
	g, _ := a.ground(pm.body, up)
	t := float64(a.frameNo) / 60
	at := func(z, y float64) mathx.Vec3 { return center.Add(up.Scale(g + y)).Add(fwd.Scale(z)) }
	z, y, to := path(t)
	eye := at(z, 0)
	h, _ := a.ground(pm.body, eye.Sub(center).Norm())
	a.lookCam = &rl.Camera3D{Position: vec(eye.Sub(center).Norm().Scale(math.Max(h, g-6) + y).Add(center)), Target: vec(at(to, 2)), Up: vec(up), Fovy: 45, Projection: rl.CameraPerspective}
}

// clipShot is the clip camera at time t: a smooth curve through lookClip.
func clipShot(t float64) lookShot {
	k := lookClip
	i := 0
	for i+2 < len(k) && t > k[i+1].t {
		i++
	}
	p := func(j int) lookShot { return k[max(0, min(len(k)-1, j))].lookShot }
	u := mathx.Clamp((t-k[i].t)/(k[i+1].t-k[i].t), 0, 1)
	cr := func(a, b, c, d float64) float64 { // Catmull-Rom
		return 0.5 * (2*b + (c-a)*u + (2*a-5*b+4*c-d)*u*u + (3*b-a-3*c+d)*u*u*u)
	}
	v3 := func(f func(lookShot) mathx.Vec3) mathx.Vec3 {
		a, b, c, d := f(p(i-1)), f(p(i)), f(p(i+1)), f(p(i+2))
		return mathx.V3(cr(a.X, b.X, c.X, d.X), cr(a.Y, b.Y, c.Y, d.Y), cr(a.Z, b.Z, c.Z, d.Z))
	}
	return lookShot{at: v3(func(s lookShot) mathx.Vec3 { return s.at }), to: v3(func(s lookShot) mathx.Vec3 { return s.to }),
		fovy: p(i).fovy + (p(i+1).fovy-p(i).fovy)*u}
}

// recordFrame saves the frame just drawn when recording, and reports whether
// the recording is finished.
func (a *App) recordFrame() bool {
	if a.cfg.RecordDir == "" {
		return false
	}
	if a.film != nil {
		a.film.save()
		return false
	}
	name := fmt.Sprintf("f%05d.png", a.frameNo)
	if a.net != nil && a.net.began {
		name = fmt.Sprintf("m%06d.png", a.net.frames) // the same frame has the same name on every computer
	}
	img := rl.LoadImageFromScreen()
	rl.ExportImage(*img, filepath.Join(a.cfg.RecordDir, name))
	rl.UnloadImage(img)
	return a.frameNo >= a.cfg.ScreenshotFrames
}

// offFilm counts the frames of a match with other people that is being
// recorded, and reports whether this one is left out.
func (a *App) offFilm() bool {
	if a.cfg.RecordDir == "" || a.net == nil || !a.net.began {
		return false
	}
	a.net.frames++
	if a.cfg.RecordTicks == nil {
		return false
	}
	if a.curr.GameOver { // the end always, and nothing after it
		if a.net.over++; a.net.over > 60*6 {
			a.quit = true
		}
		return false
	}
	for _, r := range a.cfg.RecordTicks {
		if t := a.curr.Tick; t >= r[0] && t < r[1] {
			return false
		}
	}
	return true
}

// drawCursor is the mouse for recordings, which otherwise don't show it.
func (a *App) drawCursor() {
	a.film.drawPointer()
	if a.cfg.RecordDir == "" || a.cfg.RecordTicks == nil || a.lookCam != nil {
		return
	}
	m := rl.GetMousePosition()
	at := func(x, y float32) rl.Vector2 { return rl.Vector2{X: m.X + x, Y: m.Y + y} }
	fillTriangle(at(-2, -4), at(-2, 23), at(18, 15), rl.Black)
	fillTriangle(at(0, 0), at(0, 18), at(13, 13), rl.White)
}

// LookFrame is the frame staged look scenes are laid out in: up, and the way
// the factory faces when its forward vector is zero.
func LookFrame(up, forward mathx.Vec3) (right, upN, fwd mathx.Vec3) { return unitFrame(up, forward) }
