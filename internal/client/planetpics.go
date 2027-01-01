package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Pictures of designed planets for the system creator: on its map (systemchart.go), in its
// gallery (planetgallery.go) and in the list of systems. Each is the small map's ball
// (minimapdraw.go) in the colors of its ground, made from a coarser version of it on
// another core, and turns in the light of its sun.

const (
	picsMost = 96 // kept at once
	picsJobs = 2  // made at once
)

// picKey is what a picture is of: a planet without its name or its place.
type picKey struct {
	spec planetspec.Spec
	home bool
}

func picOf(s *planetspec.Spec, home bool) picKey {
	k := picKey{nowhere(*s), home}
	k.spec.Name, k.spec.Start = "", false
	return k
}

// planetPic is a planet's picture.
type planetPic struct {
	globe    *mapGlobeMesh
	kind     protocol.PlanetKind
	angle    float64 // where on its orbit its seed puts it, degrees
	uploaded bool
	used     int // the frame it was last asked for
}

type picResult struct {
	key picKey
	pic *planetPic
}

// planetPics has the pictures there are and makes those that are asked for.
type planetPics struct {
	have map[picKey]*planetPic
	jobs map[picKey]bool
	done chan picResult
}

// makePic makes a picture, on any goroutine.
func makePic(make func(planetspec.Spec, bool) (protocol.TerrainData, float64), key picKey) *planetPic {
	td, angle := make(key.spec, key.home)
	pm := &planetMesh{body: td.Body, terrain: td, loc: geo.NewLocator(td.Cells, td.Neighbors, td.Triangles)}
	pm.cellCol = cellColors(&pm.terrain)
	var surf *lookgen.Surface
	if !td.Look.Kind.Gas() {
		surf = lookgen.NewSurface(td, pm.loc, 1)
	}
	return &planetPic{globe: makeMapGlobe(pm, surf), kind: td.Look.Kind, angle: angle}
}

// picture is that of key, or nil while it is being made.
func (a *App) picture(key picKey) *planetPic {
	p := &a.pics
	if a.cfg.PlanetPicture == nil {
		return nil
	}
	if p.have == nil {
		p.have, p.jobs, p.done = map[picKey]*planetPic{}, map[picKey]bool{}, make(chan picResult, picsJobs)
	}
	for more := true; more; {
		select {
		case r := <-p.done:
			delete(p.jobs, r.key)
			p.have[r.key] = r.pic
			r.pic.used = a.frameNo
		default:
			more = false
		}
	}
	if pic := p.have[key]; pic != nil {
		pic.used = a.frameNo
		return pic
	}
	if a.cfg.ScreenshotPath != "" { // at once, for a picture of the screen
		pic := makePic(a.cfg.PlanetPicture, key)
		pic.used, p.have[key] = a.frameNo, pic
		return pic
	}
	if !p.jobs[key] && len(p.jobs) < picsJobs {
		p.jobs[key] = true
		p.trim()
		maker := a.cfg.PlanetPicture
		go func() { p.done <- picResult{key, makePic(maker, key)} }()
	}
	return nil
}

// trim forgets the picture that wasn't used for the longest time, if there are too many.
func (p *planetPics) trim() {
	if len(p.have) < picsMost {
		return
	}
	var old picKey
	first := math.MaxInt
	for k, pic := range p.have {
		if pic.used < first {
			old, first = k, pic.used
		}
	}
	if pic := p.have[old]; pic != nil {
		if pic.uploaded {
			pic.globe.unload()
		}
		delete(p.have, old)
	}
}

// seedAngle is where on its orbit a match finds s, in degrees, as far as that is known yet.
func (a *App) seedAngle(s *planetspec.Spec, home bool) float64 {
	if pic := a.picture(picOf(s, home)); pic != nil {
		return pic.angle
	}
	return usualAngle(s, home)
}

// usualAngle stands in for a place on the orbit that isn't known.
func usualAngle(s *planetspec.Spec, home bool) float64 {
	if home {
		return 226
	}
	return float64(s.Seed * 137 % 360)
}

// ballLean is how far the planets' north poles lean toward whoever looks at them.
const ballLean = 0.45

// drawBall draws a planet's picture around at, r pixels large, lit from sun: x to the right,
// y up and z toward the viewer. spin is how far it has turned.
func (a *App) drawBall(pic *planetPic, at rl.Vector2, r float32, sun mathx.Vec3, spin float64) bool {
	pt := &a.mapPaint
	if pic == nil || r < 1 || !pt.shader() {
		return false
	}
	if !pic.uploaded {
		pic.globe.upload()
		pic.uploaded = true
	}
	air := []float32{0.45, 0.68, 1, 0.75}
	switch {
	case !pic.kind.HasAir():
		air[3] = 0
	case pic.kind == protocol.KindVolcano:
		air[0], air[1], air[2] = 1, 0.5, 0.25
	}
	if air[3] > 0 && r > 5 { // the glow of the air outside of it
		glowDot(at, r*1.22, rl.NewColor(uint8(255*air[0]), uint8(255*air[1]), uint8(255*air[2]), 110))
	}
	rl.DrawRenderBatchActive()
	// The planet's own axes as they lie on the screen.
	ss, cs := math.Sincos(spin)
	sl, cl := math.Sincos(ballLean)
	x := mathx.V3(cs, sl*ss, -cl*ss)
	y := mathx.V3(0, cl, sl)
	z := mathx.V3(ss, -sl*cs, cl*cs)
	own := func(v mathx.Vec3) []float32 {
		return []float32{float32(x.Dot(v)), float32(y.Dot(v)), float32(z.Dot(v))}
	}
	rl.SetShaderValue(pt.mat.Shader, pt.eye, own(mathx.V3(0, 0, 1)), rl.ShaderUniformVec3)
	rl.SetShaderValue(pt.mat.Shader, pt.sun, own(sun.Norm()), rl.ShaderUniformVec3)
	rl.SetShaderValue(pt.mat.Shader, pt.air, air, rl.ShaderUniformVec4)
	// Flat in depth, so that all of it is between the near and the far plane of a flat picture.
	flat := func(v mathx.Vec3) mathx.Vec3 { return mathx.V3(v.X*float64(r), -v.Y*float64(r), v.Z*1e-3) }
	rl.DrawMesh(pic.globe.mesh, pt.mat.Material, toMatrix(affine{X: flat(x), Y: flat(y), Z: flat(z), T: mathx.V3(float64(at.X), float64(at.Y), -0.5)}))
	return true
}

// ballSpin is how far the planets in pictures have turned by now.
func (a *App) ballSpin() float64 {
	if a.cfg.ScreenshotPath != "" {
		return 0.6
	}
	return math.Mod(rl.GetTime()*0.12, 2*math.Pi)
}
